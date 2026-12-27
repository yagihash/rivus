package modelfile

import (
	"slices"
	"strings"
	"testing"

	"github.com/yagihash/rivus/internal/model"
)

// A row that the flags leave to its `extend`s is turned into rules as a row that each file writes: what the files that
// are out say is in none of them.
func TestExtendAlone(t *testing.T) {
	const (
		bundled = head + "entries:\n- function: a.F\n  value_from: [{label: http.request, at: result0}]\n  used_as: [{label: sql.statement, at: arg0}]\n  moves: [{from: arg0, to: result0}]\n- function: a.G\n  value_from: [{label: http.request, at: result0}]\n"
		check   = userHead + "entries:\n- extend: a.F\n  add: {adds_check: [{label: html.escaped, at: result}]}\n"
		source  = userHead + "entries:\n- extend: a.F\n  add: {value_from: [{label: cli.argument, at: result0}]}\n"
	)
	// The rules name the function, so that a use of theirs is there to be left out.
	rules := "rules:\n- rule: sql\n  pairs: [{pair: input, value_from: [{label: \"*\"}], used_as: [{label: sql.statement}, {function: a.F, at: arg0}]}]\n"
	lower := func(t *testing.T, user string, o Options) *model.RuleSet {
		t.Helper()
		files := codeCase{"bundled.yaml", bundled, "bundled-rules.yaml", rules, "m.yaml", user}
		rs, err := layered(t, files, o).RuleSet(files.id("m.yaml"))
		if err != nil {
			t.Fatal(err)
		}
		return rs
	}
	out := Options{Excluded: []FileID{{"bundled.yaml", true}}}

	// unused is what was left out of the user's entries, as "file key".
	unused := func(t *testing.T, o Options, files ...string) []string {
		t.Helper()
		var got []string
		for _, u := range layered(t, append(codeCase{"bundled.yaml", bundled, "bundled-rules.yaml", rules}, files...), o).Unused {
			if u.Why != ExcludedByFlag {
				t.Errorf("unused = %+v", u)
			}
			got = append(got, u.Ref.File.Name+" "+u.Key)
		}
		return got
	}
	// lowerAll lowers every file of the user's, each of which gets its share of the row, and puts the models together.
	lowerAll := func(t *testing.T, files ...string) (all model.RuleSet) {
		t.Helper()
		set := append(codeCase{"bundled.yaml", bundled, "bundled-rules.yaml", rules}, files...)
		l := layered(t, set, out)
		for i := 0; i < len(files); i += 2 {
			rs, err := l.RuleSet(set.id(files[i]))
			if err != nil {
				t.Fatalf("%s: %v", files[i], err)
			}
			all.Sanitizers = append(all.Sanitizers, rs.Sanitizers...)
			all.Propagators = append(all.Propagators, rs.Propagators...)
		}
		return all
	}
	modelled := func(rs *model.RuleSet) int { return len(rs.Sanitizers) + len(rs.Propagators) }

	// A check without a move would be the model of the whole call, so it is not applied, at any place.
	for _, at := range []string{"result", "result0", "result1", "arg1"} {
		user := userHead + "entries:\n- extend: a.F\n  add: {adds_check: [{label: html.escaped, at: " + at + "}]}\n"
		if rs := lower(t, user, out); modelled(rs) != 0 {
			t.Errorf("a check alone at %s: %+v %+v", at, rs.Sanitizers, rs.Propagators)
		}
		if got := unused(t, out, "m.yaml", user); !slices.Equal(got, []string{"m.yaml adds_check"}) {
			t.Errorf("a check alone at %s: unused %v", at, got)
		}
	}
	// where the file that has the move stays, the check is on it and goes into the bundled file's set
	if rs := lower(t, check, Options{}); len(rs.Sanitizers) != 0 || len(unused(t, Options{}, "m.yaml", check)) != 0 {
		t.Errorf("with the row there: %+v", rs.Sanitizers)
	}
	// A move of the user's that does not reach the check leaves it out, and keeps the move.
	beside := userHead + "entries:\n- extend: a.F\n  add: {moves: [{from: arg0, to: result0}], adds_check: [{label: html.escaped, at: result1}]}\n"
	if rs := lower(t, beside, out); len(rs.Sanitizers) != 0 || len(rs.Propagators) != 1 || !slices.Equal(unused(t, out, "m.yaml", beside), []string{"m.yaml adds_check"}) {
		t.Errorf("a check beside a move elsewhere: %+v %+v", rs.Sanitizers, rs.Propagators)
	}
	// The other keys that stand on a move are left out the same way, and do not fail the run.
	checkedMove := userHead + "entries:\n- extend: a.F\n  add: {moves: [{from: arg0, to: result0}], adds_check: [{label: html.escaped, at: result0}]}\n"
	for key, add := range map[string]string{
		"value_from":    "value_from: [{label: store.read, at: result}]",
		"numeric_moves": "numeric_moves: [{from: arg1, to: result1}]",
		"reorders":      "reorders: true",
		"shared_fields": "shared_fields: [0, 1]",
	} {
		user := userHead + "entries:\n- extend: a.F\n  add: {" + add + "}\n"
		for name, files := range map[string][]string{
			"without a move":        {"m.yaml", user},
			"beside a checked move": {"m.yaml", checkedMove, "n.yaml", user},
		} {
			want := []string{files[len(files)-2] + " " + key}
			if got := unused(t, out, files...); !slices.Equal(got, want) {
				t.Errorf("%s %s: unused %v, want %v", key, name, got, want)
			}
			if rs := lowerAll(t, files...); len(rs.Propagators) != 0 {
				t.Errorf("%s %s: %+v", key, name, rs.Propagators)
			}
		}
		// With a move that another file adds, it stands on that one.
		moved := userHead + "entries:\n- extend: a.F\n  add: {moves: [{from: arg1, to: result0}]}\n"
		// A file whose own move is checked leaves the key to the file whose move is not.
		uncovered := userHead + "entries:\n- extend: a.F\n  add: {moves: [{from: arg1, to: result1}]}\n"
		files := []string{"m.yaml", strings.Replace(checkedMove, "add: {", "add: {"+add+", ", 1), "n.yaml", uncovered}
		if p := lowerAll(t, files...).Propagators; len(p) != 1 || got(p[0], key) == 0 {
			t.Errorf("%s beside a checked move and another file's: %+v", key, p)
		}
		// The move may be in either file, before or after the one that says the key.
		for _, files := range [][]string{{"m.yaml", moved, "n.yaml", user}, {"m.yaml", user, "n.yaml", moved}} {
			p := lowerAll(t, files...).Propagators
			if len(p) != 1 || got(p[0], key) == 0 || len(unused(t, out, files...)) != 0 {
				t.Errorf("%s beside the move of another file: %+v", key, p)
			}
		}
	}
	// `moves: none` and `calls` are moves for them to stand on too. a.G has no bundled move to speak against `none`.
	for _, moves := range []string{"moves: none", "calls: [{function_at: arg0}]"} {
		still := userHead + "entries:\n- extend: a.G\n  add: {" + moves + ", reorders: true}\n"
		if p := lower(t, still, out).Propagators; len(p) != 1 || !p[0].Reorders || len(unused(t, out, "m.yaml", still)) != 0 {
			t.Errorf("beside %s: %+v", moves, p)
		}
	}
	rs := lower(t, source, out)
	if len(rs.Sources) != 1 || len(rs.Sources[0].Labels) != 1 || rs.Sources[0].Kind != model.KindCallResult || len(rs.Sinks) != 0 {
		t.Errorf("a source alone: %+v %+v", rs.Sources, rs.Sinks)
	}

	// Two files that add to the row: each has its own.
	sink := userHead + "entries:\n- extend: a.F\n  add: {used_as: [{label: sql.statement, at: arg1}], value_from: [{label: file.content, at: result0}]}\n"
	files := codeCase{"bundled.yaml", bundled, "bundled-rules.yaml", rules, "m.yaml", source, "n.yaml", sink}
	l := layered(t, files, out)
	for _, c := range []struct {
		file, label string
		sinks       int
	}{{"m.yaml", "user_input", 0}, {"n.yaml", "file_content", 1}} {
		rs, err := l.RuleSet(files.id(c.file))
		if err != nil {
			t.Fatal(err)
		}
		if len(rs.Sources) != 1 || !slices.Equal(rs.Sources[0].Labels, []string{c.label}) || len(rs.Sinks) != c.sinks {
			t.Errorf("%s: %+v %+v", c.file, rs.Sources, rs.Sinks)
		}
	}
	// A check of one file covers the move that another adds, and is not asked of a file whose moves it does not reach.
	move := userHead + "entries:\n- extend: a.F\n  add: {moves: [{from: arg0, to: result0}]}\n"
	second := userHead + "entries:\n- extend: a.F\n  add: {moves: [{from: arg0, to: result1}]}\n"
	for _, c := range []struct {
		name        string
		files       []string
		propagators int
	}{
		{"the check before the move", []string{"m.yaml", check, "n.yaml", move}, 0},
		{"the move before the check", []string{"m.yaml", move, "n.yaml", check}, 0},
		{"a move to another result beside a checked one", []string{"m.yaml", checkedMove, "n.yaml", second}, 1},
		{"a move to another result before a checked one", []string{"m.yaml", second, "n.yaml", checkedMove}, 1},
	} {
		rs := lowerAll(t, c.files...)
		if len(rs.Sanitizers) != 1 || len(rs.Sanitizers[0].Flows) != 1 || len(rs.Propagators) != c.propagators ||
			len(unused(t, out, c.files...)) != 0 {
			t.Errorf("%s: %+v %+v", c.name, rs.Sanitizers, rs.Propagators)
		}
	}
}

// got is how much of what a key says is on a propagator.
func got(p model.Propagator, key string) int {
	switch key {
	case "value_from":
		if p.Boundary == model.BoundaryStoredData {
			return 1
		}
	case "numeric_moves":
		return len(p.NumericFlows)
	case "reorders":
		if p.Reorders {
			return 1
		}
	}
	return len(p.SharedFields)
}
