package taint

import (
	"go/types"
	"slices"
	"strings"
	"sync"

	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/sg"
)

// What a field of one object may hold: the types its values were made with, and the functions. It is answered only when
// every use of the object is followed, so that every store to the field is seen. Anything else is untraced, with the
// reason, and the caller then keeps every candidate: an answer that misses a value would drop a real flow.
//
// fieldConsts (fieldconsts.go) asks about a field of all the objects of a type, and so reads every store of the program
// and gives up on a field that anything may write without one. This walk asks about one object, made where the walk can
// see it, and gives up on any use that may hand the object to what it does not follow, so the two share no condition: a
// write by reflection, by unread code or by the user of a library needs the object to be handed over first. What neither
// reads is unsafe arithmetic from the address of one field to another (only a conversion of that address is refused).

const (
	// maxFieldDepth is how many calls deep the object is followed, and maxFieldSteps how many steps one answer takes: a
	// value looked at for where the object is made, or a use of the object. Beyond either, the field is untraced.
	maxFieldDepth = 12
	maxFieldSteps = 4000
)

// fieldValues is what is stored in a field, each list sorted, a type by the name behind its aliases. Both are empty when
// nothing is stored but a nil that has no methods (a nil of a type with a name is a value of the type: a method runs
// with it as its receiver). A field that is never stored holds the zero value of its type, which is not told: where that type cannot be nil (a struct, a
// type parameter), an empty answer does not say that there is nothing to call.
type fieldValues struct {
	types, funcs []string
}

// untraced says why not every value of a field is known; empty when every one is.
type untraced string

// objectWalk answers what fields of the objects of a program hold. It may be asked from several goroutines.
type objectWalk struct {
	prog  *sg.Program
	built *builtTypes
	uses  sync.Map // *sg.Func -> funcUses
}

// funcUses are the instructions of a function by the values they read.
type funcUses struct {
	of map[*sg.Value][]*sg.Instr
	// unsupported is an instruction that the extractor could not express: what it reads is not told.
	unsupported *sg.Instr
}

func newObjectWalk(prog *sg.Program, built *builtTypes) *objectWalk {
	return &objectWalk{prog: prog, built: built}
}

func (h *objectWalk) usesOf(fn *sg.Func) funcUses {
	if u, ok := h.uses.Load(fn); ok {
		return u.(funcUses)
	}
	u := funcUses{of: map[*sg.Value][]*sg.Instr{}}
	for _, b := range fn.Blocks {
		for _, in := range b.Instrs {
			if in.Op == ir.OpUnsupported {
				u.unsupported = in
			}
			for i, a := range in.Args {
				if !slices.Contains(in.Args[:i], a) {
					u.of[a] = append(u.of[a], in)
				}
			}
		}
	}
	h.uses.Store(fn, u)
	return u
}

// of is what the field of the object obj may hold. obj is a value of a function of Go or Dart that is the object: one that
// is allocated there, or that a function called there makes and returns.
func (h *objectWalk) of(obj *sg.Value, field string) (fieldValues, untraced) {
	w := &objectTrace{h: h, field: field, frames: map[frameKey]*walkFrame{}, seen: map[located]bool{}}
	if obj.Func == nil {
		w.stop("the object is not a value of a function")
		return fieldValues{}, w.failed
	}
	objects, ok := w.object(located{obj, &walkFrame{fn: obj.Func}}, 0)
	for i := 0; ok && i < len(objects); i++ {
		ok = w.follow(objects[i])
	}
	var out fieldValues
	for i := 0; ok && i < len(w.stored); i++ {
		ok = w.fact(w.stored[i], &out)
	}
	if !ok {
		return fieldValues{}, w.failed
	}
	slices.Sort(out.types)
	slices.Sort(out.funcs)
	out.types, out.funcs = slices.Compact(out.types), slices.Compact(out.funcs)
	return out, ""
}

// walkFrame is a function that the walk is in, and how it came there: the call, or the make_closure, of its parent. The
// frame the question is asked in has no parent.
type walkFrame struct {
	fn     *sg.Func
	call   *sg.Instr
	args   []*sg.Value // the values of the parent that the parameters (then the captured values) of fn are; nil: not known
	parent *walkFrame
	depth  int
}

// frameKey tells frames apart by the whole way to them: where a function returns the object, the walk goes on in its
// caller, so the same call reached through two callers is two frames.
type frameKey struct {
	parent *walkFrame
	call   *sg.Instr
	fn     *sg.Func
}

// located is a value in a frame.
type located struct {
	v  *sg.Value
	fr *walkFrame
}

