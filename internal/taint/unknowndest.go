package taint

import (
	"fmt"
	"slices"
	"strings"

	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/model"
	"github.com/yagihash/rivus/internal/sg"
)

// A write through a reference reaches every name of the object only when the analysis can tell which objects the
// reference holds. It can for what the function makes, for the address of a variable and for what the caller gives (the
// summary of the function takes the write to the caller's argument). It cannot, or only in part, for a reference taken
// from a package variable, from a type assertion of a value that is not a parameter, or from what a function returns
// that did not make it (in Dart also from a field typed by a type parameter, from a list or a map of objects of
// dart:async and from a sink of a StreamController kept in a variable): another name of the object may not see the write. A write of data that rivus follows through
// such a reference leaves a note, so that the miss is not silent. Nothing is added or taken from the findings.
//
// In Go the same holds for a reference read out of an object that a function made, when one of what the function was given
// is not told, and for a write through a branch that joins what a row with alias returned (joinsRow).
//
// In Go the reference may also be held: what a called function or a model writes through an interface that this function
// stored in a variable, a field or an element (noteUnfollowedHeld, noteHeldInModelDest).
//
// unknownOrigin is the one place that decides it for a reference, and aliasRowOrigin for what is passed to a call that
// keeps it (a row with alias, a function that returns what it makes); noteUnknownDest is called where a write is applied (a
// store of the function, the write of a callee's summary, the write of a model).

// originQuestion is what a search for an origin asks of a value. The answers differ, so a value met again is walked once
// for each question that was not asked of it yet.
type originQuestion uint8

const (
	askedDirect  originQuestion = iota // unknownOrigin of the reference written through itself
	askedThrough                       // unknownOrigin of one that the reference was read out of
	askedIface                         // ifaceLeafOrigin, of the object of an interface value
)

// askedOrigins are the questions that one search has asked, which ends its walk round a loop.
type askedOrigins map[askedOrigin]bool

type askedOrigin struct {
	v *sg.Value
	q originQuestion
}

// first says whether q is asked of v for the first time, and keeps that it was.
func (a askedOrigins) first(v *sg.Value, q originQuestion) bool {
	k := askedOrigin{v, q}
	if a[k] {
		return false
	}
	a[k] = true
	return true
}

// unknownOrigin says where the reference v comes from when the analysis cannot tell which objects it holds, and ""
// when it can. through says that v is not the reference written through itself, but one that it was read out of.
func (s *state) unknownOrigin(v *sg.Value, through bool, asked askedOrigins) string {
	// (a φ has no instruction of the IR)
	if v == nil || v.Instr == nil || !(v.Kind == sg.KResult && v.Instr.IR != nil || v.Kind == sg.KPhi && s.isGo) {
		return ""
	}
	q := askedDirect
	if through {
		q = askedThrough
	}
	if !asked.first(v, q) {
		return ""
	}
	in := v.Instr
	first := func(vals []*sg.Value) string {
		for _, a := range vals {
			if o := s.unknownOrigin(a, through, asked); o != "" {
				return o
			}
		}
		return ""
	}
	switch in.Op {
	case ir.OpCopy, ir.OpConvert, ir.OpAddrOf, sg.OpPhi:
		if in.Op == ir.OpCopy && len(in.Args) == 1 && isSinkView(in.Args[0]) {
			return "the sink of a StreamController that is kept in a variable"
		}
		if s.joinsRow(v, map[*sg.Value]bool{}) {
			return joinedRowOrigin
		}
		return first(in.Args)
	case ir.OpGlobalLoad:
		name := in.IR.Global
		if !s.heldGlobal(name) {
			return ""
		}
		// written by the name of the variable, what it alone holds is read by that name
		if !through && !s.eng.sharedGlobals()[name] {
			return ""
		}
		return "the package variable " + name
	case ir.OpLoad, ir.OpFieldLoad, ir.OpIndexLoad:
		if len(in.Args) == 0 {
			return ""
		}
		// Dart: what a type parameter types is read with no class, and an object of dart:async that is taken out of a
		// list or a map is the place in the list, not the object that was put there
		if in.Op == ir.OpFieldLoad && in.IR.Operator == "erased" {
			return "a field whose type is a type parameter"
		}
		if in.Op == ir.OpIndexLoad && asyncHolder(v) {
			return "an element of a list or a map"
		}
		if o := s.unknownOrigin(in.Args[0], true, asked); o != "" {
			return o
		}
		return s.unknownHeld(in.Args[0], asked)
	case ir.OpTypeAssert:
		if len(in.Args) == 0 || onlyParams(in.Args[0], map[*sg.Value]bool{}) {
			return ""
		}
		// out of a slot of a container or a struct, which assertedPointees follows
		if direct, alias := s.assertedPointees(v); len(direct)+len(alias) > 0 {
			// out of a variable read through its address: one pointer that is followed does not say that all are
			if load := loadedValue(in.Args[0]).Instr; load == nil || load.Op != ir.OpLoad ||
				s.heldFollowed(load.Args[0], nil, asked) {
				return ""
			}
		}
		return "a type assertion"
	case ir.OpCall:
		if in.Callee == nil {
			return ""
		}
		if builtinName(in) == "append" {
			return first(in.Args)
		}
		if builtinName(in) != "" {
			return ""
		}
		if args, ok := s.eng.aliasRowArgs(s.fn, in); ok {
			for _, a := range args {
				if o := s.aliasRowOrigin(a, asked); o != "" {
					return o
				}
			}
			return ""
		}
		idx := 0
		for i, d := range in.Dsts {
			if d == v {
				idx = i
			}
		}
		fns, _ := s.callees(in)
		body := false
		for _, f := range fns {
			// a function with no body is a model (it says what it returns) or has a note of its own
			if f.fn == nil {
				continue
			}
			if !s.eng.returnsMade(f.fn, idx) {
				return "what " + f.id + " returns"
			}
			body = true
		}
		// what is read out of the object that a function made may be what the function was given
		if through && body && s.isGo {
			return s.passedOrigin(in, asked)
		}
	}
	return ""
}

