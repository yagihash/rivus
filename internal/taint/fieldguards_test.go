package taint

import (
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/sg"
	"github.com/yagihash/rivus/internal/sites"
	"github.com/yagihash/rivus/internal/testutil"
)

// receiversOf are the scenarios (the functions of the source of a finding) whose source reaches the method of the type
// name: scenario functions end in C (only A can run) or F (B can too).
func receiversOf(res *Result, name string) []string {
	var out []string
	for _, f := range res.Findings {
		if !strings.Contains(f.Sink.Func, name+".") && !strings.Contains(f.Sink.Func, name+").") {
			continue
		}
		fn := f.Source.Func
		out = append(out, fn[strings.LastIndexAny(fn, ".#")+1:])
	}
	slices.Sort(out)
	return slices.Compact(out)
}

// checkReceivers checks that every scenario of all reaches A or B, and that the ones that reach B are those that end
// in F.
func checkReceivers(t *testing.T, res *Result, all []string) {
	t.Helper()
	var wantB []string
	for _, n := range all {
		if strings.HasSuffix(n, "F") {
			wantB = append(wantB, n)
		}
	}
	slices.Sort(wantB)
	scenarios := func(names []string) []string {
		return slices.DeleteFunc(names, func(n string) bool { return !slices.Contains(all, n) })
	}
	gotB := scenarios(append(receiversOf(res, "B"), receiversOf(res, "B2")...))
	slices.Sort(gotB)
	if got := slices.Compact(gotB); !slices.Equal(got, wantB) {
		t.Errorf("reach B: %v, want %v", got, wantB)
	}
	reached := scenarios(append(append(receiversOf(res, "A"), receiversOf(res, "A2")...), append(receiversOf(res, "B"), receiversOf(res, "B2")...)...))
	slices.Sort(reached)
	want := slices.Sorted(slices.Values(all))
	if got := slices.Compact(reached); !slices.Equal(got, want) {
		t.Errorf("reach A or B: %v, want %v", got, want)
	}
}

func TestReceiverReadFromAField(t *testing.T) {
	prog := loadIR(t, testutil.Testdata(), "./cases/heldrecv/...")
	rules := testutil.Rules(t)
	rules.Expand(prog.gossa, 0)
	res := prog.engine(prog.sites(rules), rules, DefaultOptions()).Run()
	checkReceivers(t, res, []string{
		"literalC", "constructorC", "setterC", "otherFieldC", "passedOnC", "holderImplementsC",
		"writtenTwiceF", "writtenByCalleeF", "writtenByClosureF", "writtenThroughCopyF", "keptGlobalF",
		"mergedF", "typeNotToldF", "nothingStoredF",
	})
}

// A field guard leaves a candidate out only on an answer that names a type for every value of the field, for a call that
// passes the object itself.
func TestFieldGuardExcludes(t *testing.T) {
	obj := &sg.Value{Kind: sg.KResult}
	d := &dispatchSpec{recv: "a.A", all: []string{"a.A", "a.B", "a.C"}, field: "out"}
	g := Guard{Params: []int{0}, disp: d}
	for _, c := range []struct {
		name    string
		answer  fieldAnswer
		written bool
		want    bool // the flow can happen
	}{
		{"another type", fieldAnswer{values: fieldValues{types: []string{"a.B"}}}, true, false},
		{"two other types", fieldAnswer{values: fieldValues{types: []string{"a.B", "a.C"}}}, true, false},
		{"its type too", fieldAnswer{values: fieldValues{types: []string{"a.A", "a.B"}}}, true, true},
		{"a type that is no candidate", fieldAnswer{values: fieldValues{types: []string{"a.Other"}}}, true, true},
		{"nothing stored", fieldAnswer{}, true, true},
		{"untraced", fieldAnswer{values: fieldValues{types: []string{"a.B"}}, why: "x"}, true, true},
		{"stand-ins for the arguments", fieldAnswer{values: fieldValues{types: []string{"a.B"}}}, false, true},
	} {
		answers := &fieldAnswers{}
		answers.memo.Store(fieldQuestion{obj, "out"}, c.answer)
		ci := &callInfo{argv: []*sg.Value{obj}, written: c.written, fields: answers, built: &builtTypes{}}
		if got := ci.feasible([]Guard{g}); got != c.want {
			t.Errorf("%s: feasible = %v, want %v", c.name, got, c.want)
		}
	}
}

