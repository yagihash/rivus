package taint

import (
	"sort"
	"strings"
	"time"

	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/sg"
)

// Root is where a cell tree is anchored: an SSA value (Idx -1), one result of
// a multi-valued instruction (Idx >= 0), or one result of the analysed
// function (V == nil).
type Root struct {
	V   *sg.Value
	Idx int
}

// Loc is a cell: a root plus an access path.
type Loc struct {
	Root Root
	Path string
}

func own(v *sg.Value) Root { return Root{V: v, Idx: -1} }

// unknownRoot says that the root of a path is not known (trunc). It is no root of a cell: one without a value has the number of
// a result (from 0) or excIdx.
var unknownRoot = Root{Idx: -1}

// cpos is a position (ir.Pos) in 24 bytes: the file is the number of its name
// in the table of strings (packFile). The offset is 64 bits wide: the Rust extractor makes
// it as line*100000+col, which does not fit in 32 bits from about the 21,475th
// line, and a cut offset no longer finds the text of the step in the file.
type cpos struct {
	offset            int64
	file              strID
	length, line, col int32
}

func packPos(p ir.Pos) cpos {
	return cpos{int64(p.Offset), packFile(p), int32(p.Length), int32(p.Line), int32(p.Col)}
}

func (c cpos) pos() ir.Pos {
	file, directive := unpackFile(c.file)
	return ir.Pos{File: file, Offset: int(c.offset), Length: int(c.length), Line: int(c.line), Col: int(c.col), Directive: directive}
}

// found is an element read from some cell.
type found struct {
	E    Elem // possibly extended to the read path
	Cell Loc  // where it was found
	Orig Elem // as stored there
	Rel  string
	// Cut: the path of E was cut at the depth limit when it was extended to the read path (a read below a cell that
	// holds the element): the hop that carries it carries access_path_truncated. It is not part of what the element is.
	Cut bool
	// then is what the hop that takes it does to its mark (flowmark.go). Not part of what the element is.
	then flowMark
	// IfPanics: the deferred call that reads it sees it only where something panics before it is overwritten
	// (readIfPanics). Not part of what the element is.
	IfPanics bool
}

// isBoxed says whether the parameter is the receiver of state.boxedRecv.
func (s *state) isBoxed(param int) bool { return param == 0 && s.boxedRecv }

