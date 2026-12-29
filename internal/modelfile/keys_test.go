package modelfile

import (
	"reflect"
	"strings"
	"testing"

	"github.com/yagihash/rivus/internal/model"
)

func loadModel(t *testing.T, text string) *Model {
	t.Helper()
	set, err := Load([]File{{Name: "bundled.yaml", Data: []byte(head + text), Bundled: true}})
	if err != nil {
		t.Fatalf("%s: %v", text, err)
	}
	return set.Models[0]
}

// Each key of a flow and of a call is read into what the analysis of today calls by another or the same name.
func TestFlowAndCallKeys(t *testing.T) {
	for _, c := range []struct {
		row   string
		flows []model.Flow
		calls []model.CallRow
	}{
		{row: "moves: [{from: arg0, to: result0, alias: true}]", flows: []model.Flow{{From: "arg0", To: "result0", Alias: true}}},
		{row: "moves: [{from: arg0, to: result0, keep_shape: true, through_pointer: true}]", flows: []model.Flow{{From: "arg0", To: "result0", KeepShape: true, ThroughPointer: true}}},
		{row: "moves: [{from: arg0, to: arg1, into_held: true}]", flows: []model.Flow{{From: "arg0", To: "arg1", IntoHeld: true}}},
		{row: "moves: [{from: arg0, to: result0, same_shape: true}]", flows: []model.Flow{{From: "arg0", To: "result0", SameShape: true}}},
		{row: "moves: [{from: arg0, to: arg1, same_shape_if_target: true}]", flows: []model.Flow{{From: "arg0", To: "arg1", SameShapeIfTarget: true}}},
		{row: "moves: [{from: arg0, to: result0, bare: true}]", flows: []model.Flow{{From: "arg0", To: "result0", Bare: true}}},
		{row: "moves: [{from: arg0, to: arg1, channel: true}]", flows: []model.Flow{{From: "arg0", To: "arg1", Channel: true}}},
		{row: "moves: [{from: args, to: result0, error_operands: bare}]", flows: []model.Flow{{From: "args", To: "result0", ErrorOperands: "bare"}}},
		{row: "moves: [{from: arg0, to: result0, approximate: because}]", flows: []model.Flow{{From: "arg0", To: "result0", Approximate: "because"}}},
		{row: "calls: [{function_at: arg0, with: [arg1], return_to: result0}]", calls: []model.CallRow{{Fn: "arg0", With: model.WithList{"arg1"}, Ret: "result0"}}},
		{row: `calls: [{function_at: arg0, with: [{param: 1, from: "recv[]"}, {param: 0, from: none}], params: 2}]`, calls: []model.CallRow{{Fn: "arg0", With: model.WithList{"", "recv[]"}, Params: ptr(2)}}},
		{row: "calls: [{function_at: arg0, with: [{param: 0, from: arg2}, {param: 0x1, from: arg1}]}]", calls: []model.CallRow{{Fn: "arg0", With: model.WithList{"arg2", "arg1"}}}},
		{row: "calls: [{function_at: recv, with: [arg0]}]", calls: []model.CallRow{{Fn: "recv", With: model.WithList{"arg0"}}}},
		{row: "calls: [{function_at: arg0, mode: defer}]", calls: []model.CallRow{{Fn: "arg0", Mode: "defer"}}},
		{row: "calls: [{method: write_str, with: [recv, arg0], checked_by: cell}]", calls: []model.CallRow{{Method: "write_str", With: model.WithList{"recv", "arg0"}, CheckedBy: "cell"}}},
		{row: `moves: [{from: arg0, to: result}]
  calls: [{function_at: arg1, return_to: "recv[]"}]`, flows: []model.Flow{{From: "arg0", To: "result"}}, calls: []model.CallRow{{Fn: "arg1", Ret: "recv[]"}}},
	} {
		row := loadModel(t, "entries:\n- function: a.F\n  "+c.row+"\n").Entries[0].(*FunctionRow)
		var flows []model.Flow
		for _, f := range row.Moves.Flows {
			flows = append(flows, f.row())
		}
		var calls []model.CallRow
		for _, x := range row.Calls {
			calls = append(calls, x.row())
		}
		if !reflect.DeepEqual(flows, c.flows) || !reflect.DeepEqual(calls, c.calls) {
			t.Errorf("%s: got %+v %+v, want %+v %+v", c.row, flows, calls, c.flows, c.calls)
		}
	}
	row := loadModel(t, "entries:\n- function: a.F\n  numeric_moves: [{from: args, to: result0, approximate: because}]\n").Entries[0].(*FunctionRow)
	if n := row.NumericMoves; len(n) != 1 || n[0].From.Text != "args" || n[0].To.Text != "result0" || n[0].Approximate != "because" {
		t.Errorf("numeric_moves: %+v", n)
	}
}

