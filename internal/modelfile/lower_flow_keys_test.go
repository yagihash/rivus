package modelfile

import "testing"

// One case for each key that says how a value moves: it makes the rule set that the rule file of the same meaning makes.
func TestRuleSetOfFlowKeys(t *testing.T) {
	const entry = "entries:\n- function: a.F\n  "
	const set = "ruleset: a/b\n"
	// moves is one flow of a propagator, written the same way in both forms
	moves := func(flow string) [2]string {
		return [2]string{"moves: [" + flow + "]", "propagators: [{symbol: a.F, flows: [" + flow + "]}]"}
	}
	calls := func(model, current string) [2]string {
		return [2]string{"calls: [" + model + "]", "propagators: [{symbol: a.F, calls: [" + current + "]}]"}
	}
	for _, c := range []struct {
		name string
		row  [2]string // of the model file and of the rule file
	}{
		{"alias", moves("{from: arg0, to: result, alias: true}")},
		{"keep_shape", moves("{from: arg0, to: result0, keep_shape: true}")},
		{"through_pointer", moves("{from: arg0, to: result0, keep_shape: true, through_pointer: true}")},
		{"same_shape", moves("{from: arg0, to: result0, same_shape: true}")},
		{"same_shape_if_target", moves("{from: arg0, to: arg1, same_shape_if_target: true}")},
		{"bare", moves("{from: arg0, to: result0, bare: true}")},
		{"channel", moves("{from: arg0, to: arg1, channel: true}")},
		{"error_operands bare", moves("{from: args, to: result0, error_operands: bare}")},
		{"error_operands parts", moves("{from: args, to: result0.wrapped, error_operands: parts}")},
		{"approximate", moves("{from: arg0, to: result0, approximate: because}")},

		{"function_at, with and return_to", calls("{function_at: arg0, with: [arg1], return_to: result0}", "{fn: arg0, with: [arg1], ret: result0}")},
		{"with by parameter, and params", calls("{function_at: arg0, with: [{param: 1, from: recv}], params: 2}", "{fn: arg0, with: [{param: 1, from: recv}], params: 2}")},
		{"mode", calls("{function_at: arg0, mode: go}, {function_at: arg1, mode: defer}", "{fn: arg0, mode: go}, {fn: arg1, mode: defer}")},
		{"method and checked_by", calls("{method: write_str, with: [recv, arg0], checked_by: cell}", "{method: write_str, with: [recv, arg0], checked_by: cell}")},

		{"calls beside moves", [2]string{
			"moves: [{from: arg0, to: result0}]\n  calls: [{function_at: arg1, with: [arg0]}]",
			"propagators: [{symbol: a.F, flows: [{from: arg0, to: result0}], calls: [{fn: arg1, with: [arg0]}]}]"}},
		{"calls beside moves none", [2]string{
			"moves: none\n  calls: [{function_at: arg0}]",
			"propagators: [{symbol: a.F, pure: true, calls: [{fn: arg0}]}]"}},
		{"calls beside a checked move", [2]string{
			"moves: [{from: arg0, to: result0, approximate: because}]\n  adds_check: [{label: checked.for_every_rule, at: result0}]\n  calls: [{function_at: arg1}]",
			"sanitizers: [{symbol: a.F, drops: [\"*\"], flows: [{from: arg0, to: result0, approximate: because}]}]\npropagators: [{symbol: a.F, calls: [{fn: arg1}]}]"}},
	} {
		t.Run(c.name, func(t *testing.T) {
			same(t, userModel(entry+c.row[0]+"\n"), set+c.row[1]+"\n")
		})
	}
	t.Run("calls that an extend adds", func(t *testing.T) {
		same(t, codeCase{"bundled.yaml", head + entry + "moves: [{from: arg0, to: result0}]\n",
			"m.yaml", "model: c/d\nlanguage: go\nentries:\n- extend: a.F\n  add: {calls: [{function_at: arg1, with: [arg0]}]}\n"},
			set+"propagators: [{symbol: a.F, flows: [{from: arg0, to: result0}], calls: [{fn: arg1, with: [arg0]}]}]\n")
	})
}