// state is the analysis state of one function.
type state struct {
	// coarse: the function is a dependency function of a component that was moved to the coarse summary (coarse.go): its
	// access paths are cut at depth 0.
	coarse bool
	// spare: the memory of a reason that no cell kept, for the next one (state_spare.go)
	spare spareHops
	// isGo: the function is Go (decided once, when the state is made: trunc asks for it at every cut)
	isGo bool
	// traits: how the aliases of the function are read (aliastraits.go)
	traits aliasTraits
	eng    *Engine
	// useIndex: the instructions that use a value of this function (made when needed: callrows.go)
	useIndex map[*sg.Value][]*sg.Instr
	// the alloc that makes each address of the function (made when needed: cellcoroutine.go)
	allocIndex map[*sg.Value]*sg.Instr
	// what each storage of the function is written with (made when needed: replacedfields.go)
	funcStores *storeWalk
	// sinkNotes are the uncertainties of the sink being checked (a sink behind an interface).
	sinkNotes []*Uncertainty
	fn        *sg.Func

	cells map[Root]map[string]Set
	// notCopied are the package variables whose cell has only what this function added: the global state is not copied into
	// it yet (state_global.go)
	notCopied map[Root]bool
	// assigned are the package variables that the function stores into (made when needed: heldnothing.go)
	assigned map[string]bool
	// expBuf is the room that expandBuf cuts the results of one application of a summary from
	expBuf []expanded
	// seenMap is the map of the set that expandParam uses for a large expansion, kept to be emptied and used again
	seenMap map[Elem]int
	changed bool

	// limited are the parameters whose value this function calls through a call that is over the candidate limit
	// (Summary.LimitedParams)
	limited map[int]bool
	// movedArrays are the arrays whose elements the function moves within them, walkers the pointers that walk, and
	// walkedWrite says that the instruction at hand writes through one of them (unfixed.go)
	movedArrays map[Root][]string
	walkers     map[*sg.Value]bool
	walkedWrite bool
	// reordered are the parameters whose elements this function moved (mixElems; Summary.ReorderedParams)
	reordered map[int]bool
	// unresolved are the parameters that this function holds a function in that it calls with no candidate
	// (Summary.UnresolvedParams)
	unresolved map[int]bool
	// funcParams are the parameters whose cell holds a function value that this function calls (Summary.FuncCallParams),
	// and spec is what the analysis of this function with function values given (funcspec.go) has
	funcParams map[int]bool
	// keyParams are the parameters that this function uses as the key of a map without knowing the key (Summary.KeyParams)
	keyParams map[int]bool
	// branchParams are the parameters that this function passes on to a branch of a callee (Summary.BranchParams)
	branchParams map[int]bool
	// nilParams are those that it passes on to a comparison with nil (Summary.NilParams)
	nilParams map[int]bool
	spec      *specCtx
	// calledEnv is what the closure that is applied now captured (funcorigin.go)
	calledEnv []*originSet
	// unsure are the parameters whose data is passed to a call that is not read (Options.TrackUnread; Summary.Unsure)
	unsure map[int]bool
	// charStopped are the parameters whose data stopped here at a character read, and the function (Summary.CharStopped)
	charStopped map[int]string
	// numStopped are the parameters whose data stopped here at a number or a bool (a comparison, a parse, a length that a model
	// gives; a character read too, when the function carries nothing out: carriesOut is false and CharStopped does not tell it),
	// and the function (Summary.NumberStopped); sinkInside says that this function, or one that it calls, has a sink
	// (Summary.SinkInside)
	numStopped  map[int]string
	sinkInside  bool
	descends    bool // Summary.Descends
	carries     int8 // carriesOut: 1 yes, -1 no, 0 not worked out
	deletedMaps int8 // hasDeletedMap: 1 yes, -1 no, 0 not worked out

	paramRoot map[Root]int // parameter and free variable roots -> index
	numbering map[*sg.Value]int
	// flow: which calls with no model the parameters reach (flowstops.go); nil unless Options.FlowStops
	flow *flowStops
	// numericStops: by source site, where its data stopped at a number or a bool here.
	numericStops map[string]numericStop
	// numericCount is how many times an element (a real one or a symbolic one of a parameter) was dropped here because
	// its place is a number or a bool (summary.numeric_stops). A visit counts what it sees; the last complete one stays.
	numericCount int               // other causes: a length, a counter, a conversion, a comparison (real elements only)
	charCount    int               // a value read as an element of a string, bytes or runes (any element: a parameter's too)
	stores       []*sg.Instr       // the stores of the function (aliasLocs looks for what a cell holds)
	wholeAliases *wholeCellAliases // the aliases of the whole cell of a map (mapaliascells.go), made when first asked
	aliasCalls   []*sg.Instr       // the calls whose summary may say an alias (aliassum.go)
	mapLists     []*sg.Instr       // the calls that make a list of the objects of `m.values` (mapvalues.go)
	funcLoads    []*sg.Instr       // the loads of a function value out of a field or an element (loadCopies)
	// ptrStores are the stores (store, field_store, index_store, a send on a channel) of a pointer into a cell, and valStores the stores of
	// a value that is not a pointer (a closure's environment copied into the variable that holds it):
	// the two make ptrAlias (ptrcells.go). Only in a program of a language that has closure environments.
	ptrStores []*sg.Instr
	// appendCalls are the calls of the builtin append whose elements are given as a slice (Go): ptrAlias follows the elements into the result
	appendCalls []*sg.Instr
	// elemHeld is what the interface values in the fields of the elements of a slice refer to, and elemCopies the structs that the
	// elements are copies of, as setters that the function calls appended them (Go: aliasElemHeld, aliasElemCopy)
	elemHeld, elemCopies map[Loc][]Loc
	heldCalls            []*sg.Instr // the calls of Rust's std that carry the pointers a container holds (heldelem.go)
	valStores            []*sg.Instr
	ptrAlias             map[Loc]map[Loc]struct{}
	// toldSame is the part of ptrAlias that a callee said of its results: a cell of one that holds what another cell of one holds
	// (aliasResult with a TPath). sharedFieldAliases and resultObjectAliases hand these on to the callers of this function.
	toldSame map[Loc]map[Loc]struct{}
	// spareAlias: the pairs (cell, target) of ptrAlias that only spare entries of callees say (addSpareAlias)
	spareAlias map[[2]Loc]spareRank
	// sibCells: the cells of a returned struct that hold clones of one Rc (aliasSibling), each with the cells that hold the same storage
	sibCells map[Loc]map[Loc]struct{}
	copyOf   map[Loc][]Loc // a cell that holds a copy of a struct -> the cells it was copied from
	// heldReached: what each cell reaches by heldCopyPointees' walk, until ptrAlias or copyOf changes (heldReach)
	heldReached map[Loc][]Loc
	// walked: the answers of typedWalk, by the type and the path
	walked map[ir.TypeID]map[string]walkAnswer
	// behindElem: the answers of heldBehindElem, until the tables of the aliases are made again
	behindElem map[Loc][]Loc
	locSet     map[*sg.Value]map[Loc]bool
	locCache   map[*sg.Value][]Loc
	// the function values seeded in this function (funccells.go)
	funcSeeded map[*sg.Value]bool
	// the closures made in this function, by the function they are (funccells.go)
	closureMk map[string]*sg.Instr
	// the values that closures captured, carried by the closure value (capcells.go): the make_closure that capture a
	// variable by reference, the bindings made for a call and their locations, and the calls that may be unbound
	capMakes []*sg.Instr
	// argOnly: whether a closure made here is only an argument of calls (onlyArgument)
	argOnly map[*sg.Instr]bool
	// fieldsOnly: whether the closure made here does no more with one of the values it captured than read its fields (capturesOnlyFields)
	fieldsOnly map[capturedArg]bool
	// cutNames: for each cell that a write was cut to, the names of the last field that the cut dropped (capcut.go)
	cutNames   map[cutKey]map[string]bool
	inCutNames []string // the names that the callee's cut of the element being applied dropped (noteCut)
	passedCut  map[cutKey]bool
	cutCells   map[Loc]bool
	uncutKeys  map[Loc]*uncutElems         // elements written whole to a cell as deep as a cut path (capcut.go)
	capAlias   map[string]map[Loc]struct{} // the step of the closure values -> the variable it captured by reference
	// capMade: the part of capAlias that the closures made in this function say (not the ones a callee's summary says): capCutMirror
	// reads only these. capOfCall: for a closure value that a call handed back (its cell and a step), what that call says it stands for.
	capMade    map[string]map[Loc]struct{}
	capOfCall  map[Loc]map[Loc]struct{}
	capVals    map[capKey][]*sg.Value
	capLocs    map[*sg.Value][]Loc
	capCells   map[capCellKey]*sg.Value  // the variables that a callee's closure steps stand for (capalias.go)
	cellWiths  map[cellWithKey]*sg.Value // the values that a cell of an operand fills a callback's parameter with (callrows.go)
	capPending []capPend
	// lost: the writes of closure values that may have no variable to take them (lostwrite.go)
	lost     []lostWrite
	lostSeen map[lostWrite]bool
	// unknownWrites are the writes whose destination is not told (unknowndest.go), one for each instruction of unknownDests
	unknownWrites []unknownWrite
	unknownDests  map[*sg.Instr]bool
	storedSlots   map[Root][]storedSlot // what the stores of the function put in each place (unknowndest.go)
	heldClear     map[heldNode]struct{} // the places from which a write meets no value that is not told (heldsearch.go)
	// capTargets keeps the sorted objects of a closure until capAlias grows (capcells.go)
	capAliasGen  int
	capTargetsOf map[string]capTargetList
	// unfilled: the sink reads of a callee that no cell of the caller could carry (unfilled.go)
	unfilled unfilledList
	// unfilledLeft: the ones that nothing filled (said, and the reason to seed the results: resultseed.go); resultSeeds: what is seeded
	unfilledLeft []unfilledRead
	resultSeeds  []resultSeed
	// resBind: the roots of the results of the call being applied (resultseed.go)
	resBind []Root
	// resWatch: the calls whose callee has a sink reach of its result, which read the cells of the result of the call again when they change
	resWatch map[*sg.Instr]bool
	rowWith  []*sg.Value // the values that a row of calls hands to the callback it applies
	// order: the cells whose reads look at the order of the instructions (cellorder.go); nil where there are none
	order        *cellOrder
	escaped      map[Loc]bool // the common cells of channels that were stored in a field (sharedcells.go)
	locsComplete bool         // the fixed point ended by itself, not by a time limit or maxLocPositions: a single location is the only one
	locsFinal    bool         // locCache may be filled: the fixed point of the locations is reached
	// anyIdx: a cell of a constant element ("[k]", elemidx.go) is, or was, in the function: the cells are read by the
	// relation of "[]" and "[k]". False in the functions of the other languages, and in most of Go's.
	anyIdx bool

	branches        *[]*sg.Block
	guardSides      map[*sg.Block][]guardSide
	edgeGuardCache  map[[2]*sg.Block][]Guard
	guardOverflow   bool
	condCache       map[*sg.Block]*condBase
	blockGuardCache map[*sg.Block][]Guard
	rootVer         map[Root]int   // number of elements added to each root: change detector
	paramElems      map[Loc]*int32 // number of symbolic elements in each cell (maxCellElems)
	// addLog is, for each root, the path of each element added to it, in
	// order: rootVer[r] is the length of addLog[r], so a number of it is a place
	// in the log, and what was added since is what follows.
	addLog   map[Root][]string
	callSigs map[*sg.Instr]callSignature
	// callInfos are the last callInfo of each call, and hadOnly says that the call being applied is applied again only
	// because what a function that is not read had grew (callInfoOf)
	callInfos    map[callKey][]*callInfo
	hadOnly      bool
	sortedElems  map[Loc]cachedElems
	sortedPaths  map[Root]cachedPaths
	collectMemo  map[Loc]*collected      // active during one summary application
	hadKeysMemo  map[int]map[hadKey]bool // whose data each index of the callee's Summary.Had stands for, during one summary application (hadKeys)
	collectCache map[Loc]cachedCollect
	traceMemo    map[ref]traced
	guardMemo    map[ref]guardAnswer
	cutCache     map[cutPathKey]cutPath
	// guarded is set once any hop of this analysis has been given guards: until then no chain has any, and guardsOfChain
	// need not walk one
	guarded    bool
	guardEpoch int // changes when a reason that is there changes what a walk of its chain reads (guards, unguarded, another reason)
	expandMemo map[Elem][]expanded
	// payloadEmpty is set while a summary is applied (payloadnote.go): the parameter (+1; 0 is none) whose taint, passed by the call, found
	// nothing at the path the callee reads below an Option's content.
	payloadEmpty int
	keepMemo     map[Elem][]expanded // expandKeep: the same, for the elements whose cells are not merged
	onceMemo     map[Elem][]expanded // expandOnce: keepMemo without the repeated entries
	// shifted: copyLoc is copying the elements of a slice to places that are not theirs (append puts the elements of its
	// second argument after the first): the places of the elements are not kept (elemidx.go)
	shifted bool
	// shiftAt: with shifted, the number of the element that the first element of the slice comes to (0: not known, the places are not
	// kept): append(x, y...) with the length of x known puts the element j of y at n+j (shiftIdx)
	shiftAt int
	// shiftKey: with shifted, the cell of the key that the one element of the second argument of append is put in (keyindex.go); "": the
	// places are shifted as shiftAt says
	shiftKey string
	// fnUses are the uses of the values of the function, made when a function that appends a literal asks (keyindex.go)
	fnUses map[*sg.Value][]*sg.Instr
	// inBox: copyLoc is copying what is in the box of a thrown value (OpExceptionValue): a symbolic element of a parameter that is
	// found in a cell above the box (a value that was thrown with no box) is not extended into it
	inBox bool
	// copyAnyType: what is copied forgets the type it was a source of (wholesource.go).
	copyAnyType bool
	// boxedRecv: the receiver of the call being applied is an interface value that holds a pointer (what it
	// points to lives under "/*"), where the callee takes the pointer itself
	boxedRecv bool
	// panicBind: what the element of recover() (panicParam) is at the call being applied (recover.go)
	panicBind panicBind

	// opaque are the roots of the values that a call neither read nor modelled was given (noteOpaque)
	opaque map[Root]bool
	// opaqueBy is the instruction that marked a root (multiMark: more than one): a sink does not see its own mark
	opaqueBy map[Root]*sg.Instr
	// had is whose data a function that is not read had, and the call (unreadhad.go); hadVer counts its changes
	had    map[hadKey]*sg.Instr
	hadVer int

	suppressions map[string]*Suppression
	findings     map[findingKey]*rawFinding
	sinkReaches  map[sinkKey]*SinkReach
	uncertain    []*Uncertainty
	// cutsSaid are the notes of funcspec_cut.go that uncertain has
	cutsSaid map[seedCutKey]bool
	// markChar: the instruction being transferred is a character read: what it puts into a number is a character
	// (-char-taint). noChar: the call being applied is a model or an unmodelled call: what it puts into a number is
	// not (a length, a count, a parse of the text), whatever its operands hold.
	markChar, noChar bool
	// seqAt: the range or the channel operation being transferred (seqmark.go): the notes of its hops are marked.
	seqAt     *seqCtx
	truncated bool
	widened   bool
	// marks of the elements of the cells that have one (flowmark.go); nil until one does. lowered: one got lower in
	// this pass, which asks for another pass as changed does.
	marks   cellMarks
	lowered bool
	// lowerVer: how many times a mark got lower in the cells of each root. staleMarks: the function was left before its
	// fixed point, so a lower mark may not have been handed on (analyze).
	lowerVer   map[Root]int
	lowers     int // how many times a mark got lower, in all cells (copyonce.go)
	staleMarks bool
	// cutting and making are what the instruction or the move that is being followed does to the place of a value
	// (madeplace.go).
	cutting, making bool
	// capMerged: a widening merged a part that was below a captured value into the whole of a parameter. The whole
	// does not carry what was captured, so flows can be lost by it, not only added.
	capMerged bool
	adds      int
	// the destinations that addsNothing looked at, and those that were placed for it (Engine.dstsChecked)
	dstsChecked, dstsPlaced int
	// nothing remembers where addsNothing found nothing to add (nothingmemo.go); chainWalks counts its comparisons of
	// the guards of two chains
	nothing    *nothingMemo
	chainWalks int
	// uncheckedAdds is the part of adds that is second values of already_checked, which Budget does not count: they
	// must not cut a function short before the real values are all there.
	uncheckedAdds int
	exceeded      bool
	// exceededBy says which limit stopped the analysis (degBudget, degFuncTimeout, degRunTimeout)
	exceededBy uint8
	// limit is when the clock stops this analysis (timeLimit says which one), looked at by outOfTime from inside one
	// instruction; timeUp is set once it passed
	limit     time.Time
	timeLimit uint8
	timeUp    bool
	clock     uint32
	// notAfter, when not zero, is the time that this analysis must end by, whatever -func-timeout leaves it: the second
	// analysis of a function (resultseed.go) takes the end of the first one's time
	notAfter time.Time

	// pstrong are the strong stores through a parameter's pointee, and seedReads the places of the read being made that leave out, or note,
	// the incoming symbolic element (strongparam.go)
	pstrong     []paramStrong
	pstrongDone bool
	seedReads   map[Loc]seedRead
}

