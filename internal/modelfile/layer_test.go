package modelfile

import (
	"errors"
	"slices"
	"strings"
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
	if len(l.Rows) != 1 || !l.Rows[0].Parts[0].File.Bundled || len(l.Overridden) != 0 {
		t.Errorf("the bundled row is not the one in use: %+v", l.Rows)
	}
	if len(l.Unused) != 3 || slices.ContainsFunc(l.Unused, func(u Unused) bool { return u.Why != ExcludedByFlag }) {
		t.Errorf("unused = %+v", l.Unused)
	}
}

func TestCancelThatTakesNoBundledRowIsListed(t *testing.T) {
	l := layered(t, codeCase{"m.yaml", ownRow, "n.yaml", cancelF}, Options{})
	if len(l.Rows) != 1 || len(l.Added) != 1 || len(l.Cancelled) != 0 || len(l.Unused) != 1 || l.Unused[0].Why != NoBundledRow {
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

// An `any_except` that the pair has is redundant; one that excepts other names is not.
func TestRepeatedAnyExceptIsRedundant(t *testing.T) {
	l := layered(t, withBaseRule("- cancel: sql\n- rule: sql\n  pairs: [{pair: own, value_from: {any_except: [store.read, cli.stdin]}, used_as: [{label: file.path}]}]\n"+
		"- extend: sql\n  add: {to_pair: {own: {value_from: {any_except: [cli.stdin, store.read]}}}}\n"+
		"- extend: sql\n  add: {to_pair: {own: {value_from: {any_except: [store.read]}}}}\n"), Options{})
	if len(l.Redundant) != 1 || l.Redundant[0].Fact != "value_from any_except cli.stdin, store.read" {
		t.Errorf("redundant = %+v", l.Redundant)
	}
}

func TestExcludedRuleFile(t *testing.T) {
	l := layered(t, withBaseRule("- extend: sql\n  add: {not_reported_when_checked: [html.escaped]}\n"), Options{Excluded: []FileID{{"bundled-rules.yaml", true}}})
	if len(l.Rules) != 0 || len(l.Unused) != 1 || l.Unused[0].Why != ExcludedByFlag {
		t.Errorf("rules %+v, unused %+v", l.Rules, l.Unused)
	}
	if want := (LoadedFile{FileID: FileID{"bundled-rules.yaml", true}, Out: ExcludedByFlag}); l.Files[0] != want {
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

// An extend that adds to a pair which a flag took away keeps the rest of what it says.
func TestExtendWithALostPair(t *testing.T) {
	const (
		own = "rules:\n- cancel: sql\n- rule: sql\n  pairs: [{pair: own, value_from: [{label: cli.argument}], used_as: [{label: file.path}]}, " +
			"{pair: input, value_from: [{label: cli.argument}], used_as: [{label: file.path}]}]\n"
		both = "rules:\n- extend: sql\n  add: {to_pair: {own: {used_as: [{label: sql.statement}]}, input: {value_from: [{label: cli.stdin}]}}, " +
			"pairs: [{pair: more, value_from: [{label: cli.stdin}], used_as: [{label: file.path}]}], not_reported_when_checked: [html.escaped]}\n"
		onlyLost = "rules:\n- extend: sql\n  add: {to_pair: {own: {used_as: [{label: sql.statement}]}}}\n"
	)
	files := codeCase{"bundled-rules.yaml", baseRule, "a.yaml", own, "b.yaml", both, "c.yaml", onlyLost}
	o := Options{Excluded: []FileID{files.id("a.yaml")}}
	// Twice on one Set: layering leaves the loaded files as they are.
	_, set, err := layer(t, files, o)
	if err != nil {
		t.Fatal(err)
	}
	for range 2 {
		l, err := set.Layer(o)
		if err != nil {
			t.Fatal(err)
		}
		if len(l.Rules) != 1 {
			t.Fatalf("rules = %+v", l.Rules)
		}
		r := l.Rules[0]
		if len(r.Pairs) != 2 || r.Pairs[0].Name != "input" || len(r.Pairs[0].From) != 2 || r.Pairs[1].Name != "more" ||
			!slices.Equal(r.NotReported, []string{"html.escaped"}) {
			t.Errorf("rule = %+v", r)
		}
		if len(l.Extended) != 1 || len(l.Extended[0].By) != 1 || l.Extended[0].By[0].File != files.id("b.yaml") {
			t.Errorf("extended = %+v", l.Extended)
		}
		var lost []string
		for _, u := range l.Unused {
			if u.Ref.File != files.id("a.yaml") {
				lost = append(lost, u.Ref.File.Name+" "+u.Pair+" "+u.Why)
			}
		}
		if want := []string{"b.yaml own " + ExcludedByFlag, "c.yaml own " + ExcludedByFlag}; !slices.Equal(lost, want) {
			t.Errorf("unused = %q, want %q", lost, want)
		}
	}
	all := layered(t, files, Options{})
	if len(all.Unused) != 0 || len(all.Extended) != 1 {
		t.Errorf("with every file: unused %+v, extended %+v", all.Unused, all.Extended)
	}
}

// The fix that a clash names can be there already, in an item that a flag left out: the message names the items of the
// same target that the flag left out, with their side.
func TestClashNamesWhatAFlagLeftOut(t *testing.T) {
	const (
		cancelF    = userHead + "entries:\n- cancel: a.F\n"
		noneRow    = head + "entries:\n- function: a.F\n  moves: none\n"
		extendFlow = userHead + "entries:\n- extend: a.F\n  add: {moves: [{from: arg0, to: result0}]}\n"
		noneField  = head + "entries:\n- field: a.T.F\n  value_from: none\n"
		ownField   = userHead + "entries:\n- field: a.T.F\n  value_from: [{label: http.request}]\n"
		extendSrc  = userHead + "entries:\n- extend: a.T.F\n  add: {value_from: [{label: cli.argument}]}\n"
		cancelSQL  = "rules:\n- cancel: sql\n"
		sqlOwn     = "rules:\n- rule: sql\n  pairs: [{pair: input, value_from: [{label: cli.argument}], used_as: [{label: file.path}]}]\n"
		rulesOwn   = "rules:\n- cancel: sql\n- rule: sql\n  pairs: [{pair: own, value_from: [{label: cli.argument}], used_as: [{label: file.path}]}]\n"
		morePairs  = "rules:\n- extend: sql\n  add: {pairs: [{pair: input, value_from: [{label: cli.stdin}], used_as: [{label: file.path}]}]}\n"
		llm        = "  origin: llm\n  decided_at: \"2026-01-01\"\n  rationale: x\n  model_version: y\n"
		llmExtend  = "rules:\n- extend: sql\n  origin: llm\n  decided_at: \"2026-01-01\"\n  rationale: x\n  model_version: y\n  add: {not_reported_when_checked: [html.escaped]}\n"
	)
	for _, c := range []struct {
		name  string
		files codeCase
		o     Options
		want  []string // the end of the one message
	}{
		{"moves", codeCase{"bundled.yaml", noneRow, "a.yaml", cancelF, "b.yaml", ownRow, "c.yaml", extendFlow},
			Options{Excluded: []FileID{{"a.yaml", false}, {"b.yaml", false}}},
			[]string{"about one function (a flag leaves out the cancel at a.yaml:4, the row at b.yaml:4)"}},
		{"sources", codeCase{"bundled.yaml", noneField, "a.yaml", ownField, "b.yaml", extendSrc},
			Options{Excluded: []FileID{{"a.yaml", false}}},
			[]string{"about one place (a flag leaves out the row at a.yaml:4)"}},
		{"a rule", codeCase{"bundled-rules.yaml", baseRule, "a.yaml", cancelSQL, "b.yaml", sqlOwn, "c.yaml", llmExtend},
			Options{Excluded: []FileID{{"a.yaml", false}}, DeterministicOnly: true},
			[]string{`there is another rule "sql" (a flag leaves out the cancel at a.yaml:2, the extend at c.yaml:2)`}},
		{"a pair", codeCase{"bundled-rules.yaml", baseRule, "a.yaml", rulesOwn, "b.yaml", morePairs},
			Options{Excluded: []FileID{{"a.yaml", false}}},
			[]string{`already has a pair "input" (a flag leaves out the cancel at a.yaml:2, the row at a.yaml:3)`}},
		{"a bundled item", codeCase{"bundled.yaml", noneRow, "bundled-more.yaml", head + "entries:\n- function: a.F\n  moves: none\n" + llm,
			"a.yaml", ownRow, "b.yaml", extendFlow,
			// neither is named: a row of another language, and one of a file whose library is not used
			"c.yaml", "model: c/d\nlanguage: rust\nentries:\n- function: a.F\n  moves: none\n", "bundled-unused.yaml", noneRow},
			Options{Excluded: []FileID{{"a.yaml", false}, {"c.yaml", false}}, NotLoaded: []string{"bundled-unused.yaml"}, DeterministicOnly: true},
			[]string{"(a flag leaves out the row at a.yaml:4, the row at bundled bundled-more.yaml:4)"}},
	} {
		t.Run(c.name, func(t *testing.T) {
			_, _, err := layer(t, c.files, c.o)
			var es Errors
			if !errors.As(err, &es) || len(es) != len(c.want) {
				t.Fatalf("err = %v", err)
			}
			for i, e := range es {
				if !strings.HasSuffix(e.What, c.want[i]) {
					t.Errorf("got %q, want the end %q", e.What, c.want[i])
				}
			}
		})
	}
}

// Load looks at every item of the files. What a flag then leaves out can have been what kept two other items apart.
func TestItemsLeftOutByAFlag(t *testing.T) {
	const (
		rulesOwn    = "rules:\n- cancel: sql\n- rule: sql\n  pairs: [{pair: own, value_from: [{label: cli.argument}], used_as: [{label: file.path}]}]\n"
		toOwn       = "rules:\n- extend: sql\n  add: {to_pair: {own: {used_as: [{label: sql.statement}]}}}\n"
		morePairs   = "rules:\n- extend: sql\n  add: {pairs: [{pair: input, value_from: [{label: cli.stdin}], used_as: [{label: file.path}]}]}\n"
		lostAndMore = "rules:\n- extend: sql\n  add: {to_pair: {own: {used_as: [{label: sql.statement}]}}, pairs: [{pair: input, value_from: [{label: cli.stdin}], used_as: [{label: file.path}]}]}\n"
		sqlOwn      = "rules:\n- rule: sql\n  pairs: [{pair: own, value_from: [{label: cli.argument}], used_as: [{label: file.path}]}]\n"
		cancelSQL   = "rules:\n- cancel: sql\n"
		noneRow     = head + "entries:\n- function: a.F\n  moves: none\n"
		extendFlow  = userHead + "entries:\n- extend: a.F\n  add: {moves: [{from: arg0, to: result0}]}\n"
	)
	for _, c := range []struct {
		name  string
		files codeCase
		out   string // the file that a flag leaves out
		code  Code   // the clash, or ""
	}{
		{"a pair of a rule left out", codeCase{"bundled-rules.yaml", baseRule, "a.yaml", rulesOwn, "b.yaml", toOwn}, "a.yaml", ""},
		{"the rest of an extend with a lost pair", codeCase{"bundled-rules.yaml", baseRule, "a.yaml", rulesOwn, "b.yaml", lostAndMore}, "a.yaml", CodeDuplicatePair},
		{"a row left out under a cancel and an extend", codeCase{"bundled.yaml", bundledRow, "a.yaml", ownRow, "b.yaml", cancelF, "c.yaml", extendF}, "a.yaml", ""},
		{"a pair that the bundled rule has too", codeCase{"bundled-rules.yaml", baseRule, "a.yaml", rulesOwn, "b.yaml", morePairs}, "a.yaml", CodeDuplicatePair},
		{"a row that hid `moves: none`", codeCase{"bundled.yaml", noneRow, "a.yaml", ownRow + "  moves: [{from: arg1, to: result0}]\n", "b.yaml", extendFlow}, "a.yaml", CodeMovesConflict},
		{"a cancel of a rule", codeCase{"bundled-rules.yaml", baseRule, "a.yaml", cancelSQL, "b.yaml", sqlOwn}, "a.yaml", CodeDuplicateRule},
	} {
		t.Run(c.name, func(t *testing.T) {
			layered(t, c.files, Options{}) // all of it goes together
			o := Options{Excluded: []FileID{c.files.id(c.out)}}
			if c.code != "" {
				wantCode(t, c.files, o, string(c.code))
				return
			}
			l := layered(t, c.files, o)
			if len(l.Unused) == 0 || slices.ContainsFunc(l.Unused, func(u Unused) bool { return u.Why != ExcludedByFlag }) {
				t.Errorf("unused = %+v", l.Unused)
			}
		})
	}
}
