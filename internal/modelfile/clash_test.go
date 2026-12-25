package modelfile

import (
	"slices"
	"strings"
	"testing"
)

// The side of a file comes from who gave it, not from its name: a user's file may be named as a bundled one is.
func TestUserFileNamedAsABundledOne(t *testing.T) {
	const cancelled = "rules:\n- cancel: sql\n- rule: sql\n  pairs: [{pair: p, value_from: [{label: http.request}], used_as: [{label: sql.statement}]}]\n"
	for name, files := range map[string][]File{
		"rule written again": {
			{Name: "rules.yaml", Data: []byte(baseRule), Bundled: true},
			{Name: "rules.yaml", Data: []byte(cancelled)},
		},
		"row written again": {
			{Name: "m.yaml", Data: []byte(head + "entries:\n- function: a.F\n  moves: none\n"), Bundled: true},
			{Name: "m.yaml", Data: []byte("model: c/d\nlanguage: go\nentries:\n- function: a.F\n  moves: [{from: arg0, to: result0}]\n")},
		},
	} {
		if _, err := Load(files); err != nil {
			t.Errorf("%s: %v", name, err)
		}
	}
}

func TestBodiesOfBundledFiles(t *testing.T) {
	const checked = "checked: [{package: p, versions: \"^1\", checked_with: \"1.0.0\", how: compared_with_bodies, on: 2026-01-01}]\n"
	one := bundledModel(checked + "bodies:\n  read_anyway: [{function: a.F}]\n  replaced_by_rows: [{function: a.F}]\nentries: []\n")
	if got := loadText(t, one); !strings.Contains(got, string(CodeBodiesConflict)) {
		t.Errorf("one file that says both: %q", got)
	}
	two := codeCase{
		"bundled-a.yaml", head + "bodies: {read_anyway: [{function: a.F}]}\nentries: []\n",
		"bundled-b.yaml", "model: c/d\nlanguage: go\n" + checked + "bodies: {replaced_by_rows: [{function: a.F}]}\nentries: []\n",
	}
	if got := loadText(t, two); got != "" {
		t.Errorf("two files that differ: %q", got)
	}
}

func TestExtendHidesAndReports(t *testing.T) {
	c := withBaseRule("- extend: sql\n  add: {not_reported_when_checked: [converted.number], also_report_when_checked: [converted.number]}\n")
	want := `r.yaml:2: E-value: extend "sql" both hides and reports "converted.number"; keep it in one of the two`
	if got := loadText(t, c); got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestCheckedOn(t *testing.T) {
	for on, ok := range map[string]bool{"2000-01-01": true, "2999-01-01": false, "2000-02-30": false} {
		got := loadText(t, bundledModel("checked: [{package: p, versions: \"^1\", checked_with: \"1.0.0\", how: snippets, on: "+on+"}]\nentries: []\n"))
		if ok != (got == "") || (!ok && !strings.HasPrefix(got, "bundled.yaml:3: E-value: on: ")) {
			t.Errorf("on %s: got %q", on, got)
		}
	}
}

// Unquoted, `.value` is a part that a model names; the field of that name is written quoted.
func TestQuotedFields(t *testing.T) {
	use := func(at string) codeCase {
		return userModel("entries:\n- function: a.F\n  used_as: [{label: sql.statement, at: '" + at + "'}]\n")
	}
	for at, want := range map[string]Code{
		`arg0."value"`: "", `arg0."value".sql`: "", `recv."content"[]."wrapped"`: "", `arg0."return"`: "",
		`arg0.value`: CodePosition, `arg0."value`: CodePosition, `arg0.""`: CodePosition, `arg0."a.b"`: CodePosition,
	} {
		got := loadText(t, use(at))
		if (want == "") != (got == "") || !strings.Contains(got, string(want)) {
			t.Errorf("%s: got %q, want %q", at, got, want)
		}
	}
	// a quoted step is a field by name, which a flow cannot go to yet; an unquoted name is read by model.ParseDest, and may load
	to := userModel("entries:\n- function: a.F\n  moves: [{from: arg0, to: 'result.\"value\"'}]\n")
	if got := loadText(t, to); !strings.Contains(got, string(CodePositionUnimplemented)) {
		t.Errorf("a flow into a quoted field: %q", got)
	}
	// quotes that change nothing are dropped from the steps, so that one field has one form
	set, err := Load(use(`arg0."query"."value"`).files())
	if err != nil {
		t.Fatal(err)
	}
	got := set.Models[0].Entries[0].(*FunctionRow).UsedAs[0].At.Steps
	if want := []string{".query", `."value"`}; !slices.Equal(got, want) {
		t.Errorf("steps = %q, want %q", got, want)
	}
}
