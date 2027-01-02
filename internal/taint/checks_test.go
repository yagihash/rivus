package taint

import (
	"slices"
	"strings"
	"testing"

	"github.com/yagihash/rivus/internal/model"
)

// checkSymbols are sanitizer rows by name: rows whose order does not matter (html, js, gate, clean), and rows whose
// order does (rename and unwrap relabel, two adds two names, wide drops what html drops and more, tidy has
// neutralises and adds none, onDerived drops what html adds). html2 adds the label that html adds, dropping another.
var checkSymbols = []string{"html", "js", "gate", "clean", "rename", "unwrap", "two", "wide", "tidy", "onDerived"}

var checkOps = map[string]op{
	"html":      {drops: []string{"input"}, adds: []string{"html_escaped"}, scoped: true},
	"html2":     {drops: []string{"file"}, adds: []string{"html_escaped"}, scoped: true},
	"js":        {drops: []string{"input"}, adds: []string{"js_escaped"}, scoped: true},
	"gate":      {drops: []string{"input"}},
	"clean":     {drops: []string{"other"}, scoped: true},
	"rename":    {drops: []string{"input"}, adds: []string{"renamed"}},
	"unwrap":    {drops: []string{"renamed"}, adds: []string{"input"}},
	"two":       {drops: []string{"other"}, adds: []string{"a", "b"}, scoped: true},
	"wide":      {drops: []string{"input", "file"}, adds: []string{"url_escaped"}, scoped: true},
	"tidy":      {drops: []string{"file"}, scoped: true},
	"onDerived": {drops: []string{"html_escaped"}, adds: []string{"env_escaped"}, scoped: true},
}

func checkRules(rows []string) *model.Rules {
	r := &model.Rules{Sanitizers: map[string][]model.Sanitizer{}, Derived: map[string]*model.DerivedLabel{}, Added: map[string]bool{}}
	for _, name := range rows {
		o := checkOps[name]
		s := model.Sanitizer{Symbol: name, Drops: o.drops, Adds: o.adds}
		if o.scoped {
			s.Neutralises = &[]string{}
		}
		r.Sanitizers[name] = []model.Sanitizer{s}
		for _, a := range o.adds {
			r.Added[a] = true
			if !o.scoped {
				continue
			}
			if r.Derived[a] == nil {
				r.Derived[a] = &model.DerivedLabel{}
			}
			r.Derived[a].From = append(r.Derived[a].From, o.drops...)
		}
	}
	return r
}

func labelsOf(elems []Elem) string {
	var out []string
	for _, e := range elems {
		out = append(out, e.Label())
	}
	slices.Sort(out)
	return strings.Join(slices.Compact(out), " ")
}

// cutWay is what a parameter's element remembers of a list of rows that a call cuts at one place: of the rows before
// the cut in the called function, and of those after it in the caller.
type cutWay struct{ inner, outer []Elem }

func newCutWay() cutWay { return cutWay{[]Elem{ParamElem(0, "")}, []Elem{ParamElem(0, "")}} }

// then is the way with one more row, before the cut or after it.
func (w cutWay) then(name string, before bool, rules *model.Rules) cutWay {
	if before {
		w.inner = sanitize(w.inner, checkOps[name], rules)
	} else {
		w.outer = sanitize(w.outer, checkOps[name], rules)
	}
	return w
}

// check is the one pair of the two.
func (w cutWay) check(rules *model.Rules) checkID {
	return thenCheck(w.inner[0].checks(), w.outer[0].checks(), rules)
}

// atCall is the labels a caller sees when the operations are remembered by a parameter's element, the first cut of
// them in one function and the rest in its caller.
func atCall(label string, rows []string, cut int, rules *model.Rules) string {
	w := newCutWay()
	for i, name := range rows {
		w = w.then(name, i < cut, rules)
	}
	return labelsOf(applyCheck(w.check(rules), RealElem(label, "o"), rules))
}

