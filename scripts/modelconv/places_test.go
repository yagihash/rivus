package main

import (
	"bytes"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

const repo = "../.."

// The committed files are what the embedded rule files convert to now, byte by byte.
func TestCommittedFilesAreCurrent(t *testing.T) {
	const fix = "in the root of the repository, run `go run ./scripts/modelconv -root .`"
	made, err := generate()
	if err != nil {
		t.Fatal(err)
	}
	for path, want := range made.files {
		got, err := os.ReadFile(filepath.Join(repo, path))
		if err != nil || !bytes.Equal(got, want) {
			t.Errorf("%s is not what its rule file converts to (%v); %s", path, err, fix)
		}
	}
	old, err := stale(repo, made.files)
	if err != nil || len(old) > 0 {
		t.Errorf("files that no rule file converts to: %v (%v); %s", old, err, fix)
	}
}

// Writing puts each file in its directory, removes what is no longer made, and does the same when run again.
func TestWrite(t *testing.T) {
	root := t.TempDir()
	old := filepath.Join(root, packDir, "go-gone.yaml")
	if err := os.MkdirAll(filepath.Dir(old), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(old, []byte("gone"), 0o644); err != nil {
		t.Fatal(err)
	}
	files := map[string][]byte{
		placeOf("go-stdlib.yaml"):     []byte("a"),
		placeOf("go-gin.yaml"):        []byte("b"),
		rulesDir + "/" + ruleFileName: []byte("c"),
	}
	want := []string{builtinDir + "/go-stdlib.yaml", packDir + "/go-gin.yaml", rulesDir + "/default-rules.yaml"}
	for range 2 {
		if err := write(root, files); err != nil {
			t.Fatal(err)
		}
		for i, path := range want {
			if got, err := os.ReadFile(filepath.Join(root, path)); err != nil || string(got) != []string{"a", "b", "c"}[i] {
				t.Errorf("%s: %q, %v", path, got, err)
			}
		}
		if got, err := stale(root, files); err != nil || !slices.Equal(got, nil) {
			t.Errorf("left over: %v, %v", got, err)
		}
	}
}