// passedOrigin is aliasRowOrigin of the first of what the call is given that has one: what a function that makes an object
// is given, the object may hold.
func (s *state) passedOrigin(in *sg.Instr, asked askedOrigins) string {
	for _, a := range in.Args {
		vals := []*sg.Value{a}
		if elems := s.variadicElems(a); len(elems) > 0 {
			vals = elems
		}
		for _, v := range vals {
			// only a reference can be written through
			if v.Class != ir.ClassInterface && !pointerLike(v) {
				continue
			}
			if o := s.aliasRowOrigin(v, asked); o != "" {
				return o
			}
		}
	}
	return ""
}

const joinedRowOrigin = "a branch that joins what a row with alias returns"

// joinsRow says whether v is a φ that takes, on some branch, an interface value that a row with alias returned: a write
// through such a φ is not taken to what the row's argument refers to, whether or not that can be told.
func (s *state) joinsRow(v *sg.Value, seen map[*sg.Value]bool) bool {
	v = unconverted(v)
	if v == nil || v.Kind != sg.KPhi || v.Instr == nil || seen[v] {
		return false
	}
	seen[v] = true
	for _, a := range v.Instr.Args {
		if call, _, ok := s.madeByRow(a); ok && call.Dsts[0].Class == ir.ClassInterface || s.joinsRow(a, seen) {
			return true
		}
	}
	return false
}

// unknownHeld is unknownOrigin of what was stored in the local variable that base is (a part of): a copy of a package
// variable holds the references of the variable.
func (s *state) unknownHeld(base *sg.Value, asked askedOrigins) string {
	cell := allocOf(base)
	if cell == nil {
		return ""
	}
	for _, st := range s.stores {
		if len(st.Args) < 2 || allocOf(st.Args[0]) != cell {
			continue
		}
		if o := s.unknownOrigin(st.Args[len(st.Args)-1], true, asked); o != "" {
			return o
		}
	}
	return ""
}

// isSinkView reports whether v is what `.sink` of a StreamController gives: another name of the controller, which the
// analysis follows only where it is written to directly.
func isSinkView(v *sg.Value) bool {
	return v != nil && v.Kind == sg.KResult && v.Instr != nil && v.Instr.Op == ir.OpCall &&
		v.Instr.Callee != nil && v.Instr.Callee.Symbol == "dart:async#StreamController.sink"
}

// allocOf is the local variable that v is the address of, or of a part of (nil: none).
func allocOf(v *sg.Value) *sg.Value {
	for i := 0; i < 8 && v != nil && v.Kind == sg.KResult && v.Instr != nil; i++ {
		switch v.Instr.Op {
		case ir.OpAlloc:
			return v
		case ir.OpAddrOf, ir.OpCopy:
			if len(v.Instr.Args) == 0 {
				return nil
			}
			v = v.Instr.Args[0]
		default:
			return nil
		}
	}
	return nil
}

