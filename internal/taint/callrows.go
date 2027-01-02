package taint

import (
	"sort"
	"strings"

	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/model"
	"github.com/yagihash/rivus/internal/sg"
)

// The rows of `calls` in a model say that a library function calls a function it was given. Where the
// function that was passed can be told (a function, or a closure made right there: one to four of them),
// its summary is applied at the call, with the values the row names for its parameters, its captured values
// bound, and its result sent where the row says. Where it cannot, the flows that stand for
// the row (model.Propagator.DerivedFlows) are used, and each use is an assumed_call.

// maxCallbacks is how many functions one row is made concrete for. More are not told: the flows stand for it.
const maxCallbacks = 4

// redirect says where the outputs of the callback go, when they are not the outputs of a call of it.
type redirect struct {
	ret []Loc
	// noThrow: what the callback throws does not leave the caller (it runs on its own, or later)
	noThrow bool
}

// callbacksOf are the functions the value is, when they are told (ExactClosures, one to four) and the program
// has a body for each. ok is false otherwise.
func (e *Engine) callbacksOf(v *sg.Value) ([]sg.Closure, bool) {
	if v == nil {
		return nil, false
	}
	cs, ok := sg.ExactClosures(v)
	return e.withBodies(cs, ok)
}

// rowCallbacksOf is callbacksOf for the function that a row of calls names: it may be given as an interface (`any`).
func (e *Engine) rowCallbacksOf(v *sg.Value) ([]sg.Closure, bool) {
	if v == nil {
		return nil, false
	}
	cs, ok := sg.ExactBoxedClosures(v)
	return e.withBodies(cs, ok)
}

// withBodies are the closures when they are one to four and the program has a body for each.
func (e *Engine) withBodies(cs []sg.Closure, ok bool) ([]sg.Closure, bool) {
	if !ok || len(cs) == 0 || len(cs) > maxCallbacks {
		return nil, false
	}
	for _, c := range cs {
		fn := e.prog.ByID[c.ID]
		if fn == nil {
			return nil, false
		}
		if c.Env != nil {
			if len(fn.FreeVars) != 0 || len(fn.Params) == 0 {
				return nil, false
			}
			continue
		}
		if c.Make != nil && len(c.Make.Args) != len(fn.FreeVars) {
			return nil, false
		}
		if c.Make == nil && len(fn.FreeVars) != 0 {
			return nil, false
		}
	}
	return cs, true
}

// pick is the value a position of a call names (recv, argN; the receiver is not counted in argN).
func pick(recv *sg.Value, args []*sg.Value, sel model.Selector) *sg.Value {
	switch sel.Kind {
	case model.SelRecv:
		return recv
	case model.SelArg:
		if !sel.All && sel.Index < len(args) {
			return args[sel.Index]
		}
	}
	return nil
}

// NoFunctionGiven reports whether the call gives no function at the argument that a row names, for certain: it does not
// pass the argument, or what it passes is null. v is what the call passes there (nil when it is not found).
func NoFunctionGiven(args []*sg.Value, sel model.Selector, v *sg.Value) bool {
	if sel.Kind == model.SelArg && !sel.All && sel.Index >= len(args) {
		return true
	}
	return sg.IsNull(v)
}

type callRowRef struct {
	p *model.Propagator
	i int
}

func (r callRowRef) row() model.CallRow { return r.p.Calls[r.i] }

// callRowsOf are the rows of calls of the models of the symbol, with the propagator that has each.
func (e *Engine) callRowsOf(sym string) []callRowRef {
	if e.rules == nil {
		return nil
	}
	var out []callRowRef
	for _, r := range e.rules.CallRowsOf(sym) {
		out = append(out, callRowRef{r.Prop, r.Index})
	}
	return out
}

// callRowsFor are the rows of calls of the call: the ones of the models of the symbol, and where there are none, the
// rows that stand for the function values given to a function of a declared package (bodyreplaced.go).
func (e *Engine) callRowsFor(ci *sg.Instr, sym string) []callRowRef {
	return append(e.symbolCallRows(ci, sym), e.implCallRows(ci)...)
}

