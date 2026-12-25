package modelfile

import (
	"strings"
	"testing"
)

func TestRuleSetOfNumericMoves(t *testing.T) {
	const entry = "entries:\n- function: a.F\n  "
	const set = "ruleset: a/b\n"
	for _, c := range []struct {
		name    string
		file    codeCase
		current string
	}{
		{"beside a move",
			userModel(entry + "moves: [{from: arg0, to: result1}]\n  numeric_moves: [{from: arg0, to: result0, approximate: because}]\n"),
			set + "propagators: [{symbol: a.F, flows: [{from: arg0, to: result1}], numeric_flows: [{from: arg0, to: result0, approximate: because}]}]\n"},
		{"beside moves none",
			userModel(entry + "moves: none\n  numeric_moves: [{from: recv, to: result}, {from: arg0, to: result}]\n"),
			set + "propagators: [{symbol: a.F, pure: true, numeric_flows: [{from: recv, to: result}, {from: arg0, to: result}]}]\n"},
		{"beside calls alone",
			userModel(entry + "calls: [{function_at: arg0}]\n  numeric_moves: [{from: arg1, to: result}]\n"),
			set + "propagators: [{symbol: a.F, calls: [{fn: arg0}], numeric_flows: [{from: arg1, to: result}]}]\n"},
		{"added by extend, once",
			codeCase{"bundled.yaml", head + entry + "moves: none\n  numeric_moves: [{from: arg0, to: result}]\n",
				"m.yaml", "model: c/d\nlanguage: go\nentries:\n- extend: a.F\n  add: {numeric_moves: [{from: arg0, to: result}, {from: arg1, to: result}]}\n"},
			set + "propagators: [{symbol: a.F, pure: true, numeric_flows: [{from: arg0, to: result}, {from: arg1, to: result}]}]\n"},
	} {
		t.Run(c.name, func(t *testing.T) { same(t, c.file, c.current) })
	}
}

func TestRuleSetRefusesNumericMoves(t *testing.T) {
	const entry = "entries:\n- function: a.F\n  "
	for name, row := range map[string]string{
		"no moves":           "numeric_moves: [{from: arg0, to: result}]\n",
		"every move checked": "moves: [{from: arg0, to: result0}]\n  adds_check: [{label: html.escaped, at: result0}]\n  numeric_moves: [{from: arg0, to: result0}]\n",
		"checked place beside a plain move": "moves: [{from: arg0, to: result0}, {from: arg1, to: result1}]\n" +
			"  adds_check: [{label: html.escaped, at: result0}]\n  numeric_moves: [{from: arg0, to: result0}]\n",
	} {
		t.Run(name, func(t *testing.T) {
			rs, err := lower(t, userModel(entry+row), "m.yaml", Options{})
			if rs != nil || err == nil || !strings.Contains(err.Error(), ": E-no-current-form: numeric_moves: ") {
				t.Errorf("RuleSet = %v, %v; want numeric_moves refused", rs, err)
			}
		})
	}
}