// objectTrace is one question: the field of one object.
type objectTrace struct {
	h      *objectWalk
	field  string
	frames map[frameKey]*walkFrame
	seen   map[located]bool
	stored []located // the values stored in the field
	steps  int
	failed untraced
}

// stop keeps the first reason, and says false.
func (w *objectTrace) stop(why untraced) bool {
	if w.failed == "" {
		w.failed = why
	}
	return false
}

func (w *objectTrace) enter(from *walkFrame, call *sg.Instr, fn *sg.Func, args []*sg.Value) *walkFrame {
	k := frameKey{from, call, fn}
	if f := w.frames[k]; f != nil {
		return f
	}
	f := &walkFrame{fn: fn, call: call, args: args, parent: from, depth: from.depth + 1}
	w.frames[k] = f
	return f
}

// body says whether the walk reads the function: a dependency's body is read only in part.
func (w *objectTrace) body(fn *sg.Func) bool {
	switch {
	case fn.Dep:
		return w.stop(untraced("the object is given to a dependency: " + fn.ID))
	case !decidesByFields(fn):
		return w.stop(untraced("a function of a language whose objects are not followed: " + fn.ID))
	}
	return true
}

// bound follows copies, and a parameter or a captured value to what the parent of the frame gives it.
func (w *objectTrace) bound(x located) located {
	for range 32 {
		switch v := x.v; {
		case v.Kind == sg.KResult && v.Instr != nil && v.Instr.Op == ir.OpCopy && !v.Instr.IR.View && len(v.Instr.Args) == 1:
			x.v = v.Instr.Args[0]
		case (v.Kind == sg.KParam || v.Kind == sg.KFreeVar) && x.fr.parent != nil && v.Param < len(x.fr.args) && x.fr.args[v.Param] != nil:
			// Dart passes nil for an argument that the call leaves out, and the parameter then holds its default, which
			// the IR tells only for a bool, an int or a string: the parameter stays what it is, not known.
			if isNilConst(x.fr.args[v.Param]) && ir.LangOf(ir.FuncID(x.fr.fn.ID)) == ir.LangDart {
				return x
			}
			x = located{x.fr.args[v.Param], x.fr.parent}
		default:
			return x
		}
	}
	return x
}

// object is the objects that the value is, each as the value whose uses are its uses: what an alloc makes, also behind
// calls of functions that return the object they make (a constructor).
func (w *objectTrace) object(x located, depth int) ([]located, bool) {
	// counted here too: every return of a constructor is walked for every way to it, before any use is read
	if !w.step() {
		return nil, false
	}
	x = w.bound(x)
	v := x.v
	if !w.body(x.fr.fn) {
		return nil, false
	}
	if v.Kind != sg.KResult || v.Instr == nil || depth > maxFieldDepth {
		return nil, w.stop("the object is not made in what is walked")
	}
	in := v.Instr
	if in.Op == ir.OpAlloc {
		return []located{x}, true
	}
	if in.Op != ir.OpCall || in.Callee.Kind != ir.CalleeStatic || in.Callee.ClosedWorldDoubt || in.Static == nil || len(in.Dsts) != 1 || len(in.Args) != len(in.Static.Params) {
		return nil, w.stop("the object is not made in what is walked")
	}
	if !w.body(in.Static) {
		return nil, false
	}
	fr := w.enter(x.fr, in, in.Static, in.Args)
	var made []located
	for _, b := range in.Static.Blocks {
		t := b.Terminator()
		if t == nil || t.Op != sg.OpReturn {
			continue
		}
		if len(t.Args) != 1 {
			return nil, w.stop("a constructor that returns more than the object")
		}
		m, ok := w.object(located{t.Args[0], fr}, depth+1)
		if !ok {
			return nil, false
		}
		made = append(made, m...)
	}
	if len(made) == 0 {
		return nil, w.stop("a constructor that returns nothing")
	}
	return made, true
}

// step counts one step of the answer, and ends the walk past the limit.
func (w *objectTrace) step() bool {
	if w.steps++; w.steps > maxFieldSteps {
		return w.stop("the object has too many uses")
	}
	return true
}

// follow reads every use of the object o, and of the values that are the same object, and collects what is stored in
// the field. A use that may hand the object to code that is not walked ends the walk.
func (w *objectTrace) follow(o located) bool {
	if w.seen[o] {
		return true
	}
	w.seen[o] = true
	if !w.body(o.fr.fn) {
		return false
	}
	if o.fr.depth > maxFieldDepth {
		return w.stop("the object goes through too many calls")
	}
	uses := w.h.usesOf(o.fr.fn)
	if uses.unsupported != nil {
		return w.stop("a function with an instruction that is not read")
	}
	for _, in := range uses.of[o.v] {
		if !w.step() {
			return false
		}
		if !w.use(o, in, uses) {
			return false
		}
	}
	return true
}