func ptr(i int) *int { return &i }

func TestFlowAndCallKeyErrors(t *testing.T) {
	for _, c := range []struct {
		row  string
		want Code
		says string
	}{
		{"moves: [{from: arg0, to: result0, alias: yes-please}]", CodeValue, ""},
		{"moves: [{from: arg0, to: result0, keep_shape: 1}]", CodeValue, ""},
		{"moves: [{from: arg0, to: result0, context_dependent: x}]", CodeUnknownField, ""},
		{"moves: [{from: arg0, to: result0, error_operands: all}]", CodeValue, ""},
		{"moves: [{from: arg0, to: result0, error_operands: bare}]", CodeKeyConflict, "from args"},
		{"moves: [{from: arg0, to: result0, approximate: ''}]", CodeValue, ""},
		{"moves: [{from: arg0, to: arg1, alias: true}]", CodeKeyConflict, "to: result"},
		{"moves: [{from: arg0, to: result0, alias: true}, {from: arg1, to: result0, alias: true}]", CodeKeyConflict, "at most one"},
		{"moves: [{from: arg0, to: result0, same_shape: true, keep_shape: true}]", CodeKeyConflict, "same_shape"},
		{"moves: [{from: arg0, to: result0, same_shape_if_target: true}]", CodeKeyConflict, "same_shape_if_target"},
		{"moves: [{from: arg0, to: result0, bare: true, channel: true}]", CodeKeyConflict, "bare"},
		{`moves: [{from: arg0, to: result0, into_held: true}]`, CodeKeyConflict, "into_held"},
		{`moves: [{from: arg0, to: args, into_held: true}]`, CodeKeyConflict, "into_held"},
		{`moves: [{from: arg0, to: recv, into_held: true}]`, CodeKeyConflict, "into_held"},
		{`moves: [{from: arg0, to: "arg1[]", into_held: true}]`, CodeKeyConflict, "into_held"},
		{`moves: [{from: arg0, to: arg1.content, into_held: true}]`, CodeKeyConflict, "into_held"},
		{`moves: [{from: arg0, to: arg1.value, into_held: true}]`, CodeKeyConflict, "into_held"},
		{`moves: [{from: arg0, to: arg1.Name, into_held: true}]`, CodeKeyConflict, "into_held"},
		{`moves: [{from: arg0, to: arg1, into_held: true, keep_shape: true}]`, CodeKeyConflict, "into_held"},
		{`moves: [{from: arg0, to: arg1, into_held: true, same_shape: true}]`, CodeKeyConflict, "into_held"},
		{`moves: [{from: arg0, to: arg1, into_held: true, same_shape_if_target: true}]`, CodeKeyConflict, "into_held"},
		{`moves: [{from: arg0, to: arg1, into_held: true, channel: true}]`, CodeKeyConflict, "into_held"},
		{`moves: [{from: arg0, to: arg1, into_held: true, alias: true}]`, CodeKeyConflict, "into_held"},
		{"numeric_moves: [{from: arg0, to: arg1, into_held: true}]", CodeUnknownField, ""},
		{"numeric_moves: []", CodeEmptyList, ""},
		{"numeric_moves: [{from: arg0}]", CodeMissingField, ""},
		{"numeric_moves: [{from: arg0, to: result0, alias: true}]", CodeUnknownField, ""},
		{"calls: []", CodeEmptyList, ""},
		{"calls: [{}]", CodeKeyConflict, "exactly one of function_at"},
		{"calls: [{function_at: arg0, method: write}]", CodeKeyConflict, "exactly one of function_at"},
		{"calls: [{function_at: recv.Handler}]", CodePositionUnimplemented, ""},
		{"calls: [{function_at: 'recv[]'}]", CodePosition, "recv or argN"},
		{"calls: [{function_at: result}]", CodePosition, "recv or argN"},
		{"calls: [{function_at: args}]", CodePosition, "recv or argN"},
		{"callbacks: [{function_at: recv, value_from: [{label: http.request, at: arg0}]}]", CodePosition, "argN"},
		{"calls: [{fn: arg0}]", CodeUnknownField, ""},
		{"calls: [{method: 'a b'}]", CodeValue, ""},
		{"calls: [{method: write, return_to: result0, with: [arg0]}]", CodeKeyConflict, "return_to and mode"},
		{"calls: [{method: write, with: ['arg0[]']}]", CodeKeyConflict, "not a cell"},
		{"calls: [{function_at: arg0, with: [result0]}]", CodePosition, ""},
		{"calls: [{function_at: arg0, with: ['arg1.Name']}]", CodePosition, ""},
		{"calls: [{function_at: arg0, with: arg1}]", CodeValue, ""},
		{"calls: [{function_at: arg0, with: [{param: 0}]}]", CodeValue, ""},
		{"calls: [{function_at: arg0, with: [{param: 0, from: arg1}, {param: 0, from: arg2}]}]", CodeValue, ""},
		{"calls: [{function_at: arg0, params: -1}]", CodeValue, ""},
		{"calls: [{function_at: arg0, params: two}]", CodeValue, ""},
		{"calls: [{function_at: arg0, mode: later}]", CodeValue, ""},
		{"calls: [{function_at: arg0, checked_by: harness}]", CodeValue, ""},
		{"calls: [{function_at: arg0, checked_by: cell}, {function_at: arg1}]", CodeKeyConflict, "say the same"},
		{"calls: [{function_at: arg0, return_to: result0}]", CodeKeyConflict, "return_to needs with (what goes in comes out when the function is not known), or moves that say"},
		{"calls: [{function_at: arg0, with: [arg1], return_to: named.x}]", CodePositionUnimplemented, ""},
		{"calls: [{function_at: arg0, with: [arg1], return_to: args}]", CodePosition, ""},
	} {
		got := loadText(t, bundledModel("entries:\n- function: a.F\n  "+c.row+"\n"))
		if !strings.Contains(got, string(c.want)) || !strings.Contains(got, c.says) || strings.Count(got, "E-") != 1 {
			t.Errorf("%s: got %q, want one %s that says %q", c.row, got, c.want, c.says)
		}
	}
}

