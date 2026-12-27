package modelfile

import (
	"fmt"
	"slices"
	"strings"
	"testing"
)

// The bundled file of these tests has a row that moves a value, one of a method, one that only makes a source, and a
// type whose bodies it replaces.
const idleBundled = `model: rivus/go/base
language: go
library: {module: b}
checked:
- {package: b, versions: ">=1", checked_with: "1.0.0", how: compared_with_bodies, on: "2026-01-01"}
bodies: {replaced_by_rows: [{type: b.Gone}]}
entries:
- function: b.F
  moves: [{from: arg0, to: result}]
- function: (b.T).M
  moves: [{from: arg0, to: result}]
- function: b.S
  value_from: [{label: http.request, at: result}]
`

// Each key that may change nothing, in a shape that takes effect and in one that does not. `§` is the number of the
// line that is expected to be said: the lines of want are those of the user's file, and a bundled file says none.
func TestIdleLines(t *testing.T) {
	const head = "model: c/d\nlanguage: go\n" // lines 1 and 2
	for _, c := range []struct {
		name, user string
		other      string // a second file of the user's
		options    Options
		want       []string // "line key"
	}{
		{name: "library with a default", user: "library: {module: a}\nbodies: {default: replaced_by_rows}\nentries: []\n"},
		{name: "library with default read", user: "library: {module: a}\nbodies: {default: read}\nentries: []\n"},
		{name: "library alone", user: "library: {module: a}\nentries: []\n", want: []string{"3 library"}},
		{name: "library of modules, the key on its own line", user: "library:\n  modules: [a, e]\nentries: []\n", want: []string{"3 library"}},

		{name: "reason of a default", user: "library: {module: a}\nbodies: {default: replaced_by_rows, reason: why}\nentries: []\n"},
		{name: "reason of a replaced type", user: "bodies: {reason: why, replaced_by_rows: [{type: a.T}]}\nentries: []\n"},
		{name: "reason, and a flag reads every body", user: "bodies: {reason: why, replaced_by_rows: [{type: a.T}]}\nentries: []\n",
			options: Options{ReadDeclaredBodies: true}},
		{name: "reason alone", user: "bodies:\n  reason: why\nentries: []\n", want: []string{"4 bodies.reason"}},
		{name: "reason of read", user: "library: {module: a}\nbodies: {default: read, reason: why}\nentries: []\n", want: []string{"4 bodies.reason"}},

		{name: "a function with a row of the file", user: "bodies: {read_anyway: [{function: a.F}]}\nentries:\n- function: a.F\n  moves: [{from: arg0, to: result}]\n"},
		{name: "a function with a row of another file", user: "bodies: {read_anyway: [{function: a.F}]}\nentries: []\n",
			other: "entries:\n- function: a.F\n  moves: [{from: arg0, to: result}]\n"},
		{name: "a function with a bundled row", user: "bodies: {read_anyway: [{function: b.F}]}\nentries: []\n"},
		{name: "a type with a bundled row of a method", user: "bodies: {read_anyway: [{type: b.T}]}\nentries: []\n"},
		{name: "a type that a bundled file replaces", user: "bodies: {read_anyway: [{type: b.Gone}]}\nentries: []\n"},
		{name: "a function with no row", user: "bodies: {read_anyway: [{function: a.F}]}\nentries: []\n", want: []string{"3 bodies.read_anyway"}},
		{name: "a function with a row that moves nothing", user: "bodies: {read_anyway: [{function: b.S}]}\nentries: []\n", want: []string{"3 bodies.read_anyway"}},
		{name: "a type with no row", user: "bodies: {read_anyway: [{type: a.T}]}\nentries: []\n", want: []string{"3 bodies.read_anyway"}},
		{name: "a type whose one method the file replaces by name", user: "bodies:\n  read_anyway: [{type: a.T}]\n  replaced_by_rows: [{function: (a.T).M}]\nentries:\n- function: (a.T).M\n  moves: [{from: arg0, to: result}]\n",
			want: []string{"4 bodies.read_anyway"}},
		{name: "a row that the flags leave out", user: "bodies: {read_anyway: [{function: b.F}]}\nentries: []\n",
			options: Options{Excluded: []FileID{{Name: "b.yaml", Bundled: true}}}, want: []string{"3 bodies.read_anyway"}},

		{name: "every one, each with its line", user: "library: {module: a}\nbodies:\n  reason: why\n  read_anyway:\n  - {function: a.F}\n  - {function: b.F}\n  - {type: a.T}\nentries: []\n",
			want: []string{"3 library", "5 bodies.reason", "7 bodies.read_anyway", "9 bodies.read_anyway"}},
		{name: "two items on one line", user: "bodies: {read_anyway: [{function: a.F}, {function: a.G}]}\nentries: []\n",
			want: []string{"3 bodies.read_anyway", "3 bodies.read_anyway"}},
	} {
		t.Run(c.name, func(t *testing.T) {
			files := []File{{Name: "b.yaml", Data: []byte(idleBundled), Bundled: true}, {Name: "u.yaml", Data: []byte(head + c.user)}}
			if c.other != "" {
				files = append(files, File{Name: "v.yaml", Data: []byte("model: c/e\nlanguage: go\n" + c.other)})
			}
			set, err := Load(files)
			if err != nil {
				t.Fatal(err)
			}
			l, err := set.Layer(c.options)
			if err != nil {
				t.Fatal(err)
			}
			for _, f := range l.Files {
				if f.Out != "" {
					continue
				}
				if _, err := l.RuleSet(f.FileID); err != nil {
					t.Fatal(err)
				}
			}
			var got []string
			for _, x := range l.Idle(FileID{Name: "u.yaml"}) {
				got = append(got, fmt.Sprintf("%d %s", x.Line, x.Key))
			}
			if !slices.Equal(got, c.want) {
				t.Errorf("got %q; want %q", got, c.want)
			}
			if x := l.Idle(FileID{Name: "b.yaml", Bundled: true}); len(x) != 0 {
				t.Errorf("a bundled file says %v", x)
			}
		})
	}
}

