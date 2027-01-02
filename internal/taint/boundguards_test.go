package taint

import (
	"testing"

	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/sg"
	"github.com/yagihash/rivus/internal/testutil"
)

// A call of a function value read from a field, and of a method value that binds a field or a parameter, leaves out the
// candidates that the object or the argument of the caller cannot be, and only then.
func TestReceiverOfAFunctionValue(t *testing.T) {
	prog := loadIR(t, testutil.Testdata(), "./cases/heldfunc/...")
	rules := testutil.Rules(t)
	rules.Expand(prog.gossa, 0)
	res := prog.engine(prog.sites(rules), rules, DefaultOptions()).Run()
	checkReceivers(t, res, []string{
		"funcFieldC", "funcFieldConstructorC", "funcFieldPassedOnC",
		"funcFieldTwiceF", "funcFieldGlobalF", "funcFieldNamedF", "funcFieldNotToldF", "funcFieldNothingStoredF",
		"methodValueC", "methodValueMadeC", "methodValueDirectC", "methodValueRelayedC", "methodValueParamC", "methodValueKnownC",
		"methodValueTwiceF", "methodValueMadeTwiceF", "methodValueNotToldF", "methodValueMergedF",
	})
}

// A call of a function value read from a field is left out only on an answer that lists every function of the field,
// each a candidate of the call, and none the one of the guard.
func TestFieldGuardExcludesFunctions(t *testing.T) {
	obj := &sg.Value{Kind: sg.KResult}
	g := Guard{Params: []int{0}, disp: &dispatchSpec{fnID: "a.F", all: []string{"a.F", "a.G"}, field: "f"}}
	for _, c := range []struct {
		name   string
		values fieldValues
		want   bool // the flow can happen
	}{
		{"another function", fieldValues{funcs: []string{"a.G"}}, false},
		{"its function too", fieldValues{funcs: []string{"a.F", "a.G"}}, true},
		{"a function that the call does not list", fieldValues{funcs: []string{"a.Other"}}, true},
		{"a value told by its type only", fieldValues{funcs: []string{"a.G"}, types: []string{"a.Handler"}}, true},
		{"nothing stored", fieldValues{}, true},
	} {
		answers := &fieldAnswers{}
		answers.memo.Store(fieldQuestion{obj, "f"}, fieldAnswer{values: c.values})
		ci := &callInfo{argv: []*sg.Value{obj}, written: true, fields: answers, built: &builtTypes{}}
		if got := ci.feasible([]Guard{g}); got != c.want {
			t.Errorf("%s: feasible = %v, want %v", c.name, got, c.want)
		}
	}
}

// The guard of the call in a method value is decided only by what the method value of its own wrapper binds, and only
// for a call that passes what is written; it is carried to a parameter only for a call of the value that the parameter
// holds, and takes the room that the other guards leave.
func TestBoundGuard(t *testing.T) {
	const wrapper = "a.I.Put$bound"
	fn := &sg.Func{ID: wrapper, Params: []*sg.Value{{Kind: sg.KParam}}}
	spec := dispatchSpec{recv: "a.B", all: []string{"a.A", "a.B"}}
	made := &sg.Value{Kind: sg.KResult, Type: "a.A"}
	closure := func(of ir.FuncID) *sg.Value {
		return &sg.Value{Kind: sg.KResult, Instr: &sg.Instr{Op: ir.OpMakeClosure, IR: &sg.InstrInfo{Func: of}, Args: []*sg.Value{made}}}
	}

	captured, bound := spec, spec
	captured.captured, bound.boundBy = true, wrapper
	if !captured.spare() || !bound.spare() || spec.spare() {
		t.Error("the guards of a bound value, and no other, take the spare room")
	}
	if v, ok := bound.boundValue(closure(wrapper)); !ok || v != made {
		t.Error("the value that the wrapper binds is not read")
	}
	if _, ok := bound.boundValue(closure("a.main$1")); ok {
		t.Error("the value that another function captures is read as the bound one")
	}

	holder := &sg.Value{Kind: sg.KFreeVar}
	if !bindsReceiver(fn, holder) {
		t.Error("the bound value of a wrapper is not taken")
	}
	if bindsReceiver(&sg.Func{ID: "a.main$1"}, holder) {
		t.Error("a value that a closure captured is taken as a bound one")
	}

	param := &sg.Value{Kind: sg.KParam, Name: "w"}
	call := func(kind ir.CalleeKind, called *sg.Value) *callInfo {
		return &callInfo{instr: &sg.Instr{Callee: &ir.Callee{Kind: kind}, Args: []*sg.Value{called}}, argv: []*sg.Value{{Kind: sg.KUndef}, {Kind: sg.KResult}}}
	}
	g := Guard{Params: []int{1}, disp: &captured, fn: fn}
	if p, d, ok := call(ir.CalleeValue, param).liftedSpec(g); !ok || p != param || d.boundBy != wrapper || d.bound != 0 {
		t.Error("a call of the value of a parameter does not carry the guard to it")
	}
	if _, _, ok := call(ir.CalleeValue, &sg.Value{Kind: sg.KResult}).liftedSpec(g); ok {
		t.Error("the guard is carried to a value that is no parameter")
	}
	if _, _, ok := call(ir.CalleeStatic, param).liftedSpec(g); ok {
		t.Error("the first argument of a static call is taken for the called value")
	}
}

// A guard of a bound value is not decided by stand-ins for the arguments.
func TestBoundGuardOfStandIns(t *testing.T) {
	const wrapper = "a.I.Put$bound"
	made := &sg.Value{Kind: sg.KResult, Instr: &sg.Instr{Op: ir.OpAlloc}, Type: "a.A"}
	built := &builtTypes{}
	if built.of(made) != "a.A" {
		t.Fatal("the type of the value is not told")
	}
	closure := &sg.Value{Kind: sg.KResult, Instr: &sg.Instr{Op: ir.OpMakeClosure, IR: &sg.InstrInfo{Func: wrapper}, Args: []*sg.Value{made}}}
	for name, c := range map[string]struct {
		d   dispatchSpec
		arg *sg.Value
	}{
		"captured": {dispatchSpec{captured: true}, made},
		"bound":    {dispatchSpec{boundBy: wrapper}, closure},
	} {
		d := c.d
		d.recv, d.all = "a.B", []string{"a.A", "a.B"}
		for _, written := range []bool{true, false} {
			ci := &callInfo{fn: &sg.Func{ID: "a.f"}, argv: []*sg.Value{c.arg}, written: written, anyTyped: true, built: built}
			if got := ci.feasible([]Guard{{Params: []int{0}, disp: &d}}); got == written {
				t.Errorf("%s, written %v: feasible = %v", name, written, got)
			}
		}
	}
}

// testdata/ir/dart_heldfunc.jsonl is the IR that rivus-dart gives for testdata/dart/cases/heldfunc.
func TestReceiverOfAFunctionValueInDart(t *testing.T) {
	checkReceivers(t, runDartCase(t, "heldfunc"), []string{
		"funcFieldC", "funcFieldPassedOnC", "funcFieldTwiceF", "funcFieldByClosureF",
		"methodValueC", "methodValueMadeC", "methodValueDirectC", "methodValueRelayedC", "methodValueParamC",
		"methodValueTwiceF", "methodValueNotToldF",
	})
}