// k is the access path depth of this function: Options.DepK in a function of a dependency (when it is set), Options.K in
// the others.
func (s *state) k() int {
	if s.coarse {
		return 0
	}
	if s.fn != nil && s.fn.Dep && s.eng.opts.DepK > 0 {
		return s.eng.opts.DepK
	}
	return s.eng.opts.K
}

// maxCellElems is the number of symbolic elements a cell may hold before more
// of them are widened to the whole parameter.
const maxCellElems = 96

// cachedElems and cachedPaths remember sorted views of cells. Sets only
// ever grow, so a cache is valid as long as its length matches.
type cachedElems struct {
	n     int
	elems []Elem
}

type cachedPaths struct {
	n     int
	paths []string
}

func (s *state) elemsOf(r Root, path string, set Set) []Elem {
	if s.sortedElems == nil {
		s.sortedElems = map[Loc]cachedElems{}
	}
	k := Loc{r, path}
	if c, ok := s.sortedElems[k]; ok && c.n == len(set) {
		return c.elems
	}
	e := set.sorted()
	s.sortedElems[k] = cachedElems{len(set), e}
	return e
}

// producedElemsOf is elemsOf without the elements that the function did not produce (a nil reason: read from the global
// store), which a summary leaves out. They are taken out before the sort: the cell of a global that many functions write
// holds an element for each of them, every function that writes it has the cell, and a sort of the whole of it in each
// analysis makes the time grow with the square of the number of writers. The cache of elemsOf holds whole cells, so only a
// cell that has nothing to take out goes through it.
func (s *state) producedElemsOf(r Root, path string, set Set) []Elem {
	n := 0
	for _, w := range set {
		if w != nil {
			n++
		}
	}
	if n == len(set) {
		return s.elemsOf(r, path, set)
	}
	out := make([]Elem, 0, n)
	for e, w := range set {
		if w != nil {
			out = append(out, e)
		}
	}
	sortElems(out)
	return out
}

