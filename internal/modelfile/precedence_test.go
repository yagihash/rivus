package modelfile

import (
	"errors"
	"fmt"
	"maps"
	"math/rand/v2"
	"os"
	"reflect"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/yagihash/rivus/internal/model"
)

// The rows of testdata/precedence.md that cannot be checked yet, by their Test column, and the stage that will.
var precedenceLater = map[string]string{
	"version-out":      "when the engine matches rows to the versions of the program",
	"sig-mismatch":     "when the frontend matches `signature` with the code",
	"row-missing":      "when the frontend reads the bodies of a package instead of its rows",
	"unreadable":       "when the engine reads these files and writes notes",
	"reserved-opt-out": "when the engine takes its rules from these files and says that it follows numbers",
	"unused":           "when the engine counts what each row and rule matched",
	"two-rules":        "when the report numbers flows",
}

// precedenceCase is the input of one row. What is expected comes from the table only.
type precedenceCase struct {
	files codeCase
	also  codeCase // the other input of a row that speaks of two situations
	opts  Options
	on    ChangeTarget // what the row is about
	ask   BodyQuery
	facts []string // what is said of the implementation, of a row about match: implementations (fitted)
}

const (
	bundledRow  = head + "entries:\n- function: a.F\n  used_as: [{label: sql.statement, at: arg0}]\n  moves: [{from: arg0, to: result0}]\n"
	userHead    = "model: c/d\nlanguage: go\n"
	ownRow      = userHead + "entries:\n- function: a.F\n  used_as: [{label: file.path, at: arg1}]\n"
	extendF     = userHead + "entries:\n- extend: a.F\n  add: {used_as: [{label: file.path, at: arg1}]}\n"
	sourceF     = head + "entries:\n- function: a.F\n  value_from: [{label: http.request, at: result0}]\n  moves: [{from: arg0, to: result0}]\n"
	cancelF     = userHead + "entries:\n- cancel: a.F\n"
	bodiesRead  = head + "library: {module: a}\nbodies: {default: read}\nentries: []\n"
	bodiesByOwn = userHead + "library: {module: a}\nbodies: {default: replaced_by_rows}\nentries: []\n"
)

const (
	typeF  = "- type: a.F\n  value_from: [{label: http.request, as: parameter}]\n"
	fieldF = "- field: a.F\n  value_from: [{label: http.request}]\n"
	extSrc = userHead + "entries:\n- extend: a.F\n  add: {value_from: [{label: file.content, at: result0}]}\n"

	movesM   = "- function: (*a.T).M\n  moves: [{from: arg0, to: result0}]\n"
	ownM     = userHead + "entries:\n" + movesM
	extendM  = userHead + "entries:\n- extend: (*a.T).M\n  add: {moves: [{from: arg1, to: result0}]}\n"
	readsM   = head + "bodies: {read_anyway: [{function: (*a.T).M}]}\nentries:\n" + movesM
	readsOfT = head + "bodies: {read_anyway: [{type: a.T}]}\nentries:\n" + movesM
)

var funcF = ChangeTarget{"go", "a.F"}

