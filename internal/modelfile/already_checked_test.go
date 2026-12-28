package modelfile

import (
	"maps"
	"slices"
	"strings"
	"testing"

	"github.com/yagihash/rivus/internal/model"
)

// Wherever a model file has an item of value_from, `already_checked` in it reaches the source rule that the item makes.
func TestAlreadyCheckedInEveryPlace(t *testing.T) {
	places := map[string]string{ // %s is the item's second key
		"field":           "- field: a.T.F\n  value_from: [{label: http.request%s}]\n",
		"type":            "- type: a.T\n  value_from: [{label: http.request, as: parameter%s}]\n",
		"subtypes":        "- type: a.T\n  value_from: [{label: http.request, as: subtype_parameter, with_param_type: a.P%s}]\n",
		"result":          "- function: a.F\n  value_from: [{label: http.request, at: result0%s}]\n",
		"filled argument": "- function: a.F\n  value_from: [{label: http.request, at: arg0%s}]\n",
		"parameter":       "- function: a.F\n  value_from: [{label: http.request, at: arg0, as: parameter%s}]\n",
		"receiver":        "- function: a.F\n  value_from: [{label: http.request, at: recv, as: parameter%s}]\n",
		"marker":          "- marker: mustEmbed*\n  value_from: [{label: http.request, as: parameter%s}]\n",
		"callbacks":       "- function: a.F\n  callbacks: [{function_at: arg0, value_from: [{label: http.request, at: arg0%s}]}]\n",
		"extend":          "- function: a.F\n  moves: none\n- extend: a.F\n  add:\n    value_from: [{label: http.request, at: result0%s}]\n",
	}
	const checked = ", already_checked: [{label: html.escaped, guaranteed_by: x}]"
	for place, doc := range places {
		for _, key := range []string{"", checked} {
			sources := sourcesOf(t, "entries:\n"+strings.Replace(doc, "%s", key, 1))
			if len(sources) != 1 {
				t.Errorf("%s: %d sources, want 1", place, len(sources))
				continue
			}
			want := []string(nil)
			if key != "" {
				want = []string{"http_request"}
			}
			if got := slices.Sorted(maps.Keys(sources[0].Checked)); len(got) != len(want) {
				t.Errorf("%s, %q: checked labels %v, want %d", place, key, got, len(want))
			}
		}
	}
}

// An item that does not say it takes the check away from the label: one without it, or with another, is not outvoted.
func TestAlreadyCheckedIsNotOutvoted(t *testing.T) {
	const a = "{label: vcs.file_content, already_checked: [{label: html.escaped, guaranteed_by: x}]}"
	for name, c := range map[string]struct {
		items string
		want  int // labels that stay checked
	}{
		"the same twice":   {a + ", " + a, 1},
		"one without":      {a + ", {label: vcs.file_content}", 0},
		"one with another": {a + ", {label: vcs.file_content, already_checked: [{label: url.percent_encoded, guaranteed_by: x}]}", 0},
		"another label":    {a + ", {label: file.content}", 1},
	} {
		s := sourcesOf(t, "entries:\n- field: a.T.F\n  value_from: ["+c.items+"]\n")
		if len(s) != 1 || len(s[0].Checked) != c.want {
			t.Errorf("%s: %+v, want %d checked labels", name, s, c.want)
		}
	}
}

func TestAlreadyCheckedErrors(t *testing.T) {
	for name, c := range map[string]struct {
		value string
		code  Code
	}{
		"empty list":             {"[]", CodeEmptyList},
		"no guaranteed_by":       {"[{label: html.escaped}]", CodeMissingField},
		"empty guaranteed_by":    {`[{label: html.escaped, guaranteed_by: ""}]`, CodeValue},
		"no label":               {"[{guaranteed_by: x}]", CodeMissingField},
		"unknown label":          {"[{label: no.such, guaranteed_by: x}]", CodeUnknownLabel},
		"a label of value_from":  {"[{label: http.request, guaranteed_by: x}]", CodeLabelWrongRole},
		"a key of adds_check":    {"[{label: html.escaped, guaranteed_by: x, at: result}]", CodeUnknownField},
		"not a list of mappings": {"[html.escaped]", CodeValue},
	} {
		es := loadErrors(t, "entries:\n- field: a.T.F\n  value_from: [{label: vcs.file_content, already_checked: "+c.value+"}]\n")
		if len(es) != 1 || es[0].Code != c.code || es[0].Line != 5 {
			t.Errorf("%s: %v; want one %s at line 5", name, es, c.code)
		}
	}
}

// store.read with no store gives the value no origin, so there is no value for a check to be on.
func TestAlreadyCheckedOnStoredData(t *testing.T) {
	set, err := Load(userModel("entries:\n- function: a.F\n  moves: none\n  value_from: [{label: store.read, at: result, already_checked: [{label: html.escaped, guaranteed_by: x}]}]\n").files())
	if err == nil {
		_, err = lowered(set)
	}
	if err == nil || !strings.Contains(err.Error(), "already_checked") {
		t.Errorf("got %v, want an error about already_checked", err)
	}
}

func loadErrors(t *testing.T, doc string) Errors {
	t.Helper()
	set, err := Load(userModel(doc).files())
	es, ok := err.(Errors)
	if set != nil || !ok {
		t.Fatalf("Load(%q) = %v, %v; want errors", doc, set, err)
	}
	return es
}

func sourcesOf(t *testing.T, doc string) []model.Source {
	t.Helper()
	set, err := Load(userModel(doc).files())
	if err != nil {
		t.Fatalf("Load(%q): %v", doc, err)
	}
	rs, err := lowered(set)
	if err != nil {
		t.Fatalf("lowering %q: %v", doc, err)
	}
	return rs.Sources
}

func lowered(set *Set) (*model.RuleSet, error) {
	layered, err := set.Layer(Options{})
	if err != nil {
		return nil, err
	}
	return layered.RuleSet(FileID{Name: "m.yaml"})
}