func (s *state) pathsOf(r Root, cm map[string]Set) []string {
	if s.sortedPaths == nil {
		s.sortedPaths = map[Root]cachedPaths{}
	}
	if c, ok := s.sortedPaths[r]; ok && c.n == len(cm) {
		return c.paths
	}
	paths := make([]string, 0, len(cm))
	for p := range cm {
		paths = append(paths, p)
	}
	sort.Strings(paths)
	s.sortedPaths[r] = cachedPaths{len(cm), paths}
	return paths
}

// target is where `add` puts an element, worked out once: `add`, `plainExists` and `addsNothing` all
// decide from it, so that a change of what add does (what it leaves out, how it cuts a path, when it
// widens a cell) is a change of this function and of nothing else.
type target struct {
	charNote bool // a character entered a number (-char-taint): the hop says so (char_transform)
	loc      Loc  // the location, its path cut at K
	trunc    bool // the path was cut
	numeric  bool // a number or a bool that is not followed: add leaves it out (and says so for a real element)
	set      Set  // what the cell holds (nil: there is nothing there yet)
	e        Elem // the element, widened when the cell holds very many symbolic elements of one parameter
	widened  bool // e was widened
	capLost  bool // the widening dropped a captured value's part
}

// targetOf works out where adding e at l would put it. With create the cell and its set are made, as
// add needs; without, they are only looked up.
func (s *state) targetOf(l Loc, e Elem, create bool) target {
	p := s.placeOf(l)
	return s.targetAt(&p, e, create)
}

