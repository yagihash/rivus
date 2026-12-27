package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/yagihash/rivus/internal/report"
)

// A function that `read_anyway` names is told by its body where the body is read, that of a dependency too, and by its
// row where it is not. testdata/go-read-anyway has bodies that return b and rows that return a: the handler with the
// input in a (…A) is found by the row, the one with it in b (…B) by the body.
func TestReadAnywayReadsTheBodyOfADependency(t *testing.T) {
	t.Parallel()
	dir, err := filepath.Abs(filepath.Join("..", "..", "testdata", "go-read-anyway"))
	if err != nil {
		t.Fatal(err)
	}
	rows, err := os.ReadFile(filepath.Join(dir, "rows.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	var named []string
	for _, line := range strings.Split(string(rows), "\n") {
		if f, ok := strings.CutPrefix(line, "  - function: "); ok && !strings.HasSuffix(f, ".give") { // give has no moves to keep
			named = append(named, "{function: "+f+"}")
		}
	}
	read := writeTemp(t, strings.Replace(string(rows), "entries:\n", "bodies: {read_anyway: ["+strings.Join(named, ", ")+"]}\nentries:\n", 1))
	kept := writeTemp(t, string(rows))

	handlers := func(side string, names ...string) []string {
		for i := range names {
			names[i] += side
		}
		return names
	}
	want := func(groups ...[]string) []string {
		out := slices.Concat(groups...)
		slices.Sort(out)
		return out
	}
	own := []string{"ownDirect", "ownMethod", "ownValue"}
	dep := []string{"depDirect", "depMethod", "depValue"}
	bodyless := []string{"ownBodylessA"}
	for name, c := range map[string]struct {
		args   []string
		want   []string
		unread []string // the functions with a dependency_body_unread
	}{
		"read_anyway, the dependency read": {
			[]string{"-rules", read, "-dep-dir", "dep"},
			want(handlers("B", slices.Clone(own)...), handlers("B", slices.Clone(dep)...), bodyless, []string{"depChain", "givenB", "depAlias", "depInterfaceB"}),
			nil,
		},
		"read_anyway, the dependency not read": {
			[]string{"-rules", read, "-dep-dir", "dep", "-no-deps"},
			want(handlers("B", slices.Clone(own)...), handlers("A", slices.Clone(dep)...), bodyless, []string{"depChain", "givenA", "depInterfaceA"}),
			nil,
		},
		// the project's own body is read beside the row of a direct call and of a method, and not through a value with two
		// candidates; a dependency's body is not read
		"rows, the dependency read": {
			[]string{"-rules", kept, "-dep-dir", "dep"},
			want(handlers("A", slices.Clone(own)...), handlers("B", "ownDirect", "ownMethod"), handlers("A", slices.Clone(dep)...), bodyless, []string{"depChain", "givenB", "depInterfaceA"}),
			[]string{"depInterfaceA", "depInterfaceB"},
		},
		"rows, the dependency not read": {
			[]string{"-rules", kept, "-dep-dir", "dep", "-no-deps"},
			want(handlers("A", slices.Clone(own)...), handlers("B", "ownDirect", "ownMethod"), handlers("A", slices.Clone(dep)...), bodyless, []string{"depChain", "givenA", "depInterfaceA"}),
			nil,
		},
	} {
		out := runIn(t, binary, dir, nil, append(append([]string{"analyze"}, c.args...), "./app")...)
		var rep report.Report
		if err := json.Unmarshal(out, &rep); err != nil {
			t.Fatal(err)
		}
		var unread []string
		for _, u := range rep.Uncertainties {
			if u.Kind == "dependency_body_unread" {
				unread = append(unread, u.Func[strings.LastIndex(u.Func, ".")+1:])
			}
		}
		slices.Sort(unread)
		if !slices.Equal(unread, c.unread) {
			t.Errorf("%s: dependency_body_unread in %v, want %v", name, unread, c.unread)
		}
		got := found(t, out)
		slices.Sort(got)
		if !slices.Equal(got, c.want) {
			t.Errorf("%s:\n got %v\nwant %v", name, got, c.want)
		}
	}
}
