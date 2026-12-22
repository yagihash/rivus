package graphdb

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"sort"
	"strings"
	"sync"
	"time"
)

// The source hash is the key of a saved file: the file is used again only
// when what it was made from is exactly what there is now. It is made of
//
//   - the configuration: the flags, the rules, the version of rivus, the
//     environment and the toolchains (a list of names and values),
//   - the files the load read, each with the hash of its content, and
//   - the manifest: the hash of the list of the files of the tree, so that a
//     file that is new (that the load could now read) is noticed too.
//
// A doubt always means "make it again": a false "fresh" misses a change, and a
// false "stale" only costs the time of an index.

// KeyVersion is the version of how the hash is composed.
const KeyVersion = "rivus.srckey/1"

// Entry is a file to hash.
type Entry struct {
	// Path is the name the file is stored under, Abs where it is.
	Path, Abs, Kind string
	// SHA256 and Size, when SHA256 is set, are the hash and the size of the content as the analysis read it: HashFiles takes
	// them for a regular file (it reads the file only for a link, or when it is not there) and holds the time the file was
	// written against since all the same.
	SHA256 string
	Size   int64
}

// HashFiles hashes the content of the entries, in parallel. The result is in
// the order of the entries. A file that cannot be read is recorded with the
// hash "unreadable": it is the same at the next check, and a file that becomes
// readable is a change. since, if not zero, is when the load started: a file
// that was written after that may have changed while it was read, and is an
// error (the index would claim a state that no one saw).
func HashFiles(entries []Entry, since time.Time) ([]FileRec, error) {
	out := make([]FileRec, len(entries))
	errs := make([]error, len(entries))
	var wg sync.WaitGroup
	next := make(chan int)
	for w := 0; w < hashWorkers(); w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			buf := make([]byte, 64<<10) // one buffer for every file of the worker, not one for each
			for i := range next {
				e := entries[i]
				rec := FileRec{Path: e.Path, Kind: e.Kind}
				sum, size, mod, err := hashEntry(e, buf)
				if err != nil {
					rec.SHA256, rec.Size = "unreadable", -1
				} else {
					rec.SHA256, rec.Size = sum, size
					if !since.IsZero() && !mod.Before(since) && guarded(e.Kind) {
						errs[i] = fmt.Errorf("%s changed while it was being read: run it again once the files are at rest", e.Path)
					}
				}
				out[i] = rec
			}
		}()
	}
	for i := range entries {
		next <- i
	}
	close(next)
	wg.Wait()
	for _, err := range errs {
		if err != nil {
			return nil, err
		}
	}
	return out, nil
}

// hashWorkers is how many files are hashed at once: a few, so that the hash does not take the cores the analysis (or the
// extractor that runs beside it) needs; reading cached files is not what waits for more.
func hashWorkers() int { return max(1, min(4, runtime.NumCPU()/2)) }

// hashEntry is hashFile, but for an entry whose content the analysis read it takes that (the file is only looked at, for its time).
func hashEntry(e Entry, buf []byte) (string, int64, time.Time, error) {
	if e.SHA256 != "" {
		if fi, err := os.Lstat(e.Abs); err == nil && fi.Mode().IsRegular() {
			return e.SHA256, e.Size, fi.ModTime(), nil
		}
	}
	return hashFile(e.Abs, buf)
}

// guarded: the files whose change during the load is an error. The lock files
// are not: a tool the load runs may write one (cargo makes a Cargo.lock).
func guarded(kind string) bool { return kind != "lock" && kind != "module" && kind != "generated" }

func hashFile(path string, buf []byte) (string, int64, time.Time, error) {
	fi, err := os.Lstat(path)
	if err != nil {
		return "", 0, time.Time{}, err
	}
	h := sha256.New()
	switch {
	case fi.Mode()&os.ModeSymlink != 0:
		// a link is its target's name and, when it leads to a file, the content of the file: the load reads the file through its
		// own path, and the listing of the tree does not follow links, so that nothing else holds the content (a file outside
		// the tree). A link to a directory is the name only (it is not walked here).
		t, err := os.Readlink(path)
		if err != nil {
			return "", 0, time.Time{}, err
		}
		io.WriteString(h, "link:"+t)
		size, mod := int64(len(t)), fi.ModTime()
		switch ti, err := os.Stat(path); {
		case err != nil:
			io.WriteString(h, "\x00unreachable")
		case ti.Mode().IsRegular():
			f, err := os.Open(path)
			if err != nil {
				io.WriteString(h, "\x00unreadable")
				break
			}
			defer f.Close()
			io.WriteString(h, "\x00content:")
			n, err := io.CopyBuffer(h, struct{ io.Reader }{f}, buf)
			if err != nil {
				return "", 0, time.Time{}, err
			}
			size += n
			if ti.ModTime().After(mod) {
				mod = ti.ModTime()
			}
		}
		return hex.EncodeToString(h.Sum(nil)), size, mod, nil
	case !fi.Mode().IsRegular():
		return "", 0, time.Time{}, fmt.Errorf("%s: not a regular file", path)
	}
	f, err := os.Open(path)
	if err != nil {
		return "", 0, time.Time{}, err
	}
	defer f.Close()
	n, err := io.CopyBuffer(h, struct{ io.Reader }{f}, buf)
	if err != nil {
		return "", 0, time.Time{}, err
	}
	return hex.EncodeToString(h.Sum(nil)), n, fi.ModTime(), nil
}

