package taint

import (
	"cmp"
	"slices"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/sg"
	"github.com/yagihash/rivus/internal/sites"
)

// Objects held in the fields of other objects.
//
// A class instance of Dart is a pointer, as is a `*T` of Go (which says less of it: paramStoreAliases). `Noter(st, out)` stores `st` into a field of the object it makes, and a
// method of that object writes `this.st.last = msg` (Go: a setter `b.o = o`, then `b.o.val = v`): the cell of the field holds a copy of
// `st`, so the write lands in the copy, and the caller that reads `st.last` does not see it. In one function ptrAlias (ptrcells.go) says
// where the pointer in a cell came from. The call is another function, so its summary says it as well: AliasOut, which a caller adds to
// its own ptrAlias (callAliases) before it works out the locations of its values.

// AliasOut says that the cell Path of the result (or of the parameter) Index holds a pointer to the object of the parameter Param
// (below TPath): what is written through the cell is written to that object as well.
type AliasOut struct {
	Kind  string // OutResult or OutParam
	Index int
	Path  string
	Param int
	TPath string
	// Held says that the cell holds a clone of the storage that the target is (`Rc::clone`): a write through either is a write through the
	// other, which a caller records as siblings (sibCells) and not only as a pointer.
	Held bool
	// Spare says which entries this one leaves its place to when a summary is full (boundAliases).
	Spare spareRank
	// Result is the other result of an aliasResult entry (Param is not used then).
	Result int
	// Global is the package variable that an aliasRetGlobal entry points to (Param is not used then).
	Global *sg.Value
}

// spareRank is which aliases of a summary are cut first when it is full: the higher, the sooner. An emitter that is added to
// what a summary says takes only the places that the older ones leave, so that no function loses an alias that was said before.
type spareRank uint8

const (
	spareNot         spareRank = iota // not spare: cut only after all the spare ones
	spareSome                         // an emitter that was added to what a summary says (fieldPointerAliases)
	spareShared                       // one added later still, which must not push out the spareSome ones either (sharedFieldAliases)
	spareElem                         // one added later, which must not push out any of those (the elements of getterAliases)
	spareIfaceElem                    // one added later, which must not push out any of those (ifaceElemAliases)
	spareCopied                       // one added later, which must not push out any of those (a copy in an object or a list)
	spareParamCopied                  // one added later, which must not push out any of those (paramCopyAliases)
	spareAppended                     // one added later, which must not push out any of those (appendedElemAliases)
	spareKept                         // the newest one, which must not push out any of those (keptResultAliases)
)

// paramIndexed says whether the Index of the entry is a parameter, whose cell it is about, and not a result: such an entry says
// nothing of what a result is.
func (a AliasOut) paramIndexed() bool {
	switch a.Kind {
	case OutParam, aliasParamCopy, aliasElemCopy, aliasElemHeld, aliasElemMade:
		return true
	}
	return false
}

// resultLost says whether an entry of all that is about a result is not in kept, what boundAliases left of it: a result that
// was said to be nothing but parameters may then be something else.
func resultLost(all, kept []AliasOut) bool {
	return slices.ContainsFunc(all, func(a AliasOut) bool {
		return !a.paramIndexed() && !slices.ContainsFunc(kept, func(k AliasOut) bool {
			a.Spare = k.Spare // (a repeat that differs in nothing else is the same entry: dedupAliases)
			return a == k
		})
	})
}

// aliasRetGlobal is the Kind of an AliasOut that says that the result itself is the address of a package variable (`return &G`, or a
// field of it: TPath): a write through what the caller got is a write to the variable, so it reaches the functions that read the
// variable, as a write in the function that owns it does. The entry has no parameter: Global is the variable.
const aliasRetGlobal = "retglobal"

// aliasRet is the Kind of an AliasOut that says that the result itself is a pointer into a parameter: the object that the function
// hands back is the one that it was given (an element of a list that it looked up, a field that it reads), not a new one. Path is
// empty; Param and TPath are where the pointer points.
const aliasRet = "ret"

// aliasCopy is the Kind of an AliasOut that says that the cell Path of the result Index is a copy of the struct that is at TPath
// of the parameter Param (`*a = *p`; Go): the pointers inside it are those of the original, and a field of it of its own is not.
// A caller records it as a copy (copyOf), not as a pointer.
const aliasCopy = "copy"

// aliasParamCopy is aliasCopy for a cell of a parameter: the cell Path of the parameter Index holds, after the call, a copy of the
// struct that is at TPath of the parameter Param (`a.in = r.in`; paramCopyAliases).
const aliasParamCopy = "paramcopy"

// aliasElemCopy says that the cell Path of the parameter Index, the elements of a slice that the function appended to, holds a copy
// of the struct that is at TPath of the parameter Param. It is read as aliasElemHeld is, and only for the interface values in it:
// it is not a copy in copyOf.
const aliasElemCopy = "elemcopy"

// aliasElemHeld says that the interface value in the cell Path of the parameter Index, a field of the elements of a slice that the
// function appended to, refers to what is at TPath of the parameter Param (appendedElemAliases). It is not a pointer in ptrAlias: the
// elements of all the calls are one cell, and what every callee writes through it would be written to each object that was ever
// appended, which multiplies the work of a program that subscribes many objects. So a caller reads it only for a value that it takes
// out of the cell itself (ifaceHeld).
const aliasElemHeld = "elemheld"

