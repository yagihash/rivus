package taint

import (
	"fmt"
	"slices"
	"strings"

	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/sg"
)

// A row with alias whose argument is an interface (Go).
//
// The result of `bufio.NewWriter(&b)` is by its row the same storage as the argument, but the argument is the interface
// value, which has cells of its own: what the caller reads is `b`, what the value refers to. Here are what the result is
// the same storage as (aliasRowSources), the places of it (aliasRowReferents), and what is said of a write through it
// when they cannot be told (aliasRowOrigin).

// aliasRowArgs are the values that the result of the call is by its row the same storage as: the argument that the row
// names, or the elements of a variadic slice made here (io.MultiWriter(&a, &b)). ok is false for another call, and for a
// language other than Go.
func (e *Engine) aliasRowArgs(fn *sg.Func, in *sg.Instr) (args []*sg.Value, ok bool) {
	if in == nil || in.Op != ir.OpCall || in.Callee == nil || ir.LangOf(ir.FuncID(fn.ID)) != ir.LangGo || indexOfMapByConst(in) {
		return nil, false
	}
	i, ok := e.aliasOperand(in)
	if !ok {
		return nil, false
	}
	if elems := variadicElems(fn, in.Args[i]); len(elems) > 0 {
		return elems, true
	}
	return []*sg.Value{in.Args[i]}, true
}

// aliasRowSources is v, or, when v is the result of a row with alias, what it is the same storage as, through every such
// row. A summary reads what a function returns or stores through it: `&S{bufio.NewWriter(w)}` holds w.
func (s *state) aliasRowSources(v *sg.Value) []*sg.Value {
	var out []*sg.Value
	seen := map[*sg.Value]bool{}
	var walk func(v *sg.Value)
	walk = func(v *sg.Value) {
		if v == nil || seen[v] {
			return
		}
		seen[v] = true
		if _, args, ok := s.madeByRow(v); ok {
			for _, a := range args {
				walk(a)
			}
			return
		}
		out = append(out, v)
	}
	walk(v)
	return out
}

// madeByRow is the call of a row with alias that made v, through the conversions to an interface type (`return
// bufio.NewWriter(w)` of a function that returns an io.Writer), and what its result is the same storage as.
func (s *state) madeByRow(v *sg.Value) (in *sg.Instr, args []*sg.Value, ok bool) {
	v = unconverted(v)
	if v == nil || v.Kind != sg.KResult || v.Instr == nil || len(v.Instr.Dsts) == 0 || v.Instr.Dsts[0] != v {
		return nil, nil, false
	}
	args, ok = s.eng.aliasRowArgs(s.fn, v.Instr)
	return v.Instr, args, ok
}

// unconverted is v without the conversions to an interface type that made it.
func unconverted(v *sg.Value) *sg.Value {
	for v != nil && v.Kind == sg.KResult && v.Instr != nil && v.Instr.Op == ir.OpConvert && v.Instr.IR != nil &&
		(v.Instr.IR.Operator == "make_interface" || v.Instr.IR.Operator == "change_interface") && len(v.Instr.Args) == 1 {
		v = v.Instr.Args[0]
	}
	return v
}

// packsArguments says whether v is the array that the variadic arguments of a call are packed in: what is stored in it is
// passed to the call, not kept. What append and copy are given is kept, in a slice.
func (s *state) packsArguments(v *sg.Value) bool {
	if !isAlloc(v) {
		return false
	}
	for _, u := range s.usesOf(v) {
		if u.Op != ir.OpCopy || len(u.Dsts) != 1 {
			continue
		}
		uses := s.usesOf(u.Dsts[0])
		return len(uses) == 1 && uses[0].Op == ir.OpCall && !isCall(uses[0], "builtin.append") &&
			!isCall(uses[0], "builtin.copy") &&
			uses[0].Args[len(uses[0].Args)-1] == u.Dsts[0]
	}
	return false
}