// The guards of a field take the room that the others leave: none of the others is pushed out by them, and their loss
// is not told as a loss of conditions.
func TestFieldGuardsPushNoOtherGuardOut(t *testing.T) {
	guard := func(cond string, disp *dispatchSpec, call *GuardCall) Guard {
		return Guard{Cond: cond, Func: cond, disp: disp, Call: call}
	}
	held := &dispatchSpec{recv: "a.A", field: "out"}
	param := &dispatchSpec{recv: "a.A"}
	names := func(gs []Guard) []string {
		var out []string
		for _, g := range gs {
			out = append(out, g.Cond)
		}
		slices.Sort(out)
		return out
	}
	for _, c := range []struct {
		name     string
		in       []Guard
		want     []string
		overflow bool
	}{
		{"four branches and a field", []Guard{guard("a-field", held, nil), guard("b1", nil, nil), guard("b2", nil, nil), guard("b3", nil, nil), guard("b4", nil, nil)},
			[]string{"b1", "b2", "b3", "b4"}, false},
		{"four of calls and a field", []Guard{guard("a-field", held, nil), guard("p1", param, nil), guard("p2", param, nil), guard("p3", param, nil), guard("p4", param, nil)},
			[]string{"p1", "p2", "p3", "p4"}, false},
		{"room for one, first the one still open", []Guard{guard("a-given", held, &GuardCall{}), guard("c-open", held, nil), guard("b1", nil, nil), guard("b2", nil, nil), guard("b3", nil, nil)},
			[]string{"b1", "b2", "b3", "c-open"}, false},
		{"too many others", []Guard{guard("a-field", held, nil), guard("b1", nil, nil), guard("p1", param, nil), guard("p2", param, nil), guard("p3", param, nil), guard("p4", param, nil)},
			[]string{"p1", "p2", "p3", "p4"}, true},
	} {
		in := slices.Clone(c.in)
		got, over := capGuards(false, c.in)
		if !slices.Equal(names(got), c.want) || over != c.overflow {
			t.Errorf("%s: %v %v, want %v %v", c.name, names(got), over, c.want, c.overflow)
		}
		if !slices.EqualFunc(in, c.in, sameGuard) {
			t.Errorf("%s: the list of the caller was changed", c.name)
		}
	}
}

// A guard of a field and one of the parameter itself are two conditions, with no position once lifted.
func TestFieldGuardIsAnotherCondition(t *testing.T) {
	a := Guard{Func: "f", Params: []int{0}, disp: &dispatchSpec{recv: "a.A"}}
	b := Guard{Func: "f", Params: []int{0}, disp: &dispatchSpec{recv: "a.A", field: "out"}}
	if a.computeKey() == b.computeKey() {
		t.Errorf("one key for both: %s", a.computeKey())
	}
}

// Rust's objects are not walked: no guard is made for a field there.
func TestReceiverParam(t *testing.T) {
	param := &sg.Value{Kind: sg.KParam}
	load := &sg.Value{Kind: sg.KResult, Instr: &sg.Instr{Op: ir.OpFieldLoad, Args: []*sg.Value{param}, IR: &sg.InstrInfo{Field: "out"}}}
	deeper := &sg.Value{Kind: sg.KResult, Instr: &sg.Instr{Op: ir.OpFieldLoad, Args: []*sg.Value{load}, IR: &sg.InstrInfo{Field: "in"}}}
	call := &sg.Value{Kind: sg.KResult, Instr: &sg.Instr{Op: ir.OpCall, Args: []*sg.Value{param}, IR: &sg.InstrInfo{}}}
	goFn, rustFn := &sg.Func{ID: "example.com/a.f"}, &sg.Func{ID: "a::f"}
	for _, c := range []struct {
		name  string
		fn    *sg.Func
		recv  *sg.Value
		field string
		ok    bool
	}{
		{"the parameter", goFn, param, "", true},
		{"a field of it", goFn, load, "out", true},
		{"a field of a field", goFn, deeper, "", false},
		{"what a call of it returns", goFn, call, "", false},
		{"a field in Rust", rustFn, load, "", false},
	} {
		got, field, ok := receiverParam(c.fn, c.recv)
		if ok != c.ok || field != c.field || ok && got != param {
			t.Errorf("%s: %v %q %v", c.name, got, field, ok)
		}
	}
}

// testdata/ir/dart_heldrecv.jsonl is the IR that rivus-dart gives for testdata/dart/cases/heldrecv.
func TestReceiverReadFromAFieldInDart(t *testing.T) {
	checkReceivers(t, runDartCase(t, "heldrecv"), []string{
		"literalC", "factoryC", "setterC", "passedOnC",
		"writtenTwiceF", "writtenByCalleeF", "writtenByCascadeF", "writtenThroughListF", "writtenThroughDynamicF", "writtenByHeirF",
	})
}

// runDartCase analyses testdata/ir/dart_<name>.jsonl with the rules of testdata/dart/cases/<name>.
func runDartCase(t *testing.T, name string) *Result {
	t.Helper()
	dir := "../../testdata/dart/cases/" + name
	f, err := os.Open("../../testdata/ir/dart_" + name + ".jsonl")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	prog, err := ir.Read(f)
	if err != nil {
		t.Fatal(err)
	}
	g, err := sg.Build(ir.MemSource(prog))
	if err != nil {
		t.Fatal(err)
	}
	rules := testutil.Layered(t, nil, dir+"/rules.yaml", dir+"/rules.rules.yaml")
	return New(g, ir.NewStreamTexts(prog), sites.Enumerate(ir.MemSource(prog), ir.NewStreamTexts(prog), rules), rules, DefaultOptions()).Run()
}