// aliasElemMade is aliasElemHeld for a value that the function made itself (`NewFile(m)`): the cell Path of the parameter Index
// holds an object that no name of the caller has, so the cell's own "/*" stands for it. A write through the value and a read of
// it meet there; what the object holds of the parameters is not followed.
const aliasElemMade = "elemmade"

// maxAliasOuts bounds the aliases a summary says, for every language (boundAliases is the one place that cuts): a function that makes
// more is not told apart from one that says the shortest of them (aliasSteps), those of the same length in the order of
// lessAliasOut. A function over the bound loses the writes through the others in its callers (a missed flow, not an extra one).
// The alias_limit record says which functions.
const maxAliasOuts = 32

// minAliasSteps is the depth at which aliasDepth cuts at the least: a Dart path has a "*" step between its fields (`a.b.c.d` is
// /b/*/c/*/d), so it is well over -k long, and a bound of 2k loses flows that are found without one.
const minAliasSteps = 12

// aliasDepth is the number of steps that the paths of an alias may have at the depth k (Options.K). A summary adds the path of
// an alias of its callee to the path of the argument, so where objects point at each other in a circle each pass of a recursion
// says aliases one turn longer, and the analysis never ends. An alias over the bound is left out whole, never cut: a cut path
// stands for everything below it, and makes the work grow instead.
func aliasDepth(k int) int { return max(4*k, minAliasSteps) }

// aliasSteps is the length of an alias: that of its longer path.
func aliasSteps(a AliasOut) int { return max(pathDepth(a.Path), pathDepth(a.TPath)) }

// boundAliases drops the repeats and the aliases of more than depth steps, and cuts the rest to maxAliasOuts: the entries of
// the highest Spare rank are cut first, then the longest, those of the same length in the order of lessAliasOut; deep and many say which of the
// two bounds left something out.
func boundAliases(out []AliasOut, depth int) (kept []AliasOut, deep, many bool) {
	sort.Slice(out, func(i, j int) bool { return lessAliasOut(out[i], out[j]) })
	out = dedupAliases(out)
	n := len(out)
	out = slices.DeleteFunc(out, func(a AliasOut) bool { return aliasSteps(a) > depth })
	deep = len(out) < n
	if len(out) > maxAliasOuts {
		slices.SortStableFunc(out, func(a, b AliasOut) int {
			return cmp.Or(cmp.Compare(a.Spare, b.Spare), cmp.Compare(aliasSteps(a), aliasSteps(b)))
		})
		out = out[:maxAliasOuts]
		sort.Slice(out, func(i, j int) bool { return lessAliasOut(out[i], out[j]) })
		many = true
	}
	return out, deep, many
}

// resultLocs are the places that each result of the function is made of (idx: which result), and calls f (when not nil) for each,
// with the value returned.
func (s *state) resultLocs(f func(i int, r *sg.Value, l Loc)) (rets []Loc, idx []int) {
	for _, b := range s.fn.Blocks {
		for _, in := range b.Instrs {
			if in.Op != sg.OpReturn {
				continue
			}
			for i, r := range in.Args {
				for _, l := range s.locs(r) {
					rets = append(rets, l)
					idx = append(idx, i)
					if f != nil {
						f(i, r, l)
					}
				}
			}
		}
	}
	return rets, idx
}

func lessAliasOut(a, b AliasOut) bool {
	if a.Kind != b.Kind {
		return a.Kind < b.Kind
	}
	if a.Index != b.Index {
		return a.Index < b.Index
	}
	if a.Path != b.Path {
		return a.Path < b.Path
	}
	if a.Param != b.Param {
		return a.Param < b.Param
	}
	if a.Result != b.Result {
		return a.Result < b.Result
	}
	if a.TPath != b.TPath {
		return a.TPath < b.TPath
	}
	if a.Held != b.Held {
		return !a.Held
	}
	if a.Global != b.Global {
		if a.Global == nil || b.Global == nil {
			return a.Global == nil
		}
		return a.Global.Less(b.Global)
	}
	return a.Spare < b.Spare // last: dedupAliases keeps the first of two that differ in this only
}

// aliasName is what the signature of a summary says of the target of an alias: the parameter, or the package variable.
func aliasName(a AliasOut) string {
	if a.Global != nil {
		return a.Global.Name
	}
	return strconv.Itoa(a.Param)
}

// retGlobalAliases are the aliasRetGlobal entries of this function: the results that are the address of a package variable (or of a
// field of one). Not an element of a container (`&G[i]`): which element it is is not told here.
func (s *state) retGlobalAliases() []AliasOut {
	var out []AliasOut
	for _, b := range s.fn.Blocks {
		for _, in := range b.Instrs {
			if in.Op != sg.OpReturn {
				continue
			}
			for i, r := range in.Args {
				if !pointerLike(r) {
					continue
				}
				for _, l := range s.locs(r) {
					if l.Root.V == nil || l.Root.V.Kind != sg.KGlobal || strings.Contains(l.Path, "[") {
						continue
					}
					out = append(out, AliasOut{Kind: aliasRetGlobal, Index: i, Global: l.Root.V, TPath: l.Path})
				}
			}
		}
	}
	return out
}

