package modelfile

import (
	"slices"
	"testing"
)

func layered(t *testing.T, c codeCase, o Options) *Layered {
	t.Helper()
	l, _, err := layer(t, c, o)
	if err != nil {
		t.Fatal(err)
	}
	return l
}

// A user's row replaces a bundled one whole, so what the bundled one said of moves clashes with nothing.
func TestReplacedMovesDoNotClash(t *testing.T) {
	l := layered(t, codeCase{
		"bundled.yaml", head + "entries:\n- function: a.F\n  moves: none\n",
		"m.yaml", userHead + "entries:\n- function: a.F\n  moves: [{from: arg0, to: result0}]\n",
	}, Options{})
	if len(l.Overridden) != 1 || !slices.Equal(l.Overridden[0].Dropped, []string{"moves none"}) {
		t.Errorf("overridden = %+v", l.Overridden)
	}
}

// A fact that differs only in its condition is another fact.
func TestDroppedConditionIsWarned(t *testing.T) {
	l := layered(t, codeCase{
		"bundled.yaml", head + "entries:\n- function: a.F\n  used_as: [{label: sql.statement, at: arg0, only_when: [{fact: argument_type_is, of: arg0, types: [string]}]}]\n",
		"m.yaml", userHead + "entries:\n- function: a.F\n  used_as: [{label: sql.statement, at: arg0}]\n",
	}, Options{})
	if len(l.Overridden) != 1 || len(l.Overridden[0].Dropped) != 1 {
		t.Errorf("overridden = %+v", l.Overridden)
	}
}

func TestDeterministicOnlyLeavesOutLLMRows(t *testing.T) {
	llm := "  origin: llm\n  decided_at: \"2026-01-01\"\n  rationale: x\n  model_version: y\n"
	l := layered(t, codeCase{
		"bundled.yaml", bundledRow,
		"m.yaml", ownRow + llm,
		"n.yaml", userHead + "entries:\n- function: a.G\n  moves: none\n" + llm + "- extend: a.G\n  add: {used_as: [{label: file.path, at: arg0}]}\n",
	}, Options{DeterministicOnly: true})
	if len(l.Rows) != 1 || !l.Rows[0].Parts[0].Bundled || len(l.Overridden) != 0 {
		t.Errorf("the bundled row is not the one in use: %+v", l.Rows)
	}
	if len(l.Unused) != 3 || slices.ContainsFunc(l.Unused, func(u Unused) bool { return u.Why != ExcludedByFlag }) {
		t.Errorf("unused = %+v", l.Unused)
	}
}

func TestCancelThatTakesNoBundledRowIsListed(t *testing.T) {
	l := layered(t, codeCase{"m.yaml", ownRow, "n.yaml", cancelF}, Options{})
	if len(l.Rows) != 1 || len(l.Cancelled) != 0 || len(l.Unused) != 1 || l.Unused[0].Why != NoBundledRow {
		t.Errorf("rows %+v, cancelled %+v, unused %+v", l.Rows, l.Cancelled, l.Unused)
	}
}

func TestRuleCancelledAndWrittenAgain(t *testing.T) {
	l := layered(t, withBaseRule("- cancel: sql\n- rule: sql\n  pairs: [{pair: own, value_from: [{label: cli.argument}], used_as: [{label: file.path}]}]\n"+
		"- extend: sql\n  add: {to_pair: {own: {value_from: [{label: cli.argument}]}}, pairs: [{pair: more, value_from: [{label: cli.stdin}], used_as: [{label: file.path}]}]}\n"), Options{})
	if len(l.Rules) != 1 || len(l.Rules[0].Pairs) != 2 || l.Rules[0].Pairs[0].Name != "own" || len(l.Rules[0].Pairs[0].From) != 1 {
		t.Errorf("rules = %+v", l.Rules)
	}
	if len(l.Cancelled) != 1 || len(l.Redundant) != 1 || len(l.Added) != 0 {
		t.Errorf("cancelled %+v, redundant %+v, added %+v", l.Cancelled, l.Redundant, l.Added)
	}
}

func TestExcludedRuleFile(t *testing.T) {
	l := layered(t, withBaseRule("- extend: sql\n  add: {not_reported_when_checked: [html.escaped]}\n"), Options{Excluded: []string{"bundled-rules.yaml"}})
	if len(l.Rules) != 0 || len(l.Unused) != 1 || l.Unused[0].Why != ExcludedByFlag {
		t.Errorf("rules %+v, unused %+v", l.Rules, l.Unused)
	}
	if want := (LoadedFile{Name: "bundled-rules.yaml", Bundled: true, Out: ExcludedByFlag}); l.Files[0] != want {
		t.Errorf("files = %+v", l.Files)
	}
}

func TestBodiesSettings(t *testing.T) {
	files := codeCase{
		"bundled.yaml", head + "library: {module: a}\nchecked: [{package: a, versions: \"1.0.0\", checked_with: \"1.0.0\", how: compared_with_bodies, on: 2026-01-01}]\n" +
			"bodies: {default: replaced_by_rows, read_anyway: [{function: a.New}]}\nentries: []\n",
		"m.yaml", userHead + "library: {module: a}\nbodies: {default: replaced_by_rows}\nentries: []\n",
	}
	ask := func(o Options, fn string) BodySetting {
		s := layered(t, files, o).BodiesOf(BodyQuery{Language: "go", Module: "a", Package: "a", Function: fn})
		s.Ref = Ref{}
		return s
	}
	for _, c := range []struct {
		o    Options
		fn   string
		want BodySetting
	}{
		{Options{}, "a.F", BodySetting{Value: BodiesReplaced, By: ByUser}},
		{Options{}, "a.New", BodySetting{Value: BodiesRead, By: ByBundled}}, // an exception is not undone by a default
		{Options{ReplacedBodies: []string{"a"}}, "a.New", BodySetting{Value: BodiesReplaced, By: ByFlag}},
		{Options{ReadDeclaredBodies: true, ReplacedBodies: []string{"a"}}, "a.F", BodySetting{Value: BodiesRead, By: ByFlag}},
	} {
		if got := ask(c.o, c.fn); got != c.want {
			t.Errorf("%+v %s: %+v, want %+v", c.o, c.fn, got, c.want)
		}
	}
}