// targetAt is targetOf for a location that is placed already.
func (s *state) targetAt(p *place, e Elem, create bool) target {
	t := target{loc: p.loc, trunc: p.trunc, e: e}
	if p.trunc {
		t.e = e.anyType() // the cell is not the place of the value any more
		e = t.e
	}
	if p.numeric {
		if !s.charEnters(e) {
			// numeric: nothing is cut or looked up for what add leaves out
			return target{loc: Loc{p.loc.Root, p.norm}, e: e, numeric: true}
		}
		// a character read out of a text, or what was made of one: it enters the number (-char-taint)
		t.e = e.WithChar(true)
		t.charNote = true
		e = t.e
	}
	if create {
		s.noteWritten(Loc{p.loc.Root, p.norm}, t)
	}
	if create {
		cm := s.writeCells(p.loc.Root)
		t.set = cm[t.loc.Path]
		if t.set == nil {
			if !s.anyIdx && hasIdxSeg(t.loc.Path) {
				s.anyIdx = true
			}
			t.set = Set{}
			cm[t.loc.Path] = t.set
		}
		p.set = t.set
	} else if t.set = p.set; t.set == nil {
		if cm, ok := s.cells[p.loc.Root]; ok {
			t.set = cm[t.loc.Path]
			p.set = t.set
		}
	}
	// A cell that holds very many symbolic elements, each for another part of a
	// parameter, says "something from this parameter": the parts are merged
	// into the whole (more than the truth, except for the part of a captured value,
	// which the whole does not carry: capLost). Without it the work
	// grows with the product of what the cell holds and what the summaries ask
	// of it. Only the symbolic elements count: a cell of a global starts with a
	// copy of all that every function wrote to it, and that number says nothing
	// about the parameters.
	if e.Kind == Param && e.path != 0 && p.held == nil {
		p.held = s.paramElems[t.loc]
	}
	if e.Kind == Param && e.path != 0 && p.held != nil && *p.held > maxCellElems {
		t.capLost = e.path.captured()
		t.e.path = 0
		t.widened = true
	}
	if s.order != nil {
		s.noteWrite(t.loc.Root, t.loc.Path, t.e)
	}
	return t
}