// summaryAliases are the aliases of this function that a caller needs: a cell of a parameter or of what is returned that holds a
// pointer to (a part of) a parameter. Every language gets the results that are (a part of) a package variable (retGlobalAliases).
// Dart, where every object is held by pointer, gets them all (slotAliasOuts), also through the objects that the function made
// (wrappedSlotAliases), the results that are a parameter too (aliasRet), the steps of the closure values (capSummaryAliases), an
// object that two cells of a result hold (sharedFieldAliases) and a result that a cell of a parameter holds as well
// (keptResultAliases); Go
// gets the parameters that the function itself stores, or appends, into a field of another, or puts into a slice or a channel that
// another is or holds (paramStoreAliases), what the structs that it appends to a field hold in their interface fields
// (appendedElemAliases), the same of what a function that it calls appended to a parameter (forwardedElemAliases), the copies of a
// struct of a parameter that it
// puts into a field of another (paramCopyAliases), the fields of a
// parameter that hold the pointer, or the address, of a field of another (fieldPointerAliases), of an object that it hands back by pointer or in an
// interface (constructorAliases, which also says the objects that are a copy of a struct of a parameter) or of a struct that it
// hands back by value (resultCellAliases), the results that are held in a field, or are an element, of a parameter (getterAliases)
// or are a parameter itself (paramResultAliases), the steps of the closure values that stand for the object of a parameter
// (capSummaryAliases), what the result of a constructor that it calls holds, where its own result holds it too (handedOnAliases),
// an object of the function that it puts into a field of a parameter and also hands back or puts into a field of another
// parameter (sharedObjectAliases), an object that two results are two ways to (resultObjectAliases) and one that two cells of a
// result hold (sharedFieldAliases); Rust gets the references it hands back (retSummaryAliases) and reads the cells of a result
// also through its copies (rustSlotAliases).
//
// Go says these relations by narrow emitters, one shape at a time, to keep the summaries small: one emitter that says all of
// ptrAlias more than doubled the work of the analysis of rivus itself.
func (s *state) summaryAliases(sum *Summary) []AliasOut {
	if ir.LangOf(ir.FuncID(s.fn.ID)) != ir.LangDart {
		var out []AliasOut
		var held heldGraph // what the walks of this summary know of ptrAlias, and whether one of them left something out
		if s.eng.prog.HasEnv {
			out = append(append(s.retSummaryAliases(), s.rustSlotAliases()...), s.rustSiblingAliases()...)
		} else {
			out = append(append(s.capSummaryAliases(sum), s.paramStoreAliases(&held)...), s.getterAliases()...)
			out = append(out, s.paramCopyAliases()...)
			out = append(out, s.forwardedElemAliases()...)
			out = append(out, s.resultCellAliases(&held)...)
			out = append(out, s.handedOnAliases(&held)...)
			out = append(out, s.sharedObjectAliases()...)
			out = append(out, s.resultObjectAliases()...)
			out = append(out, s.sharedFieldAliases(&held)...)
			self, only := s.paramResultAliases()
			out = append(out, self...)
			sum.ResultIsParam = only
		}
		out = append(out, s.retGlobalAliases()...)
		all := slices.Clone(out) // (boundAliases reorders and cuts out in place)
		out, sum.AliasesDeep, sum.AliasesCut = boundAliases(out, aliasDepth(s.eng.opts.K))
		if !s.eng.prog.HasEnv && s.fn.Recv {
			sum.Unfollowed = slices.DeleteFunc(distinctAliases(s.madeAliases(&held)), func(a AliasOut) bool { return slices.Contains(out, a) })
		}
		sum.AliasesDeep, sum.AliasesCut = sum.AliasesDeep || held.deep, sum.AliasesCut || held.many
		// (an entry of the result that was left out would leave the result without what it is; the cells of a parameter that a
		// recursive setter says one step longer in each turn do not)
		sum.ResultIsParam = sum.ResultIsParam && !held.deep && !held.many && !resultLost(all, out)
		return out
	}
	var out []AliasOut
	add := func(a AliasOut) { out = append(out, a) }
	// the locations that each result is made of: a cell below one of them is a cell of the result
	rets, idx := s.resultLocs(func(i int, r *sg.Value, l Loc) {
		if p, ok := s.paramRoot[l.Root]; ok && pointerLike(r) {
			add(AliasOut{Kind: aliasRet, Index: i, Param: p, TPath: l.Path})
		}
	})
	s.slotAliasOuts(rets, idx, add)
	var held heldGraph
	out = append(out, s.wrappedSlotAliases(&held, rets, idx)...)
	out = append(out, s.sharedFieldAliases(&held)...)
	out = append(out, s.keptResultAliases(rets, idx)...)
	// a singleton that a getter, a factory or a function hands out is the object of the static or top-level variable that holds it
	out = append(out, s.retGlobalAliases()...)
	out = append(out, s.capSummaryAliases(sum)...)
	out, sum.AliasesDeep, sum.AliasesCut = boundAliases(out, aliasDepth(s.eng.opts.K))
	sum.AliasesDeep, sum.AliasesCut = sum.AliasesDeep || held.deep, sum.AliasesCut || held.many
	// `return this`: the result is the argument (resultIsExactly)
	sum.ResultIsParam = s.eng.resultIsExactly(s.fn) && !sum.AliasesDeep && !sum.AliasesCut
	return out
}

