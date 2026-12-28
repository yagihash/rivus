package graphdb

import (
	"slices"

	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/model"
	"github.com/yagihash/rivus/internal/sg"
	"github.com/yagihash/rivus/internal/taint"
)

// implicitOf gives what the call of a function without a body calls in its own code, and whether it may call more than that:
// what namedImplicit says, and for Dart also the function values that the analysis takes a function with no body and no
// model to call.
func implicitOf(rules *model.Rules, on *taint.OnCalls, dart bool, in *sg.Instr) (ids []ir.FuncID, unknown bool) {
	if in.Callee == nil || isStreamListen(in) {
		// listen registers the callback and does not call it: where it is called is the add of a sync controller (the flow layer gives
		// that call to the add), or the stream's own events, which no call of the project is. The registration is the reference that the
		// function value has (a ref: how it is given to listen), not an edge of a call.
		return nil, false
	}
	ids, unknown = namedImplicit(rules, on, dart, in)
	if !dart {
		return ids, unknown
	}
	given, all := on.NoModel(in)
	ids = slices.Clip(ids)
	for _, id := range given {
		if !slices.Contains(ids, id) {
			ids = append(ids, id)
		}
	}
	return ids, unknown || !all
}

// namedImplicit is what Callee.Implicit, the rows of the models and the tables of the languages name. For a Go function without a body that the extractor has no table entry for (internal/frontend/goir/stdcalls.go),
// a function value that is given to it may be called by it, and rivus does not know: the call is marked, so that the call graph
// does not leave it out in silence.
func namedImplicit(rules *model.Rules, on *taint.OnCalls, dart bool, in *sg.Instr) (ids []ir.FuncID, unknown bool) {
	c := in.Callee
	ids, unknown = c.Implicit, c.ImplicitUnknown
	if len(ids) > 0 || unknown {
		return ids, unknown
	}
	if dart {
		if ids, unknown, ok := dartImplicit(rules, on, in); ok {
			return ids, unknown
		}
	}
	if ids, unknown, ok := rustDefaultMethod(in); ok {
		return ids, unknown
	}
	if ids, unknown, ok := rustStdImplicit(rules, in); ok {
		return ids, unknown
	}
	if c.Kind == ir.CalleeValue && in.Pos.Line == 0 {
		return iteratorBody(in)
	}
	if c.Kind != ir.CalleeStatic || c.FFI || in.StaticID == "" || in.Static != nil || LangOf(string(in.StaticID)) != ir.LangGo {
		return nil, false
	}
	for _, a := range in.Args {
		if a != nil && a.Class == ir.ClassFunc {
			return nil, true
		}
	}
	return nil, false
}

// iteratorBody gives the body of a range-over-func loop that the call of the iterator (a call that the builder adds, with no place in the
// source) hands to an iterator of a dependency, or of the standard library (slices.Values): that code calls the body, as `yield`, in
// code that has no place in the project, so the call graph of the project holds no call of it. The call that hands it over is where the
// edge is. Without a candidate (the iterator is a function value that is not known: a parameter) the body is called by code that is not
// known: unknown is set, so that the call graph does not leave it out in silence.
func iteratorBody(in *sg.Instr) (out []ir.FuncID, unknown bool) {
	if len(in.CandidateFns) == 0 {
		return nil, true
	}
	for _, f := range in.CandidateFns {
		if !f.Dep {
			return nil, false
		}
	}
	for _, a := range in.Args[1:] {
		if a != nil && a.Kind == sg.KResult && a.Instr != nil && a.Instr.Op == ir.OpMakeClosure && a.Instr.IR != nil && a.Instr.IR.Func != "" {
			out = append(out, a.Instr.IR.Func)
		}
	}
	return out, false
}

// isStreamListen says that the call is Stream.listen of dart:async.
func isStreamListen(in *sg.Instr) bool {
	return in.Callee != nil && in.Callee.Symbol == "dart:async#Stream.listen"
}
