package main

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
)

// A run that is taken up keeps the packages that ended, tries again those that failed or could not be loaded, and drops the line
// that a stopped run left unfinished; doing it twice gives the same file.
func TestResultsKeepsWhatEnded(t *testing.T) {
	path := filepath.Join(t.TempDir(), "out.jsonl")
	done := `{"Package":"a","Outcome":"done"}` + "\n" + `{"Package":"c","Outcome":"time limit"}` + "\n"
	if err := os.WriteFile(path, []byte(done+`{"Package":"b","Outcome":"not loaded"}`+"\n"+`{"Package":"e","Outcome":"failed"}`+"\n"+`{"Package":"d","Outc`), 0o644); err != nil {
		t.Fatal(err)
	}
	for range 2 {
		f, have, err := results(path, true)
		if err != nil {
			t.Fatal(err)
		}
		f.Close()
		var pkgs []string
		for p := range have {
			pkgs = append(pkgs, p)
		}
		slices.Sort(pkgs)
		if !slices.Equal(pkgs, []string{"a", "c"}) {
			t.Errorf("packages %q", pkgs)
		}
		if got, err := os.ReadFile(path); err != nil || string(got) != done {
			t.Errorf("file %q, %v", got, err)
		}
	}
	// a file that holds something else is not overwritten
	if err := os.WriteFile(path, []byte("hello\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, _, err := results(path, true); err == nil {
		t.Error("another file was taken")
	}
	if got, _ := os.ReadFile(path); string(got) != "hello\n" {
		t.Errorf("another file was changed: %q", got)
	}
}
