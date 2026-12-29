package modelfile

import (
	"errors"
	"testing"

	"github.com/yagihash/rivus/internal/model"
)

// The sentences that a user reads where a row of flows or calls is refused: by the check of the row as it is read (in
// the words of the keys of a model file) and by the check of the whole rule set (in the words of package model).
func TestRefusedRowSentences(t *testing.T) {
	negative := -1
	flows := func(f ...model.Flow) error { return model.ValidateFlows(f, "row") }
	calls := func(c ...model.CallRow) error { return model.ValidateCalls(nil, c, "row") }
	for _, c := range []struct {
		name       string
		err        error
		file, rule string
	}{
		{"two alias flows", flows(model.Flow{From: "arg0", To: "result", Alias: true}, model.Flow{From: "arg1", To: "result", Alias: true}), "a model has at most one flow with alias (the result is the same storage as one argument)", "row.flows[1]: a model has at most one flow with alias (the result is the same storage as one argument)"},
		{"bad from", flows(model.Flow{From: "x", To: "result"}), "from: invalid selector \"x\" (want recv, argN, args, result, resultN or results)", "row.flows[0].from: invalid selector \"x\" (want recv, argN, args, result, resultN or results)"},
		{"alias from a cell", flows(model.Flow{From: "arg0[k]", To: "result", Alias: true}), "alias needs the whole argument, not a cell of it", "row.flows[0]: alias needs the whole argument, not a cell of it"},
		{"bad to", flows(model.Flow{From: "arg0", To: "x"}), "to: invalid selector \"x\" (want recv, argN, args, result, resultN or results)", "row.flows[0].to: invalid selector \"x\" (want recv, argN, args, result, resultN or results)"},
		{"varargs with keep_shape", flows(model.Flow{From: "varargs", To: "result", KeepShape: true}), "varargs and varargN go with a plain flow, not with keep_shape, same_shape, same_shape_if_target, alias or channel", "row.flows[0]: varargs and varargN go with a plain flow, not with keep_shape, same_shape, same_shape_if_target, alias or channel"},
		{"alias from a part of the receiver", flows(model.Flow{From: "recv[arg0]", To: "result", Alias: true}), "alias needs the whole argument, not a part of the receiver", "row.flows[0]: alias needs the whole argument, not a part of the receiver"},
		{"keep_shape to a field", flows(model.Flow{From: "arg0", To: "result.URL", KeepShape: true}), "keep_shape, alias and channel go with the whole position, not a field of it", "row.flows[0]: keep_shape, alias and channel go with the whole position, not a field of it"},
		{"keep_shape to a part", flows(model.Flow{From: "arg0", To: "result.value", KeepShape: true}), "a named part goes with a plain flow, not with keep_shape, same_shape, alias or channel", "row.flows[0]: a named part goes with a plain flow, not with keep_shape, same_shape, alias or channel"},
		{"field of the source with alias", flows(model.Flow{From: "arg0.URL", To: "result", Alias: true}), "a field of the source goes with a plain flow, not with keep_shape, same_shape, same_shape_if_target, alias, channel, bare or through_pointer", "row.flows[0]: a field of the source goes with a plain flow, not with keep_shape, same_shape, same_shape_if_target, alias, channel, bare or through_pointer"},
		{"bare with channel", flows(model.Flow{From: "arg0", To: "arg1", Bare: true, Channel: true}), "bare goes with a plain flow, not with keep_shape, same_shape, same_shape_if_target, alias, channel or a named part of the source", "row.flows[0]: bare goes with a plain flow, not with keep_shape, same_shape, same_shape_if_target, alias, channel or a named part of the source"},
		{"unknown error_operands", flows(model.Flow{From: "args", To: "result", ErrorOperands: "text"}), "error_operands is \"bare\" or \"parts\", not \"text\"", "row.flows[0]: error_operands is \"bare\" or \"parts\", not \"text\""},
		{"error_operands from one argument", flows(model.Flow{From: "arg0", To: "result", ErrorOperands: "bare"}), "error_operands goes with a plain flow from args", "row.flows[0]: error_operands goes with a plain flow from args"},
		{"error_operands parts without a part", flows(model.Flow{From: "args", To: "result", ErrorOperands: "parts"}), "error_operands \"parts\" goes with a named part of the destination", "row.flows[0]: error_operands \"parts\" goes with a named part of the destination"},
		{"same_shape with channel", flows(model.Flow{From: "arg0", To: "arg1", SameShape: true, Channel: true}), "same_shape goes with the whole result or the whole of an argument, and not with keep_shape, alias or channel", "row.flows[0]: same_shape goes with the whole result or the whole of an argument, and not with keep_shape, alias or channel"},
		{"same_shape_if_target to a result", flows(model.Flow{From: "arg0", To: "result", SameShapeIfTarget: true}), "same_shape_if_target goes with the whole of an argument, and not with same_shape, keep_shape, alias or channel", "row.flows[0]: same_shape_if_target goes with the whole of an argument, and not with same_shape, keep_shape, alias or channel"},
		{"into_held to a result", flows(model.Flow{From: "arg0", To: "result", IntoHeld: true}), "into_held goes with the whole of one argument (to: argN, not a cell, content, part or field of it), and not with keep_shape, same_shape, same_shape_if_target, alias or channel", "row.flows[0]: into_held goes with the whole of one argument (to: argN, not a cell, content, part or field of it), and not with keep_shape, same_shape, same_shape_if_target, alias or channel"},
		{"through_pointer alone", flows(model.Flow{From: "arg0", To: "result", ThroughPointer: true}), "through_pointer goes with keep_shape", "row.flows[0]: through_pointer goes with keep_shape"},
		{"through_pointer to an argument", flows(model.Flow{From: "arg0", To: "arg1", KeepShape: true, ThroughPointer: true}), "through_pointer goes with one result (to: result or resultN), not \"arg1\": what the pointer refers to is read into one result only (an argument or the receiver does not get it, and of results only the first would)", "row.flows[0]: through_pointer goes with one result (to: result or resultN), not \"arg1\": what the pointer refers to is read into one result only (an argument or the receiver does not get it, and of results only the first would)"},
		{"keep_shape to a cell", flows(model.Flow{From: "arg0", To: "arg1[]", KeepShape: true}), "keep_shape goes with the whole destination, not a cell of it", "row.flows[0]: keep_shape goes with the whole destination, not a cell of it"},
		{"alias to an argument", flows(model.Flow{From: "arg0", To: "arg1", Alias: true}), "alias goes with to: result", "row.flows[0]: alias goes with to: result"},
		{"alias from a result", flows(model.Flow{From: "result", To: "result", Alias: true}), "alias needs an argument to be the same storage as", "row.flows[0]: alias needs an argument to be the same storage as"},
		{"fn is a result", calls(model.CallRow{Fn: "result0"}), "function_at: \"result0\" is not a position (recv or argN)", "row.calls[0].fn: \"result0\" is not a position (recv or argN)"},
		{"fn none", calls(model.CallRow{Fn: "none"}), "function_at: \"none\" is not a position (recv or argN)", "row.calls[0].fn: \"none\" is not a position (recv or argN)"},
		{"with none", calls(model.CallRow{Fn: "arg0", With: model.WithList{"none"}}), "with[0]: \"none\" is not a position (recv or argN); to pass nothing write {param: N, from: none}", "row.calls[0].with[0]: \"none\" is not a position (recv or argN); to pass nothing write {param: N, from: none}"},
		{"with a cell of args", calls(model.CallRow{Fn: "arg0", With: model.WithList{"args[]"}}), "with[0]: \"args[]\" is not a position (recv or argN)", "row.calls[0].with[0]: \"args[]\" is not a position (recv or argN)"},
		{"ret none", calls(model.CallRow{Fn: "arg0", With: model.WithList{"recv"}, Ret: "none"}), "return_to: \"none\" is not a position (recv or argN, resultN); leave return_to out when the result is dropped", "row.calls[0].ret: \"none\" is not a position (recv or argN, resultN); leave ret out when the result is dropped"},
		{"ret is not a position", calls(model.CallRow{Fn: "arg0", With: model.WithList{"recv"}, Ret: "nope"}), "return_to: \"nope\" is not a position (recv or argN, resultN)", "row.calls[0].ret: \"nope\" is not a position (recv or argN, resultN)"},
		{"ret is a cell of args", calls(model.CallRow{Fn: "arg0", With: model.WithList{"recv"}, Ret: "args[]"}), "return_to: \"args[]\" is not a position (recv or argN, resultN)", "row.calls[0].ret: \"args[]\" is not a position (recv or argN, resultN)"},
		{"neither fn nor method", calls(model.CallRow{With: model.WithList{"recv"}}), "exactly one of function_at (the argument that is called) and method (the method of the receiver's trait that is called) is required", "row.calls[0]: exactly one of fn (the argument that is called) and method (the method of the receiver's trait that is called) is required"},
		{"method is not a name", calls(model.CallRow{Method: "a b"}), "method: \"a b\" is not a method name", "row.calls[0].method: \"a b\" is not a method name"},
		{"method with ret", calls(model.CallRow{Method: "m", Ret: "result0"}), "a row with a method calls it as a call is: return_to and mode are not for it", "row.calls[0]: a row with a method calls it as a call is: ret and mode are not for it"},
		{"method with a cell", calls(model.CallRow{Method: "m", With: model.WithList{"recv[]"}}), "with[0]: \"recv[]\": a row with a method takes whole operands, not a cell", "row.calls[0].with[0]: \"recv[]\": a row with a method takes whole operands, not a cell"},
		{"ret is a cell of a result", calls(model.CallRow{Fn: "arg0", With: model.WithList{"recv"}, Ret: "result0[]"}), "return_to: \"result0[]\" is not a position", "row.calls[0].ret: \"result0[]\" is not a position"},
		{"unknown checked_by", calls(model.CallRow{Fn: "arg0", CheckedBy: "harness"}), "checked_by: \"harness\" (want cell, or nothing)", "row.calls[0].checked_by: \"harness\" (want cell, or nothing)"},
		{"checked_by on one row only", calls(model.CallRow{Fn: "arg0", CheckedBy: "cell"}, model.CallRow{Fn: "arg1"}), "checked_by: the rows of one function say the same (the first row says \"cell\")", "row.calls[1].checked_by: the rows of one function say the same (the first row says \"cell\")"},
		{"negative params", calls(model.CallRow{Fn: "arg0", Params: &negative}), "params: -1 (the number of parameters of the callback: 0 or more)", "row.calls[0].params: -1 (the number of parameters of the callback: 0 or more)"},
		{"unknown mode", calls(model.CallRow{Fn: "arg0", Mode: "later"}), "mode: \"later\" (want call, go or defer)", "row.calls[0].mode: \"later\" (want call, go or defer)"},
		{"ret without with", calls(model.CallRow{Fn: "arg0", Ret: "result0"}), "return_to needs with (what goes in comes out when the function is not known), or moves that say where the result comes from", "row.calls[0]: ret needs with (what goes in comes out when the function is not known), or flows that say where the result comes from"},
	} {
		t.Run(c.name, func(t *testing.T) {
			file, rule := refusedSentences(c.err)
			if file != c.file || rule != c.rule {
				t.Errorf("{%q, %q}", file, rule)
			}
		})
	}
}