func (e *Engine) symbolCallRows(ci *sg.Instr, sym string) []callRowRef {
	if rows := e.callRowsOf(sym); len(rows) > 0 {
		return rows
	}
	if rows := e.replacedRows(ci); len(rows) > 0 {
		return rows
	}
	return e.noModelRows(ci)
}

// callbackFuncs are the functions that the rows of the call make concrete: the call depends on their
// summaries (the order of the analysis).
func (e *Engine) callbackFuncs(ci *sg.Instr) []*sg.Func {
	if ci.Callee == nil {
		return nil
	}
	rows := e.callRowsFor(ci, ci.Callee.Symbol)
	out := e.implFuncs(ci)
	if len(rows) == 0 {
		return out
	}
	for _, r := range rows {
		if m := r.row().Method; m != "" {
			out = append(out, e.methodImpls(ci.Callee.Symbol, m)...)
			continue
		}
		sel, err := model.ParseSelector(r.row().Fn)
		if err != nil {
			continue
		}
		cs, ok := e.rowCallbacksOf(pick(ci.Recv(), ci.CallArgs(), sel))
		if !ok {
			continue
		}
		for _, c := range cs {
			out = append(out, e.prog.ByID[c.ID])
		}
	}
	return out
}

// callBindings are the values that the closures made concrete by the rows of the call captured: what the
// call reads besides its operands.
func (s *state) callBindings(cc *callCtx) []*sg.Value {
	rows := s.eng.callRowsFor(cc.in, cc.sym)
	if len(rows) == 0 {
		return nil
	}
	var out []*sg.Value
	for _, r := range rows {
		if r.row().Method != "" {
			continue
		}
		sel, err := model.ParseSelector(r.row().Fn)
		if err != nil {
			continue
		}
		cs, ok := s.eng.rowCallbacksOf(pick(cc.recv, cc.args, sel))
		if !ok {
			continue
		}
		for _, c := range cs {
			if c.Make != nil {
				out = append(out, c.Make.Args...)
			}
		}
	}
	return out
}

