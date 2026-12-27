package taint

import (
	"sort"
	"strings"

	"github.com/yagihash/rivus/internal/model"
	"github.com/yagihash/rivus/internal/sg"
)

// A row of calls (`fn: arg1`) names the function that a library function calls. When the function given has no body in the
// program (a function of a package whose body a rule file replaces, or of a dependency that is not read), what it does is
// the row of its own model, and where it has none, the call is unmodeled: the same as a call of it that is written out. The
// function is called with what the row says (`with`), its first result goes where the row's `ret` says, and what it writes
// to its operands is written to where the row's `writes` says.

// bodylessFuncValue is the symbol of the function that the operand is when it is one function without a body, called as a
// plain function (a method value is not: its receiver is the first operand, and the model of a method names recv), or "".
func (e *Engine) bodylessFuncValue(v *sg.Value) string {
	ref := v.FuncRef()
	if ref == nil || ref.Fn != nil || e.prog.ByID[string(ref.FuncID)] != nil {
		return ""
	}
	id := string(ref.FuncID)
	if id == "" || strings.HasPrefix(id, "(") || strings.HasPrefix(id, "<") || strings.HasPrefix(id, "builtin.") {
		return ""
	}
	if i := strings.IndexByte(id, '['); i > 0 && !strings.Contains(id, "::") && !strings.HasPrefix(id, "package:") {
		id = id[:i] // an instance of a generic function of Go (F[string]) is named by the rules as F
	}
	return id
}

// applyBodylessFuncRow applies the row (the i-th of the model of the call) for the function given when it is a function
// without a body. It reports whether it did; when it did not, the caller says what it says of a function that is not known.
func (s *state) applyBodylessFuncRow(cc *callCtx, i int, row model.CallRow, fn *sg.Value) bool {
	sym := s.eng.bodylessFuncValue(fn)
	if sym == "" {
		return false
	}
	rules := s.eng.rules
	modelled := rules.HasModel(sym)
	unit := rules.ReplacedBy(sym, sym)
	if !modelled && unit == "" {
		return false
	}
	with, _ := s.rowOperands(cc, row, nil)
	rd := s.rowRedirect(cc, row)
	res := s.funcRowResult(cc, i)
	x := &callCtx{in: cc.in, args: with, roots: []Root{own(res)}, sym: sym, only: &callee{id: sym}}
	before := s.heldBefore(with, rd.writes)
	opaqueBefore := s.opaqueOf(with)
	if modelled {
		s.applyModel(x)
	} else {
		s.unmodeled(x, s.newNote(cc.in, KindUnmodeledLibraryCall, "the body of the "+unit+" is not read (a rule file declares that its models stand for it) and the model has no row for the function, which is given to "+cc.sym+" and called by it", sym))
	}
	if len(rd.ret) > 0 {
		src := []Loc{{x.roots[0], ""}}
		if len(s.opaque) > 0 {
			s.carryOpaque(src, rd.ret)
		}
		for _, d := range rd.ret {
			s.copyLoc(src[0], d, s.whyCall(cc.in, sym))
		}
	}
	// what the function writes to an operand is what the operand holds now and did not hold when it was called (what was
	// there already is not written by the function: a model that writes nothing copies nothing); the row says where that goes.
	// A function that writes again an element the operand held (the same cell and origin) is not seen: nothing is new.
	keys := make([]int, 0, len(rd.writes))
	for k := range rd.writes {
		keys = append(keys, k)
	}
	sort.Ints(keys)
	for _, k := range keys {
		if k >= len(with) {
			continue
		}
		held := before[k]
		skip := func(f found) bool { return held[heldKey{f.E, f.Cell, f.Orig}] }
		w := s.whyCall(cc.in, sym)
		if len(s.opaque) > 0 {
			// a function that is not read marks the operands it was given (unmodeled): that is all it says of what it wrote
			var marked []Loc
			for _, l := range s.locs(with[k]) {
				if !opaqueBefore[l.Root] {
					marked = append(marked, l)
				}
			}
			s.carryOpaque(marked, rd.writes[k])
		}
		for _, d := range rd.writes[k] {
			for _, sl := range s.locs(with[k]) {
				s.copyLocSkipping(sl, d, w, true, skip, false)
			}
		}
	}
	return true
}

// funcRowResult is the value that stands for what the function given returns, one for each row of the call (the key's
// parameter is below zero, where cellOperand's are not).
func (s *state) funcRowResult(cc *callCtx, i int) *sg.Value {
	k := cellWithKey{cc.in, -1 - i}
	v := s.cellWiths[k]
	if v == nil {
		v = &sg.Value{Kind: sg.KResult, Func: s.fn, Name: "result"}
		if s.cellWiths == nil {
			s.cellWiths = map[cellWithKey]*sg.Value{}
		}
		s.cellWiths[k] = v
	}
	return v
}

// heldKey names an element of a cell, as the read of the cell gives it.
type heldKey struct {
	e    Elem
	cell Loc
	orig Elem
}

// heldBefore is what each operand that the row writes to holds before the function given is applied.
func (s *state) heldBefore(with []*sg.Value, writes map[int][]Loc) map[int]map[heldKey]bool {
	out := map[int]map[heldKey]bool{}
	for k := range writes {
		if k >= len(with) {
			continue
		}
		m := map[heldKey]bool{}
		for _, l := range s.locs(with[k]) {
			for _, f := range s.collect(l) {
				m[heldKey{f.E, f.Cell, f.Orig}] = true
			}
		}
		out[k] = m
	}
	return out
}

// opaqueOf is which of the operands' roots are marked opaque now.
func (s *state) opaqueOf(vs []*sg.Value) map[Root]bool {
	out := map[Root]bool{}
	for _, v := range vs {
		for _, l := range s.locs(v) {
			if s.opaque[l.Root] {
				out[l.Root] = true
			}
		}
	}
	return out
}