var precedenceCases = map[string]precedenceCase{
	"add-new": {files: codeCase{"bundled.yaml", bundledRow, "m.yaml", userHead + "entries:\n- function: a.G\n  moves: none\n"}, on: ChangeTarget{"go", "a.G"}},
	"override-row": {
		files: codeCase{"bundled.yaml", bundledRow, "m.yaml", ownRow},
		also:  codeCase{"bundled.yaml", bundledRow, "m.yaml", userHead + "entries:\n- function: a.F\n  used_as: [{label: sql.statement, at: arg0}]\n  moves: [{from: arg0, to: result0}]\n  adds_check: [{label: html.escaped, at: result0}]\n"},
		on:    funcF,
	},
	"cancel":               {files: codeCase{"bundled.yaml", bundledRow, "m.yaml", cancelF}, on: funcF},
	"cancel-function-type": {files: codeCase{"bundled.yaml", bundledRow + typeF, "m.yaml", cancelF}, on: funcF},
	"extend-function-type": {files: codeCase{"bundled.yaml", bundledRow + typeF, "m.yaml", userHead + "entries:\n- extend: a.F\n  add: {value_from: [{label: file.content, at: result0}]}\n"}, on: funcF},
	"cancel-and-write":     {files: codeCase{"bundled.yaml", bundledRow, "m.yaml", ownRow + "- cancel: a.F\n"}, on: funcF},
	"cancel-missing":       {files: codeCase{"m.yaml", cancelF}},
	"cancel-twice":         {files: codeCase{"bundled.yaml", bundledRow, "m.yaml", cancelF, "n.yaml", cancelF}, on: funcF},
	"rule-dup":             {files: withBaseRule("- rule: sql\n  pairs: [{pair: p, value_from: [{label: http.request}], used_as: [{label: sql.statement}]}]\n")},
	"row-dup":              {files: codeCase{"m.yaml", ownRow, "n.yaml", ownRow}},
	"extend-rule": {
		files: withBaseRule("- extend: sql\n  add: {to_pair: {input: {used_as: [{function: a.F, at: arg0}]}}, not_reported_when_checked: [html.escaped]}\n"),
		on:    ChangeTarget{Name: "sql"},
	},
	"extend-row":      {files: codeCase{"bundled.yaml", bundledRow, "m.yaml", extendF}, on: funcF},
	"extend-missing":  {files: codeCase{"m.yaml", extendF}},
	"extend-unloaded": {files: codeCase{"bundled.yaml", bundledRow, "m.yaml", extendF}, opts: Options{NotLoaded: []string{"bundled.yaml"}}, on: funcF},
	"extend-excluded": {files: codeCase{"bundled.yaml", bundledRow, "m.yaml", extendF}, opts: Options{Excluded: []FileID{{"bundled.yaml", true}}}, on: funcF},
	"extend-many": {
		files: codeCase{"bundled.yaml", bundledRow, "m.yaml", extendF, "n.yaml", userHead + "entries:\n- extend: a.F\n  add: {used_as: [{label: network.address, at: arg2}]}\n"},
		on:    funcF,
	},
	"extend-redundant": {
		files: codeCase{"bundled.yaml", bundledRow, "m.yaml", userHead + "entries:\n- extend: a.F\n  add: {used_as: [{label: sql.statement, at: arg0}]}\n"},
		on:    funcF,
	},
	"cancel-extend":       {files: codeCase{"bundled.yaml", bundledRow, "m.yaml", cancelF + "- extend: a.F\n  add: {moves: none}\n"}},
	"cancel-write-extend": {files: codeCase{"bundled.yaml", bundledRow, "m.yaml", ownRow + "- cancel: a.F\n", "n.yaml", userHead + "entries:\n- extend: a.F\n  add: {used_as: [{label: network.address, at: arg2}]}\n"}, on: funcF},
	"override-extend":     {files: codeCase{"bundled.yaml", bundledRow, "m.yaml", ownRow, "n.yaml", userHead + "entries:\n- extend: a.F\n  add: {used_as: [{label: network.address, at: arg2}]}\n"}, on: funcF},
	"override-none": {
		files: codeCase{"bundled.yaml", sourceF, "m.yaml", userHead + "entries:\n- function: a.F\n  value_from: none\n"},
		also:  codeCase{"bundled.yaml", head + "entries:\n- function: a.F\n  value_from: none\n", "m.yaml", userHead + "entries:\n- function: a.F\n  value_from: none\n"},
		on:    funcF,
	},
	"extend-none": {
		files: codeCase{"bundled.yaml", bundledRow, "m.yaml", userHead + "entries:\n- extend: a.F\n  add: {value_from: none}\n"},
		on:    funcF,
	},
	"field-specific": {files: codeCase{"bundled.yaml", fieldRows("a/b", "a.T.*", fromRequest, "a.T.F", fromFile)}},
	"field-specific-across": {
		files: codeCase{"bundled.yaml", fieldRows("a/b", "a.T.F", fromFile), "m.yaml", fieldRows("c/d", "a.T.*", fromRequest)},
		also:  codeCase{"bundled.yaml", fieldRows("a/b", "a.T.*", fromRequest, "a.T.F", fromRequest), "m.yaml", fieldRows("c/d", "a.T.F", fromFile)},
	},
	"param-specific": {files: codeCase{"bundled.yaml", paramRows("a/b", "- type: a.T\n  value_from: "+asParameter, "- function: a.F\n  value_from: "+atArg0)}},
	"param-none":     {files: codeCase{"bundled.yaml", paramRows("a/b", "- type: a.T\n  value_from: "+asParameter, "- function: a.F\n  value_from: none")}},
	"param-specific-across": {files: codeCase{
		"bundled.yaml", paramRows("a/b", "- function: a.F\n  value_from: "+atArg0),
		"m.yaml", paramRows("c/d", "- type: a.T\n  value_from: "+asParameter),
	}},
	"bodies-user": {files: codeCase{"bundled.yaml", bodiesRead, "m.yaml", bodiesByOwn}, ask: BodyQuery{Language: "go", Module: "a", Function: "a.F"}},
	"bodies-flag": {
		files: codeCase{"bundled.yaml", bodiesRead, "m.yaml", userHead + "bodies: {read_anyway: [{function: a.F}]}\nentries: []\n"},
		opts:  Options{ReplacedBodies: []string{"a"}},
		ask:   BodyQuery{Language: "go", Module: "a", Package: "a", Function: "a.F"},
	},
	"bodies-conflict": {files: codeCase{
		"m.yaml", head + "bodies: {read_anyway: [{function: a.F}]}\nentries: []\n",
		"n.yaml", userHead + "bodies: {replaced_by_rows: [{function: a.F}]}\nentries: []\n",
	}},
	"reserved-default": {files: codeCase{"bundled-rules.yaml", baseRule}, on: ChangeTarget{Name: "sql"}},
	"label-dup": {
		files: codeCase{
			"m.yaml", head + "labels: {checks: [{name: a/x.y, means: x}]}\nentries: []\n",
			"n.yaml", userHead + "labels: {checks: [{name: a/x.y, means: x}]}\nentries: []\n",
		},
		also: codeCase{
			"m.yaml", head + "labels: {checks: [{name: a/x.y, means: x}]}\nentries: []\n",
			"n.yaml", userHead + "labels: {used_as: [{name: a/x.y, means: x}]}\nentries: []\n",
		},
	},
	"cancel-function-field": {files: codeCase{"bundled.yaml", bundledRow + fieldF, "m.yaml", cancelF}, on: funcF},
	"cancel-type-field":     {files: codeCase{"bundled.yaml", head + "entries:\n" + typeF + fieldF, "m.yaml", cancelF}, on: funcF},
	"extend-function-field": {files: codeCase{"bundled.yaml", bundledRow + fieldF, "m.yaml", extSrc}, on: funcF},
	"extend-type-field":     {files: codeCase{"bundled.yaml", head + "entries:\n" + typeF + fieldF, "m.yaml", extSrc}, on: funcF},
	"read-anyway-own-row":   {files: codeCase{"bundled.yaml", readsM, "m.yaml", ownM}, also: codeCase{"bundled.yaml", readsOfT, "m.yaml", ownM}},
	"read-anyway-extend":    {files: codeCase{"bundled.yaml", readsM, "m.yaml", extendM}, also: codeCase{"bundled.yaml", readsOfT, "m.yaml", extendM}},
	"param-specific-type-across": {files: codeCase{
		"bundled.yaml", paramRows("a/b", "- type: a.T\n  value_from: "+asParameter),
		"m.yaml", paramRows("c/d", "- function: a.F\n  value_from: "+atArg0),
	}},
	"param-none-across": {files: codeCase{
		"bundled.yaml", paramRows("a/b", "- type: a.T\n  value_from: "+asParameter),
		"m.yaml", paramRows("c/d", "- function: a.F\n  value_from: none"),
	}},
	"match-moves": besideMatch("moves: [{from: arg0, to: result}]\n  adds_check: [{label: html.escaped, at: result}]", "moves: none",
		"moves none"),
	"match-uses": besideMatch("used_as: [{label: sql.statement, at: arg0}]", "used_as: [{label: file.path, at: arg1}]",
		"used path [1]"),
	"match-results": besideMatch("value_from: [{label: http.request, at: result}]", "value_from: none"),
	"match-parameter": besideMatch("value_from: [{label: http.request, at: arg0, as: parameter}]",
		"value_from: [{label: file.content, at: arg0, as: parameter}]", "parameter [file_content] [0]"),
	"match-other-kind": besideMatch("moves: [{from: arg0, to: result}]", "used_as: [{label: sql.statement, at: arg0}]",
		"move arg0>result", "used sql [0]"),
	"match-rule-named": {
		files: append(matchFiles("used_as: [{label: sql.statement, at: arg0}]", "", false),
			"r.yaml", "rules:\n- extend: path\n  add: {to_pair: {input: {used_as: [{function: (*a.T).M, at: arg1}]}}}\n"),
		facts: []string{"used path [1]", "used sql [0]"},
	},
	"match-bodies": {
		files: codeCase{"bundled-rules.yaml", twoUses,
			"m.yaml", userHead + "bodies: {read_anyway: [{function: (a.I).M}]}\nentries:\n" + ifaceRow("moves: [{from: arg0, to: result}]"),
			"n.yaml", "model: e/f\nlanguage: go\nentries:\n" + ownImplRow("moves: [{from: arg1, to: result}]")},
		facts: []string{"move arg1>result", "reads body"},
	},
	"param-kept-across": {files: codeCase{
		"bundled.yaml", paramRows("a/b", "- type: a.T\n  value_from: "+asParameter),
		"m.yaml", paramRows("c/d", "- function: a.F\n  moves: none"),
	}},
	"extend-same-use": {
		files: codeCase{"bundled-rules.yaml", oneRule(everySource, sqlUse, ""), "bundled.yaml", bundledRow,
			"m.yaml", userHead + "entries:\n- extend: a.F\n  add: {used_as: [{label: sql.statement, at: arg0}]}\n"},
		opts: Options{NoBundledSourcesSinks: true},
	},
	"extend-same-source": {
		files: codeCase{"bundled.yaml", sourceF,
			"m.yaml", userHead + "entries:\n- extend: a.F\n  add: {value_from: [{label: http.request, at: result0}]}\n"},
		opts: Options{NoBundledSourcesSinks: true},
	},
}

