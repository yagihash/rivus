package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const storeFlow = `{
  "dart": {"silent_miss": 0, "false_positive": 0, "match": 5, "match_caveat": 1},
  "go": {"silent_miss": 0, "false_positive": 1, "match": 7, "match_caveat": 2}
}`

// A baseline written into a directory holds one file per key, and reads back as what was written; writing it again changes nothing.
func TestBaselineDirRoundTrip(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "flow")
	for i := 0; i < 2; i++ {
		w, err := createBaseline(dir)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := w.Write([]byte(storeFlow)); err != nil {
			t.Fatal(err)
		}
		if err := w.Close(); err != nil {
			t.Fatal(err)
		}
	}
	ents, _ := os.ReadDir(dir)
	if len(ents) != 2 || ents[0].Name() != "dart.json" || ents[1].Name() != "go.json" {
		t.Fatalf("files: %v", ents)
	}
	go1, _ := os.ReadFile(filepath.Join(dir, "go.json"))
	if !strings.HasPrefix(string(go1), "{\n  \"go\": {\n    \"silent_miss\": 0,") || !strings.HasSuffix(string(go1), "}\n") {
		t.Errorf("go.json: %q", go1)
	}
	r, err := openBaseline(dir)
	if err != nil {
		t.Fatal(err)
	}
	f, err := ReadBaseline(r)
	if err != nil {
		t.Fatal(err)
	}
	if f["go"].Match != 7 || f["dart"].MatchCaveat != 1 || len(f) != 2 {
		t.Errorf("%+v", f)
	}
	// a key that is gone from what is written is gone from the directory
	w, _ := createBaseline(dir)
	w.Write([]byte(`{"go": {"silent_miss": 0, "false_positive": 1, "match": 7, "match_caveat": 2}}`))
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(dir, "dart.json")); !os.IsNotExist(err) {
		t.Errorf("dart.json must be removed: %v", err)
	}
}

// An update through the command writes the directory, and the numbers of the languages that the measurement does not hold are kept.
func TestBaselineDirUpdateKeepsOtherLanguages(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "flow")
	w, _ := createBaseline(dir)
	w.Write([]byte(storeFlow))
	w.Close()
	rows := filepath.Join(t.TempDir(), "rows.tsv")
	os.WriteFile(rows, []byte("lang\tfixture\tid\tsource\tsink\tclass\tuncertainty_kinds\ngo\tf\t1\ta\tb\tmatch\t\n"), 0o644)
	var out, errb bytes.Buffer
	if code := ratchetMain([]string{"-update", "-rows", rows, "-baseline", dir}, &out, &errb); code != 0 {
		t.Fatalf("%d %s %s", code, out.String(), errb.String())
	}
	dart, _ := os.ReadFile(filepath.Join(dir, "dart.json"))
	if !strings.Contains(string(dart), `"match": 5`) {
		t.Errorf("dart.json changed: %s", dart)
	}
	gof, _ := os.ReadFile(filepath.Join(dir, "go.json"))
	if !strings.Contains(string(gof), `"match": 1`) {
		t.Errorf("go.json not updated: %s", gof)
	}
}

// A file that holds another key than its name, a name that is no key, and an empty directory are errors.
func TestBaselineDirRejectsMisplacedFiles(t *testing.T) {
	for name, files := range map[string]map[string]string{
		"wrong key":  {"go.json": `{"dart": {}}`},
		"two keys":   {"go.json": `{"go": {}, "dart": {}}`},
		"odd name":   {"go-ret-x.json": `{"go:ret": {}}`},
		"other file": {"go.txt": `x`},
		"empty":      {},
	} {
		dir := t.TempDir()
		for n, c := range files {
			os.WriteFile(filepath.Join(dir, n), []byte(c), 0o644)
		}
		if _, err := openBaseline(dir); err == nil {
			t.Errorf("%s: must fail", name)
		}
	}
	if _, err := openBaseline(filepath.Join(t.TempDir(), "none")); !os.IsNotExist(err) {
		t.Errorf("a missing directory must be ErrNotExist: %v", err)
	}
}

func TestFragmentNames(t *testing.T) {
	for _, c := range []struct{ key, file string }{{"go", "go.json"}, {"go:ret", "go-ret.json"}, {"dart:async", "dart-async.json"}} {
		if fragmentFile(c.key) != c.file {
			t.Errorf("%s: %s", c.key, fragmentFile(c.key))
		}
		if k, ok := fragmentKey(c.file); !ok || k != c.key {
			t.Errorf("%s: %s %v", c.file, k, ok)
		}
	}
}

// loosen.json names the file of a directory baseline (<measure>/<lang>[-<dir>].json): it loosens a count of that file and of no other.
func TestLoosenPerFile(t *testing.T) {
	t.Cleanup(resetLoosen)
	t.Setenv("PR_NUMBER", "7")
	t.Setenv("BASE_SHA", "")
	path := filepath.Join(t.TempDir(), "loosen.json")
	os.WriteFile(path, []byte(`[{"file":"programs/go.json","lang":"go","program":"p","side":"flow","metric":"match","from":3,"to":2,"pr":7,"reason":"r"},
{"file":"combos/go-ret.json","lang":"go:ret","program":"call","side":"flow","metric":"match","from":3,"to":2,"pr":7,"reason":"r"}]`), 0o644)
	if err := useLoosen(path, "scripts/bench/baselines/programs"); err != nil {
		t.Fatal(err)
	}
	if len(loosenState.items) != 1 || !loosened("go/p flow", "match", 3, 2) {
		t.Errorf("the entry of programs/go.json must loosen its count: %v", loosenState.items)
	}
	if loosened("rust/p flow", "match", 3, 2) {
		t.Error("an entry of go.json must not loosen a count of rust.json")
	}
	if err := useLoosen(path, "scripts/bench/baselines/combos"); err != nil {
		t.Fatal(err)
	}
	if !loosened("go:ret/call flow", "match", 3, 2) || loosened("go/call flow", "match", 3, 2) {
		t.Error("go-ret.json holds the key go:ret only")
	}
}

// The real baselines are in the form that writing them gives, file by file: the same input gives the same bytes, so an update touches only the files
// whose numbers moved.
func TestRealBaselineFilesAreInWrittenForm(t *testing.T) {
	measures, err := os.ReadDir("../bench/baselines")
	if err != nil || len(measures) == 0 {
		t.Fatalf("no baselines: %v", err)
	}
	for _, m := range measures {
		src := filepath.Join("../bench/baselines", m.Name())
		merged, err := readBaselineBytes(src)
		if err != nil {
			t.Fatal(err)
		}
		dst := filepath.Join(t.TempDir(), m.Name())
		w, _ := createBaseline(dst)
		w.Write(merged)
		if err := w.Close(); err != nil {
			t.Fatal(err)
		}
		files, _ := os.ReadDir(src)
		for _, f := range files {
			a, _ := os.ReadFile(filepath.Join(src, f.Name()))
			b, err := os.ReadFile(filepath.Join(dst, f.Name()))
			if err != nil || !bytes.Equal(a, b) {
				t.Errorf("%s/%s is not in the form that an update writes", m.Name(), f.Name())
			}
		}
	}
}
