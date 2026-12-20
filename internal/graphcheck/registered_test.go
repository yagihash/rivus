package graphcheck

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func stubRivus(t *testing.T, body string) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), "rivus")
	if err := os.WriteFile(p, []byte("#!/bin/sh\n"+body+"\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	return p
}

// A "graph callees --refs" that fails or prints what is not JSON is kept in the notes, once for each function, and the function
// registers nothing; one that works adds no note.
func TestRegisteredByKeepsWhatItCouldNotRead(t *testing.T) {
	cases := []struct {
		name, body string
		want       map[string]bool
		notes      string
	}{
		{"fails", "echo boom >&2; exit 2", map[string]bool{}, "boom"},
		{"not json", "echo nope", map[string]bool{}, "not JSON"},
		{"ok", `echo '{"edges":[{"to":"cb","kind":"ref","via_callee":"dart:async#Stream.listen"}]}'`, map[string]bool{"cb": true}, ""},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			var notes []string
			f := registeredBy(stubRivus(t, c.body), t.TempDir(), nil, "g.db", &notes)
			for i := 0; i < 2; i++ {
				got := f("caller")
				if len(got) != len(c.want) || got["cb"] != c.want["cb"] {
					t.Fatalf("registered %v, want %v", got, c.want)
				}
			}
			if c.notes == "" {
				if len(notes) != 0 {
					t.Fatalf("notes %v, want none", notes)
				}
				return
			}
			if len(notes) != 1 || !strings.Contains(notes[0], c.notes) || !strings.Contains(notes[0], "caller") {
				t.Fatalf("notes %q, want one that has %q and the caller", notes, c.notes)
			}
		})
	}
}