// retSummaryAliases are the aliasRet entries only, for Rust: a function that hands back a reference into one of its parameters (`&self.0`)
// says where, so that its caller reads the result as the place of its own argument and keeps the shape of what is there.
func (s *state) retSummaryAliases() []AliasOut {
	var out []AliasOut
	s.resultLocs(func(i int, r *sg.Value, l Loc) {
		// not an element of a container (`&self.v[i]`): which element it is is not told here, and a caller that read its place
		// would find the cells of every element (the old flat result says that with its own note)
		if p, ok := s.paramRoot[l.Root]; ok && pointerLike(r) && !strings.Contains(l.Path, "[") {
			out = append(out, AliasOut{Kind: aliasRet, Index: i, Param: p, TPath: l.Path})
		}
	})
	return out
}

// callAliases adds to ptrAlias what the summaries of the functions called here say (Summary.Aliases): the cell of the result (or
// of an argument) that holds a pointer to another argument. Only the calls of one function (static, or through an interface that
// has one implementation), the constructors and the setters. It reports whether something was added.
func (s *state) callAliases(limit time.Time) (changed, inTime bool) {
	steps := 0
	for _, in := range s.aliasCalls {
		fns, bindings := s.callees(in)
		if len(fns) != 1 || fns[0].fn == nil {
			continue
		}
		sum := s.sumOf(fns[0].fn)
		if sum == nil || len(sum.Aliases) == 0 {
			continue
		}
		argv := append(append([]*sg.Value(nil), in.Args...), bindings...)
		for _, a := range sum.Aliases {
			if a.Kind == aliasSibling {
				if a.Index < len(in.Dsts) && s.addSiblings(Loc{own(in.Dsts[a.Index]), a.Path}, Loc{own(in.Dsts[a.Index]), a.TPath}) {
					changed = true
				}
				continue
			}
			if a.Kind == aliasResult {
				// (the one with an empty Path is of the result itself: sameResultLocs)
				if a.Path != "" && a.Index < len(in.Dsts) && a.Result < len(in.Dsts) {
					cell, held := Loc{own(in.Dsts[a.Index]), a.Path}, Loc{own(in.Dsts[a.Result]), a.TPath}
					if s.addAlias(cell, held) {
						changed = true
					}
					if a.TPath != "" {
						s.keepToldSame(cell, held)
					}
				}
				continue
			}
			if a.Param >= len(argv) || argv[a.Param] == nil || a.Kind == aliasRet || a.Kind == aliasRetGlobal || a.Kind == aliasIfaceElem {
				continue
			}
			if a.Kind == aliasCap {
				for _, t := range s.locs(argv[a.Param]) {
					if s.addCalleeCapAlias(in, fns[0].fn, a.Path, Loc{t.Root, t.Path + a.TPath}) {
						changed = true
					}
				}
				continue
			}
			if a.Kind == aliasCapCell {
				for _, c := range s.capCellsOf(in, a.Path) {
					if s.addCalleeCapAlias(in, fns[0].fn, a.Path, c) {
						changed = true
					}
					for _, t := range s.locs(argv[a.Param]) {
						if s.addAlias(c, Loc{t.Root, t.Path + a.TPath}) {
							changed = true
						}
					}
				}
				continue
			}
			if a.Kind == aliasElemMade {
				if a.Index < len(argv) && argv[a.Index] != nil {
					for _, l := range s.locs(argv[a.Index]) {
						cell := Loc{l.Root, l.Path + a.Path}
						if addElemHeld(&s.elemHeld, cell, Loc{cell.Root, cell.Path + "/*"}) {
							changed = true
						}
					}
				}
				continue
			}
			if a.Kind == aliasElemHeld || a.Kind == aliasElemCopy {
				if a.Index < len(argv) && argv[a.Index] != nil {
					held := &s.elemHeld
					targets := s.argReferents(argv[a.Param], a.TPath)
					if a.Kind == aliasElemCopy {
						held, targets = &s.elemCopies, s.throughPointers(targets)
					}
					for _, l := range s.locs(argv[a.Index]) {
						for _, t := range targets {
							if steps++; steps%aliasCheckEvery == 0 && s.after(limit) {
								return changed, false
							}
							if addElemHeld(held, Loc{l.Root, l.Path + a.Path}, t) {
								changed = true
							}
						}
					}
				}
				continue
			}
			if a.Kind == aliasCopy || a.Kind == aliasParamCopy {
				var dsts []Loc
				if a.Kind == aliasCopy {
					if a.Index < len(in.Dsts) {
						dsts = []Loc{{own(in.Dsts[a.Index]), a.Path}}
					}
				} else if a.Index < len(argv) && argv[a.Index] != nil {
					for _, l := range s.locs(argv[a.Index]) {
						dsts = append(dsts, Loc{l.Root, l.Path + a.Path})
					}
				}
				if len(dsts) > 0 {
					for _, t := range s.throughPointers(s.argReferents(argv[a.Param], a.TPath)) {
						for _, dst := range dsts {
							if s.addCopy(dst, t) {
								changed = true
							}
						}
					}
				}
				continue
			}
			var slots []Loc
			switch a.Kind {
			case OutResult:
				if a.Index < len(in.Dsts) {
					slots = []Loc{{own(in.Dsts[a.Index]), a.Path}}
				}
			case OutParam:
				if a.Index < len(argv) && argv[a.Index] != nil {
					for _, l := range s.locs(argv[a.Index]) {
						slots = append(slots, Loc{l.Root, l.Path + a.Path})
					}
				}
			}
			if a.Kind == OutParam && a.TPath == "/*" {
				// a setter stored the interface value it was given: a struct that was put into it by value is copied into the cell,
				// as by a store here (madeAliases says the copy for a result)
				for _, box := range s.ifaceBoxes(argv[a.Param]) {
					for _, sl := range slots {
						if s.addCopy(sl, Loc{own(box), ""}) {
							changed = true
						}
					}
				}
			}
			for _, t := range s.argReferents(argv[a.Param], a.TPath) {
				if s.sentinelTarget(a, t) {
					continue
				}
				for _, sl := range slots {
					if steps++; steps%aliasCheckEvery == 0 && s.after(limit) {
						return changed, false
					}
					add := s.addAlias
					if a.Spare != spareNot {
						add = func(slot, target Loc) bool { return s.addSpareAlias(slot, target, a.Spare) }
					}
					if add(sl, t) {
						changed = true
					}
					if a.Held && s.addSiblings(sl, t) {
						changed = true
					}
				}
			}
		}
	}
	return changed, true
}