// onlyParams reports whether the value is a parameter or a captured variable on every branch.
func onlyParams(v *sg.Value, seen map[*sg.Value]bool) bool {
	if v == nil {
		return false
	}
	if v.Kind == sg.KParam || v.Kind == sg.KFreeVar || v.Kind == sg.KConst || seen[v] {
		return true
	}
	seen[v] = true
	if v.Kind != sg.KResult || v.Instr == nil {
		return false
	}
	switch v.Instr.Op {
	case ir.OpCopy, ir.OpConvert, sg.OpPhi:
		for _, a := range v.Instr.Args {
			if !onlyParams(a, seen) {
				return false
			}
		}
		return true
	}
	return false
}

// calledIDs are the functions that a call can reach: its static callee, or every candidate of a dynamic call.
func calledIDs(in *sg.Instr) []ir.FuncID {
	if in.StaticID != "" {
		return []ir.FuncID{in.StaticID}
	}
	return in.Candidates
}

// returnsMade reports whether the i-th result of fn is always a value that fn, or a function of this kind that it calls,
// makes. It does not look at what fn does with the object before it returns it: one that fn also stores somewhere else
// (a registry) still counts as made, and a write to the result has no note.
func (e *Engine) returnsMade(fn *sg.Func, i int) bool {
	k := freshKey{fn, i}
	if r, ok := e.madeResults.Load(k); ok {
		return r.(bool)
	}
	r := e.allMade(fn, i, map[freshKey]bool{})
	e.madeResults.Store(k, r)
	return r
}

func (e *Engine) allMade(fn *sg.Func, i int, busy map[freshKey]bool) bool {
	k := freshKey{fn, i}
	if busy[k] {
		return true
	}
	busy[k] = true
	seen := map[*sg.Value]bool{}
	var made func(v *sg.Value) bool
	made = func(v *sg.Value) bool {
		if v == nil || v.Kind == sg.KConst || v.Kind == sg.KUndef || seen[v] {
			return true
		}
		seen[v] = true
		if v.Kind != sg.KResult || v.Instr == nil {
			return false
		}
		in := v.Instr
		switch in.Op {
		case ir.OpAlloc, ir.OpMakeClosure, ir.OpBinop, ir.OpUnop, ir.OpConst:
			return true
		case ir.OpCopy, ir.OpConvert, ir.OpAddrOf, sg.OpPhi:
			for _, a := range in.Args {
				if !made(a) {
					return false
				}
			}
			return true
		case ir.OpCall:
			if isSinkView(v) {
				return len(in.Args) > 0 && made(in.Args[0])
			}
			// a call with no body to read (outside the program, a model) has no names for it that are followed
			for j, d := range in.Dsts {
				if d != v {
					continue
				}
				for _, id := range calledIDs(in) {
					if f := e.prog.ByID[string(id)]; f != nil && !e.allMade(f, j, busy) {
						return false
					}
				}
				return true
			}
		}
		return false
	}
	for _, b := range fn.Blocks {
		for _, in := range b.Instrs {
			if in.Op == sg.OpReturn && i < len(in.Args) && !made(in.Args[i]) {
				return false
			}
		}
	}
	return true
}

const unknownDestDetail = "data that rivus follows is written through a reference taken from %s: rivus cannot tell every object it refers to, so a read of the same object by another name may not see this write; check what else reads the object written here"

// noteUnknownDest keeps, for sayUnknownDests, a write of what carries something through the reference dest.
func (s *state) noteUnknownDest(in *sg.Instr, dest *sg.Value) {
	if !s.isGo && ir.LangOf(ir.FuncID(s.fn.ID)) != ir.LangDart {
		return
	}
	if o := s.unknownOrigin(dest, false, askedOrigins{}); o != "" {
		s.keepUnknownDest(in, o)
	}
}

// noteUnfollowedHeld is noteUnknownDest for what a called function writes at path below the argument v, through a
// reference that is held there: in the variable at v, or in a field or an element of what v refers to. The callee leaves it
// to its caller to say what the reference is.
func (s *state) noteUnfollowedHeld(in *sg.Instr, v *sg.Value, path string) {
	if !s.isGo || s.unknownDests[in] || !strings.Contains(path, "/*") {
		return
	}
	// what a function made holds what it was given
	if callOrBranch(v) {
		if o := s.unknownOrigin(v, true, askedOrigins{}); o != "" {
			s.keepUnknownDest(in, o)
			return
		}
	}
	segs := strings.Split(path[1:], "/")
	if segs[0] == "*" && s.holdsInterface(v) {
		// the variable itself: nothing else may store in it either
		if !s.heldFollowed(v, in, askedOrigins{}) {
			s.keepUnknownDest(in, "a type assertion")
		}
		return
	}
	if s.storedUnfollowed(s.placesOf(v, map[*sg.Value]bool{}), segs, askedOrigins{}) {
		s.keepUnknownDest(in, "a type assertion")
	}
}