// HashBytes is the SHA-256 of s, in hex.
func HashBytes(b []byte) string {
	s := sha256.Sum256(b)
	return hex.EncodeToString(s[:])
}

// SkipDir says which directories the listing of a tree leaves out: the
// version control data, the places tools put what they make, the output of the
// build. A directory that the analysis can read (a hidden one that holds
// source, as lib/.generated does) is not left out.
func SkipDir(root, dir string, name string) bool {
	switch name {
	case ".git", ".hg", ".svn", ".dart_tool", ".rivus", "node_modules", ".gradle", ".idea", ".vscode":
		return true
	case "build", "target":
		// build output at the top of a project; deeper, a package may have such a name
		return filepath.Dir(dir) == root
	}
	return false
}

// ListTree lists the files of the directories in roots (the first is the
// project: its files are named relative to it, the others by their absolute
// path), without the directories SkipDir leaves out, and without the paths in
// exclude (the file of the graph itself). A link is listed by its name and not
// followed. The list is sorted.
func ListTree(roots []string, exclude map[string]bool) ([]Entry, error) {
	return ListTreeScoped(roots, exclude, nil)
}

// Scope is a directory (absolute) that ListTreeScoped lists: its whole tree when Deep, else only the files that are in it.
type Scope struct {
	Dir  string
	Deep bool
	// SkipHidden leaves out of a Deep tree the files and directories below Dir that begin with "." or "_" (what
	// "//go:embed dir" does not embed). Another scope that reaches them still lists them.
	SkipHidden bool
}

// ListTreeScoped is ListTree for the part of the roots the scopes name: what it lists is what ListTree lists, left to the
// files that are in a scope (and the files that are directly in a root, which are where the go.mod and the go.work are). A
// nil scope is no limit. It is for a load that reads some directories of a large tree, as the Go load does: a file that is
// new in a directory it does not read is not a change of what it read.
func ListTreeScoped(roots []string, exclude map[string]bool, scope []Scope) ([]Entry, error) {
	var out []Entry
	type root struct {
		dir   string
		first bool
	}
	var kept []root
	for i, r := range roots {
		inside := false
		for _, k := range kept {
			if r == k.dir || strings.HasPrefix(r, k.dir+string(filepath.Separator)) {
				inside = true
			}
		}
		if !inside {
			kept = append(kept, root{r, i == 0})
		}
	}
	for _, rt := range kept {
		display := func(p string) string {
			if rt.first {
				if r, err := filepath.Rel(rt.dir, p); err == nil {
					return filepath.ToSlash(r)
				}
			}
			return filepath.ToSlash(p)
		}
		unreadable := func(p string) {
			// a directory that cannot be listed is a doubt, not a pass
			out = append(out, Entry{Path: display(p) + "/?unreadable", Abs: p, Kind: "tree"})
		}
		walk := func(start string, skipHidden bool) error {
			return filepath.WalkDir(start, func(p string, d fs.DirEntry, err error) error {
				if err != nil {
					if p == rt.dir {
						return err
					}
					unreadable(p)
					return nil
				}
				if skipHidden && p != start && (strings.HasPrefix(d.Name(), ".") || strings.HasPrefix(d.Name(), "_")) {
					if d.IsDir() {
						return filepath.SkipDir
					}
					return nil
				}
				if d.IsDir() {
					if p != rt.dir && SkipDir(rt.dir, p, d.Name()) {
						return filepath.SkipDir
					}
					return nil
				}
				if exclude[p] {
					return nil
				}
				out = append(out, Entry{Path: display(p), Abs: p, Kind: "tree"})
				return nil
			})
		}
		if scope == nil {
			if err := walk(rt.dir, false); err != nil {
				return nil, err
			}
			continue
		}
		for _, sc := range scopesIn(rt.dir, scope) {
			if sc.Deep {
				if err := walk(sc.Dir, sc.SkipHidden); err != nil {
					return nil, err
				}
				continue
			}
			ents, err := os.ReadDir(sc.Dir)
			if err != nil {
				if sc.Dir == rt.dir {
					return nil, err
				}
				unreadable(sc.Dir)
				continue
			}
			for _, d := range ents {
				p := filepath.Join(sc.Dir, d.Name())
				if !d.IsDir() && !exclude[p] {
					out = append(out, Entry{Path: display(p), Abs: p, Kind: "tree"})
				}
			}
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Path < out[j].Path })
	// a tree that skips hidden files does not hold the scopes under it, so two scopes may list one file
	return slices.CompactFunc(out, func(a, b Entry) bool { return a.Path == b.Path }), nil
}