// argReferents are the places below tpath of the argument v of an alias. What an interface parameter refers to is below its
// "/*"; where the argument is an interface value that was made of a pointer, that is what the pointer points to. A path
// that does not start with "/*" is of a callee that takes the pointer itself (a method called through an interface), so an
// interface argument is also what it holds (heldByIface) and what the cell it was read from holds (ifaceSlots): else what such a method hands back is the value's own cell only,
// and the next call of a chain writes to nothing the caller knows. What was read out of an element of a parameter
// (ofParamElement) is also what is below the cell's "/*", which the callers know (heldBehindElem).
func (s *state) argReferents(v *sg.Value, tpath string) []Loc {
	at := s.locs(v)
	if rest, ok := strings.CutPrefix(tpath, "/*"); ok && (rest == "" || rest[0] == '/') && s.isGo && !pointerLike(v) {
		if refs := s.ifaceReferents(v); len(refs) > 0 {
			at, tpath = refs, rest
		}
	} else if s.isGo && v.Class == ir.ClassInterface {
		slots := s.ifaceSlots(v)
		held := append(s.heldByIface(v), s.ifaceHeld(slots)...)
		for _, l := range slots {
			if ofParamElement(l) {
				at = append(at, Loc{l.Root, l.Path + "/*"})
			}
		}
		for _, l := range held {
			// what an earlier call of the chain handed back and that holds pointers of its own is left out: what it holds
			// is here already, and every call would otherwise hold one more place than the one before
			if isCallResult(l.Root.V) && l.Path == "" && len(s.pointees([]Loc{l})) > 0 {
				continue
			}
			at = append(at, l)
		}
	}
	out := make([]Loc, len(at))
	for i, l := range at {
		out[i] = Loc{l.Root, l.Path + tpath}
	}
	return out
}

// ofParamElement says whether the cell is a part of an element of a list or a map that is in a parameter (`d.ents[i].node`), at
// any depth (elementOfParam is only an element of the list that the parameter itself is).
// What the callers put in it is known to them only, so a write through what was read out of it is said below its "/*".
func ofParamElement(l Loc) bool {
	return l.Root.V != nil && l.Root.V.Kind == sg.KParam && strings.Contains(l.Path, "[")
}

// heldBehindElem are the places that a write at l is also at because l goes through the pointer in a cell of an element
// (`/ents/[0]/node/*/…`, what a callee says of a write through what it read out of the element): the objects that the function
// knows were put there (ifaceHeld; of a cell that cannot hold an interface value, without its own pointees). Go only.
func (s *state) heldBehindElem(l Loc) []Loc {
	if !s.isGo {
		return nil
	}
	var out []Loc
	for i := 0; i+2 <= len(l.Path); i++ {
		if l.Path[i:i+2] != "/*" || i+2 < len(l.Path) && l.Path[i+2] != '/' || !strings.Contains(l.Path[:i], "[") {
			continue
		}
		cell := Loc{l.Root, l.Path[:i]}
		slots := s.throughPointers([]Loc{cell})
		// A pointer of the cell's own is followed as any other (mirror), so only an interface value needs that one here. What
		// is known through the copies of the cell (a literal, an append, a range) or through what setters appended, mirror does
		// not follow: it is looked up whatever the cell holds.
		var held []Loc
		if s.mayHoldInterface(cell) {
			held = s.ifaceHeld(slots)
		} else {
			held = s.appendedHeld(s.copiedPointees(slots), slots)
		}
		for _, t := range held {
			// not cut here: targetOf cuts it, and says that it did (access_path_truncated)
			out = append(out, Loc{t.Root, t.Path + l.Path[i+2:]})
		}
	}
	return out
}

// addElemHeld records in m (elemHeld or elemCopies) that the cell has to do with target, and reports whether that is new.
func addElemHeld(m *map[Loc][]Loc, cell, target Loc) bool {
	if cell == target || slices.Contains((*m)[cell], target) {
		return false
	}
	if *m == nil {
		*m = map[Loc][]Loc{}
	}
	(*m)[cell] = append((*m)[cell], target)
	return true
}

