package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestLoosenCheck(t *testing.T) {
	entry := func(approved string) string {
		return `{"file":"flow/go.json","lang":"go","metric":"match","from":2,"to":1,` + approved + `,"reason":"approved"}`
	}
	sha := strings.Repeat("a", 40)
	own, ownBase, other := entry(`"pr":7`), entry(`"base":"`+sha+`"`), entry(`"pr":6`)
	otherBase := entry(`"base":"` + strings.Repeat("b", 40) + `"`)
	list := func(e ...string) string { return "[" + strings.Join(e, ",") + "]\n" }
	for _, c := range []struct {
		name      string
		now, base string // base "": the base has no file
		want      int
	}{
		{"own entries", list(own, ownBase), list(), 0},
		{"another number among them", list(own, other), list(), 1},
		{"another base commit", list(otherBase), list(), 1},
		{"not changed, others left behind", list(other), list(other), 0},
		{"emptied", list(), list(other), 0},
		{"no file in the base", list(other), "", 1},
		{"malformed", "[{}]", list(), 1},
	} {
		t.Run(c.name, func(t *testing.T) {
			t.Setenv("PR_NUMBER", "7")
			t.Setenv("BASE_SHA", sha)
			dir := t.TempDir()
			write := func(name, s string) string {
				p := filepath.Join(dir, name)
				if err := os.WriteFile(p, []byte(s), 0o644); err != nil {
					t.Fatal(err)
				}
				return p
			}
			args := []string{"-loosen", write("now.json", c.now)}
			if c.base != "" {
				args = append(args, "-base", write("base.json", c.base))
			}
			var out, errOut strings.Builder
			if got := loosenCheckMain(args, &out, &errOut); got != c.want {
				t.Fatalf("exit %d, want %d: %s%s", got, c.want, out.String(), errOut.String())
			}
		})
	}
}