type precedenceRow struct{ id, outcome, test string }

func precedenceTable(t *testing.T) []precedenceRow {
	doc, err := os.ReadFile("testdata/precedence.md")
	if err != nil {
		t.Fatal(err)
	}
	var rows []precedenceRow
	for _, m := range regexp.MustCompile(`(?m)^\| (P[0-9]+) \|[^|]*\| ([^|]+) \| ([a-z-]+) \|$`).FindAllStringSubmatch(string(doc), -1) {
		rows = append(rows, precedenceRow{m[1], m[2], m[3]})
	}
	if lines := len(regexp.MustCompile(`(?m)^\| P`).FindAll(doc, -1)); lines != len(rows) {
		t.Fatalf("%d lines of the table and %d that read", lines, len(rows))
	}
	return rows
}

func TestPrecedence(t *testing.T) {
	rows := precedenceTable(t)
	if len(rows) != 57 {
		t.Errorf("the table has %d rows, want 57", len(rows))
	}
	seen := map[string]bool{}
	for i, r := range rows {
		if want := fmt.Sprintf("P%02d", i+1); r.id != want {
			t.Errorf("row %d is %s, want %s", i+1, r.id, want)
		}
		if seen[r.test] {
			t.Errorf("two rows name the test %q", r.test)
		}
		seen[r.test] = true
		_, has := precedenceCases[r.test]
		if _, later := precedenceLater[r.test]; has == later {
			t.Errorf("%s (%s) needs one of a case and an entry of precedenceLater", r.id, r.test)
		}
	}
	for name := range precedenceCases {
		if !seen[name] {
			t.Errorf("the case %q is not in the table", name)
		}
	}
	for name := range precedenceLater {
		if !seen[name] {
			t.Errorf("%q of precedenceLater is not in the table", name)
		}
	}
	for _, r := range rows {
		if c, ok := precedenceCases[r.test]; ok {
			t.Run(r.test, func(t *testing.T) { checkOutcome(t, r.outcome, c) })
		}
	}
}

