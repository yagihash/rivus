package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func noDepDir(string) bool { return false }

func TestDepthBeyond(t *testing.T) {
	// app (main) -> a -> b -> c; app -> fmt (std) -> d (std); app -> c via a test variant only
	in := `{"ImportPath":"c","DepOnly":true,"Standard":false,"Module":{"Main":false}}
{"ImportPath":"b","DepOnly":true,"Imports":["c"],"Module":{"Main":false}}
{"ImportPath":"a","DepOnly":true,"Imports":["b"],"Module":{"Main":false}}
{"ImportPath":"d","DepOnly":true,"Standard":true}
{"ImportPath":"fmt","DepOnly":true,"Imports":["d"],"Standard":true}
{"ImportPath":"app","Imports":["a","fmt"],"Module":{"Main":true}}
{"ImportPath":"app [app.test]","Imports":["a","c"],"Module":{"Main":true}}
{"ImportPath":"app.test","Imports":["app [app.test]"]}
`
	for depth, want := range map[int]string{1: "a,b,c", 2: "b", 3: "", 4: ""} {
		got, err := depthBeyond(strings.NewReader(in), depth, noDepDir)
		if err != nil {
			t.Fatal(err)
		}
		if s := strings.Join(got, ","); s != want {
			t.Errorf("depth %d: %q, want %q", depth, s, want)
		}
	}
}

// A module that a replace points to by a directory is the project (depth 0), so what it imports is at depth 1;
// a package under -dep-dir is not.
func TestDepthBeyondReplacedModule(t *testing.T) {
	in := `{"ImportPath":"z","DepOnly":true,"Dir":"/w/lib/z","Module":{"Main":false}}
{"ImportPath":"lib/x","DepOnly":true,"Dir":"/w/lib/x","Imports":["z"],"Module":{"Main":false,"Replace":{"Dir":"/w/lib"}}}
{"ImportPath":"lib/y","DepOnly":true,"Dir":"/w/skel/y","Imports":["z"],"Module":{"Main":false,"Replace":{"Dir":"/w/skel"}}}
{"ImportPath":"app","Imports":["lib/x","lib/y"],"Module":{"Main":true}}
`
	got, err := depthBeyond(strings.NewReader(in), 1, noDepDir)
	if err != nil {
		t.Fatal(err)
	}
	if s := strings.Join(got, ","); s != "z" {
		t.Errorf("replace dir: %q, want z", s)
	}
	got, err = depthBeyond(strings.NewReader(in), 1, func(d string) bool { return strings.HasPrefix(d, "/w/skel") })
	if err != nil {
		t.Fatal(err)
	}
	if s := strings.Join(got, ","); s != "lib/y,z" {
		t.Errorf("-dep-dir: %q, want lib/y,z", s)
	}
}

// -lang rust in a directory with a go.mod does not run go list.
func TestDepDepthSetSkipsGoWithLangRust(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "go.mod"), []byte("module m\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	bin := t.TempDir()
	mark := filepath.Join(bin, "called")
	stub := "#!/bin/sh\ntouch " + mark + "\nexit 1\n"
	if err := os.WriteFile(filepath.Join(bin, "go"), []byte(stub), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
	o := withRun(analyzeOpts{})
	o.dir, o.lang, o.depLimit = dir, "rust", 1
	rs, err := o.depDepthSet(nil)
	if err != nil || rs != nil {
		t.Fatalf("got %v, %v; want nil, nil", rs, err)
	}
	if _, err := os.Stat(mark); err == nil {
		t.Error("go list was run")
	}
}
