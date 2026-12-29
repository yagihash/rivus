package graphq_test

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/yagihash/rivus/internal/graphq"
	"github.com/yagihash/rivus/internal/ir"
)

// generated is a program whose gen.go was written from y/parser.y: gen.go:10 and :11 are its lines 100 and 101. The
// directive over line 10 gives columns, the one over line 11 gives none. A directive also names gen.go itself, for the
// line 3 that has code of its own and for the line 50 that has none.
func generated(t *testing.T) *graphq.Engine {
	testDirected = map[string]ir.DirectivePos{
		"gen.go:10:3":  {File: "y/parser.y", Line: 100, Column: 7},
		"gen.go:10:9":  {File: "y/parser.y", Line: 100, Column: 20},
		"gen.go:11:3":  {File: "y/parser.y", Line: 101},
		"gen.go:11:9":  {File: "y/parser.y", Line: 101},
		"other.go:8:2": {File: "gen.go", Line: 3},
		"other.go:9:2": {File: "gen.go", Line: 50},
	}
	return build(t, []fnDef{
		{"S", []call{{"gen.go", 3, 1, "", "T", nil}}},
		{"T", []call{{"gen.go", 10, 3, "", "B", nil}, {"gen.go", 10, 9, "", "C", nil}, {"gen.go", 11, 3, "", "D", nil}, {"gen.go", 11, 9, "", "E", nil}}},
		{"U", []call{{"other.go", 8, 2, "", "F", nil}, {"other.go", 9, 2, "", "F", nil}}},
		{"B", nil}, {"C", nil}, {"D", nil}, {"E", nil}, {"F", nil},
	})
}

func TestTargetAtThePlaceOfADirective(t *testing.T) {
	e := generated(t)
	for spec, want := range map[string]struct {
		calls []string // the calls that the target is, or that it may be
		desc  string
	}{
		"y/parser.y:100":    {[]string{"gen.go:10:3", "gen.go:10:9"}, "2 calls on y/parser.y:100"},
		"parser.y:100":      {[]string{"gen.go:10:3", "gen.go:10:9"}, "2 calls on parser.y:100"},
		"parser.y:100:20":   {[]string{"gen.go:10:9"}, "call site gen.go:10:9"},
		"parser.y:100:12":   {[]string{"gen.go:10:3"}, "the call that begins at column 7 is taken"},
		"parser.y:101:4":    {[]string{"gen.go:11:3", "gen.go:11:9"}, "2 calls on parser.y:101"},
		"gen.go:10":         {[]string{"gen.go:10:3", "gen.go:10:9"}, "2 calls on gen.go:10"},
		"gen.go:3":          {[]string{"gen.go:3:1"}, "call site gen.go:3:1"}, // the code comes before the directive
		"gen.go:50":         {[]string{"other.go:9:2"}, "call site other.go:9:2"},
		"/proj/gen.go:10:3": {[]string{"gen.go:10:3"}, "call site gen.go:10:3"},
	} {
		r, err := e.Resolve(spec, false)
		if err != nil {
			t.Errorf("%s: %v", spec, err)
			continue
		}
		var got []string
		if r.Call != nil {
			got = append(got, at(r.Call.File, r.Call.Line, r.Call.Col))
		}
		for _, c := range r.Ambiguous {
			got = append(got, at(c.File, c.Line, c.Col))
		}
		if !slices.Equal(got, want.calls) || !strings.Contains(r.Desc, want.desc) {
			t.Errorf("%s: %v %q, want %v %q", spec, got, r.Desc, want.calls, want.desc)
		}
	}
	for spec, want := range map[string]string{
		"parser.y:102":   "no call at parser.y:102",
		"parser.y:100:2": "no call at parser.y:100",
		"nowhere.y:100":  `no file "nowhere.y"`,
	} {
		if _, err := e.Resolve(spec, false); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%s: %v, want %q", spec, err, want)
		}
	}
	// the filter that names a call takes the position too
	r, err := e.Path("T", "C", graphq.Options{AvoidCall: []string{"parser.y:100:20"}})
	if err != nil || r.Reachable {
		t.Errorf("--avoid-call: %v %+v", err, r)
	}
}

func TestPlacesAtThePlaceOfADirective(t *testing.T) {
	e := generated(t)
	var places []graphq.Place
	for i, spec := range []string{"parser.y:100", "parser.y:100:20", "gen.go:10", "parser.y:102", "nowhere.y:1"} {
		p, err := graphq.ParsePlace(spec)
		if err != nil {
			t.Fatal(err)
		}
		p.InputLine = i + 1
		places = append(places, p)
	}
	r, err := e.Places(places)
	if err != nil {
		t.Fatal(err)
	}
	got := map[string][]string{}
	for _, b := range r.Bundles {
		for _, p := range b.Places {
			calls := []string{b.Function.ID}
			for _, c := range p.Calls {
				calls = append(calls, c.At)
			}
			got[p.Place] = append(got[p.Place], calls...)
		}
	}
	for spec, want := range map[string][]string{
		"parser.y:100":    {"T", "gen.go:10:3", "gen.go:10:9"},
		"parser.y:100:20": {"T", "gen.go:10:3", "gen.go:10:9"},
		"gen.go:10":       {"T", "gen.go:10:3", "gen.go:10:9"},
	} {
		if !slices.Equal(got[spec], want) {
			t.Errorf("%s: %v, want %v", spec, got[spec], want)
		}
	}
	var lost []string
	for _, n := range r.NotFound {
		lost = append(lost, n.Place+": "+n.Reason)
	}
	want := []string{"parser.y:102: the graph has no code that a //line directive gives the line", `nowhere.y:1: no file "nowhere.y" in the graph (or several files end so)`}
	if !slices.Equal(lost, want) {
		t.Errorf("not found: %q, want %q", lost, want)
	}
}

func at(file string, line, col int) string { return fmt.Sprintf("%s:%d:%d", file, line, col) }

// A name that several files of the code end with stays one of the code: the files are listed to choose from, and a
// directive of the same name is not taken for them, whether it has a call of its own at the line or not.
func TestAnAmbiguousNameOfTheCodeIsNotLookedUpInTheDirectives(t *testing.T) {
	testDirected = map[string]ir.DirectivePos{"x/gen.go:11:2": {File: "gen.go", Line: 9}}
	e := build(t, []fnDef{
		{"S", []call{{"x/gen.go", 9, 2, "", "T", nil}, {"x/gen.go", 11, 2, "", "T", nil}, {"x/gen.go", 30, 2, "", "T", nil}}},
		{"U", []call{{"y/gen.go", 9, 2, "", "T", nil}}},
		{"T", nil},
	})
	for _, spec := range []string{"gen.go:9", "gen.go:30"} {
		if _, err := e.Resolve(spec, false); err == nil || !strings.Contains(err.Error(), `no file "gen.go"`) || !strings.Contains(err.Error(), "x/gen.go") || !strings.Contains(err.Error(), "y/gen.go") {
			t.Errorf("%s: %v", spec, err)
		}
		p, err := graphq.ParsePlace(spec)
		if err != nil {
			t.Fatal(err)
		}
		r, err := e.Places([]graphq.Place{p})
		if err != nil {
			t.Fatal(err)
		}
		if len(r.Bundles) != 0 || len(r.NotFound) != 1 || !strings.Contains(r.NotFound[0].Reason, "several files end so); near it: x/gen.go, y/gen.go") {
			t.Errorf("places %s: %+v %+v", spec, r.Bundles, r.NotFound)
		}
	}
}
