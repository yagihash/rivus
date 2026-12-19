package taint

// Function values that are held in a cell. A function that the code of the project makes
// (make_closure, a function used as a value) puts one Real element of the label funcLabel, whose origin is
// "fn:<ID of the function>", in the cell of the value. The element is carried as the data is: by copies, φ,
// fields, containers, globals, the results and the arguments of calls. At a call of a function value that
// nothing else gave a candidate, the elements that the cell of the called value holds are the functions it may
// be, and the summary of each is applied (applyFuncCells).
//
// An element of this label is not taint: its origin is no source site, so it is never a finding (buildFinding), and
// the statistics of the summaries count it apart. Only Dart is carried (the call graph of Go resolves the calls,
// and the closures of Rust are narrowed by valuecalls), and only what the code of the project makes
//
// The cell is told by its root: the objects that two allocations make are two roots, and the functions stored in
// one are not read through the other. What the cell does not tell apart (the instances that one allocation makes,
// the keys of a container) is over-approximated, and the call says so (unresolved_callee).

import (
	"sort"
	"strings"
	"sync"

	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/sg"
)

const (
	funcLabel  = "FUNC"
	funcOrigin = "fn:"
)

var funcLabelID = intern(funcLabel)

// isFuncElem says whether the element is a function value (funcLabel), not taint.
func isFuncElem(e Elem) bool {
	return e.Kind == Real && e.label == funcLabelID
}

// funcCellsOn says whether the function values made in this function are carried.
func (s *state) funcCellsOn() bool {
	return !s.fn.Dep && ir.LangOf(ir.FuncID(s.fn.ID)) == ir.LangDart
}

// seedFunc puts the function the value stands for in the cell.
func (s *state) seedFunc(l Loc, id string, pos ir.Pos, what string) {
	s.add(l, RealElem(funcLabel, funcOrigin+id), s.origin(pos, what))
}

// funcCellCall says whether the call is one that the cell of the called value may give candidates: a call of a
// function value that nothing else resolved (the candidates of valuecalls and of the extractor come first, and a
// limit of rivus' own that left functions out keeps its uncertainty).
func (s *state) funcCellCall(ci *sg.Instr) bool {
	c := ci.Callee
	if c == nil || c.Kind != ir.CalleeValue || len(ci.Args) == 0 || !s.funcCellsOn() {
		return false
	}
	return ci.Static == nil && len(c.ValueCands) == 0 && len(c.Candidates) == 0 &&
		(c.ValueLimit == "" || c.ValueLimit == ir.ValueCallerDepthLimit)
}

// funcCellCands are the functions that the cell of the called value holds (sorted).
func (s *state) funcCellCands(ci *sg.Instr) []string {
	set := map[string]bool{}
	for _, f := range s.flatten(s.locs(ci.Args[0])) {
		if f.E.Kind == Real && f.E.label == funcLabelID {
			id := strings.TrimPrefix(f.E.Origin(), funcOrigin)
			if fn := s.eng.prog.ByID[id]; fn != nil && len(fn.Params) < len(ci.Args)-1 {
				// a function cannot be called with more arguments than it has parameters (optional and named ones count): a
				// function of another type that the cell holds, because it does not tell the values that flow through it apart
				continue
			}
			set[id] = true
		}
	}
	if len(set) == 0 {
		return nil
	}
	out := make([]string, 0, len(set))
	for id := range set {
		out = append(out, id)
	}
	sort.Strings(out)
	return out
}

// closureBindings are the values that the closure of fn captured, when it is made in this function.
func (s *state) closureBindings(fn *sg.Func) []*sg.Value {
	if s.closureMk == nil {
		s.closureMk = map[string]*sg.Instr{}
		for _, b := range s.fn.Blocks {
			for _, in := range b.Instrs {
				if in.Op == ir.OpMakeClosure && in.IR != nil && in.IR.Func != "" {
					s.closureMk[string(in.IR.Func)] = in
				}
			}
		}
	}
	if mk := s.closureMk[fn.ID]; mk != nil && len(mk.Args) == len(fn.FreeVars) {
		return mk.Args
	}
	return nil
}