// into_held says where a write goes, which only the analysis of Go follows: in a file of another language it is
// refused at its line, not read and dropped.
func TestIntoHeldIsForGo(t *testing.T) {
	for _, lang := range []string{"dart", "rust"} {
		file := "model: t/a\nlanguage: " + lang + "\nentries:\n- function: a.F\n  moves: [{from: arg0, to: arg1, into_held: true}]\n"
		got := loadText(t, codeCase{"bundled.yaml", file})
		if !strings.Contains(got, string(CodeKeyConflict)) || !strings.Contains(got, `"into_held" is for Go only`) {
			t.Errorf("%s: got %q", lang, got)
		}
	}
}

func TestFunctionFacts(t *testing.T) {
	m := loadModel(t, `facts:
  - {function: a.F, runs: operands, at: arg1, format: arg0}
  - {function: a.F, operand_methods_to: result}
  - {function: a.G, role: controller_new, sync_arg: sync, order_args: [onListen]}
  - {function: a.H, reads_config: true}
  - {global: os.Stderr, holds: nothing}
entries: []
`)
	want := []Fact{
		&RunsFact{Line: 4, RunsRow: model.RunsRow{Symbol: "a.F", Runs: "operands", At: "arg1", Format: "arg0"}},
		&FunctionFact{Line: 5, Function: "a.F", OperandMethodsTo: Position{Text: "result", Base: BaseResult, Index: -1}},
		&RoleFact{Line: 6, RoleRow: model.RoleRow{Symbol: "a.G", Role: "controller_new", SyncArg: "sync", OrderArgs: []string{"onListen"}}},
		&ConfigReadFact{Line: 7, Function: "a.H"},
		&GlobalFact{Line: 8, Global: "os.Stderr", Holds: "nothing"},
	}
	if !reflect.DeepEqual(m.Facts, want) {
		for _, f := range m.Facts {
			t.Errorf("got %+v", f)
		}
	}
	for _, c := range []struct {
		facts string
		want  Code
		says  string
	}{
		{"{function: a.F, runs: sometimes}", CodeValue, ""},
		{"{function: a.F, runs: operands}", CodeKeyConflict, "want argN"},
		{"{function: a.F, runs: chain, at: arg0}", CodeKeyConflict, "needs methods"},
		{"{function: a.F, runs: receiver, at: arg0}", CodeKeyConflict, "takes no at"},
		{"{function: a.F, runs: operands, at: recv}", CodePosition, ""},
		{"{function: a.F, runs: type_impl}", CodeKeyConflict, "needs trait"},
		{"{function: a.F, runs: receiver}, {function: a.F, runs: receiver}", CodeDuplicateRow, ""},
		{"{function: a.F, runs: receiver, role: controller_add}", CodeKeyConflict, "runs and role"},
		{"{function: a.F, role: listener}", CodeValue, ""},
		{"{function: a.F, role: controller_new}", CodeKeyConflict, "sync_arg"},
		{"{function: a.F, role: controller_add, sync_arg: sync}", CodeKeyConflict, "no sync_arg"},
		{"{function: a.F, reads_config: false}", CodeValue, ""},
		{"{function: a.F, reads_config: true, holds: nothing}", CodeUnknownField, ""},
		{"{function: 'a.com/x/v*.F', reads_config: true}", "", ""},
		{"{function: 'a.com/v*x.F', reads_config: true}", CodeValue, ""},
		{"{global: a.V}", CodeMissingField, ""},
		{"{global: a.V, holds: some}", CodeValue, ""},
		{"{global: a.V, holds: nothing}, {global: a.V, holds: everything}", CodeDuplicateRow, ""},
		{"{type: a.T, keeps_writes: true, holds_writes_as_content: true}", CodeKeyConflict, ""},
		{"{type: a.T, holds_writes_as_content: false}", CodeValue, ""},
	} {
		got := loadText(t, bundledModel("facts: ["+c.facts+"]\nentries: []\n"))
		if (c.want == "") != (got == "") || !strings.Contains(got, string(c.want)) || !strings.Contains(got, c.says) {
			t.Errorf("%s: got %q, want %q that says %q", c.facts, got, c.want, c.says)
		}
	}
}

