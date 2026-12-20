package taint

import (
	"strings"

	"github.com/yagihash/rivus/internal/model"
	"github.com/yagihash/rivus/internal/sg"
)

// A row of calls (`fn: arg1`) names the function that a library function calls. When the function given has no body in the
// program (a function of a package whose body a rule file replaces, or of a dependency that is not read), what it does is
// the row of its own model, and where it has none, the call is unmodeled: the same as a call of it that is written out. The
// function is called with what the row says (`with`), its first result goes where the row's `ret` says, and what it writes
// to its operands is written to them.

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

// applyBodylessFuncRow applies the row for the function given when it is a function without a body. It reports whether it
// did; when it did not, the caller says what it says of a function that is not known.
func (s *state) applyBodylessFuncRow(cc *callCtx, row model.CallRow, fn *sg.Value) bool {
	sym := s.eng.bodylessFuncValue(fn)
	if sym == "" {
		return false
	}
	rules := s.eng.rules
	modelled := rules.HasModel(sym)
	if !modelled && !rules.ReplacedBody(UnitOf(sym)) {
		return false
	}
	with, _ := s.rowOperands(cc, row)
	rd := s.rowRedirect(cc, row)
	res := s.funcRowResult(cc)
	x := &callCtx{in: cc.in, args: with, roots: []Root{own(res)}, sym: sym}
	if modelled {
		s.applyModel(x)
	} else {
		unit := UnitOf(sym)
		s.unmodeled(x, s.newNote(cc.in, KindUnmodeledLibraryCall, "the body of the package "+unit+" is not read (a rule file declares that its models stand for it) and the model has no row for the function, which is given to "+cc.sym+" and called by it", sym))
	}
	if len(rd.ret) > 0 {
		s.copyLocs([]Loc{{x.roots[0], ""}}, rd.ret, "call "+sym, cc.in)
	}
	return true
}

// funcRowResult is the value that stands for what the function given returns, one for the call.
func (s *state) funcRowResult(cc *callCtx) *sg.Value {
	k := cellWithKey{cc.in, -1}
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
