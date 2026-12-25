package model

import (
	"slices"
	"strings"
	"testing"
)

func TestNamedParam(t *testing.T) {
	named := func(s Source) Source {
		s.Kind, s.Symbol, s.BySpecificity, s.Labels = KindParam, "a.F", true, []string{"x"}
		return s
	}
	none := Source{Kind: KindParam, Symbol: "a.F", BySpecificity: true}
	for _, c := range []struct {
		name string
		row  Source
		recv bool
		want []int // of the parameters 0 to 3
	}{
		{"an argument", named(Source{Params: []int{1}}), false, []int{1}},
		{"an argument of a method", named(Source{Params: []int{1}}), true, []int{2}},
		{"the receiver", named(Source{Recv: true}), true, []int{0}},
		{"a receiver that there is none of", named(Source{Recv: true}), false, nil},
		{"arg0 is the receiver of a method of Rust", named(Source{Params: []int{0}, ArgsCountRecv: true}), true, []int{0}},
		{"arg1 of a method of Rust", named(Source{Params: []int{1}, ArgsCountRecv: true}), true, []int{1}},
		{"arg0 of a function of Rust", named(Source{Params: []int{0}, ArgsCountRecv: true}), false, []int{0}},
		{"none", none, false, []int{0, 1, 2, 3}},
		{"none of a method", none, true, []int{0, 1, 2, 3}},
		{"a rule of a rule file", Source{Kind: KindParam, Params: []int{1}, Labels: []string{"x"}}, false, nil},
		{"a rule expanded to the function", Source{Kind: KindParam, Params: []int{1}, BySpecificity: true, Labels: []string{"x"}, expanded: true}, false, nil},
	} {
		var got []int
		for i := range 4 {
			if NamedParam([]Source{c.row}, c.recv, i) {
				got = append(got, i)
			}
		}
		if !slices.Equal(got, c.want) {
			t.Errorf("%s: %v, want %v", c.name, got, c.want)
		}
	}
}

// Only rules made of model files win over others: a rule file cannot write the marks of them.
func TestParamMarksAreNotOfRuleFiles(t *testing.T) {
	const head = "ruleset: a/b\nsources:\n- {kind: param, symbol: a.F, params: [0], labels: [x], "
	for _, key := range []string{"by_specificity", "args_count_recv", "expanded"} {
		if _, err := Parse(strings.NewReader(head+key+": true}\n"), "r.yaml"); err == nil {
			t.Errorf("a rule file writes %s", key)
		}
	}
	if _, err := Parse(strings.NewReader("ruleset: a/b\nsources:\n- {kind: param, symbol: a.F}\n"), "r.yaml"); err == nil {
		t.Error("a param rule of a file has no params, recv or labels")
	}
}