// ifaceHeld are the places that the values in these cells, which an interface value was loaded out of (ifaceSlots), refer to: what
// the pointers in them point to, and what setters appended to them (aliasElemHeld, aliasElemCopy).
func (s *state) ifaceHeld(slots []Loc) []Loc {
	return s.appendedHeld(s.pointees(slots), slots)
}

// appendedHeld is out with what setters appended to the cells (ifaceHeld).
func (s *state) appendedHeld(out, slots []Loc) []Loc {
	if len(s.elemHeld) == 0 && len(s.elemCopies) == 0 {
		return out
	}
	n := len(out)
	for _, sl := range slots {
		for l := range s.copiedBack(sl) {
			// A setter says what it appended for every element ("[]"), so a read at a constant index is looked up there too;
			// the path as it is stays, for a constant index in the path of the container itself.
			for _, at := range slices.Compact([]Loc{l, {l.Root, collapseIdx(l.Path)}}) {
				out = append(out, s.elemHeld[at]...)
				for i := 0; i <= len(at.Path); i++ {
					if i < len(at.Path) && at.Path[i] != '/' {
						continue
					}
					for _, src := range s.elemCopies[Loc{at.Root, at.Path[:i]}] {
						out = append(out, s.pointees([]Loc{{src.Root, src.Path + at.Path[i:]}})...)
					}
				}
			}
		}
	}
	if len(out) > n {
		out = distinctLocs(out)
	}
	return out
}

// collectAliasCalls lists the calls whose summary may say an alias, and the loads of a function value out of a field or an
// element (loadCopies).
func (s *state) collectAliasCalls() {
	s.aliasCalls, s.funcLoads, s.mapLists = s.aliasCalls[:0], s.funcLoads[:0], s.mapLists[:0]
	dart := ir.LangOf(ir.FuncID(s.fn.ID)) == ir.LangDart
	if !dart && s.eng.prog.HasEnv {
		s.collectRustAliasCalls()
		return
	}
	for _, b := range s.fn.Blocks {
		for _, in := range b.Instrs {
			if (in.Op == ir.OpFieldLoad || in.Op == ir.OpIndexLoad) && len(in.Dsts) > 0 && in.Dsts[0].Class == ir.ClassFunc {
				s.funcLoads = append(s.funcLoads, in)
			}
			if !dart && s.boxedStruct(in) {
				// (Go: a struct value put into an interface is a copy of it)
				s.funcLoads = append(s.funcLoads, in)
			}
			if !dart && (in.Op == ir.OpLoad || in.Op == ir.OpFieldLoad || in.Op == ir.OpIndexLoad) && len(in.Dsts) > 0 && s.isStructCopy(in.Dsts[0]) {
				// (Go: a struct value that may hold a pointer, loaded out of a cell: a copy of it)
				s.funcLoads = append(s.funcLoads, in)
			}
			if !dart && isChanRecv(in) && s.isStructCopy(in.Dsts[0]) {
				// (Go: a received struct value is a copy of an element of the channel)
				s.funcLoads = append(s.funcLoads, in)
			}
			if !dart && s.stepsToStruct(in) {
				// (Go: the value of a map range is loaded out of a cell in the same way)
				s.funcLoads = append(s.funcLoads, in)
			}
			if dart && in.Op == ir.OpCall && keepsElems(in) && len(in.Dsts) > 0 && pointerLike(in.Dsts[0]) && (mapValuesOwner(in.Dsts[0]) != nil || isElemView(in.Dsts[0])) {
				s.mapLists = append(s.mapLists, in)
			}
			if in.Op == ir.OpCall && s.followsReturn(in) {
				s.aliasCalls = append(s.aliasCalls, in)
			}
		}
	}
}