// scopesIn are the scopes that are in root (and the files of root itself), without those another one holds and without those
// that ListTree would not reach (under a directory SkipDir leaves out).
func scopesIn(root string, scope []Scope) []Scope {
	sep := string(filepath.Separator)
	inRoot := func(d string) bool { return d == root || strings.HasPrefix(d, root+sep) }
	reachable := func(d string) bool {
		rel, err := filepath.Rel(root, d)
		if err != nil || rel == "." {
			return true
		}
		cur := root
		for _, part := range strings.Split(rel, sep) {
			next := filepath.Join(cur, part)
			if SkipDir(root, next, part) {
				return false
			}
			cur = next
		}
		return true
	}
	cand := []Scope{{Dir: root}}
	for _, sc := range scope {
		if inRoot(sc.Dir) && reachable(sc.Dir) {
			cand = append(cand, Scope{Dir: filepath.Clean(sc.Dir), Deep: sc.Deep, SkipHidden: sc.SkipHidden})
		}
	}
	var out []Scope
	seen := map[Scope]bool{}
	for _, c := range cand {
		held := false
		for _, o := range cand {
			if o.Deep && !o.SkipHidden && o != c && (c.Dir == o.Dir || strings.HasPrefix(c.Dir, o.Dir+sep)) {
				held = true
			}
		}
		if !held && !seen[c] {
			seen[c] = true
			out = append(out, c)
		}
	}
	return out
}

// Manifest is the hash of a list of names.
func Manifest(entries []Entry) string {
	h := sha256.New()
	for _, e := range entries {
		fmt.Fprintf(h, "%d:%s\n", len(e.Path), e.Path)
	}
	return hex.EncodeToString(h.Sum(nil))
}

// Compose makes the source hash from its parts.
func Compose(config map[string]string, files []FileRec, manifest string) string {
	h := sha256.New()
	fmt.Fprintf(h, "%s\n", KeyVersion)
	keys := make([]string, 0, len(config))
	for k := range config {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		fmt.Fprintf(h, "cfg %d:%s %d:%s\n", len(k), k, len(config[k]), config[k])
	}
	fs := append([]FileRec(nil), files...)
	sort.Slice(fs, func(i, j int) bool { return fs[i].Path < fs[j].Path })
	for _, f := range fs {
		fmt.Fprintf(h, "file %d:%s %s %s\n", len(f.Path), f.Path, f.Kind, f.SHA256)
	}
	fmt.Fprintf(h, "manifest %s\n", manifest)
	return hex.EncodeToString(h.Sum(nil))
}

// Parts is the key as made now, to be held against the one a file recorded.
type Parts struct {
	Config   map[string]string
	Files    []FileRec
	Manifest string
}

// Differences says what is not the same in the two keys, for a reader: one
// line for each thing, the first max of them (and a count of the rest).
func Differences(stored *KeyParts, now *Parts, max int) []string {
	var out []string
	add := func(s string) { out = append(out, s) }
	keys := map[string]bool{}
	for k := range stored.Config {
		keys[k] = true
	}
	for k := range now.Config {
		keys[k] = true
	}
	sorted := make([]string, 0, len(keys))
	for k := range keys {
		sorted = append(sorted, k)
	}
	sort.Strings(sorted)
	for _, k := range sorted {
		a, aok := stored.Config[k]
		b, bok := now.Config[k]
		switch {
		case aok && !bok:
			add(fmt.Sprintf("%s: was set, now it is not", k))
		case !aok && bok:
			add(fmt.Sprintf("%s: was not set, now it is", k))
		case a != b:
			add(fmt.Sprintf("%s: changed (%s -> %s)", k, shorten(a), shorten(b)))
		}
	}
	old := map[string]FileRec{}
	for _, f := range stored.Files {
		old[f.Path] = f
	}
	seen := map[string]bool{}
	for _, f := range now.Files {
		seen[f.Path] = true
		o, ok := old[f.Path]
		switch {
		case !ok:
			add(fmt.Sprintf("file added: %s", f.Path))
		case o.SHA256 != f.SHA256:
			add(fmt.Sprintf("file changed: %s", f.Path))
		}
	}
	for _, f := range stored.Files {
		if !seen[f.Path] {
			add(fmt.Sprintf("file gone: %s", f.Path))
		}
	}
	if stored.Manifest != now.Manifest {
		add("the list of the files of the tree changed (a file was added, removed or renamed)")
	}
	if len(out) > max {
		rest := len(out) - max
		out = append(out[:max], fmt.Sprintf("... and %d more", rest))
	}
	return out
}

func shorten(s string) string {
	if len(s) > 60 {
		return s[:57] + "..."
	}
	return s
}

// RulesHash is the hash of the part of the configuration that is the rules (the keys "rules.*": the built-in rules by their content,
// the packs and the files). A result that depends on the rules is old when it differs.
func RulesHash(config map[string]string) string {
	keys := make([]string, 0, len(config))
	for k := range config {
		if strings.HasPrefix(k, "rules.") {
			keys = append(keys, k)
		}
	}
	sort.Strings(keys)
	h := sha256.New()
	for _, k := range keys {
		fmt.Fprintf(h, "%d:%s %d:%s\n", len(k), k, len(config[k]), config[k])
	}
	return hex.EncodeToString(h.Sum(nil))
}