// layer loads the files and layers them, and checks that no order of loading changes the result.
func layer(t *testing.T, files codeCase, o Options) (*Layered, *Set, error) {
	t.Helper()
	list := files.files()
	load := func() (*Layered, *Set, error) {
		set, err := Load(list)
		if err != nil {
			return nil, nil, err
		}
		l, err := set.Layer(o)
		return l, set, err
	}
	got, set, err := load()
	rnd := rand.New(rand.NewPCG(1, 2))
	for i := range 20 {
		if i == 0 {
			slices.Reverse(list)
		} else {
			rnd.Shuffle(len(list), func(a, b int) { list[a], list[b] = list[b], list[a] })
		}
		again, _, err2 := load()
		if (err == nil) != (err2 == nil) {
			t.Fatalf("in another order: %v, at first %v", err2, err)
		}
		if !reflect.DeepEqual(again, got) {
			t.Fatal("the order of loading changes the result")
		}
	}
	return got, set, err
}

func wantCode(t *testing.T, files codeCase, o Options, code string) {
	t.Helper()
	_, _, err := layer(t, files, o)
	var es Errors
	if !errors.As(err, &es) {
		t.Fatalf("err = %v, want %s", err, code)
	}
	for _, e := range es {
		if string(e.Code) != code {
			t.Errorf("got %q, want only %s", e, code)
		}
	}
}