// applyFuncCells applies the summary of each function that the cell of the called value holds, besides what the call
// does without them: the call stays one that nothing resolved (the value may be a function that is not in the cell).
// More than ir.ValueEnumerateMost functions are all followed too (the result does not depend on the order of the iteration), and the call says so.
func (s *state) applyFuncCells(cc *callCtx) {
	ci := cc.in
	if !s.funcCellCall(ci) {
		return
	}
	s.noteFuncParams(ci.Args[0])
	ids := s.funcCellCands(ci)
	if len(ids) == 0 {
		return
	}
	cc.cellCands = true
	if len(ids) > ir.ValueEnumerateMost {
		// A flow that was added while the cell held fewer cannot be taken back, so the result would depend on the order of
		// the iteration if the cell were folded: every function of the cell is followed (the same whatever the order), and
		// the call says that there are more than rivus keeps for a call (condition ii)
		s.newNote(ci, KindDepthLimit, "candidate_limit: the cell of the function value holds "+itoa(len(ids))+" functions, more than the "+itoa(ir.ValueEnumerateMost)+" that rivus keeps for a call; all of them are followed here, because a flow added while the cell held fewer cannot be taken back (rivus' limit, not the code's)", "")
	}
	if s.spec == nil {
		s.eng.noteCellCands(ci, ids)
	} else {
		// The call graph keeps what the general analysis of the function found: the analysis with function values given (funcspec.go)
		// reads cells that do not tell the instances apart more widely, and its candidates would be edges that no call has.
		// They are kept apart, and the call says that it has more.
		s.eng.noteSpecCands(ci, s.specPassed(ids))
	}
	n := s.newNote(ci, KindUnresolvedCallee, "func_cells: the functions that were put in the cell this value is read from are followed ("+itoa(len(ids))+
		"); the cell does not tell apart the instances that one allocation makes or the keys of a container, so a function that this call does not call may be among them, and the value may be a function that was not put in the cell", "")
	n.Candidates = ids
	notes := []*Uncertainty{n}
	rules := s.eng.rules
	for _, id := range ids {
		fn := s.eng.prog.ByID[id]
		vc := ir.ValueCand{ID: ir.FuncID(id), Symbol: id, Param: -1, Recv: strings.HasPrefix(id, "(")}
		if fn != nil {
			vc.Symbol, vc.Recv = fn.Symbol, fn.Recv
		}
		cx := s.valueCtx(cc, vc)
		if cx.sym != "" && rules.HasModel(cx.sym) {
			s.applyModel(cx)
			continue
		}
		if fn == nil {
			continue // no body: the call keeps what it does for a function that is not known
		}
		s.applySummary(cx, fn, s.closureBindings(fn), notes, nil)
	}
}

// funcRefs are, for the instructions of the Dart functions of the project that name a function (a closure that is
// made, a function used as a value), that function: the call that reads the function values of a cell needs its
// summary, and the function that makes the value is analysed after it (as for a closure that escapes).
func funcRefs(fns []*sg.Func) map[*sg.Instr][]*sg.Func {
	out := map[*sg.Instr][]*sg.Func{}
	for _, fn := range fns {
		if fn.Dep || ir.LangOf(ir.FuncID(fn.ID)) != ir.LangDart {
			continue
		}
		for _, b := range fn.Blocks {
			for _, in := range b.Instrs {
				if in.Op == ir.OpMakeClosure && in.IR != nil && in.IR.Func != "" {
					if f := fn.Prog.ByID[string(in.IR.Func)]; f != nil && f != fn {
						out[in] = append(out[in], f)
					}
				}
				for _, a := range in.Args {
					if a != nil && a.Kind == sg.KFunc && a.Fn != nil && a.Fn != fn && ir.LangOf(ir.FuncID(a.Fn.ID)) == ir.LangDart {
						out[in] = append(out[in], a.Fn)
					}
				}
			}
		}
	}
	return out
}

type cellCands struct {
	mu  sync.Mutex
	ids map[string]bool
}

// noteCellCands records the functions that a call read from a cell, in any of the rounds and for any caller.
func (e *Engine) noteCellCands(ci *sg.Instr, ids []string) {
	v, _ := e.cellCalls.LoadOrStore(ci, &cellCands{ids: map[string]bool{}})
	c := v.(*cellCands)
	c.mu.Lock()
	for _, id := range ids {
		c.ids[id] = true
	}
	c.mu.Unlock()
}

// noteSpecCands records the functions that a call read from a cell in an analysis with function values given.
func (e *Engine) noteSpecCands(ci *sg.Instr, ids []string) {
	v, _ := e.specCalls.LoadOrStore(ci, &cellCands{ids: map[string]bool{}})
	c := v.(*cellCands)
	c.mu.Lock()
	for _, id := range ids {
		c.ids[id] = true
	}
	c.mu.Unlock()
}