// applyCallRow applies one row of calls at the call.
func (s *state) applyCallRow(cc *callCtx, p *model.Propagator, i int, mref *ModelRef) {
	row := p.Calls[i]
	if row.Method != "" {
		s.applyMethodRow(cc, row)
		return
	}
	fsel, err := model.ParseSelector(row.Fn)
	if err != nil {
		return
	}
	fnv := pick(cc.recv, cc.args, fsel)
	cs, ok := s.eng.rowCallbacksOf(fnv)
	if !ok {
		if NoFunctionGiven(cc.args, fsel, fnv) {
			return // there is no function to call: nothing is assumed of it, and nothing is unknown
		}
		if s.applyBodylessFuncRow(cc, i, row, sg.Unboxed(fnv)) {
			return
		}
		derived := p.DerivedFlows(i)
		s.applyFlows(cc, derived, nil, "", mref)
		if len(derived) == 0 {
			// nothing stands for the row (it carries nothing, or the flows of the model say it): the function that was
			// given is still not followed, and that is said
			if !s.inDep() {
				s.newNote(cc.in, KindUnresolvedCallee, "the function given to "+cc.sym+" is not known here: what it does with what the library hands it is not followed", cc.sym)
			}
		}
		return
	}
	with, cellWith := s.rowOperands(cc, row, s.refParams(cs))
	background := row.Mode == model.CallModeGo || row.Mode == model.CallModeDefer
	rd := s.rowRedirect(cc, row)
	if cc.in.Elems == ir.ElemsMapped && row.Standard && row.Ret == "result0" {
		// what the function returns is an element of the result (`l.map(f)`), not the result itself: a read of
		// an element then keeps the fields of what was returned apart. It is in the cell and in what the cell
		// points to, which a step of a loop and an index read (readElems puts a copy at both too)
		slots := suffix(rd.ret, "[]")
		rd.ret = append(slots, suffix(slots, "*")...)
	} else if row.Standard && row.Ret == "recv[]" && strings.HasPrefix(cc.sym, "dart:") {
		// the same for what the function puts in the receiver (`m.putIfAbsent(k, f)`): without it `m[k].f` does not see
		// it, and nor does a copy of the map that keeps the places
		rd.ret = append(rd.ret, suffix(rd.ret, "*")...)
	}

	s.rowWith = with // pendUnfilled: what fills the parameters of the callback is a value of the call
	defer func() { s.rowWith = nil }()
	var notes []*Uncertainty
	if row.Assumed != "" {
		notes = append(notes, s.newNote(cc.in, KindAssumedCall, row.Assumed, cc.sym))
	}
	if sel, err := model.ParseDest(row.Ret); (err == nil && sel.Cell != "") || (cellWith && !elementsOfIterable(cc.sym)) {
		// what the callback returns is written to a cell of a collection (the values of a map), or what it is given is read from one:
		// its elements are not told apart (not said for a list or an Iterable: the callback of forEach is given an element, as it was
		// when it was given the whole list)
		notes = append(notes, s.pathNote(KindContainerImprecision, "the elements of the container are not told apart, and writes through other references to it are not followed", cc.in.Pos))
	}
	if len(cs) > 1 {
		d := s.newNote(cc.in, KindDynamicDispatch, "the function given to "+cc.sym+" is one of several", cc.sym)
		for _, c := range cs {
			d.Candidates = append(d.Candidates, c.ID)
		}
		sort.Strings(d.Candidates)
		notes = append(notes, d)
	}
	if background {
		notes = append(notes, s.pathNote(KindConcurrency, backgroundNoteDetail, cc.in.Pos))
	}
	for _, c := range cs {
		fn := s.eng.prog.ByID[c.ID]
		args := make([]*sg.Value, len(fn.Params))
		first := firstParam(c)
		if c.Env != nil {
			args[0] = c.Env
		}
		for k := first; k < len(args); k++ {
			if k-first < len(with) {
				args[k] = with[k-first]
			} else {
				args[k] = &sg.Value{Kind: sg.KUndef}
			}
		}
		var bindings []*sg.Value
		if c.Make != nil {
			bindings = c.Make.Args
		}
		x := &callCtx{in: cc.in, args: args, roots: cc.roots, sym: cc.sym, rd: rd}
		if row.Mode == model.CallModeGo {
			x.goEnv = c.Env // copiedFreeVar judges the note of the callback by what the environment holds
		}
		s.applySummary(x, fn, bindings, notes, nil)
	}
}

// firstParam is the parameter of the function that takes the first operand of a row of calls: a closure of Rust takes its
// environment before it.
func firstParam(c sg.Closure) int {
	if c.Env != nil {
		return 1
	}
	return 0
}

// refParams says, for the k-th operand of a row of calls, whether a function that the row calls reads the object behind it:
// it takes it as a reference, or (Dart) as a value of no class (dartslot.go).
func (s *state) refParams(cs []sg.Closure) func(k int) bool {
	return func(k int) bool {
		for _, c := range cs {
			i := firstParam(c) + k
			if params := s.eng.prog.ByID[c.ID].Params; i < len(params) && (pointerLike(params[i]) || s.noClass(params[i])) {
				return true
			}
		}
		return false
	}
}

// rowOperands are what a row of calls calls the function with (`with`), and whether one of them is a cell of an operand. ref
// (nil: the function has no body) says which of them the function takes as a reference.
func (s *state) rowOperands(cc *callCtx, row model.CallRow, ref func(k int) bool) (with []*sg.Value, cellWith bool) {
	with = make([]*sg.Value, len(row.With))
	for k, t := range row.With {
		if sel, err := model.ParseSource(t); err == nil {
			with[k] = pick(cc.recv, cc.args, sel)
			if sel.Cell != "" && with[k] != nil {
				with[k], cellWith = s.cellOperand(cc, k, with[k], sel, ref != nil && ref(k)), true
			}
		}
		if with[k] == nil {
			with[k] = &sg.Value{Kind: sg.KUndef}
		}
	}
	return with, cellWith
}

