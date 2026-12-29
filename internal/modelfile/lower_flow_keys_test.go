package modelfile

import "testing"

// One case for each key that says how a value moves.
func TestRuleSetOfFlowKeys(t *testing.T) {
	const entry = "entries:\n- function: a.F\n  "
	moves := func(flow string) string { return "moves: [" + flow + "]" }
	calls := func(model string) string { return "calls: [" + model + "]" }
	for _, c := range []struct {
		name string
		row  string
	}{
		{"alias", moves("{from: arg0, to: result, alias: true}")},
		{"keep_shape", moves("{from: arg0, to: result0, keep_shape: true}")},
		{"through_pointer", moves("{from: arg0, to: result0, keep_shape: true, through_pointer: true}")},
		{"into_held", moves("{from: arg0, to: arg1, into_held: true}")},
		{"same_shape", moves("{from: arg0, to: result0, same_shape: true}")},
		{"same_shape_if_target", moves("{from: arg0, to: arg1, same_shape_if_target: true}")},
		{"bare", moves("{from: arg0, to: result0, bare: true}")},
		{"channel", moves("{from: arg0, to: arg1, channel: true}")},
		{"error_operands bare", moves("{from: args, to: result0, error_operands: bare}")},
		{"error_operands parts", moves("{from: args, to: result0.wrapped, error_operands: parts}")},
		{"approximate", moves("{from: arg0, to: result0, approximate: because}")},

		{"function_at, with and return_to", calls("{function_at: arg0, with: [arg1], return_to: result0}")},
		{"with by parameter, and params", calls("{function_at: arg0, with: [{param: 1, from: recv}], params: 2}")},
		{"mode", calls("{function_at: arg0, mode: go}, {function_at: arg1, mode: defer}")},
		{"method and checked_by", calls("{method: write_str, with: [recv, arg0], checked_by: cell}")},

		{"calls beside moves", "moves: [{from: arg0, to: result0}]\n  calls: [{function_at: arg1, with: [arg0]}]"},
		{"calls beside moves none", "moves: none\n  calls: [{function_at: arg0}]"},
		{"calls beside a checked move", "moves: [{from: arg0, to: result0, approximate: because}]\n  adds_check: [{label: checked.for_every_rule, at: result0}]\n  calls: [{function_at: arg1}]"},
	} {
		t.Run(c.name, func(t *testing.T) {
			same(t, userModel(entry+c.row+"\n"))
		})
	}
	t.Run("calls that an extend adds", func(t *testing.T) {
		same(t, codeCase{"bundled.yaml", head + entry + "moves: [{from: arg0, to: result0}]\n",
			"m.yaml", "model: c/d\nlanguage: go\nentries:\n- extend: a.F\n  add: {calls: [{function_at: arg1, with: [arg0]}]}\n"})
	})
}
