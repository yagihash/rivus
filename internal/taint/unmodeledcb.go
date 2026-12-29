package taint

import (
	"fmt"
	"slices"
	"sort"
	"strings"

	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/model"
	"github.com/yagihash/rivus/internal/sg"
)

// A function that has no body in the program and no model (a function of the standard library, or of a dependency
// that is not read) may call a function value that it is given and use what it returns. The default for such a
// call is that what goes in comes out (unmodeled_library_call), and a closure that is given to it carries nothing
// of what it captured into that: its captured values are applied where it is made, as if it were called, and what
// it returns is left out (applyMade says so). So `re.ReplaceAllStringFunc(s, func(string) string { return v })`
// has a result without v, with nothing said about it.
//
// For such a call the rows of calls that stand for it are made here, as for a package whose body is not read
// (bodyreplaced.go): each function value that is given, and that the program has a body for, is taken to be called,
// and what it returns is taken to reach the result of the call (assumed_call, the function named in the note).
// A function that has a model, or a body, is not affected: its rows, or its body, say what it does. The one exception is a
// member of the Dart SDK whose implementations that are read all have a body (mayRunSDKImpl): the SDK's own, which are not
// read, may be what runs, so the rows are made beside the bodies.

// noModelCallee reports whether the call may run code that has no body in the program and no model, that is a call
// that stays unmodeled: a function without a body (not a foreign function, reflection, a body that could not be read,
// or a package whose rows are declared to stand for its body: those say it their own way), a method of an interface
// that no implementation of the program is known for, or a member of the Dart SDK whose known implementations all have
// a body (the SDK's own are not among them).
func (e *Engine) noModelCallee(ci *sg.Instr) bool {
	if e.rules == nil || ci.Callee == nil || ci.Callee.FFI {
		return false
	}
	sym := ci.Callee.Symbol
	if sym == "" || builtinName(ci) != "" || e.rules.HasModel(sym) || len(e.rules.CallSources[sym]) > 0 {
		return false
	}
	if ci.StaticID == "" {
		if ci.Callee.Kind != ir.CalleeDynamic {
			return false
		}
		bare := func(id ir.FuncID) bool { return e.prog.ByID[string(id)] == nil }
		return len(ci.Candidates) == 0 || mayRunSDKImpl(ci) && !slices.ContainsFunc(ci.Candidates, bare)
	}
	if ci.Static != nil {
		return false
	}
	ids := []string{string(ci.StaticID)}
	if kind, _ := externalKind(ids, sym); kind != KindUnmodeledLibraryCall {
		return false
	}
	return e.skippedBody(ids, sym) == nil && e.replacedUnit(ci) == ""
}

// NoModelCalls tells what the analysis calls of what is given to a function with no body and no model, for a caller outside
// the analysis: the call graph has an edge to the functions that the analysis calls.
type NoModelCalls struct{ eng Engine }

// NewNoModelCalls answers for the functions of prog under the rules.
func NewNoModelCalls(prog *sg.Program, rules *model.Rules) *NoModelCalls {
	return &NoModelCalls{Engine{prog: prog, rules: rules}}
}

// Callees are the functions that the analysis takes the call to call: the function values it is given
// (noModelGiven). all is false when a function is given that is not told which one it is.
func (o *NoModelCalls) Callees(in *sg.Instr) (ids []ir.FuncID, all bool) {
	given, untold := o.eng.noModelGiven(in)
	for _, g := range given {
		for _, id := range g.ids {
			ids = append(ids, ir.FuncID(id))
		}
	}
	slices.Sort(ids)
	return slices.Compact(ids), !untold
}

// noModelFn is a function value given to a function that has no body and no model: the argument it is given at, and
// the functions it is.
type noModelFn struct {
	arg int
	ids []string
}

// noModelGiven are the function values that a call that noModelCallee reports is given. The analysis
// (noModelRows) and the call graph (NoModelCalls) both go by it. untold is true when the call also gives a function
// that is not told which one it is (a parameter, a field, more than a few, one with no body in the program).
func (e *Engine) noModelGiven(ci *sg.Instr) (given []noModelFn, untold bool) {
	if !e.noModelCallee(ci) {
		return nil, false
	}
	for i, a := range ci.CallArgs() {
		cs, ok := e.callbacksOf(a)
		if !ok {
			untold = untold || (!sg.IsNull(a) && isFuncOperand(e, a))
			continue // what goes in comes out already (the default of the call)
		}
		ids := make([]string, len(cs))
		for k, c := range cs {
			ids[k] = c.ID
		}
		sort.Strings(ids)
		given = append(given, noModelFn{i, ids})
	}
	return given, untold
}