// capCutMirror are the cells that a write at c is also a write at when c is above the closures that hold an object (a bound
// method, a lambda): the write is whole below c (an access path that was cut at depth -k says so), so it is a write to the whole of
// every object that such a closure captured, and of what those objects hold by pointer (ptrAlias). Without it a write that a
// callee makes through a closure, deep in a field of a field, is cut before the step of the captured object that tells where it goes
// (capMirror finds none), and the object never sees it.
//
// A closure that a container holds (a "[]" step in its place) is left out when no cut shortened the write: the write adds to the
// container, and what it adds (a function value among others) is not a value of the object that the closure captured. Taken as one,
// a bound method that a list holds put into its receiver every function value that the list was given.
func (s *state) capCutMirror(c Loc, cutNames []string, add func(Loc)) {
	if len(s.capAlias) == 0 || ir.LangOf(ir.FuncID(s.fn.ID)) != ir.LangDart {
		return
	}
	cut, cutNames := splitCut(cutNames)
	cm := s.touchedCells(c.Root)
	if len(cm) == 0 {
		return
	}
	// the objects that the closures captured, each with the names that apply to its closure
	type captured struct {
		loc   Loc
		names []string
	}
	var whole []captured
	seen := map[string]bool{}
	for _, p := range s.pathsOf(c.Root, cm) {
		if !pathHasPrefix(p, c.Path) {
			continue
		}
		if !cut && slices.Contains(strings.Split(p, "/"), "[]") {
			continue // the write adds to the container that holds the closure: it is not one into what the closure captured
		}
		// the closures held at or below c: each is the function that a function value of the cell names
		// sorted (and kept sorted by elemsOf until the cell grows): which closure is met first decides which objects the
		// capped expansion below reaches
		for _, e := range s.elemsOf(c.Root, p, cm[p]) {
			if !isFuncElem(e) {
				continue
			}
			base := s.capBaseOfOrigin(strings.TrimPrefix(e.Origin(), funcOrigin))
			if seen[base] {
				continue
			}
			seen[base] = true
			names, applies := namesOfClosure(cutNames, base)
			if !applies {
				continue
			}
			// sorted: the expansion below stops after 64 objects, so which ones it reaches must not depend on the map order
			ts := s.capTargets(base)
			for _, t := range ts {
				whole = append(whole, captured{t, names})
			}
		}
	}
	// what the captured objects hold by pointer is written to as well
	truncated := false
	for k := 0; k < len(whole); k++ {
		if k >= 64 {
			// the expansion was cut short: an object with the field may be beyond, so do not narrow by name
			truncated = true
			break
		}
		t := whole[k]
		var us []Loc
		for slot, ts := range s.ptrAlias {
			if slot.Root == t.loc.Root && len(slot.Path) > len(t.loc.Path) && pathHasPrefix(slot.Path, t.loc.Path) {
				for u := range ts {
					us = append(us, u)
				}
			}
		}
		slices.SortFunc(us, cmpLoc)
		for _, u := range us {
			whole = append(whole, captured{u, t.names})
		}
	}
	for _, w := range whole {
		if truncated || s.hasField(w.loc, w.names) {
			add(w.loc)
		}
	}
}

// loadCopies says that a function value that is loaded out of a field or an element is a copy of the cell it came from: what a
// callee writes through the closure that it holds (the state that the closure captured) is written to the cell it was loaded from
// as well (copyOf). Without it the write lands in the temporary that the load made, and the function that holds the closure
// (a parameter, an object in a list) never says it.
func (s *state) loadCopies() (changed bool) {
	add := func(dst *sg.Value, srcs []Loc) {
		for _, src := range srcs {
			if s.addCopy(Loc{own(dst), ""}, src) {
				changed = true
			}
		}
	}
	for _, in := range s.funcLoads {
		if in.Op == ir.OpCall && in.Callee != nil && in.Callee.Symbol == symRangeNext {
			// the step gives ok, the key and the value; the iterator's places are those of the map
			add(in.Dsts[2], suffix(s.locs(in.Args[0]), "[]"))
			continue
		}
		add(in.Dsts[0], s.loadSources(in))
	}
	return changed
}

// isStructCopy says whether v is a struct (or an array) value that may hold a pointer: one read out of a cell is a copy of it.
func (s *state) isStructCopy(v *sg.Value) bool {
	return v.Class == ir.ClassStruct && s.mayHoldPointer(v)
}

// stepsToStruct says whether in is the step of a map range whose value is such a copy.
func (s *state) stepsToStruct(in *sg.Instr) bool {
	return in.Op == ir.OpCall && in.Callee != nil && in.Callee.Symbol == symRangeNext && len(in.Args) == 1 && len(in.Dsts) == 3 &&
		s.isStructCopy(in.Dsts[2])
}

// loadSources are the places that a load, a field load or an index load reads, and that a conversion is a copy of.
func (s *state) loadSources(in *sg.Instr) []Loc {
	switch in.Op {
	case ir.OpConvert:
		return s.locs(in.Args[0])
	case ir.OpLoad:
		return s.loadAddr(in)
	case ir.OpFieldLoad:
		return suffix(s.locs(in.Args[0]), in.IR.Field)
	case ir.OpCall:
		return suffix(s.locs(in.Args[0]), "[]") // a receive (chanelem.go)
	}
	return s.elemLocs(in, s.locs(in.Args[0]), false)
}

// throughPointers are the places of ls and, for each pointer step ("/*") of one of them, the places that it is in the object that
// the function knows the pointer to point to (pointees, as a load of the pointer reads it): the struct that was copied out of
// `*h.in` is the one that the caller put into h.in, where the caller did so itself.
func (s *state) throughPointers(ls []Loc) []Loc {
	seen := map[Loc]bool{}
	for _, l := range ls {
		seen[l] = true
	}
	out := slices.Clone(ls)
	for n := 0; n < len(out); n++ {
		p := out[n].Path
		for i := 0; i+2 <= len(p); i++ {
			if p[i] != '/' || p[i+1] != '*' || i+2 < len(p) && p[i+2] != '/' {
				continue
			}
			for _, t := range s.pointees([]Loc{{out[n].Root, p[:i]}}) {
				path, _ := s.trunc(t.Path+p[i+2:], s.k())
				if next := (Loc{t.Root, path}); !seen[next] {
					seen[next] = true
					out = append(out, next)
				}
			}
		}
	}
	return out
}

// retAliased is what the summary of the function a call calls says that the pointer it hands back is.
type retAliased struct {
	locs []Loc
	// args are the arguments that the result is, when it is nothing but them (Summary.ResultIsParam): the result then has no
	// object of its own, and locs are theirs. nil when it may be something else as well.
	args []*sg.Value
}

