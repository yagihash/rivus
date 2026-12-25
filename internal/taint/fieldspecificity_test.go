package taint

import (
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/yagihash/rivus/internal/model"
	"github.com/yagihash/rivus/internal/modelfile"
	"github.com/yagihash/rivus/internal/sites"
)

// A field that a model file takes out of `T.*` is not a source, nor are the fields inside it; a field with a like name
// stays one, and a value that the program writes into the field is followed as before.
func TestFieldTakenOutOfEveryField(t *testing.T) {
	const src = `package zz

type Inner struct{ A string }

type T struct {
	Foo, Foo2 Inner
	P         *Inner
}

type Alias = T

func In() string { return "" }

func Out(s string) {}

func none(t *T) { Out(t.Foo.A) }

func like(t *T) { Out(t.Foo2.A) }

func copied(t T) {
	f := t.Foo
	Out(f.A)
}

func whole(t *T) {
	u := *t
	Out(u.Foo.A)
}

func pointer(t *T) { Out(t.P.A) }

func aliased(t *Alias) { Out(t.Foo.A) }

func written(t *T) {
	t.Foo.A = In()
	Out(t.Foo.A)
}
`
	const file = `model: a/b
language: go
entries:
- function: zz.In
  value_from: [{label: http.request, at: result0}]
- field: zz.T.*
  value_from: [{label: http.request}]
- field: zz.T.Foo
  value_from: none
- field: zz.T.P
  value_from: none
`
	set, err := modelfile.Load([]modelfile.File{{Name: "m.yaml", Data: []byte(file)}})
	if err != nil {
		t.Fatal(err)
	}
	layered, err := set.Layer(modelfile.Options{})
	if err != nil {
		t.Fatal(err)
	}
	rs, err := layered.RuleSet(modelfile.FileID{Name: "m.yaml"})
	if err != nil {
		t.Fatal(err)
	}
	sink, err := model.Parse(strings.NewReader("ruleset: t/sink\nsinks: [{symbol: zz.Out, args: [0], category: injection, accepts: [user_input]}]\n"), "sink.yaml")
	if err != nil {
		t.Fatal(err)
	}
	rules := model.Merge(rs, sink)
	if err := rules.Validate(); err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	for name, data := range map[string]string{"go.mod": "module zz\n\ngo 1.27\n", "zz.go": src} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(data), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	l := loadIR(t, dir, "./...")
	st := l.sites(rules)
	// a field that is taken out is no place of a source either
	var places []string
	for _, s := range st.Sites {
		if s.Role == sites.RoleSource && s.Kind == model.KindField {
			places = append(places, s.Symbol)
		}
	}
	slices.Sort(places)
	if places = slices.Compact(places); !slices.Equal(places, []string{"zz.T.Foo2"}) {
		t.Errorf("fields that are places of a source = %q, want zz.T.Foo2 alone", places)
	}
	res := l.engine(st, rules, DefaultOptions()).Run()
	lines := strings.Split(src, "\n")
	var got []string
	for _, f := range res.Findings {
		name, _, _ := strings.Cut(strings.TrimPrefix(lines[f.Sink.Position.Line-1], "func "), "(")
		if strings.HasPrefix(name, "\t") {
			name = "line " + strconv.Itoa(f.Sink.Position.Line)
		}
		got = append(got, name)
	}
	slices.Sort(got)
	// like, and the line of the sink in written
	want := []string{"like", "line " + strconv.Itoa(slices.Index(lines, "\tt.Foo.A = In()")+2)}
	slices.Sort(want)
	if !slices.Equal(got, want) {
		t.Errorf("findings in %q, want %q", got, want)
	}
}