// What makes it enough for keepsSomething to look for a replaced type in the bundled files: two files of the user's
// cannot say both of one type.
func TestIdleLinesUserTypeReplacedAndReadIsRefused(t *testing.T) {
	_, err := Load([]File{
		{Name: "a.yaml", Data: []byte("model: c/a\nlanguage: go\nbodies: {replaced_by_rows: [{type: a.T}]}\nentries: []\n")},
		{Name: "b.yaml", Data: []byte("model: c/b\nlanguage: go\nbodies: {read_anyway: [{type: a.T}]}\nentries: []\n")},
	})
	if err == nil || !strings.Contains(err.Error(), string(CodeBodiesConflict)) {
		t.Errorf("got %v; want %s", err, CodeBodiesConflict)
	}
}

// A bundled file says nothing of the shapes that a user's file is told of.
func TestIdleLinesOfABundledFile(t *testing.T) {
	const idle = "model: rivus/go/idle\nlanguage: go\nlibrary: {module: a}\nbodies:\n  reason: why\n  read_anyway: [{function: a.F}, {type: a.T}]\nentries: []\n"
	for _, bundled := range []bool{true, false} {
		set, err := Load([]File{{Name: "i.yaml", Data: []byte(idle), Bundled: bundled}})
		if err != nil {
			t.Fatal(err)
		}
		l, err := set.Layer(Options{})
		if err != nil {
			t.Fatal(err)
		}
		got := l.Idle(FileID{Name: "i.yaml", Bundled: bundled})
		if want := map[bool]int{true: 0, false: 4}[bundled]; len(got) != want {
			t.Errorf("bundled %v: got %v", bundled, got)
		}
		for _, x := range got {
			if strings.TrimSpace(x.Why) == "" {
				t.Errorf("no reason in %v", x)
			}
		}
	}
}