// add puts an element into a cell. It records w as the reason the first time.
func (s *state) add(l Loc, e Elem, w *why) {
	s.addShared(nil, l, e, w, nil)
}

// addShared is add that keeps the walk of the chain of w in c (see guardsOfChainShared); c may be nil. With alias, the
// reason has its note: it is made only when a cell keeps it, and until then w, which differs only in the note, stands
// for it.
func (s *state) addShared(c *chainAnswer, l Loc, e Elem, w *why, alias *aliasHop) {
	if alias != nil && alias.made != nil {
		w = alias.made
	}
	if s.outOfTime() {
		return // the clock stopped this analysis: what is added now is not kept, and a loop that adds many cells ends fast
	}
	if s.dropsWrite(l) {
		return
	}
	t := s.targetOf(l, e, true)
	if t.numeric {
		s.countNumericStop(l.Root.V, e)
		if e.Kind == Real {
			s.noteNumericStop(e, w, l.Root.V)
		} else if e.Kind == Param && (isCharRead(l.Root.V) || constStringByteRead(l.Root.V)) && s.carriesOut() {
			// only a note for the callers (Summary.CharStopped), no flow: the judgment that counts char_reads may be used
			s.noteCharStopped(int(e.Param), s.eng.funcID(s.fn))
		} else if e.Kind == Param {
			s.noteNumStopped(int(e.Param), s.eng.funcID(s.fn))
		}
		return
	}
	if t.trunc {
		s.truncated = true
	}
	if t.widened {
		s.widened = true
	}
	if t.capLost {
		s.capMerged = true
	}
	at, fullPath := l, l.Path
	l, e, set := t.loc, t.e, t.set
	var m flowMark
	if w != nil {
		m = w.mark
	}
	m = s.targetMark(t, m)
	if old, ok := set[e]; ok {
		s.lowerMark(ref{l, e}, m)
		// The element is already here. If it came with other guards, the
		// guards recorded for it do not describe it any more.
		if old != nil && w != nil {
			differ := !(sameGuards(old.guards(), w.guards()) && sameGuards(old.calleeGuards(), w.calleeGuards()) && old.call() == w.call())
			// (a reason that is unguarded from the start: the element came by two cells that have other guards, expandParam)
			differ = differ || (w.unguarded() && !old.unguarded())
			// The guards of a hop are not all: a φ or a return up the chain
			// may hold others. If the two come from different places, the
			// guards of the whole chains are compared.
			if !differ && !old.unguarded() && !sameFrom(old.from, w.from) {
				k := ref{l, e}
				og, oo := s.guardsOfChain(l, e)
				ng, no := s.guardsOfChainShared(c, w, k)
				differ = oo || no || !sameGuards(og, ng)
			}
			if differ {
				// the epoch moves only when what a chain reads changes: a hop that is unguarded, or that holds the
				// functions of w already, stays as it is however often the element comes again
				if gs, ok := orHop(old, w); ok {
					if !sameGuards(old.guards(), gs) {
						old.mk().guards = gs
						s.guarded = s.guarded || len(gs) > 0
						s.guardEpoch++
					}
				} else if !old.unguarded() {
					old.markUnguarded()
					s.guardEpoch++
				}
			}
			s.writeOverFuncSeed(set, ref{l, e}, old, w, alias)
		}
		return
	}
	if s.storeHolds(l, e) {
		return // as above: the element is there, with no reason of this function
	}
	if e.Kind == Param && !e.whole {
		// the cell holds all of what the parameter has below the path already: the same element with its own shape adds nothing, and
		// its reason (a call through the candidates of a dispatch, say) must not replace the one that put the whole element there
		if _, ok := set[e.WithWhole()]; ok {
			s.lowerMark(ref{l, e.WithWhole()}, m)
			// the instruction wrote the value into the element that the cell holds: a read that leaves out what is
			// overwritten (cellorder.go) looks at the writers of that one
			if s.order != nil {
				s.noteWrite(l.Root, l.Path, e.WithWhole())
			}
			return
		}
	}
	// The notes of the hop are made only when it is kept: an element that is there already (most of the
	// additions, in a long run) needs none, and they do not change what is compared above (guards, where it
	// came from).
	if w != nil {
		w = s.keepHop(w, alias)
	}
	if s.walkedWrite || s.movedArrays != nil {
		w = s.withUnfixedNote(w, at)
	}
	if t.charNote {
		w = s.withCharNote(w)
	}
	if t.trunc {
		// the hop that put the element into the cell below the cut: the cell stands for everything under it
		w = s.withCutNote(w, at.Root, t.loc.Path, pathDepth(fullPath), "stored")
	}
	if t.widened {
		w = s.withCellWidenedNote(w)
	}
	set[e] = w
	s.marks.set(ref{l, e}, m)
	if e.Kind == Param {
		if s.paramElems == nil {
			s.paramElems = map[Loc]*int32{}
		}
		held := s.paramElems[l]
		if held == nil {
			held = new(int32)
			s.paramElems[l] = held
		}
		*held++
		if *held == maxCellElems+1 {
			s.nothing.widen(l)
		}
	}
	s.changed = true
	s.adds++
	if e.unchecked() {
		s.uncheckedAdds++
	}
	if s.rootVer == nil {
		s.rootVer = map[Root]int{}
	}
	s.rootVer[l.Root]++
	if s.addLog == nil {
		s.addLog = map[Root][]string{}
	}
	// one entry for each step of the version of the root (collect reads the log by it)
	s.addLog[l.Root] = append(s.addLog[l.Root], l.Path)
}