func checkOutcome(t *testing.T, outcome string, c precedenceCase) {
	if code, ok := strings.CutPrefix(outcome, "error "); ok {
		wantCode(t, c.files, c.opts, code)
		return
	}
	if code, ok := strings.CutPrefix(outcome, "accepted / error "); ok {
		if _, _, err := layer(t, c.files, c.opts); err != nil || c.also == nil {
			t.Fatalf("not accepted: %v", err)
		}
		wantCode(t, c.also, c.opts, code)
		return
	}
	// the reads of `T.F` of these rows give what the row of `T.F` in use says, a file
	fieldReads := func(files codeCase) {
		t.Helper()
		if got := readAt(t, files, c.opts, "a.T.F"); !slices.Equal(got, []string{"file_content"}) {
			t.Errorf("a.T.F is read as %q", got)
		}
	}
	// what the broad rows say of the first parameter of a.F, after the function row
	param := func(want []string) {
		t.Helper()
		if got := paramAt(t, c.files, c.opts); !slices.Equal(got, want) {
			t.Errorf("the parameter of a.F is read as %q, want %q", got, want)
		}
	}
	switch outcome {
	case "the row of the implementation alone", "the facts of both rows", "both uses",
		"the setting stays, without the facts of the match row":
		for _, files := range []codeCase{c.files, c.also} {
			if files == nil {
				continue
			}
			if got := fitted(t, files, c.opts); !slices.Equal(got, c.facts) {
				t.Errorf("got %q, want %q", got, c.facts)
			}
		}
		return
	case "the function row alone for that argument":
		param([]string{"file_content"})
		return
	case "no parameter of the function is a source":
		param(nil)
		return
	case "the type row stays; no warning":
		param([]string{"user_input"})
		if l, _, err := layer(t, c.files, c.opts); err != nil || len(l.Overridden) != 0 {
			t.Errorf("warned, or %v", err)
		}
		return
	case "what you added stays":
		var got []bool // of each rule of a.F, whether it is there for what a user wrote
		rs, err := lower(t, c.files, "bundled.yaml", c.opts)
		if err != nil {
			t.Fatal(err)
		}
		for _, s := range rs.Sinks {
			got = append(got, s.UsersUse)
		}
		for _, s := range rs.Sources {
			got = append(got, s.Origin == model.OriginHuman)
		}
		if !slices.Equal(got, []bool{true}) {
			t.Errorf("rules of a.F: %v, want the one you added", got)
		}
		return
	case "your row stands for the function":
		for _, files := range []codeCase{c.files, c.also} {
			// without your row the bundled one is left to the body
			movesLeftToBody(t, files[:2], c.opts, []bool{true}, 1)
			movesLeftToBody(t, files, c.opts, []bool{false}, 1)
		}
		return
	case "the extended row stands only where the body is not read":
		for _, files := range []codeCase{c.files, c.also} {
			movesLeftToBody(t, files, c.opts, []bool{true}, 2)
		}
		return
	case "the row of `T.F` alone":
		fieldReads(c.files)
		return
	case "the bundled `T.F` over your `T.*`; your `T.F` over the bundled one":
		fieldReads(c.files)
		fieldReads(c.also)
		return
	}
	l, set, err := layer(t, c.files, c.opts)
	if err != nil {
		t.Fatal(err)
	}
	written := writtenFacts(set, c.on)
	got := usedFacts(l, c.on)
	changed := func(list []Change) int {
		return len(slices.DeleteFunc(slices.Clone(list), func(x Change) bool { return x.ChangeTarget != c.on }))
	}
	overrides := func(l *Layered) (dropped []string) {
		for _, o := range l.Overridden {
			dropped = append(dropped, o.Dropped...)
		}
		return dropped
	}
	same := func(want []string) {
		t.Helper()
		if len(want) == 0 || !slices.Equal(got, want) {
			t.Errorf("in use:\n%q\nwant:\n%q", got, want)
		}
	}
	why, unused := strings.CutPrefix(outcome, "unused: ")
	switch {
	case unused:
		if len(l.Unused) != 1 || l.Unused[0].ChangeTarget != c.on || l.Unused[0].Why != why {
			t.Errorf("unused = %+v, want %s", l.Unused, why)
		}
	case outcome == "what you added, alone":
		same(written.extends)
		if changed(l.Extended) != 1 || len(l.Unused) != 0 || len(written.bundled) == 0 {
			t.Errorf("extended = %+v, unused %+v", l.Extended, l.Unused)
		}
	case outcome == "added":
		same(written.user)
		if changed(l.Added) != 1 || len(written.bundled) != 0 {
			t.Errorf("added = %+v", l.Added)
		}
	case outcome == "your-row-whole; warns if a bundled fact is dropped":
		same(written.user)
		if len(overrides(l)) == 0 {
			t.Error("no warning for a dropped fact")
		}
		for _, f := range overrides(l) {
			if !slices.Contains(written.bundled, f) || slices.Contains(got, f) {
				t.Errorf("%q is not a dropped fact", f)
			}
		}
		if c.also == nil {
			t.Fatal("no input that drops nothing")
		}
		kept, _, err := layer(t, c.also, c.opts)
		if err != nil {
			t.Fatal(err)
		}
		if d := overrides(kept); len(d) != 0 {
			t.Errorf("warned with nothing dropped: %q", d)
		}
	case outcome == "your-row-whole; no warning":
		same(written.user)
		if len(written.bundled) == 0 || len(overrides(l)) != 0 {
			t.Errorf("overridden = %+v", l.Overridden)
		}
	case outcome == "removed" || outcome == "removed (once)":
		if len(got) != 0 || changed(l.Cancelled) != 1 || len(written.bundled) == 0 {
			t.Errorf("in use %q, cancelled %+v", got, l.Cancelled)
		}
	case outcome == "union" || outcome == "union of all":
		same(union(written.bundled, written.user, written.extends))
		if len(written.extends) == 0 || changed(l.Extended) != 1 {
			t.Errorf("extended = %+v", l.Extended)
		}
		if outcome == "union of all" && (len(l.Extended) != 1 || len(l.Extended[0].By) < 2) {
			t.Errorf("one extend only: %+v", l.Extended)
		}
	case outcome == "the function row removed; the `field` row stays" || outcome == "the type row removed; the `field` row stays":
		if len(l.Rows) != 1 || l.Rows[0].Kind != RowField || changed(l.Cancelled) != 1 {
			t.Errorf("rows %+v, cancelled %+v", l.Rows, l.Cancelled)
		}
	case outcome == "the function row alone takes it" || outcome == "the type row alone takes it":
		first := RowFunction
		if outcome == "the type row alone takes it" {
			first = RowType
		}
		extended := map[RowKind]bool{}
		for _, r := range l.Rows {
			extended[r.Kind] = slices.ContainsFunc(r.Parts, func(p RowPart) bool { return p.Extend })
		}
		if want := map[RowKind]bool{first: true, RowField: false}; !maps.Equal(extended, want) || changed(l.Extended) != 1 {
			t.Errorf("extended by row kind %v, want %v", extended, want)
		}
	case outcome == "both rows; E-no-current-form":
		if len(l.Rows) != 2 || changed(l.Extended) != 1 {
			t.Fatalf("rows %+v, extended %+v", l.Rows, l.Extended)
		}
		for _, r := range l.Rows {
			if !slices.ContainsFunc(r.Parts, func(p RowPart) bool { return p.Extend }) {
				t.Errorf("the %v row has no extend: %+v", r.Kind, r.Parts)
			}
		}
		_, err := l.RuleSet(FileID{"bundled.yaml", true})
		var es Errors
		if !errors.As(err, &es) || es[0].Code != CodeNoCurrentForm {
			t.Errorf("err = %v", err)
		}
	case outcome == "listed: redundant":
		same(union(written.bundled, written.user))
		if len(l.Redundant) != 1 || l.Redundant[0].ChangeTarget != c.on || !slices.Contains(written.extends, l.Redundant[0].Fact) {
			t.Errorf("redundant = %+v", l.Redundant)
		}
	case outcome == "extend applies to your row":
		same(union(written.user, written.extends))
		if len(written.extends) == 0 || len(written.bundled) == 0 {
			t.Error("the input has no extend or no bundled row")
		}
	case outcome == "yours":
		if s := l.BodiesOf(c.ask); s.By != ByUser || s.Value != BodiesReplaced {
			t.Errorf("bodies = %+v", s)
		}
	case outcome == "the flag":
		if s := l.BodiesOf(c.ask); s.By != ByFlag || s.Value != BodiesReplaced {
			t.Errorf("bodies = %+v", s)
		}
	case outcome == "the check still hides (`url.host_fixed`: URL uses only)":
		if len(l.Rules) != 1 {
			t.Fatalf("rules = %+v", l.Rules)
		}
		var hiding []string
		for _, h := range l.Rules[0].Hiding() {
			hiding = append(hiding, h.Check)
			urlOnly := len(h.OnlyUses) > 0 && !slices.Contains(h.OnlyUses, "sql.statement") && slices.Contains(h.OnlyUses, "url.request_target")
			if h.Written || (h.Check == "url.host_fixed") != urlOnly {
				t.Errorf("hiding = %+v", h)
			}
		}
		for _, check := range Reserved() {
			if !slices.Contains(hiding, check) {
				t.Errorf("%s does not hide", check)
			}
		}
	default:
		t.Fatalf("the test cannot read the outcome %q", outcome)
	}
}