// noteHeldInModelDest is noteUnfollowedHeld for what a model writes to the argument v, a pointer to an interface variable
// (`json.Unmarshal(b, &x)` with `x any`): the write goes through what the variable holds. Only what this function stores
// in the variable is judged, since one that holds nothing gets a new object, which no other name has.
func (s *state) noteHeldInModelDest(in *sg.Instr, v *sg.Value) {
	if !s.isGo || s.unknownDests[in] {
		return
	}
	ptrs := ifacePointers(v)
	if pointerLike(v) {
		ptrs = []*sg.Value{v}
	}
	for _, p := range ptrs {
		if s.holdsInterface(p) && s.storedUnfollowed(s.locs(p), []string{"*"}, askedOrigins{}) {
			s.keepUnknownDest(in, "an interface variable")
		}
	}
}

// storedUnfollowed says whether a write at path below the places at goes through an interface value that this function
// stored there and whose objects are not all told. path is the segments of an access path: a "*" is what a value stored
// in the places so far refers to.
func (s *state) storedUnfollowed(at []Loc, path []string, asked askedOrigins) bool {
	for len(path) > 0 && path[0] == "*" && len(at) > 0 {
		at = s.withCopies(at)
		for _, w := range s.storedAt(at) {
			if w.Class == ir.ClassInterface {
				if !s.valueFollowed(w, asked) {
					return true
				}
			} else if s.storedUnfollowed(s.locs(w), path[1:], asked) {
				return true
			}
		}
		path = path[1:]
	}
	return len(path) > 0 && len(at) > 0 && s.storedUnfollowed(s.placesBelow(at, path[0]), path[1:], asked)
}

// placesBelow are the places of the segment seg below the places at and what they were copied from (withCopies).
func (s *state) placesBelow(at []Loc, seg string) []Loc { return suffix(s.withCopies(at), seg) }

// withCopies are the places at and those they were copied from: a struct value stored whole, at a place or above it
// (`In{In: h}`, `b := a`), has the fields of the value it was loaded out of, and the result of append has the elements of
// its operands. A copied path is cut as every access path is, and no place is taken twice, so that `t = t.kids[0]` ends.
func (s *state) withCopies(at []Loc) []Loc {
	var all []Loc
	seen := map[Loc]bool{}
	add := func(r Root, path string) {
		path, _ = s.trunc(path, s.k())
		if l := (Loc{r, path}); !seen[l] {
			seen[l] = true
			all = append(all, l)
		}
	}
	for _, l := range at {
		add(l.Root, l.Path)
	}
	for i := 0; i < len(all); i++ {
		at := all[i]
		for _, slot := range s.storedSlotsOf(at.Root) {
			r, off, _ := pathMatch(at.Path, slot.path)
			if r != relSame && r != relAbove || slot.v.Class == ir.ClassInterface || pointerLike(slot.v) {
				continue
			}
			for _, l := range s.loadedFrom(slot.v, map[*sg.Value]bool{}) {
				add(l.Root, l.Path+at.Path[off:])
			}
		}
		if r := at.Root.V; r != nil && r.Kind == sg.KResult && r.Instr != nil && r.Instr.Op == ir.OpCall && builtinName(r.Instr) == "append" {
			for _, a := range r.Instr.Args {
				for _, l := range s.locs(a) {
					add(l.Root, l.Path+at.Path)
				}
			}
		}
	}
	return all
}

// placesOf are the places that hold the fields and the elements of v: what it refers to and, for a struct that is a value
// (an argument, a value receiver), what it was loaded out of. seen ends the walk round a loop.
func (s *state) placesOf(v *sg.Value, seen map[*sg.Value]bool) []Loc {
	if pointerLike(v) || v.Class == ir.ClassInterface {
		return s.locs(v)
	}
	return append(slices.Clone(s.locs(v)), s.loadedFrom(v, seen)...)
}