// touches reports whether an element added at the path p of a root changes what
// collect says of the path l: it does when p is l, an object that encloses l, or
// something stored below l (the three things collectUncached reads).
func touches(l, p string) bool {
	if pathHasPrefix(p, l) {
		return true // l itself, or below it
	}
	if l == "" {
		return false
	}
	return p == "" || (len(p) < len(l) && l[len(p)] == '/' && strings.HasPrefix(l, p))
}

// collect reads everything that is known about the location: the taint of
// enclosing objects (extended to the path being read), the cell itself, and
// everything stored below it. Of a part that the declared types do not have,
// it reads the one cell where such parts are written too (typedCell).
func (s *state) collect(l Loc) []found {
	return s.answerOf(l).found
}

// answerOf is collect with the answer itself, which holds what is worked out about it (copyonce.go).
func (s *state) answerOf(l Loc) *collected {
	lp, wild := normPath(l.Path)
	if s.opaque[l.Root] && hasIdxSeg(lp) {
		// a function that is not read had the memory (it may have moved the elements: a sort): any element may be where
		// a "[k]" is read
		lp, wild = collapseIdx(lp), true
	}
	if s.collectMemo != nil {
		if c, ok := s.collectMemo[l]; ok {
			return c
		}
	}
	// What is known of a location changes only when something is added to
	// its root: until then, the answer stands.
	ver := s.rootVer[l.Root]
	if c, ok := s.collectCache[l]; ok {
		if c.ver == ver {
			return c.collected
		}
		// Something was added to the root, but not necessarily to what this
		// location reads: if not, the answer stands.
		stale := false
		idx := s.anyIdx || hasIdxSeg(lp) // the same for every entry of the log
		beside := s.readsBeside(l.Root, lp)
		for _, p := range s.addLog[l.Root][c.ver:ver] {
			if touchesPathIdx(idx, lp, p) || beside.touched(idx, p) {
				stale = true
				break
			}
		}
		if !stale {
			s.collectCache[l] = cachedCollect{ver, c.collected}
			if s.collectMemo != nil {
				s.collectMemo[l] = c.collected
			}
			return c.collected
		}
	}
	out := s.collectUncached(l, lp, wild)
	out = s.appendBeside(out, l.Root, s.readsBeside(l.Root, lp))
	if s.collectCache == nil {
		s.collectCache = map[Loc]cachedCollect{}
	}
	answer := &collected{found: out}
	s.collectCache[l] = cachedCollect{ver, answer}
	if s.collectMemo != nil {
		s.collectMemo[l] = answer
	}
	return answer
}