// movesLeftToBody checks, over the rules of every file, which propagators of (*a.T).M stand only where its body is not
// read, and how many flows they have.
func movesLeftToBody(t *testing.T, files codeCase, o Options, want []bool, flows int) {
	t.Helper()
	l, _, err := layer(t, files, o)
	if err != nil {
		t.Fatal(err)
	}
	var got []bool
	n := 0
	for _, f := range l.Files {
		rs, err := l.RuleSet(f.FileID)
		if err != nil {
			t.Fatal(err)
		}
		for _, p := range rs.Propagators {
			if p.Symbol == "(*a.T).M" {
				got = append(got, p.FlowsUnlessBody)
				n += len(p.Flows)
			}
		}
	}
	if !slices.Equal(got, want) || n != flows {
		t.Errorf("flows_unless_body %v with %d flows, want %v with %d", got, n, want, flows)
	}
}

type written struct{ bundled, user, extends []string }

// writtenFacts is what the files say about on, each side by itself.
func writtenFacts(set *Set, on ChangeTarget) written {
	var w written
	for _, m := range set.Models {
		for _, e := range m.Entries {
			switch e := e.(type) {
			case *FunctionRow:
				if m.Language != on.Language || e.Function != on.Name {
					continue
				}
				if m.Bundled {
					w.bundled = union(w.bundled, factTexts(e.Effects))
				} else {
					w.user = union(w.user, factTexts(e.Effects))
				}
			case *TypeRow:
				if m.Language != on.Language || e.Type != on.Name {
					continue
				}
				if m.Bundled {
					w.bundled = union(w.bundled, factTexts(Effects{ValueFrom: e.ValueFrom}))
				} else {
					w.user = union(w.user, factTexts(Effects{ValueFrom: e.ValueFrom}))
				}
			case *ExtendRow:
				if m.Language == on.Language && e.Target == on.Name {
					w.extends = union(w.extends, factTexts(e.Add))
				}
			}
		}
	}
	for _, f := range set.Rules {
		for _, e := range f.Rules {
			switch e := e.(type) {
			case *Rule:
				if e.ID == on.Name && f.Bundled {
					w.bundled = union(w.bundled, ruleFacts(e.Pairs, e.NotReported))
				} else if e.ID == on.Name {
					w.user = union(w.user, ruleFacts(e.Pairs, e.NotReported))
				}
			case *ExtendRule:
				if e.Target == on.Name {
					w.extends = union(w.extends, ruleFacts(append(slices.Clone(e.Pairs), e.ToPair...), e.NotReported))
				}
			}
		}
	}
	return w
}