// rowRedirect is where what the function called by a row of calls returns and throws goes.
func (s *state) rowRedirect(cc *callCtx, row model.CallRow) *redirect {
	rd := &redirect{noThrow: row.Mode == model.CallModeGo || row.Mode == model.CallModeDefer}
	if row.Ret != "" {
		rd.ret = s.callRowDests(cc, row.Ret)
	}
	return rd
}

// cellOperand is the value that fills a parameter of a callback with a cell of what an operand holds (`with: ["recv[]"]`): one
// value for the call and the parameter, whose locations are the cell of the operand's.
func (s *state) cellOperand(cc *callCtx, param int, operand *sg.Value, sel model.Selector, ref bool) *sg.Value {
	cell := sel.Cell
	k := cellWithKey{cc.in, param}
	v := s.cellWiths[k]
	if v == nil {
		v = &sg.Value{Kind: sg.KResult, Func: s.fn, Name: cellValue}
		if s.cellWiths == nil {
			s.cellWiths = map[cellWithKey]*sg.Value{}
		}
		s.cellWiths[k] = v
	}
	if s.capLocs == nil {
		s.capLocs = map[*sg.Value][]Loc{}
	}
	whole := append(append([]Loc(nil), s.locs(operand)...), s.pointeeOfInterface(operand)...)
	slots := suffix(whole, cell)
	s.capLocs[v] = slots
	if cell == "[]" {
		// an element that is a reference: the fields of the object are read through it, as through one that a loop read
		refs := s.elemPointees(slots)
		if ref {
			refs = s.elemRefLocs(slots)
		}
		s.capLocs[v] = append(refs, slots...)
	}
	if cell == "[]" && givesWholeOperand(cc.sym, sel) {
		// A list keeps what the closures that were put in it captured at its own level (a summary that returns or stores the
		// list does not put them below the element cell), so an element is the list as well as its cell: the callback reads
		// the function it is given, and what that function captured. A map is not given the whole: its keys are not values.
		s.capLocs[v] = append(s.capLocs[v], whole...)
	}
	return v
}

// givesWholeOperand says whether a callback that is given a cell of the operand sel of the symbol is given the whole operand
// as well: the operand is a list or a set, not a map. A row cannot say which it is (`recv[]` is also the values of a map), so
// the symbols are named here, and TestDartCellRowsAreDecided holds them to the built-in rows.
func givesWholeOperand(sym string, sel model.Selector) bool {
	if sym == "dart:core#Function.apply" {
		// the positional arguments (arg1) are a list; the named ones (arg2) are a map
		return sel.Kind == model.SelArg && sel.Index == 1
	}
	return elementsOfIterable(sym)
}

// elementsOfIterable says whether the members of the library that the symbol names give a callback an element of the receiver
// (an Iterable of Dart, its lists and sets, and the extensions of package:collection on it), as opposed to the values of a map.
func elementsOfIterable(sym string) bool {
	return strings.HasPrefix(sym, "dart:core#Iterable.") || strings.HasPrefix(sym, "dart:core#List.") ||
		strings.HasPrefix(sym, "dart:core#Set.") || strings.HasPrefix(sym, "package:collection/src/iterable_extensions.dart#IterableExtension.")
}

type cellWithKey struct {
	in    *sg.Instr
	param int
}