// loadedFrom are the places that the value v was read out of (none: it was not loaded): through a copy and every branch of
// a φ, out of an address, a field, an element or the step of a range.
func (s *state) loadedFrom(v *sg.Value, seen map[*sg.Value]bool) []Loc {
	if v == nil || (v.Kind != sg.KResult && v.Kind != sg.KPhi) || v.Instr == nil || seen[v] {
		return nil
	}
	seen[v] = true
	switch in := v.Instr; in.Op {
	case ir.OpCopy, sg.OpPhi:
		var out []Loc
		for _, a := range in.Args {
			out = append(out, s.loadedFrom(a, seen)...)
		}
		return out
	case ir.OpLoad:
		return s.locs(in.Args[0])
	case ir.OpFieldLoad:
		return suffix(s.placesOf(in.Args[0], seen), in.IR.Field)
	case ir.OpIndexLoad:
		return suffix(s.placesOf(in.Args[0], seen), "[]")
	case ir.OpCall:
		if isRangeValue(v) {
			return suffix(s.locs(in.Args[0]), "[]")
		}
	}
	return nil
}

// storedAt are the values that the stores of the function put in a place that may be one of at (pathMatch: "[]", a
// constant index and a constant key are compatible).
func (s *state) storedAt(at []Loc) []*sg.Value {
	var out []*sg.Value
	for _, l := range at {
		for _, slot := range s.storedSlotsOf(l.Root) {
			if r, _, _ := pathMatch(l.Path, slot.path); r == relSame {
				out = append(out, slot.v)
			}
		}
	}
	return out
}

// storedSlotsOf are the stores of the function (of a variable, a field or an element) below the root r. The index is made
// once: the locations are final where a write is applied.
func (s *state) storedSlotsOf(r Root) []storedSlot {
	if s.storedSlots == nil {
		s.storedSlots = map[Root][]storedSlot{}
		for _, b := range s.fn.Blocks {
			for _, in := range b.Instrs {
				if in.Op != ir.OpStore && in.Op != ir.OpFieldStore && in.Op != ir.OpIndexStore || len(in.Args) < 2 {
					continue
				}
				for _, l := range s.slotsOf(in) {
					s.storedSlots[l.Root] = append(s.storedSlots[l.Root], storedSlot{l.Path, storedValue(in)})
				}
			}
		}
	}
	return s.storedSlots[r]
}

// storedSlot is a value that a store of the function put at a path below a root.
type storedSlot struct {
	path string
	v    *sg.Value
}

// valueFollowed says whether a write through what the stored value v refers to reaches every object that it may be: v is
// made only of interface parameters, which the caller says of its own, and of pointers whose objects are all told.
func (s *state) valueFollowed(v *sg.Value, asked askedOrigins) bool {
	for _, p := range collectIfacePointers(v, map[*sg.Value]bool{}, nil) {
		// a struct put into an interface holds no reference of its own to tell (its pointers are followed through the copy)
		if p.Kind != sg.KParam && !madeOfStruct(p) && !(pointerLike(p) && s.unknownOrigin(p, true, asked) == "") {
			return false
		}
	}
	return true
}

func (s *state) keepUnknownDest(in *sg.Instr, origin string) {
	if s.unknownDests == nil {
		s.unknownDests = map[*sg.Instr]bool{}
	}
	if !s.unknownDests[in] {
		s.unknownDests[in] = true
		s.unknownWrites = append(s.unknownWrites, unknownWrite{in, origin})
	}
}

// heldFollowed says whether a write through what the interface variable at addr holds reaches every object that it may be.
// Nothing but a load, a store and the call at (the one that is applied; nil: none) may use the address, since what
// another instruction stores there is not seen; and every value that is stored in it here is an interface parameter, or a
// pointer made into an interface whose objects are all told (unknownOrigin). A parameter or a captured variable holds the
// caller's value besides, which the caller says of its own (noteUnfollowedHeld); a local variable holds only what is stored.
func (s *state) heldFollowed(addr *sg.Value, at *sg.Instr, asked askedOrigins) bool {
	callers := addr.Kind == sg.KParam || addr.Kind == sg.KFreeVar
	if !callers && !isAlloc(addr) || addrEscapes(s.fn, addr, at) {
		return false
	}
	stored := callers
	for _, st := range s.stores {
		if len(st.Args) < 2 || st.Args[0] != addr {
			continue
		}
		if !s.valueFollowed(st.Args[len(st.Args)-1], asked) {
			return false
		}
		stored = true
	}
	return stored
}

type unknownWrite struct {
	in     *sg.Instr
	origin string
}

