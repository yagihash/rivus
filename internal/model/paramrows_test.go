package model

import (
	"slices"
	"strings"
	"testing"
)

func TestOverridden(t *testing.T) {
	named := func(s Source) Source {
		s.Kind, s.Symbol, s.BySpecificity, s.Labels = KindParam, "a.F", true, []string{"x"}
		return s
	}
	none := Source{Kind: KindParam, Symbol: "a.F", BySpecificity: true}
	broad := Source{Kind: KindParamType, BySpecificity: true}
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
		{"a rule expanded to the function", Source{Kind: KindParam, Params: []int{1}, BySpecificity: true, Labels: []string{"x"}, copied: copiedFromBroad}, false, nil},
		{"a row of an interface method", Source{Kind: KindParam, Params: []int{1}, BySpecificity: true, Labels: []string{"x"}, copied: copiedByMatch}, false, []int{1}},
	} {
		var got []int
		for i := range 4 {
			if broad.Overridden([]Source{c.row}, c.recv, i) {
				got = append(got, i)
			}
		}
		if !slices.Equal(got, c.want) {
			t.Errorf("%s: %v, want %v", c.name, got, c.want)
		}
	}
}

// A row of the function wins over one of an interface method, which wins over a broad rule; rules of one rank add up.
func TestOverriddenByRank(t *testing.T) {
	rule := func(c paramCopy) Source {
		return Source{Kind: KindParam, Params: []int{0}, Labels: []string{"x"}, BySpecificity: true, copied: c}
	}
	ranks := []Source{rule(copiedFromBroad), rule(copiedByMatch), rule(notCopied)}
	for i := range ranks {
		for j := range ranks {
			if got := ranks[i].Overridden(ranks[j:j+1], false, 0); got != (j > i) {
				t.Errorf("rank %d by rank %d: %t", i, j, got)
			}
		}
	}
	file := rule(copiedByMatch)
	file.BySpecificity = false
	if file.Overridden(ranks, false, 0) {
		t.Error("a rule of a rule file is overridden")
	}
}

// Only rules made of model files win over others: a rule file cannot write the marks of them.
func TestParamMarksAreNotOfRuleFiles(t *testing.T) {
	const head = "ruleset: a/b\nsources:\n- {kind: param, symbol: a.F, params: [0], labels: [x], "
	for _, key := range []string{"by_specificity", "args_count_recv", "copied"} {
		if _, err := Parse(strings.NewReader(head+key+": true}\n"), "r.yaml"); err == nil {
			t.Errorf("a rule file writes %s", key)
		}
	}
	if _, err := Parse(strings.NewReader("ruleset: a/b\nsources:\n- {kind: param, symbol: a.F}\n"), "r.yaml"); err == nil {
		t.Error("a param rule of a file has no params, recv or labels")
	}
}
