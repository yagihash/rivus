package modelfile

import (
	"slices"
	"strings"
	"testing"

	"github.com/yagihash/rivus/internal/model"
)

const (
	asParameter = "[{label: http.request, as: parameter}]"
	atArg0      = "[{label: file.content, at: arg0, as: parameter}]"
)

func paramRows(model string, rows ...string) string {
	return "model: " + model + "\nlanguage: go\nentries:\n" + strings.Join(rows, "\n") + "\n"
}

// paramAt is the labels of the first parameter of a.F, a function that takes an a.T, under the rules of the files.
func paramAt(t *testing.T, files codeCase, o Options) []string {
	t.Helper()
	l, _, err := layer(t, files, o)
	if err != nil {
		t.Fatal(err)
	}
	var sets []*model.RuleSet
	for _, f := range l.Files {
		rs, err := l.RuleSet(f.FileID)
		if err != nil {
			t.Fatal(err)
		}
		sets = append(sets, rs)
	}
	r := model.Merge(sets...)
	var all []model.Source
	for _, s := range r.ParamTypes {
		if s.Type == "a.T" && !(s.Overridden() && model.NamedParam(r.ParamFuncs["a.F"], false, 0)) {
			all = append(all, s)
		}
	}
	for _, s := range r.ParamFuncs["a.F"] {
		if slices.Contains(s.ParamsAt(false, 1), 0) {
			all = append(all, s)
		}
	}
	var out []string
	for _, s := range all {
		out = append(out, s.Labels...)
	}
	slices.Sort(out)
	return slices.Compact(out)
}