// sayUnknownDests makes the notes, after every other note of the function: a place has one note of a kind, and one that
// says what happens at that write tells more than this one.
func (s *state) sayUnknownDests() {
	said := map[ir.Pos]bool{}
	for _, u := range s.uncertain {
		if u.Kind == KindUnsupported {
			said[u.pos] = true
		}
	}
	for _, w := range s.unknownWrites {
		if !said[w.in.Pos] {
			said[w.in.Pos] = true
			s.newNote(w.in, KindUnsupported, fmt.Sprintf(unknownDestDetail, w.origin), "")
		}
	}
}

// noteUnknownVarargs is noteUnknownDest for the variadic arguments that a model writes to.
func (s *state) noteUnknownVarargs(cc *callCtx, sel model.Selector) {
	elems, ok := s.varargElements(cc, sel)
	if !ok {
		elems = s.variadicElems(cc.args[len(cc.args)-1])
	}
	for _, e := range elems {
		s.noteUnknownDest(cc.in, e)
		s.noteHeldInModelDest(cc.in, e)
	}
}

// noteUnknownStore is noteUnknownDest for a store of the function, whose value is the last operand.
func (s *state) noteUnknownStore(in *sg.Instr) {
	if len(in.Args) >= 2 && len(s.flatten(s.locs(in.Args[len(in.Args)-1]))) > 0 {
		s.noteUnknownDest(in, in.Args[0])
	}
}

// sharedGlobals are the package variables that hold something another name has too: one that a function stores into the
// variable and also uses otherwise, or did not make. A variable that only ever holds what was made for it is not one.
func (e *Engine) sharedGlobals() map[string]bool {
	e.sharedOnce.Do(func() {
		e.shared = map[string]bool{}
		for _, fn := range e.prog.Funcs {
			var stores []*sg.Instr
			uses := map[*sg.Value][]*sg.Instr{}
			for _, b := range fn.Blocks {
				for _, in := range b.Instrs {
					if in.Op == ir.OpGlobalStore {
						stores = append(stores, in)
					}
				}
			}
			if len(stores) == 0 {
				continue
			}
			for _, b := range fn.Blocks {
				for _, in := range b.Instrs {
					for _, a := range in.Args {
						uses[a] = append(uses[a], in)
					}
				}
			}
			for _, st := range stores {
				if st.IR != nil && len(st.Args) == 1 && !e.ownOnly(st.Args[0], uses, map[*sg.Value]bool{}) {
					e.shared[st.IR.Global] = true
				}
			}
		}
	})
	return e.shared
}

// ownOnly reports whether v, stored into a package variable, is something made that nothing but the variable keeps.
func (e *Engine) ownOnly(v *sg.Value, uses map[*sg.Value][]*sg.Instr, seen map[*sg.Value]bool) bool {
	if v == nil || v.Kind == sg.KConst || v.Kind == sg.KUndef || seen[v] {
		return true
	}
	seen[v] = true
	if v.Kind != sg.KResult || v.Instr == nil {
		return false
	}
	in := v.Instr
	switch in.Op {
	case ir.OpConst:
		return true
	case ir.OpCopy, ir.OpConvert:
		if len(in.Args) != 1 || !e.ownOnly(in.Args[0], uses, seen) {
			return false
		}
	case ir.OpLoad:
		// a literal built through a local cell
		if len(in.Args) == 0 || !e.ownOnly(in.Args[0], uses, seen) {
			return false
		}
	case ir.OpAlloc, ir.OpMakeClosure:
	case ir.OpCall:
		for i, d := range in.Dsts {
			if d != v {
				continue
			}
			for _, id := range calledIDs(in) {
				if f := e.prog.ByID[string(id)]; f != nil && !e.returnsMade(f, i) {
					return false
				}
			}
		}
	default:
		return false
	}
	// every other use keeps another name of it, and what is put into it is its own too
	for _, u := range uses[v] {
		switch u.Op {
		case ir.OpGlobalStore:
		case ir.OpStore, ir.OpFieldStore, ir.OpIndexStore:
			if len(u.Args) < 2 || u.Args[0] != v && !isAlloc(u.Args[0]) || u.Args[0] == v && !e.ownOnly(u.Args[len(u.Args)-1], uses, seen) {
				return false
			}
		case ir.OpLoad, ir.OpAddrOf, ir.OpCopy:
			for _, d := range u.Dsts {
				if !e.ownOnly(d, uses, seen) {
					return false
				}
			}
		default:
			return false
		}
	}
	return true
}

func isAlloc(v *sg.Value) bool {
	return v != nil && v.Kind == sg.KResult && v.Instr != nil && v.Instr.Op == ir.OpAlloc
}
