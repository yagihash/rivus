package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// Where a baseline lives. A baseline (-baseline, -base) is either one JSON file, or a directory (scripts/bench/baselines/<measure>) that holds one file per
// language, and per direction for the combos: <lang>[-<dir>].json ("go.json", "go-ret.json"). Splitting it means that a change of one language or direction
// touches one file, so changes of different languages do not meet in the same file.
//
// A file of the directory holds exactly the entry of its own key ("go" or "go:ret") of the single-file form, in the same form. The directory is read by
// putting the files together into that single form, which the readers of each ratchet then judge as they always did: the split changes where the numbers
// are kept, not how they are judged. A file that holds another key than its name says, or more than one key, or a name that is no key, is an error, so
// that an entry cannot hide in the file of another language (and so that the name of a file, which loosen.json names, tells what it holds).

// isBaselineDir says whether a baseline path is a directory form. A path that ends in .json is a file, so a file that does not exist yet is not a directory.
func isBaselineDir(path string) bool { return !strings.HasSuffix(path, ".json") }

// fragmentFile is the name of the file that holds the key (a language, with ":<dir>" for a direction of the combos): "go:ret" is "go-ret.json".
func fragmentFile(key string) string { return strings.ReplaceAll(key, ":", "-") + ".json" }

// fragmentKey is the key a file name stands for ("go-ret.json" is "go:ret"), and false for a name that is not of the form.
func fragmentKey(name string) (string, bool) {
	stem, ok := strings.CutSuffix(name, ".json")
	if !ok || stem == "" || strings.Contains(stem, ":") || strings.HasPrefix(stem, "-") || strings.HasSuffix(stem, "-") || strings.Contains(stem, "--") {
		return "", false
	}
	lang, dir, has := strings.Cut(stem, "-")
	if strings.Contains(dir, "-") {
		return "", false
	}
	if has {
		return lang + ":" + dir, true
	}
	return lang, true
}

// readBaselineBytes returns the single-file form of a baseline: the file itself, or the files of the directory put together.
func readBaselineBytes(path string) ([]byte, error) {
	st, err := os.Stat(path)
	if err != nil {
		return nil, err
	}
	if !st.IsDir() {
		return os.ReadFile(path)
	}
	ents, err := os.ReadDir(path)
	if err != nil {
		return nil, err
	}
	all := map[string]json.RawMessage{}
	for _, e := range ents {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".json") {
			return nil, fmt.Errorf("%s: %s is not a baseline file of a language (<lang>[-<dir>].json)", path, e.Name())
		}
		want, ok := fragmentKey(e.Name())
		if !ok {
			return nil, fmt.Errorf("%s: %s is not a name of a baseline file (<lang>[-<dir>].json)", path, e.Name())
		}
		data, err := os.ReadFile(filepath.Join(path, e.Name()))
		if err != nil {
			return nil, err
		}
		var one map[string]json.RawMessage
		if err := json.Unmarshal(data, &one); err != nil {
			return nil, fmt.Errorf("%s: %s: %w", path, e.Name(), err)
		}
		if _, hasWant := one[want]; !hasWant || len(one) != 1 {
			return nil, fmt.Errorf("%s: %s must hold the entry %q and nothing else", path, e.Name(), want)
		}
		all[want] = one[want]
	}
	if len(all) == 0 {
		// an empty directory holds no baseline, as a path that does not exist (an -update then makes it)
		return nil, fmt.Errorf("%s: no baseline file in it: %w", path, os.ErrNotExist)
	}
	return json.Marshal(all)
}

// openBaseline opens a baseline for reading in its single-file form. A path that does not exist gives an error that satisfies errors.Is(err, os.ErrNotExist).
func openBaseline(path string) (io.ReadCloser, error) {
	b, err := readBaselineBytes(path)
	if err != nil {
		return nil, err
	}
	return io.NopCloser(bytes.NewReader(b)), nil
}

// createBaseline opens a baseline for writing; what is written is the single-file form. For a file it is os.Create. For a directory the form is split when
// the writer is closed: one file per key, each written in the form of the file (indented as the single file is), the files of keys that are gone removed.
// Writing the same form twice gives the same files.
func createBaseline(path string) (io.WriteCloser, error) {
	if !isBaselineDir(path) {
		return os.Create(path)
	}
	return &splitWriter{dir: path}, nil
}

type splitWriter struct {
	dir string
	buf bytes.Buffer
}

func (w *splitWriter) Write(p []byte) (int, error) { return w.buf.Write(p) }

func (w *splitWriter) Close() error {
	var all map[string]json.RawMessage
	if err := json.Unmarshal(w.buf.Bytes(), &all); err != nil {
		return fmt.Errorf("%s: %w", w.dir, err)
	}
	if len(all) == 0 {
		return fmt.Errorf("%s: nothing to write", w.dir)
	}
	if err := os.MkdirAll(w.dir, 0o755); err != nil {
		return err
	}
	keep := map[string]bool{}
	keys := make([]string, 0, len(all))
	for k := range all {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		name := fragmentFile(k)
		if got, ok := fragmentKey(name); !ok || got != k {
			return fmt.Errorf("%s: the key %q cannot be a file name (<lang>[-<dir>].json)", w.dir, k)
		}
		var one bytes.Buffer
		if err := json.Indent(&one, mustMarshal(map[string]json.RawMessage{k: all[k]}), "", "  "); err != nil {
			return err
		}
		one.WriteByte('\n')
		if err := os.WriteFile(filepath.Join(w.dir, name), one.Bytes(), 0o644); err != nil {
			return err
		}
		keep[name] = true
	}
	ents, err := os.ReadDir(w.dir)
	if err != nil {
		return err
	}
	for _, e := range ents {
		if !keep[e.Name()] && !e.IsDir() && strings.HasSuffix(e.Name(), ".json") {
			if err := os.Remove(filepath.Join(w.dir, e.Name())); err != nil {
				return err
			}
		}
	}
	return nil
}

func mustMarshal(v any) []byte {
	b, err := json.Marshal(v)
	if err != nil {
		panic(err)
	}
	return b
}

// statBaseline is os.Stat for a baseline: a directory with no baseline file in it is as missing as a path that does not exist.
func statBaseline(path string) error {
	st, err := os.Stat(path)
	if err != nil {
		return err
	}
	if st.IsDir() {
		ents, err := os.ReadDir(path)
		if err != nil {
			return err
		}
		if len(ents) == 0 {
			return os.ErrNotExist
		}
	}
	return nil
}