// use is one instruction that reads the object. What is not listed here ends the walk.
func (w *objectTrace) use(o located, in *sg.Instr, uses funcUses) bool {
	switch in.Op {
	case ir.OpFieldStore:
		switch {
		case in.Args[1] == o.v:
			return w.stop("the object is stored in a field")
		case in.IR.Uncalled > 0:
			return w.stop("a setter that is not followed")
		case in.IR.Field == w.field:
			w.stored = append(w.stored, located{in.Args[1], o.fr})
		}
	case ir.OpFieldLoad:
		// "open": code that was not lowered may answer the read, and do anything to the object it is asked of
		if in.IR.Operator == "open" || in.IR.Uncalled > 0 {
			return w.stop("a getter that is not followed")
		}
	case ir.OpAddrOf:
		// the address of another field of the object: nothing reaches the field through it
		if path := in.IR.Path; len(path) == 0 || path[0].Kind != ir.StepField || path[0].Field == w.field {
			return w.stop("the address of the object or of the field is taken")
		}
		for _, d := range in.Dsts {
			if slices.ContainsFunc(uses.of[d], func(u *sg.Instr) bool { return u.Op == ir.OpConvert }) {
				return w.stop("the address of a field is converted")
			}
		}
	case ir.OpBinop, ir.OpUnop:
		// In Dart an operator may run the object's own code with no call in the IR (an interpolation of an Object runs
		// its toString), except a comparison with null.
		if ir.LangOf(ir.FuncID(o.fr.fn.ID)) == ir.LangDart && !comparesToNil(in) {
			return w.stop("an operator that may run the code of the object")
		}
	case ir.OpLoad, sg.OpBranch:
		// a read: a copy of the object is another object, whose writes do not reach this one
	case ir.OpConvert:
		if op := in.IR.Operator; op != "make_interface" && op != "change_interface" {
			return w.stop("the object is converted to another type")
		}
		return w.same(o.fr, in.Dsts)
	case ir.OpCopy, ir.OpTypeAssert, sg.OpPhi:
		return w.same(o.fr, in.Dsts)
	case sg.OpReturn:
		call := o.fr.call
		if call == nil || call.Op != ir.OpCall || len(call.Dsts) != 1 || len(in.Args) != 1 {
			return w.stop("the object is returned to code that is not walked")
		}
		return w.follow(located{call.Dsts[0], o.fr.parent})
	case ir.OpMakeClosure:
		fn := w.h.prog.ByID[string(in.IR.Func)]
		if fn == nil || len(in.Args) != len(fn.FreeVars) {
			return w.stop("a closure with no body captures the object")
		}
		if !w.body(fn) {
			return false
		}
		args := append(make([]*sg.Value, len(fn.Params)), in.Args...)
		fr := w.enter(o.fr, in, fn, args)
		for i, a := range in.Args {
			if a == o.v && !w.follow(located{fn.FreeVars[i], fr}) {
				return false
			}
		}
	case ir.OpCall:
		return w.call(o, in)
	default:
		return w.stop(untraced("a use that is not followed: " + string(in.Op)))
	}
	return true
}

// same follows the values that are the object under another name.
func (w *objectTrace) same(fr *walkFrame, values []*sg.Value) bool {
	for _, v := range values {
		if !w.follow(located{v, fr}) {
			return false
		}
	}
	return true
}