// What only the whole rule set shows (two parts of one row that do not go together) is said with its place in the set.
func TestRefusedRuleSetSentences(t *testing.T) {
	const entry = "entries:\n- function: a.F\n  "
	for _, c := range []struct{ name, rows, want string }{
		{"a second alias that an extend adds",
			entry + "moves: [{from: arg0, to: result, alias: true}]\n- extend: a.F\n  add: {moves: [{from: arg1, to: result, alias: true}]}\n",
			"m.yaml: propagators[0].flows[1]: a model has at most one flow with alias (the result is the same storage as one argument)"},
		{"checked_by that an extend does not say",
			entry + "calls: [{method: m, with: [recv], checked_by: cell}]\n- extend: a.F\n  add: {calls: [{method: n, with: [recv]}]}\n",
			`m.yaml: propagators[0].calls[1].checked_by: the rows of one function say the same (the first row says "cell")`},
		// the move that carries the result is a sanitizer's, so the propagator that has the calls has none
		{"a result that only a checked move carries",
			entry + "moves: [{from: arg0, to: result1, approximate: because}]\n  adds_check: [{label: checked.for_every_rule, at: result1}]\n  calls: [{function_at: arg1, return_to: result0}]\n",
			"m.yaml: propagators[0].calls[0]: ret needs with (what goes in comes out when the function is not known), or flows that say where the result comes from"},
	} {
		t.Run(c.name, func(t *testing.T) {
			if _, err := lower(t, userModel(c.rows), "m.yaml", Options{}); err == nil || err.Error() != c.want {
				t.Errorf("error %v, want %s", err, c.want)
			}
		})
	}
}