// readByAnotherName says whether what the source v of a row refers to can be read other than through the result of the
// row: a package variable of this program, and an object that something else uses too (`b := &bytes.Buffer{}` that is
// returned beside its writer). Not what is made only to be wrapped, and not a parameter, of which aliasRowOrigin and the
// summaries speak.
func (s *state) readByAnotherName(v *sg.Value) bool {
	other := false // the value, or one that it was converted from, is used by something else too
	for v != nil {
		switch v.Kind {
		case sg.KConst, sg.KUndef, sg.KParam:
			return false
		case sg.KGlobal:
			return s.heldGlobal(v.Name)
		}
		in := v.Instr
		if v.Kind == sg.KResult && in != nil && in.Op == ir.OpGlobalLoad {
			return s.heldGlobal(in.IR.Global)
		}
		if v.Kind != sg.KResult || in == nil {
			return true
		}
		other = other || s.usedBesides(v) > 1
		switch in.Op {
		case ir.OpAlloc, ir.OpCall:
			return other
		case ir.OpConvert:
			v = in.Args[0]
		default:
			return true
		}
	}
	return false
}

// heldGlobal says whether the package variable is one of this program that holds something. A variable of another program
// (os.Stderr, io.Discard) has no declaration here, and what is written to it goes out.
func (s *state) heldGlobal(name string) bool {
	_, ok := s.eng.prog.GlobalPos[name]
	return ok && !s.eng.rules.HoldsNothing(name)
}

// usedBesides counts the uses of v but those that fill it in (`&T{f: x}`): a store into v reads nothing of it.
func (s *state) usedBesides(v *sg.Value) int {
	n := 0
	for _, u := range s.uses()[v] {
		fills := (u.Op == ir.OpFieldStore || u.Op == ir.OpIndexStore) && u.Args[0] == v && !hasValue(u.Args[1:], v)
		if !fills {
			n++
		}
	}
	return n
}

// aliasRowReferents are the places that the result of a row with alias shares with what its argument refers to: what the
// pointers in an interface value point to, what an interface parameter refers to, and what a cell that the value was
// loaded from is known to point to.
func (s *state) aliasRowReferents(in *sg.Instr) []Loc {
	args, ok := s.eng.aliasRowArgs(s.fn, in)
	if !ok {
		return nil
	}
	var out []Loc
	for _, v := range args {
		if v.Class == ir.ClassInterface {
			out = append(out, s.locs(v)...)
			refs := append(s.ifaceReferents(v), s.pointees(s.ifaceSlots(v))...)
			if len(refs) == 0 {
				// as for a function's own store (argReferents): what a value that a call returned refers to is below its "/*"
				refs = suffix(s.locs(v), "*")
			}
			out = append(out, refs...)
		}
	}
	return out
}

// aliasRowOrigin says where v, which the result of a row with alias is the same storage as, comes from when the analysis
// cannot tell every object it refers to, and "" when it can: what is made into an interface here, and what the caller
// gives (the summary takes the write to the caller's value).
func (s *state) aliasRowOrigin(v *sg.Value, seen map[*sg.Value]bool) string {
	if v == nil || v.Kind == sg.KConst {
		return ""
	}
	if v.Class != ir.ClassInterface {
		if elem, ok := strings.CutPrefix(string(v.Type), "[]"); ok && s.isInterfaceType(ir.TypeID(s.eng.prog.IR.CanonType().Canon(elem))) {
			return "a slice of interface values that is not made here"
		}
		return s.unknownOrigin(v, callOrBranch(v), seen)
	}
	if s.joinsRow(v, map[*sg.Value]bool{}) {
		return joinedRowOrigin
	}
	leaves := slices.DeleteFunc(collectIfacePointers(v, map[*sg.Value]bool{}, nil), madeOfStruct)
	for _, p := range leaves {
		var o string
		switch {
		case p.Kind == sg.KParam && p.Class == ir.ClassInterface:
		case pointerLike(p):
			o = s.unknownOrigin(p, callOrBranch(p), seen)
		default:
			o = s.ifaceLeafOrigin(p, seen)
		}
		if o != "" {
			return o
		}
	}
	if len(leaves) == 0 {
		return "a value that is not a pointer"
	}
	return ""
}

// callOrBranch says whether v is the result of a call, or of a branch that may take one: what is passed on of such a value
// is what it holds too, so unknownOrigin is asked about what is read out of it.
func callOrBranch(v *sg.Value) bool {
	return v.Kind == sg.KPhi || v.Kind == sg.KResult && v.Instr != nil && v.Instr.Op == ir.OpCall
}

