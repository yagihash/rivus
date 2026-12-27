package modelfile

import (
	"slices"
	"testing"

	"github.com/yagihash/rivus/internal/model"
)

// A row that the flags leave to its `extend`s is turned into rules as a row that each file writes: what the files that
// are out say is in none of them.
func TestExtendAlone(t *testing.T) {
	const (
		bundled = head + "entries:\n- function: a.F\n  value_from: [{label: http.request, at: result0}]\n  used_as: [{label: sql.statement, at: arg0}]\n  moves: [{from: arg0, to: result0}]\n"
		check   = userHead + "entries:\n- extend: a.F\n  add: {adds_check: [{label: html.escaped, at: result}]}\n"
		atArg   = userHead + "entries:\n- extend: a.F\n  add: {adds_check: [{label: html.escaped, at: arg1}]}\n"
		stored  = userHead + "entries:\n- extend: a.F\n  add: {value_from: [{label: store.read, at: result}]}\n"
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

	rs := lower(t, check, out)
	if len(rs.Sanitizers) != 1 || len(rs.Sanitizers[0].Flows) != 0 || !slices.Equal(rs.Sanitizers[0].Adds, []string{"html_escaped"}) ||
		len(rs.Sinks) != 0 || len(rs.Sources) != 0 || len(rs.Propagators) != 0 {
		t.Errorf("a check alone: %+v", rs)
	}
	// where the file that has the move stays, the check is on it and goes into the bundled file's set
	if rs := lower(t, check, Options{}); len(rs.Sanitizers) != 0 {
		t.Errorf("with the row there: %+v", rs.Sanitizers)
	}
	if rs := lower(t, atArg, out); len(rs.Sanitizers) != 0 {
		t.Errorf("a check of what nothing moves to: %+v", rs.Sanitizers)
	}
	if rs := lower(t, stored, out); len(rs.Propagators) != 0 {
		t.Errorf("a mark of stored data without a move: %+v", rs.Propagators)
	}
	// The other keys that stand on a move are left out the same way, and do not fail the run.
	for _, key := range []string{"numeric_moves: [{from: arg0, to: result0}]", "reorders: true", "shared_fields: [0, 1]"} {
		user := userHead + "entries:\n- extend: a.F\n  add: {" + key + "}\n"
		if rs := lower(t, user, out); len(rs.Propagators) != 0 {
			t.Errorf("%s without a move: %+v", key, rs.Propagators)
		}
		// With a move that another file adds, it stands on that one.
		moved := userHead + "entries:\n- extend: a.F\n  add: {moves: [{from: arg1, to: result0}]}\n"
		files := codeCase{"bundled.yaml", bundled, "bundled-rules.yaml", rules, "m.yaml", moved, "n.yaml", user}
		rs, err := layered(t, files, out).RuleSet(files.id("m.yaml"))
		if err != nil {
			t.Fatal(err)
		}
		if p := rs.Propagators; len(p) != 1 || len(p[0].NumericFlows) == 0 && !p[0].Reorders && len(p[0].SharedFields) == 0 {
			t.Errorf("%s beside the move of another file: %+v", key, p)
		}
	}
	rs = lower(t, source, out)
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
	// A check of one file covers the move that another adds.
	move := userHead + "entries:\n- extend: a.F\n  add: {moves: [{from: arg0, to: result0}]}\n"
	files = codeCase{"bundled.yaml", bundled, "bundled-rules.yaml", rules, "m.yaml", check, "n.yaml", move}
	rs, err := layered(t, files, out).RuleSet(files.id("n.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	if len(rs.Sanitizers) != 1 || len(rs.Sanitizers[0].Flows) != 1 || len(rs.Propagators) != 0 {
		t.Errorf("the move beside the check of another file: %+v %+v", rs.Sanitizers, rs.Propagators)
	}
}