// usedFacts is what the result says about on.
func usedFacts(l *Layered, on ChangeTarget) []string {
	var out []string
	for _, r := range l.Rows {
		if r.ChangeTarget != on {
			continue
		}
		for _, p := range r.Parts {
			out = union(out, factTexts(p.Effects))
		}
	}
	for _, r := range l.Rules {
		if on != (ChangeTarget{Name: r.ID}) {
			continue
		}
		var pairs []Pair
		for _, p := range r.Pairs {
			for _, s := range p.From {
				pairs = append(pairs, Pair{Name: p.Name, From: s})
			}
			pairs = append(pairs, Pair{Name: p.Name, UsedAs: p.UsedAs})
		}
		out = union(out, ruleFacts(pairs, r.NotReported))
	}
	return out
}

func factTexts(e Effects) []string {
	var out []string
	for _, f := range facts(e) {
		out = append(out, f.text)
	}
	return out
}

func ruleFacts(pairs []Pair, notReported []string) []string {
	var out []string
	for _, p := range pairs {
		for _, x := range p.From.Labels {
			out = append(out, p.Name+" from "+x)
		}
		for _, x := range p.From.AnyExcept {
			out = append(out, p.Name+" from any but "+x)
		}
		for _, u := range p.UsedAs {
			out = append(out, p.Name+" used_as "+u.Label+u.Function)
		}
	}
	for _, c := range notReported {
		out = append(out, "not reported "+c)
	}
	return out
}

// union is every string of the lists once, in order.
func union(lists ...[]string) []string {
	out := slices.Concat(lists...)
	slices.Sort(out)
	return slices.Compact(out)
}
