package modelfile

import (
	"errors"
	"slices"
	"strings"
	"testing"
)

// Wherever a model file has an item of value_from, `already_checked` in it is one error at its line, whatever is
// written under it, and a misspelling of it stays an unknown field.
func TestAlreadyChecked(t *testing.T) {
	const good = `[{label: vcs.content, guaranteed_by: x}]`
	places := map[string]string{ // %s is the item's second key; the item is on the line that has it
		"field":     "entries:\n- field: a.T.F\n  value_from:\n  - label: http.request\n    %s\n",
		"type":      "entries:\n- type: a.T\n  value_from:\n  - label: http.request\n    as: parameter\n    %s\n",
		"function":  "entries:\n- function: a.F\n  value_from:\n  - label: http.request\n    at: result0\n    %s\n",
		"marker":    "entries:\n- marker: mustEmbed*\n  value_from:\n  - label: http.request\n    as: parameter\n    %s\n",
		"callbacks": "entries:\n- function: a.F\n  callbacks:\n  - function_at: arg0\n    value_from:\n    - label: http.request\n      at: arg0\n      %s\n",
		"extend":    "entries:\n- function: a.F\n  moves: none\n- extend: a.F\n  add:\n    value_from:\n    - label: http.request\n      at: result0\n      %s\n",
		"extend callbacks": "entries:\n- function: a.F\n  moves: none\n- extend: a.F\n  add:\n    callbacks:\n" +
			"    - function_at: arg0\n      value_from:\n      - label: http.request\n        at: arg0\n        %s\n",
	}
	values := []string{
		good, "[]", "", "yes", "{label: no.such, nope: 1}", "[{}, 3]", "[{label: a, label: a}]",
	}
	for place, doc := range places {
		line := strings.Count(head+doc[:strings.Index(doc, "%s")], "\n") + 1
		for _, v := range values {
			es := loadErrors(t, strings.Replace(doc, "%s", "already_checked: "+v, 1))
			if len(es) != 1 || es[0].Code != CodeNotYetUsable || es[0].Line != line {
				t.Errorf("%s, already_checked: %s: %v; want one %s at line %d", place, v, es, CodeNotYetUsable, line)
			}
		}
		// a block under the key: the line is the key's, not the value's
		indent := doc[strings.LastIndex(doc[:strings.Index(doc, "%s")], "\n")+1 : strings.Index(doc, "%s")]
		es := loadErrors(t, strings.Replace(doc, "%s", "already_checked:\n"+indent+"- label: vcs.content", 1))
		if len(es) != 1 || es[0].Code != CodeNotYetUsable || es[0].Line != line {
			t.Errorf("%s, a block: %v; want one %s at line %d", place, es, CodeNotYetUsable, line)
		}
		es = loadErrors(t, strings.Replace(doc, "%s", "already_check: "+good, 1))
		if len(es) != 1 || es[0].Code != CodeUnknownField || strings.Contains(es[0].Fix, "already_checked") {
			t.Errorf("%s, already_check: %v; want one %s that does not offer already_checked", place, es, CodeUnknownField)
		}
	}
}

// Each item that writes it has its own error, beside the other errors of the file.
func TestAlreadyCheckedInEveryItem(t *testing.T) {
	es := loadErrors(t, "entries:\n- field: a.T.F\n  value_from:\n"+
		"  - {label: http.request, already_checked: [], nope: 1}\n"+
		"  - {label: http.request, already_checked: []}\n")
	var got []Code
	for _, e := range es {
		got = append(got, e.Code)
		if e.Code == CodeUnknownField && strings.Contains(e.Fix, "already_checked") {
			t.Errorf("the hint offers already_checked: %v", e)
		}
	}
	slices.Sort(got)
	if want := []Code{CodeNotYetUsable, CodeNotYetUsable, CodeUnknownField}; !slices.Equal(got, want) {
		t.Errorf("got %v, want %v", es, want)
	}
}

func loadErrors(t *testing.T, model string) Errors {
	t.Helper()
	set, err := Load(userModel(model).files())
	var es Errors
	if set != nil || !errors.As(err, &es) {
		t.Fatalf("Load(%q) = %v, %v; want errors", model, set, err)
	}
	return es
}