// noModelRows are the rows of calls that stand for the function values given to a call that noModelCallee reports:
// each is called, and what it returns is the result (when the call has one). The rows name the function
// (callbackFuncs, callBindings and givenToModel read them); what the function is called with is not by position, see
// noModelCallbacks.
func (e *Engine) noModelRows(ci *sg.Instr) []callRowRef {
	given, _ := e.noModelGiven(ci)
	why := "has no body and no model (or no implementation is known)"
	if len(ci.Candidates) > 0 {
		why = "has no model and may run an implementation of the Dart SDK, which is not read"
	}
	var out []callRowRef
	for _, g := range given {
		i, ids := g.arg, g.ids
		row := model.CallRow{
			Fn: fmt.Sprintf("arg%d", i),
			Assumed: "assumed_call: " + ci.Callee.Symbol + " " + why + ", and is given the function " + strings.Join(ids, " or ") +
				" as its argument " + fmt.Sprint(i) + ": it is taken to be called by it, with what any of the other operands holds in any of its parameters",
		}
		if len(ci.Dsts) > 0 {
			row.Ret = "result"
			row.Assumed += ", and what it returns is taken to reach the result of the call"
		}
		out = append(out, callRowRef{&model.Propagator{Symbol: ci.Callee.Symbol, Calls: []model.CallRow{row}}, 0})
	}
	return out
}

// noModelCallbacks applies the function values given to a call that noModelCallee reports. What the library
// hands them is not known, so each of the other operands (the arguments, then the receiver) may reach every
// parameter (the union: each operand in turn is bound to all of the parameters; a number or a bool carries nothing
// into the body, as everywhere). The result of the function is the result of the call, when there is one.
func (s *state) noModelCallbacks(cc *callCtx) {
	ci := cc.in
	for _, r := range s.eng.noModelRows(ci) {
		row := r.row()
		sel, err := model.ParseSelector(row.Fn)
		if err != nil {
			continue
		}
		cs, ok := s.eng.callbacksOf(pick(cc.recv, cc.args, sel))
		if !ok {
			continue
		}
		var ops []*sg.Value
		for j, a := range cc.args {
			if j != sel.Index && a != nil {
				ops = append(ops, a)
			}
		}
		if cc.recv != nil {
			ops = append(ops, cc.recv)
		}
		if len(ops) == 0 {
			ops = []*sg.Value{{Kind: sg.KUndef}}
		}
		rd := &redirect{}
		if row.Ret != "" && len(cc.roots) > 0 {
			rd.ret = []Loc{{cc.roots[0], ""}}
		}
		notes := []*Uncertainty{s.newNote(ci, KindAssumedCall, row.Assumed, cc.sym)}
		if len(cs) > 1 {
			d := s.newNote(ci, KindDynamicDispatch, "the function given to "+cc.sym+" is one of several", cc.sym)
			for _, c := range cs {
				d.Candidates = append(d.Candidates, c.ID)
			}
			sort.Strings(d.Candidates)
			notes = append(notes, d)
		}
		for _, c := range cs {
			fn := s.eng.prog.ByID[c.ID]
			var bindings []*sg.Value
			if c.Make != nil {
				bindings = c.Make.Args
			}
			for _, o := range ops {
				args := make([]*sg.Value, len(fn.Params))
				first := 0
				if c.Env != nil {
					args[0], first = c.Env, 1 // a closure of Rust takes its environment first
				}
				for k := first; k < len(args); k++ {
					args[k] = o
				}
				// a call without a result is applied as the closure is where it is made: no throw, no result, and the write-back
				// of a variable that was read whole (`before := G; ...; G = before`, the cleanup of a mock) adds nothing
				x := &callCtx{in: ci, args: args, roots: cc.roots, sym: cc.sym, rd: rd, made: row.Ret == ""}
				s.applySummary(x, fn, bindings, notes, nil)
			}
		}
	}
}