// call follows the object into the functions that the call may run.
func (w *objectTrace) call(o located, in *sg.Instr) bool {
	c := in.Callee
	if c.ClosedWorldDoubt {
		return w.stop("the object is given to a call that an unread class may override")
	}
	var fns []*sg.Func
	switch c.Kind {
	case ir.CalleeStatic:
		if in.Static == nil {
			return w.stop(untraced("the object is given to a function with no body: " + string(in.StaticID)))
		}
		fns = []*sg.Func{in.Static}
	case ir.CalleeDynamic:
		// A method of the object itself (Go): the candidates have it. As an argument, the object may reach an
		// implementation that is not read (the user of a library passes their own), and in Dart a receiver may answer
		// with a noSuchMethod that is no candidate.
		if ir.LangOf(ir.FuncID(o.fr.fn.ID)) != ir.LangGo || slices.Contains(in.Args[1:], o.v) {
			return w.stop("the object is given to a call through an interface")
		}
		if len(in.Candidates) == 0 || len(in.CandidateFns) != len(in.Candidates) {
			return w.stop("a method of the object may have no body")
		}
		fns = in.CandidateFns
	default:
		return w.stop("the object is given to a call of a function value")
	}
	for _, fn := range fns {
		if !w.body(fn) {
			return false
		}
		if len(in.Args) != len(fn.Params) {
			return w.stop(untraced("the arguments do not match the parameters of " + fn.ID))
		}
		fr := w.enter(o.fr, in, fn, in.Args)
		for i, a := range in.Args {
			if a != o.v {
				continue
			}
			if fn.Params[i] == nil {
				return w.stop(untraced("a parameter that is not read: " + fn.ID))
			}
			if !w.follow(located{fn.Params[i], fr}) {
				return false
			}
		}
	}
	return true
}

// fact adds to out what a value stored in the field is: the function, or the type it was made with.
func (w *objectTrace) fact(x located, out *fieldValues) bool {
	x = w.bound(x)
	v := x.v
	switch {
	case v.Kind == sg.KFunc:
		out.funcs = append(out.funcs, string(v.FuncID))
		return true
	case isNilConst(v) && canBeNil(x.fr.fn, v):
		// A nil interface, and a nil of a type with no name, hold nothing to call. Only a field of a type parameter gets
		// here with a nil of a type that has a name and methods.
		if t := string(v.Type); v.Class != ir.ClassInterface && namesAType(t) {
			out.types = append(out.types, w.canon(t))
		}
		return true
	case v.Kind == sg.KResult && v.Instr != nil && v.Instr.Op == ir.OpMakeClosure:
		out.funcs = append(out.funcs, string(v.Instr.IR.Func))
		return true
	}
	// In the body of a generic function the type may be a type parameter ("T", "Box[T]"), which is no type that a value
	// has when the program runs.
	t := w.h.built.of(v)
	if isNilConst(v) {
		t = string(v.Type) // the zero value of a struct or of a type parameter
	}
	if namesAType(t) {
		out.types = append(out.types, w.canon(t))
		return true
	}
	return w.stop("the type of a stored value is not told")
}

// canon is the type behind the aliases that t is written with: the name that the candidates of a call have.
func (w *objectTrace) canon(t string) string { return w.h.prog.IR.CanonType().Canon(t) }

// namesAType says whether t is a type with a name, or a pointer to one, written with its package (as the IR writes a
// class of Dart and a named type of Go), whose type arguments are such types or predeclared ones. A type parameter has
// no package.
func namesAType(t string) bool {
	base, args, generic := strings.Cut(strings.TrimLeft(t, "*"), "[")
	if !strings.Contains(base, ".") {
		return false
	}
	if !generic {
		return true
	}
	args, closed := strings.CutSuffix(args, "]")
	if !closed {
		return false
	}
	depth, from := 0, 0
	for i := 0; i <= len(args); i++ {
		switch {
		case i < len(args) && args[i] == '[':
			depth++
		case i < len(args) && args[i] == ']':
			depth--
		case i == len(args) || args[i] == ',' && depth == 0:
			a := strings.TrimLeft(strings.TrimSpace(args[from:i]), "*")
			if types.Universe.Lookup(a) == nil && !namesAType(a) {
				return false
			}
			from = i + 1
		}
	}
	return true
}

// isNilConst says whether v is nil: the constant, or the zero value of a variable.
func isNilConst(v *sg.Value) bool {
	return v.Kind == sg.KConst && (v.Const == nil || v.Const.Kind == ir.ConstNil)
}

// canBeNil says whether the nil constant v of fn is nil. In Go the constant is also the zero value of a struct, an
// array and a type parameter, which have methods to call. A type parameter has the class of an interface, and a name
// with no package.
func canBeNil(fn *sg.Func, v *sg.Value) bool {
	if ir.LangOf(ir.FuncID(fn.ID)) != ir.LangGo {
		return true
	}
	switch v.Class {
	case ir.ClassPointer, ir.ClassFunc, ir.ClassContainer:
		return true
	case ir.ClassInterface:
		t := string(v.Type)
		return strings.Contains(t, ".") || t == "any" || t == "error" || strings.HasPrefix(t, "interface{")
	}
	return false
}

func comparesToNil(in *sg.Instr) bool {
	op := in.IR.Operator
	return in.Op == ir.OpBinop && (op == "==" || op == "!=") && slices.ContainsFunc(in.Args, isNilConst)
}