// ifaceLeafOrigin is aliasRowOrigin of an interface value that was not made of a pointer here.
func (s *state) ifaceLeafOrigin(v *sg.Value, seen map[*sg.Value]bool) string {
	if v.Kind == sg.KFreeVar {
		return "a captured variable"
	}
	if v.Kind != sg.KResult || v.Instr == nil || v.Instr.IR == nil {
		return "an interface value"
	}
	in := v.Instr
	switch in.Op {
	case ir.OpGlobalLoad:
		name := in.IR.Global
		if !s.heldGlobal(name) {
			return ""
		}
		return "the package variable " + name
	case ir.OpFieldLoad:
		return "a field"
	case ir.OpIndexLoad:
		return "an element of a list or a map"
	case ir.OpLoad:
		return "a variable read through its address"
	case ir.OpTypeAssert:
		return "a type assertion"
	case ir.OpCall:
		if seen[v] {
			return ""
		}
		seen[v] = true
		if args, ok := s.eng.aliasRowArgs(s.fn, in); ok {
			for _, a := range args {
				if o := s.aliasRowOrigin(a, seen); o != "" {
					return o
				}
			}
			return ""
		}
		if in.StaticID != "" {
			return "what " + string(in.StaticID) + " returns"
		}
		return "what a call returns"
	}
	return "an interface value"
}

const keptRowDetail = "alias_unfollowed: what a row with alias returns here is kept (stored, returned or sent), and it is the same storage as %s: a write through it may not reach what was passed (rivus' limit, not the code's)"

// keptRowNotes says keptRowDetail where the result of a row with alias is kept and a write through it cannot be followed
// to what it is the same storage as. Where that is not made here (a constructor that keeps a writer of its parameter may
// be given anything) it is said wherever the result is kept: who writes through it is not known at the write. Where it is
// made here, a write through what stays in this function is followed, so it is said only of what leaves.
func (s *state) keptRowNotes() {
	if s.inDep() || !s.isGo || len(s.eng.aliasArgs) == 0 {
		return
	}
	for _, b := range s.fn.Blocks {
		for _, in := range b.Instrs {
			var kept []*sg.Value
			var holder *sg.Value // the container that the value is put in: nil, it leaves the function
			switch in.Op {
			case ir.OpIndexStore:
				if !s.packsArguments(in.Args[0]) {
					kept, holder = []*sg.Value{storedValue(in)}, in.Args[0]
				}
			case ir.OpStore, ir.OpFieldStore:
				kept, holder = []*sg.Value{storedValue(in)}, in.Args[0]
			case ir.OpGlobalStore, ir.OpMakeClosure, sg.OpReturn, sg.OpThrow:
				// (a closure that is given the value itself is a method value, `x.Write`: it is not called as the method is)
				kept = in.Args
			case ir.OpCall:
				if isCall(in, symChanSend) {
					kept = in.Args[1:]
				}
			}
			if len(kept) == 0 {
				continue
			}
			for _, v := range kept {
				follows := func() bool { return holder != nil && s.containersStay([]*sg.Value{holder}, v.Type) }
				s.noteKeptRow(v, follows, map[*sg.Value]bool{})
			}
		}
	}
}

// noteKeptRow is keptRowNotes for one kept value: of every value that a φ takes, each call that made one has its note.
// follows says whether a write through the value is followed where it is kept.
func (s *state) noteKeptRow(v *sg.Value, follows func() bool, seen map[*sg.Value]bool) {
	v = unconverted(v)
	if v == nil || seen[v] {
		return
	}
	seen[v] = true
	if v.Instr != nil && v.Instr.Op == sg.OpPhi {
		for _, e := range v.Instr.Args {
			s.noteKeptRow(e, follows, seen)
		}
		return
	}
	call, _, ok := s.madeByRow(v)
	if !ok {
		return
	}
	// through every row: NewWriter(io.MultiWriter(o)) writes to what the caller passed as o
	for _, a := range s.aliasRowSources(v) {
		o := s.aliasRowOrigin(a, map[*sg.Value]bool{})
		if len(s.ifaceParams(a)) > 0 {
			o = "what the caller passes"
		}
		if o == "" && s.readByAnotherName(a) && !follows() {
			o = "what is read by another name too"
		}
		if o != "" {
			s.newNote(call, KindDepthLimit, fmt.Sprintf(keptRowDetail, o), call.Callee.Symbol)
			return
		}
	}
}