// A kind of refusal without a sentence would fail only when a user's file is refused for it.
func TestEveryRefusalKindHasASentence(t *testing.T) {
	for k := model.RefusalKind(1); k < model.NumRefusalKinds; k++ {
		if refusalTexts[k] == nil {
			t.Errorf("model.RefusalKind %d has no sentence", k)
		}
	}
}

// refusedSentences are the two ways that a refusal is said.
func refusedSentences(err error) (file, rule string) {
	var refused *model.Refusal
	if !errors.As(err, &refused) {
		return "", ""
	}
	return fileWords.sentence(refused), ruleWords.placed(refused)
}

// The facts whose check still answers a sentence are said without the place that package model puts before it.
func TestRefusedFactText(t *testing.T) {
	for facts, want := range map[string]string{
		"{function: a.F, runs: receiver, at: arg0}": "bundled.yaml:3: E-key-conflict: runs: receiver takes no at, format or methods; keep the keys that go together",
		"{function: a.F, role: controller_new}":     "bundled.yaml:3: E-key-conflict: role: controller_new needs sync_arg; keep the keys that go together",
	} {
		if got := loadText(t, bundledModel("facts: ["+facts+"]\nentries: []\n")); got != want {
			t.Errorf("%s: %q, want %q", facts, got, want)
		}
	}
}
