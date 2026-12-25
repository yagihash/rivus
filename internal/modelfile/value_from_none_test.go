package modelfile

import (
	"errors"
	"slices"
	"strings"
	"testing"
)

const (
	noneHead   = "model: c/d\nlanguage: go\nentries:\n"
	bundledTF  = head + "entries:\n- field: a.T.F\n  value_from: [{label: http.request}]\n"
	noneTF     = noneHead + "- field: a.T.F\n  value_from: none\n"
	extendNone = noneHead + "- extend: a.F\n  add: {value_from: none}\n"
	extendSrc  = noneHead + "- extend: a.F\n  add: {value_from: [{label: http.request, at: result0}]}\n"
)

// noneLines is the line of `value_from: none` in each part of the rows of name, 0 where a part does not say it.
func noneLines(l *Layered, name string) (out []int) {
	for _, r := range l.Rows {
		if r.Name == name {
			for _, p := range r.Parts {
				out = append(out, p.ValueFromNone)
			}
		}
	}
	return out
}

func TestValueFromNoneAccepted(t *testing.T) {
	for _, c := range []struct {
		name    string
		files   codeCase
		row     string
		lines   []int
		dropped []string
	}{
		{"a field row", userModel("entries:\n- field: a.T.F\n  value_from: none\n"), "a.T.F", []int{5}, nil},
		{"quoted, as moves takes it", userModel("entries:\n- field: a.T.F\n  value_from: \"none\"\n"), "a.T.F", []int{5}, nil},
		{"a function row with moves and used_as", userModel("entries:\n- function: a.F\n  value_from: none\n  moves: none\n  used_as: [{label: sql.statement, at: arg0}]\n"), "a.F", []int{5}, nil},
		{"over a bundled field row", codeCase{"bundled.yaml", bundledTF, "m.yaml", noneTF}, "a.T.F", []int{5}, []string{"value_from http.request"}},
		{"sources over a bundled none", codeCase{"bundled.yaml", head + "entries:\n- field: a.T.F\n  value_from: none\n", "m.yaml", noneHead + "- field: a.T.F\n  value_from: [{label: http.request}]\n"}, "a.T.F", []int{0}, []string{"value_from none"}},
		{"a field row cancelled and written again as none", codeCase{"bundled.yaml", bundledTF, "m.yaml", noneTF + "- cancel: a.T.F\n"}, "a.T.F", []int{5}, nil},
		{"extend of a row that is cancelled and written again without sources", codeCase{"bundled.yaml", head + "entries:\n- function: a.F\n  value_from: [{label: http.request, at: result0}]\n", "m.yaml", noneHead + "- cancel: a.F\n- extend: a.F\n  add: {value_from: none}\n- function: a.F\n  moves: none\n"}, "a.F", []int{0, 6}, nil},
		{"cancelled bundled rows contradict nothing", codeCase{"bundled.yaml", head + "entries:\n- function: a.F\n  value_from: none\n", "bundled2.yaml", head + "entries:\n- function: a.F\n  value_from: [{label: http.request, at: result0}]\n", "m.yaml", noneHead + "- cancel: a.F\n"}, "a.F", nil, nil},
		{"extend of a row with moves", codeCase{"bundled.yaml", bundledRow, "m.yaml", extendNone}, "a.F", []int{0, 5}, nil},
		{"extend of a none row", codeCase{"bundled.yaml", head + "entries:\n- function: a.F\n  value_from: none\n", "m.yaml", extendNone}, "a.F", []int{5, 5}, nil},
	} {
		t.Run(c.name, func(t *testing.T) {
			l, _, err := layer(t, c.files, Options{})
			if err != nil {
				t.Fatal(err)
			}
			got := noneLines(l, c.row)
			slices.Sort(got)
			slices.Sort(c.lines)
			if !slices.Equal(got, c.lines) {
				t.Errorf("lines of none = %v, want %v", got, c.lines)
			}
			var dropped []string
			for _, o := range l.Overridden {
				dropped = append(dropped, o.Dropped...)
			}
			if !slices.Equal(dropped, c.dropped) {
				t.Errorf("dropped = %q, want %q", dropped, c.dropped)
			}
		})
	}
}