// TestChecksAnswerAsInOneFunction: what a parameter's element remembers gives the same labels as the same sanitizers
// one after the other on the value itself, at every place where a call can cut the way: for every list of the rows up
// to 3 long, up to 4 long for rows that add one label and drop different ones, and up to 6 long for the rows that
// relabel each other or what others gave.
func TestChecksAnswerAsInOneFunction(t *testing.T) {
	t.Parallel()
	var rules *model.Rules
	labels := []string{"input", "other", "file", "unnamed"}
	// values are what each label has become by the rows, and ways are the rows cut at each place, from 0 to their
	// number: a longer list goes on from them, and nothing is done again from the first row.
	var walk func(rows, names []string, depth int, values [][]Elem, ways []cutWay)
	walk = func(rows, names []string, depth int, values [][]Elem, ways []cutWay) {
		checks := make([]checkID, len(ways))
		for cut, w := range ways {
			checks[cut] = w.check(rules)
		}
		for i, label := range labels {
			want := labelsOf(values[i])
			for cut, c := range checks {
				if got := labelsOf(applyCheck(c, RealElem(label, "o"), rules)); got != want {
					t.Fatalf("%s %v cut at %d: got %q, want %q", label, rows, cut, got, want)
				}
			}
		}
		if len(rows) == depth {
			return
		}
		for _, name := range names {
			next := make([][]Elem, len(values))
			for i, v := range values {
				next[i] = sanitize(v, checkOps[name], rules)
			}
			longer := make([]cutWay, 0, len(ways)+1)
			for _, w := range ways {
				longer = append(longer, w.then(name, false, rules))
			}
			longer = append(longer, ways[len(ways)-1].then(name, true, rules))
			walk(append(slices.Clip(rows), name), names, depth, next, longer)
		}
	}
	for _, run := range []struct {
		names []string
		depth int
	}{
		{checkSymbols, 3},
		{[]string{"html", "html2", "js", "gate"}, 4},
		{[]string{"clean", "html", "rename", "unwrap"}, 6},
		{[]string{"html", "js", "wide"}, 6},
	} {
		rules = checkRules(run.names)
		var values [][]Elem
		for _, label := range labels {
			values = append(values, []Elem{RealElem(label, "o")})
		}
		walk(nil, run.names, run.depth, values, []cutWay{newCutWay()})
	}
}

func TestGateHidesAMarkedValue(t *testing.T) {
	rules := checkRules([]string{"html", "js", "gate", "rename", "unwrap", "onDerived"})
	tests := []struct {
		rows string
		want string
	}{
		{"gate", ""},
		{"html", "html_escaped"},
		{"html gate", ""},
		{"gate html", ""},
		{"html js gate", ""},
		// a row without neutralises that adds a label, and a row that drops what another adds, do not hide
		{"html rename", "html_escaped"},
		{"rename gate", "renamed"},
		{"html onDerived", "env_escaped"},
		{"html onDerived gate", "env_escaped"},
	}
	for _, tc := range tests {
		rows := strings.Fields(tc.rows)
		for cut := 0; cut <= len(rows); cut++ {
			if got := atCall("input", rows, cut, rules); got != tc.want {
				t.Errorf("%q cut at %d: got %q, want %q", tc.rows, cut, got, tc.want)
			}
		}
	}
}

// TestChecksStayFinite: doing the same rows again and again, in any order, comes back to the pairs it has had.
func TestChecksStayFinite(t *testing.T) {
	rules := checkRules(checkSymbols)
	seen := map[checkID]bool{0: true}
	rows := []string{"rename", "unwrap", "html"}
	queue := []checkID{0}
	for len(queue) > 0 {
		c := queue[0]
		queue = queue[1:]
		for _, name := range rows {
			if n := thenCheck(c, checkOfOp(checkOps[name], rules), rules); !seen[n] {
				seen[n] = true
				queue = append(queue, n)
				if len(seen) > 1000 {
					t.Fatalf("more than 1000 pairs from %v", rows)
				}
			}
		}
	}
}

// TestElemsAreNotOrderedByInternNumber: the number of a written pair says which was made first, which differs
// between runs that analyse the functions in another order; elements, and so what is printed from them, are ordered
// by the pairs themselves.
func TestElemsAreNotOrderedByInternNumber(t *testing.T) {
	later := newCheck([]mark{{from: "order_z", name: "n"}}, nil)
	earlier := newCheck([]mark{{from: "order_a", name: "n"}}, nil)
	if later >= earlier {
		t.Fatalf("numbers %d and %d: the pairs were not new", later, earlier)
	}
	elems := []Elem{ParamElem(0, "").withChecks(later), ParamElem(0, "").withChecks(earlier)}
	sortElems(elems)
	if elems[0].checks() != earlier {
		t.Errorf("sorted by the number of the pair: %v", elems)
	}
}
