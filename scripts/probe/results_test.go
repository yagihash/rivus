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
	done := `{"Package":"a","Outcome":"done","Report":{}}` + "\n" + `{"Package":"c","Outcome":"time limit"}` + "\n"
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
	// a file that holds something else is not overwritten, whether or not it ends a line, and neither is one with a line
	// that no run writes
	for _, other := range []string{
		"hello\n",
		"hello",
		`{"my":"notes"}`,
		`{"my":"notes"}` + "\n",
		done + "notes",
		`{"Package":"a","Outcome":"finished"}` + "\n",
		`{"Package":"a","Outcome":"not started"}` + "\n",
		`{"Package":"a","Outcome":"done"}` + "\n",
		`{"Package":"a","Outcome":"time limit","Report":{}}` + "\n",
	} {
		if err := os.WriteFile(path, []byte(other), 0o644); err != nil {
			t.Fatal(err)
		}
		if _, _, err := results(path, true); err == nil {
			t.Errorf("%q was taken", other)
		}
		if got, _ := os.ReadFile(path); string(got) != other {
			t.Errorf("%q was changed to %q", other, got)
		}
	}
	// a run that was stopped as it began its first line
	for _, begun := range []string{"", "{", `{"Package":`} {
		if err := os.WriteFile(path, []byte(begun), 0o644); err != nil {
			t.Fatal(err)
		}
		f, have, err := results(path, true)
		if err != nil || len(have) != 0 {
			t.Fatalf("%q: %v, %v", begun, have, err)
		}
		f.Close()
	}
}