// used_as names the parts of a value, a named argument and the arguments of a variadic one with positions.
func TestUsedAsPartsNamedAndVariadic(t *testing.T) {
	for _, at := range []string{"arg1.configuration.query", "recv.SQL", "arg0[].SQL", "named.query", "varargs", "vararg1", "args"} {
		row := loadModel(t, "entries:\n- function: a.F\n  used_as: [{label: sql.statement, at: \""+at+"\"}]\n").Entries[0].(*FunctionRow)
		if len(row.UsedAs) != 1 || row.UsedAs[0].At.Text != at {
			t.Errorf("%s: %+v", at, row.UsedAs)
		}
	}
}

// An item that an extend repeats is told as redundant wherever it is written.
func TestRedundantFlowsAndCalls(t *testing.T) {
	items := "moves: [{from: arg0, to: result0}]\n  numeric_moves: [{from: arg0, to: result0}]\n  calls: [{function_at: arg1}]\n"
	set, err := Load(codeCase{
		"a.yaml", head + "entries:\n- function: a.F\n  " + items,
		"b.yaml", "model: a/more\nlanguage: go\nentries:\n- extend: a.F\n  add:\n    " + strings.ReplaceAll(items, "\n  ", "\n    "),
	}.files())
	if err != nil {
		t.Fatal(err)
	}
	l, err := set.Layer(Options{})
	if err != nil {
		t.Fatal(err)
	}
	if len(l.Redundant) != 3 {
		t.Errorf("redundant: %+v", l.Redundant)
	}
}