// callRowDests are the places that a row of calls names with a selector of the call: the result, or what an operand holds.
func (s *state) callRowDests(cc *callCtx, t string) []Loc {
	sel, err := model.ParseDest(t)
	if err != nil || sel.Content || sel.Part != "" {
		return nil
	}
	if sel.Cell != "" {
		// a cell of what the operand holds (`recv[]`: the values of a map)
		v := pick(cc.recv, cc.args, sel)
		if v == nil {
			return nil
		}
		return suffix(append(append([]Loc(nil), s.locs(v)...), s.pointeeOfInterface(v)...), sel.Cell)
	}
	if sel.Kind == model.SelResult {
		if sel.Index < len(cc.roots) {
			return suffixField([]Loc{{cc.roots[sel.Index], ""}}, sel.Field)
		}
		return nil
	}
	v := pick(cc.recv, cc.args, sel)
	if v == nil {
		return nil
	}
	return append(append([]Loc(nil), s.locs(v)...), s.pointeeOfInterface(v)...)
}

// applyMethodRow applies a row of calls that names a method (a provided method of a trait of the library calls a
// method of the same trait on its receiver: `Write::write_all` calls `write`). The implementations of the method that
// the program has are called, as a call of them is, with the receiver and what the row says (`with`; the positions
// count every operand, the receiver first). When the receiver is seen to be of one type, only that type's. The flows
// of the model (the library's own body, which is not read) are applied beside it.
func (s *state) applyMethodRow(cc *callCtx, row model.CallRow) {
	impls := s.eng.methodImpls(cc.sym, row.Method)
	if len(impls) == 0 {
		return
	}
	ops := cc.argv()
	if len(ops) == 0 {
		return
	}
	if t := receiverType(ops[0]); t != "" {
		var same []*sg.Func
		for _, fn := range impls {
			if self := implSelfType(fn.ID); self != "" && sameBase(self, withoutGenerics(t)) {
				same = append(same, fn)
			}
		}
		if len(same) > 0 {
			impls = same
		} else if stdLeafType(t) {
			// a type of the standard library that writes by itself (a `Vec<u8>`, a `String`) has its own method: the
			// project's implementations are of other types. A wrapper that hands the call to what it holds (a
			// `Box<W>`, an `Rc`) may have one of them inside: when what it holds is not seen (heldType), all of them
			// stay
			return
		}
	}
	// A receiver that is a parameter of this function (a `&mut dyn Write` given to it): which implementation it is
	// is for the callers to say, each by what it passed (dispatchGuards says the same of a call through an interface).
	guards := s.methodRowGuards(cc, ops[0], impls)
	with := make([]*sg.Value, 1, 1+len(row.With))
	with[0] = ops[0]
	for _, t := range row.With {
		var v *sg.Value
		if sel, err := model.ParseSelector(t); err == nil && sel.Kind == model.SelArg && !sel.All && sel.Index < len(ops) {
			v = ops[sel.Index]
		} else if err == nil && sel.Kind == model.SelRecv {
			v = ops[0]
		}
		if v == nil {
			v = &sg.Value{Kind: sg.KUndef}
		}
		with = append(with, v)
	}
	var notes []*Uncertainty
	if len(impls) > 1 {
		d := s.newNote(cc.in, KindDynamicDispatch, cc.sym+" calls "+row.Method+" of its receiver, which has several implementations", cc.sym)
		for _, fn := range impls {
			d.Candidates = append(d.Candidates, fn.ID)
		}
		sort.Strings(d.Candidates)
		notes = append(notes, d)
	}
	for _, fn := range impls {
		args := make([]*sg.Value, len(fn.Params))
		for k := range args {
			if k < len(with) {
				args[k] = with[k]
			} else {
				args[k] = &sg.Value{Kind: sg.KUndef}
			}
		}
		x := &callCtx{in: cc.in, args: args, roots: cc.roots, sym: cc.sym}
		s.applySummary(x, fn, nil, notes, guards[fn])
	}
}

// methodRowKey keys the guards of the method row of a call (the call has its own, dispatchGuards, apart).
type methodRowKey struct{ in *sg.Instr }