func TestValueFromNoneRefused(t *testing.T) {
	const srcF = head + "entries:\n- function: a.F\n  value_from: [{label: http.request, at: result0}]\n"
	const noneF = head + "entries:\n- function: a.F\n  value_from: none\n"
	for _, c := range []struct {
		name  string
		files codeCase
		code  Code
		file  string
		line  int
		fix   string
	}{
		{"a type row", userModel("entries:\n- type: a.T\n  value_from: none\n"), CodeValue, "m.yaml", 5, "cancel: a.T"},
		{"a marker row", userModel("entries:\n- marker: mustEmbed*\n  value_from: none\n"), CodeValue, "m.yaml", 5, "cancel: mustEmbed*"},
		{"extend of a type row", codeCase{"bundled.yaml", head + "entries:\n- type: a.T\n  value_from: [{label: http.request, as: parameter}]\n", "m.yaml", noneHead + "- extend: a.T\n  add: {value_from: none}\n"}, CodeValue, "m.yaml", 5, "cancel: a.T"},
		{"extend of a marker row", codeCase{"bundled.yaml", head + "entries:\n- marker: M\n  value_from: [{label: http.request, as: parameter}]\n", "m.yaml", noneHead + "- extend: M\n  add: {value_from: none}\n"}, CodeValue, "m.yaml", 5, "cancel: M"},
		{"in a list", userModel("entries:\n- field: a.T.F\n  value_from: [none]\n"), CodeValueFromConflict, "m.yaml", 5, "take `none` out"},
		{"beside a source", userModel("entries:\n- field: a.T.F\n  value_from: [{label: http.request}, none]\n"), CodeValueFromConflict, "m.yaml", 5, "take `none` out"},
		{"null", userModel("entries:\n- field: a.T.F\n  value_from:\n"), CodeValue, "m.yaml", 5, "value_from: none"},
		{"an empty list", userModel("entries:\n- field: a.T.F\n  value_from: []\n"), CodeEmptyList, "m.yaml", 5, "value_from: none"},
		{"an empty string", userModel("entries:\n- field: a.T.F\n  value_from: \"\"\n"), CodeValue, "m.yaml", 5, "write a list"},
		{"callbacks", userModel("entries:\n- function: a.F\n  callbacks: [{function_at: arg0, value_from: none}]\n"), CodeValue, "m.yaml", 5, "callbacks"},
		{"in a list of callbacks", userModel("entries:\n- function: a.F\n  callbacks: [{function_at: arg0, value_from: [none]}]\n"), CodeValueFromConflict, "m.yaml", 5, "take `none` out"},
		{"extend of sources", codeCase{"bundled.yaml", srcF, "m.yaml", extendNone}, CodeValueFromConflict, "m.yaml", 5, "cancel"},
		{"extend of a field with sources", codeCase{"bundled.yaml", bundledTF, "m.yaml", noneHead + "- extend: a.T.F\n  add: {value_from: none}\n"}, CodeValueFromConflict, "m.yaml", 5, "cancel"},
		{"sources onto none", codeCase{"bundled.yaml", noneF, "m.yaml", extendSrc}, CodeValueFromConflict, "m.yaml", 5, "cancel"},
		{"two extends", codeCase{"bundled.yaml", bundledRow, "m.yaml", extendNone, "n.yaml", extendSrc}, CodeValueFromConflict, "n.yaml", 5, "cancel"},
		{"two bundled files", codeCase{"bundled.yaml", noneF, "bundled2.yaml", srcF}, CodeValueFromConflict, "bundled2.yaml", 5, "cancel"},
		{"two rows of the user's", codeCase{"m.yaml", noneTF, "n.yaml", noneHead + "- field: a.T.F\n  value_from: [{label: http.request}]\n"}, CodeDuplicateRow, "n.yaml", 4, "one row"},
	} {
		t.Run(c.name, func(t *testing.T) {
			_, err := Load(c.files.files())
			var es Errors
			if !errors.As(err, &es) || len(es) != 1 {
				t.Fatalf("err = %v, want one %s", err, c.code)
			}
			if e := es[0]; e.Code != c.code || e.File != c.file || e.Line != c.line || !strings.Contains(e.Fix, c.fix) {
				t.Errorf("got %q (fix %q), want %s at %s:%d, a fix with %q", e, e.Fix, c.code, c.file, c.line, c.fix)
			}
		})
	}
}

// A field and a function of one name are two rows: what one says of its sources is nothing to the other. The order of
// the two in Layered.Added is not fixed, so the files are layered once.
func TestValueFromNoneOfOneKindOnly(t *testing.T) {
	set, err := Load(userModel("entries:\n- field: a.F\n  value_from: none\n- function: a.F\n  value_from: [{label: http.request, at: result0}]\n").files())
	if err != nil {
		t.Fatal(err)
	}
	if _, err := set.Layer(Options{}); err != nil {
		t.Fatal(err)
	}
}

// A flag that leaves a row of the user's out brings the bundled sources back under the user's `extend`.
func TestValueFromNoneWithAFlag(t *testing.T) {
	files := codeCase{
		"bundled.yaml", head + "entries:\n- function: a.F\n  value_from: [{label: http.request, at: result0}]\n",
		"m.yaml", noneHead + "- function: a.F\n  moves: none\n",
		"n.yaml", extendNone,
	}
	if _, _, err := layer(t, files, Options{}); err != nil {
		t.Fatal(err)
	}
	wantCode(t, files, Options{Excluded: []FileID{files.id("m.yaml")}}, string(CodeValueFromConflict))
}

func TestValueFromNoneIsNotTurnedIntoRules(t *testing.T) {
	for _, c := range []struct {
		files codeCase
		file  string
		line  int
	}{
		{userModel("entries:\n- field: a.T.F\n  value_from: none\n"), "m.yaml", 5},
		{userModel("entries:\n- function: a.F\n  value_from: none\n  moves: none\n"), "m.yaml", 5},
		{codeCase{"bundled.yaml", bundledRow, "m.yaml", extendNone}, "bundled.yaml", 5},
	} {
		l, _, err := layer(t, c.files, Options{})
		if err != nil {
			t.Fatal(err)
		}
		_, err = l.RuleSet(c.files.id(c.file))
		var es Errors
		// the line is in the file that says `none`, which for an extend is not the file of the row
		if !errors.As(err, &es) || len(es) != 1 || es[0].Code != CodeNoCurrentForm || es[0].Line != c.line || !strings.HasPrefix(es[0].What, "value_from: ") {
			t.Errorf("%v: err = %v", c.files, err)
		}
	}
}