// FuncSpecOnlyCalls are the calls of function values that an analysis with function values given (funcspec.go) found a
// function for that the graph does not have as a candidate of the call (FuncCellCandidates, or what the call names): the
// analysis follows a function there that the edges of the call do not show, and the graph says it on the call
// (Callee.ImplicitUnknown: "there may be more"), after Run. general is the result of FuncCellCandidates (the caller
// has it already). The value is the functions it found that the call does not have (sorted).
func (e *Engine) FuncSpecOnlyCalls(general map[*sg.Instr][]string) map[*sg.Instr][]string {
	out := map[*sg.Instr][]string{}
	e.specCalls.Range(func(k, v any) bool {
		in := k.(*sg.Instr)
		have := map[string]bool{}
		for _, id := range in.Candidates {
			have[string(id)] = true
		}
		for _, id := range general[in] {
			have[id] = true
		}
		c := v.(*cellCands)
		c.mu.Lock()
		defer c.mu.Unlock()
		var extra []string
		for id := range c.ids {
			if !have[id] {
				extra = append(extra, id)
			}
		}
		if len(extra) > 0 {
			sort.Strings(extra)
			out[in] = extra
		}
		return true
	})
	return out
}

// FuncCellCandidates are the functions that the calls of function values read from a cell (sorted), after Run: the
// candidates of the call, for the graph of "rivus index -taint". A call that was given more than ir.ValueEnumerateMost
// is left out.
func (e *Engine) FuncCellCandidates() map[*sg.Instr][]string {
	out := map[*sg.Instr][]string{}
	e.cellCalls.Range(func(k, v any) bool {
		c := v.(*cellCands)
		if len(c.ids) > ir.ValueEnumerateMost {
			return true
		}
		ids := make([]string, 0, len(c.ids))
		for id := range c.ids {
			ids = append(ids, id)
		}
		sort.Strings(ids)
		out[k.(*sg.Instr)] = ids
		return true
	})
	return out
}

// funcIntoDependency is the note of a call, in the code of the project, of a function of a dependency that has no `calls:`
// model (a body that is read), when an argument holds function values: the summary of a dependency does not carry
// function values out (summarize), so a call of the value that happens inside the dependency is not followed. The
// models of `calls:` say what a function calls back, and where they say it the call is not noted (the model is applied,
// and the functions of a model are not in withBody). A package whose body is not read has no body here: its callbacks
// are applied as called (replacedCallbacks, assumed_call), and no note is made.
func (s *state) funcIntoDependency(cc *callCtx, withBody []*sg.Func, modelled bool) *Uncertainty {
	if modelled || !s.funcCellsOn() {
		return nil
	}
	var dep *sg.Func
	for _, fn := range withBody {
		if fn.Dep {
			dep = fn
			break
		}
	}
	if dep == nil {
		return nil
	}
	held := false
	for _, a := range cc.in.Args {
		for _, f := range s.flatten(s.locs(a)) {
			if isFuncElem(f.E) {
				held = true
				break
			}
		}
		if held {
			break
		}
	}
	if !held {
		return nil
	}
	return s.newNote(cc.in, KindFuncValueIntoDependency, "func_value_into_dependency: a function of the project is passed to a function of a dependency that has no `calls:` model; where the dependency calls it is not followed (the summary of a dependency does not carry function values out). A `calls:` row for the function says what it calls back", cc.sym)
}

// fvNote is the note func_value_into_dependency of one function of a dependency, over all the places that call it.
type fvNote struct {
	note  *Uncertainty
	funcs map[string]bool
	sites map[string]bool
}

// specPassed are the functions of ids that the analysis was given as function values and that are not part of what a
// seed carries along: a function that a seed's closure captured (a step "cap:" below the argument) is the environment of
// the function that was passed, not a function passed to this call, so a call that reads it from a cell of the analysis is not
// shown as having it for the graph's context edges (the edges are the functions passed in that context).
func (s *state) specPassed(ids []string) []string {
	if s.spec == nil {
		return ids
	}
	passed := map[string]bool{}
	for _, sd := range s.spec.seeds {
		if !strings.Contains(sd.path, "/cap:") {
			passed[sd.id] = true
		}
	}
	var out []string
	for _, id := range ids {
		if passed[id] {
			out = append(out, id)
		}
	}
	return out
}