// methodRowGuards are the guards of the implementations that applyMethodRow applies, when the receiver is a parameter of the
// function: the flow through an implementation is real only if the caller's value has that type.
func (s *state) methodRowGuards(cc *callCtx, recv *sg.Value, impls []*sg.Func) map[*sg.Func][]Guard {
	if recv == nil || recv.Kind != sg.KParam || len(impls) == 0 {
		return nil
	}
	if m, ok := s.eng.dispatch.Load(methodRowKey{cc.in}); ok {
		return m.(map[*sg.Func][]Guard)
	}
	out := s.makeDispatchGuards(cc, recv, "", impls, false)
	s.eng.dispatch.Store(methodRowKey{cc.in}, out)
	return out
}

// receiverType is the type of the object that a receiver was made of right there: the type of the first value, through
// the copies and the conversions to a trait object, that is not a trait object itself ("" when the receiver is not made
// here, or is a trait object all the way).
func receiverType(v *sg.Value) string {
	for i := 0; i < 8 && v != nil; i++ {
		if t := string(v.Type); t != "" && !strings.Contains(t, "dyn ") {
			if isStdType(t) && !stdLeafType(t) {
				// a wrapper (a `Box<W>`) hands a call to what it holds: the type that it holds, when it is seen
				if h := heldType(v); h != "" {
					return h
				}
			}
			return t
		}
		if v.Kind != sg.KResult || v.Instr == nil || len(v.Instr.Args) != 1 {
			return ""
		}
		switch v.Instr.Op {
		case ir.OpCopy, ir.OpConvert:
			v = v.Instr.Args[0]
		default:
			return ""
		}
	}
	return ""
}

// methodImpls are the implementations that the program has (its own code, not its dependencies) of the method of
// the trait that a symbol is a method of: for `std::io::Write::write_all` and `write`, the functions
// `<T as std::io::Write>::write`.
func (e *Engine) methodImpls(sym, method string) []*sg.Func {
	i := strings.LastIndex(sym, "::")
	if i < 0 {
		return nil
	}
	trait := sym[:i]
	e.implsOnce.Do(func() {
		e.implsIndex = map[string][]*sg.Func{}
		for _, fn := range e.prog.Funcs {
			if fn.Dep || !strings.HasPrefix(fn.ID, "<") {
				continue
			}
			tr, m, ok := splitImplID(fn.ID)
			if ok {
				k := lastSegment(tr) + "::" + m
				e.implsIndex[k] = append(e.implsIndex[k], fn)
			}
		}
	})
	var out []*sg.Func
	for _, fn := range e.implsIndex[lastSegment(trait)+"::"+method] {
		if tr, _, _ := splitImplID(fn.ID); sameTraitPath(tr, trait) {
			out = append(out, fn)
		}
	}
	return out
}

// implSelfType is the type an impl method is of, without its generic arguments (`<a::T<u8> as b::Tr>::m` is `a::T`).
func implSelfType(id string) string {
	i := strings.Index(id, " as ")
	if !strings.HasPrefix(id, "<") || i < 0 {
		return ""
	}
	return withoutGenerics(id[1:i])
}

func withoutGenerics(t string) string {
	if j := strings.IndexByte(t, '<'); j >= 0 {
		return t[:j]
	}
	return t
}

// splitImplID splits `<Type as path::Trait<A>>::method` into the path of the trait (without its generic
// arguments) and the method.
func splitImplID(id string) (trait, method string, ok bool) {
	depth, as, end := 0, -1, -1
	for i := 0; i < len(id); i++ {
		switch id[i] {
		case '<':
			depth++
		case '>':
			depth--
			if depth == 0 {
				end = i
			}
		case ' ':
			if depth == 1 && as < 0 && strings.HasPrefix(id[i:], " as ") {
				as = i + 4
			}
		}
		if end >= 0 {
			break
		}
	}
	if as < 0 || end < 0 || !strings.HasPrefix(id[end:], ">::") {
		return "", "", false
	}
	trait = id[as:end]
	if j := strings.IndexByte(trait, '<'); j >= 0 {
		trait = trait[:j]
	}
	method = id[end+3:]
	if j := strings.IndexAny(method, "<:"); j >= 0 {
		method = method[:j]
	}
	return trait, method, trait != "" && method != ""
}