// retAliasLocs are the places that the pointer a call hands back points to, from the summary of the function it calls: the places
// of the argument that the result is (aliasRet), and the objects held in them (retPointees: Dart, and Go where the result is
// reached through an element). Nothing when the callees are not followed
// (followsReturn), or no summary says one. Of several implementations, the places that any of them says.
func (s *state) retAliasLocs(in *sg.Instr, v *sg.Value) retAliased {
	fns, bindings := s.returnCallees(in)
	if len(fns) == 0 {
		return retAliased{}
	}
	dart := ir.LangOf(ir.FuncID(s.fn.ID)) == ir.LangDart
	var out []Loc
	var args []*sg.Value
	// a model's row or a rule's site at this call puts what it says on the result's own object. So may a function that a function
	// value holds besides the one that is known, unless this function says which it is (Static), and another implementation.
	only := len(in.Candidates) <= 1 && fns[0].sum.ResultIsParam && len(in.Dsts) > 0 && in.Dsts[0] == v && !s.eng.rules.HasModel(s.callOf(in).sym) &&
		(in.Callee.Kind != ir.CalleeValue || in.Static != nil) &&
		len(s.eng.sites.ByIRInstr[sites.IRInstr{Func: s.fn.IR.ID, Block: in.IRBlock, Instr: in.IRIndex}]) == 0
	for _, c := range fns {
		var argv []*sg.Value
		for _, a := range c.sum.Aliases {
			if a.paramIndexed() || a.Index >= len(in.Dsts) || in.Dsts[a.Index] != v {
				continue
			}
			if a.Kind == aliasRetGlobal {
				out = append(out, Loc{Root{V: a.Global}, a.TPath})
				continue
			}
			if a.Kind != aliasRet || (!dart && !s.eng.prog.HasEnv && s.rowStandsForBody(in, c.fn)) {
				only = false
				continue
			}
			if argv == nil {
				argv = append(s.callOf(in).paramOperands(c.fn), bindings...)
			}
			// (Go: the argument itself, not a field of it)
			self := a.TPath == "" && !dart && !s.eng.prog.HasEnv
			// In a call cycle the argument is often a part of a parameter, and the result would add each round's part to it: the
			// parts are then merged into the whole, which loses its shape. The callers outside the cycle are told.
			if a.Param >= len(argv) || argv[a.Param] == nil || self && s.inSameCycle(c.fn) {
				only = false
				continue
			}
			args = append(args, argv[a.Param])
			places := s.locs(argv[a.Param])
			if self && !pointerLike(argv[a.Param]) {
				// an interface value that is called through: the object is what it points to, and the result keeps its own
				places = s.boxedPlaces(argv[a.Param])
				only = false
			} else if !dart && !s.eng.prog.HasEnv && argv[a.Param].Class == ir.ClassInterface {
				// what a method of an interface value hands back is a part of what the value holds, wherever it was loaded from
				places = s.argReferents(argv[a.Param], "")
				only = false
			}
			for _, l := range places {
				if self && inGlobalPointer(l) {
					only = false
					continue
				}
				out = append(out, Loc{l.Root, l.Path + a.TPath})
				if dart || s.isGo && throughElem(a.TPath) {
					out = append(out, s.retPointees(l, a.TPath)...)
				}
			}
		}
	}
	if !only {
		args = nil
	}
	if len(fns) > 1 {
		out = distinctLocs(out) // the implementations often say the same places
	}
	return retAliased{out, args}
}

// retAliasOuts are the entries of the summary of the callee of a call that say that its result idx is a reference into a parameter
// (aliasRet), when retAliasLocs reads them for this call: the result is then those places of the arguments.
func (s *state) retAliasOuts(in *sg.Instr, sum *Summary, v *sg.Value, idx int) []AliasOut {
	if !s.eng.prog.HasEnv || ir.LangOf(ir.FuncID(s.fn.ID)) == ir.LangDart || !pointerLike(v) || len(s.retAliasLocs(in, v).locs) == 0 {
		return nil
	}
	var out []AliasOut
	for _, a := range sum.Aliases {
		if a.Kind == aliasRet && a.Index == idx {
			out = append(out, a)
		}
	}
	return out
}

// coveredByRetAlias says whether the element is a part of what a result that is a reference into a parameter is: of the parameter, at or
// below the place that the reference points to.
func coveredByRetAlias(as []AliasOut, e Elem) bool {
	for _, a := range as {
		if int(e.Param) == a.Param && pathHasPrefix(e.Path(), a.TPath) {
			return true
		}
	}
	return false
}

// elemPointees are the pointees of the element cells of a list or a map: the objects that were put into it (Dart, Go and Rust: heldelem.go).
func (s *state) elemPointees(slots []Loc) []Loc {
	if s.eng.prog.HasEnv && ir.LangOf(ir.FuncID(s.fn.ID)) != ir.LangDart && len(s.heldCalls) == 0 {
		return nil // Rust: only a function that puts a `&mut` into a container
	}
	return s.pointees(slots)
}

// dedupAliases drops the repeats of a sorted list; of an entry that is there with two Spare ranks, the lower one stays.
func dedupAliases(l []AliasOut) []AliasOut {
	out := l[:0]
	for i, a := range l {
		same := a
		if i > 0 {
			same.Spare = l[i-1].Spare
		}
		if i == 0 || same != l[i-1] {
			out = append(out, a)
		}
	}
	return out
}