func (s *state) collectUncached(l Loc, lp string, wild bool) []found {
	// a read below a slice that may start later than its array (elemidx.go) is a read of the array, at any element
	l.Path = lp
	cm := s.cellsOf(l.Root)
	// The answer is made once, at its size: growing it by appending leaves the
	// smaller arrays behind as garbage, and these slices are what the analysis
	// makes the most of.
	paths := s.pathsOf(l.Root, cm)
	if s.anyIdx || hasIdxSeg(lp) {
		return s.collectIdx(l, wild, paths, cm)
	}
	first := sort.SearchStrings(paths, l.Path)
	n := 0
	if l.Path != "" {
		n += len(cm[""])
		for i := 1; i < len(l.Path); i++ {
			if l.Path[i] == '/' {
				n += len(cm[l.Path[:i]])
			}
		}
	}
	for i := first; i < len(paths) && strings.HasPrefix(paths[i], l.Path); i++ {
		if pathHasPrefix(paths[i], l.Path) {
			n += len(cm[paths[i]])
		}
	}
	var out []found
	if n > 0 {
		out = make([]found, 0, n)
	}
	// The enclosing objects, outermost first: an enclosing object that is
	// tainted as a whole taints this part.
	enclosing := func(p string) {
		set := cm[p]
		if set == nil {
			return
		}
		for _, e := range s.elemsOf(l.Root, p, set) {
			out = s.appendEnclosing(out, Loc{l.Root, p}, e, l.Path[len(p):])
		}
	}
	if l.Path != "" {
		enclosing("")
		for i := 1; i < len(l.Path); i++ {
			if l.Path[i] == '/' {
				enclosing(l.Path[:i])
			}
		}
	}
	// The cell itself and everything stored below it: the paths are sorted,
	// so they are one run.
	for i := first; i < len(paths) && strings.HasPrefix(paths[i], l.Path); i++ {
		p := paths[i]
		if !pathHasPrefix(p, l.Path) {
			continue
		}
		rel := p[len(l.Path):]
		for _, e := range s.elemsOf(l.Root, p, cm[p]) {
			out = append(out, found{E: e, Cell: Loc{l.Root, p}, Orig: e, Rel: rel})
		}
	}
	return out
}

// cutPath is what a path comes to when it is put into a cell: the path cut to the depth of the function, and ended where the
// declared types of the root rule out a step (typedCell).
type cutPath struct {
	norm  string // the path with the views of slices worked out (normPath)
	path  string // the path of the cell
	trunc bool   // path is not the whole of norm
	k     int    // the depth the cut was made at
}

// cutPathKey is what the cut of a path depends on besides the depth: the path, and the type that its steps are walked down.
type cutPathKey struct {
	typ  ir.TypeID
	path string
}

// cutOf gives the cut of p below root and its normalised form. A summary written to hundreds of cells puts the same few paths
// into them again and again, so the result is kept: by the path and by the type of the root, as the same path is a part that
// one type has and another does not.
func (s *state) cutOf(root Root, p string) (cutPath, string) {
	k := s.k()
	key := cutPathKey{walkedType(root), p}
	if c, ok := s.cutCache[key]; ok && c.k == k {
		return c, c.norm
	}
	norm, _ := normPath(p)
	c := cutPath{norm: norm, k: k}
	c.path, c.trunc = s.trunc(root, norm, k)
	c.path, c.trunc = s.typedCell(root, norm, c.path, c.trunc)
	if s.cutCache == nil {
		s.cutCache = map[cutPathKey]cutPath{}
	}
	s.cutCache[key] = c
	return c, norm
}