func lastSegment(path string) string {
	if i := strings.LastIndex(path, "::"); i >= 0 {
		return path[i+2:]
	}
	return path
}

// sameTraitPath: two paths name one trait when they are equal, or both are of the standard library (where it is
// defined, `core::fmt::Write`; where it is used, `std::fmt::Write`) and end in the same two names.
func sameTraitPath(a, b string) bool {
	if a == b {
		return true
	}
	std := func(p string) bool {
		return strings.HasPrefix(p, "std::") || strings.HasPrefix(p, "core::") || strings.HasPrefix(p, "alloc::")
	}
	if !std(a) || !std(b) {
		return false
	}
	// the module that the standard library puts it in is the second name (`core::iter::traits::iterator::Iterator` is `std::iter::Iterator`)
	sa, sb := strings.Split(a, "::"), strings.Split(b, "::")
	return len(sa) >= 3 && len(sb) >= 3 && sa[1] == sb[1] && sa[len(sa)-1] == sb[len(sb)-1]
}

// coveredByModel reports whether every use of the closure made here, other than a call right here, is as the
// function that a row of calls of a model makes concrete: the call applies its summary with its captured values
// bound, and applying it where it is made as well would count it twice (assumed_call is for what is not seen).
func (s *state) coveredByModel(mk *sg.Instr) bool {
	rules := s.eng.rules
	if rules == nil || (len(rules.Calls) == 0 && !rules.HasDeclared()) || len(mk.Dsts) != 1 {
		return false
	}
	useIndex := s.uses()
	seen := map[*sg.Value]bool{}
	work := []*sg.Value{mk.Dsts[0]}
	for len(work) > 0 {
		x := work[len(work)-1]
		work = work[:len(work)-1]
		if seen[x] {
			continue
		}
		seen[x] = true
		for _, u := range useIndex[x] {
			switch {
			case u.Op == ir.OpCall && u.Callee != nil && u.Callee.Kind == ir.CalleeValue && len(u.Args) > 0 && u.Args[0] == x && !hasValue(u.Args[1:], x):
				// called right here
			case u.Op == sg.OpPhi, u.Op == ir.OpCopy && u.IR != nil && !u.IR.View && len(u.Args) == 1:
				work = append(work, u.Dsts...)
			case u.Op == ir.OpCall && s.givenToModel(u, x):
			case u.Op == ir.OpConvert && len(u.Dsts) == 1 && sg.Unboxed(u.Dsts[0]) != u.Dsts[0] && len(useIndex[u.Dsts[0]]) > 0:
				work = append(work, u.Dsts[0]) // made an interface: a row of calls may be given it
			default:
				return false
			}
		}
	}
	return true
}

// givenToModel reports whether the call has the value, once, as the function of a row of calls that is made
// concrete.
func (s *state) givenToModel(u *sg.Instr, x *sg.Value) bool {
	if u.Callee == nil {
		return false
	}
	n := 0
	for _, a := range u.Args {
		if a == x {
			n++
		}
	}
	if n != 1 {
		return false
	}
	recv, args := u.Recv(), u.CallArgs()
	for _, r := range s.eng.callRowsFor(u, u.Callee.Symbol) {
		sel, err := model.ParseSelector(r.row().Fn)
		if err != nil || pick(recv, args, sel) != x {
			continue
		}
		if _, ok := s.eng.rowCallbacksOf(x); ok {
			return true
		}
	}
	return false
}

func hasValue(vs []*sg.Value, x *sg.Value) bool {
	for _, v := range vs {
		if v == x {
			return true
		}
	}
	return false
}

// isStdType: the type is a path of the standard library (std, alloc, core), not a type parameter or a type of the project.
func isStdType(t string) bool {
	for _, p := range []string{"std::", "alloc::", "core::", "&std::", "&mut std::", "&alloc::", "&mut alloc::", "&core::", "&mut core::"} {
		if strings.HasPrefix(t, p) {
			return true
		}
	}
	return false
}
