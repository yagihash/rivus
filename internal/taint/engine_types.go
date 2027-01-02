package taint

import (
	"sync"
	"sync/atomic"
	"time"

	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/model"
	"github.com/yagihash/rivus/internal/sg"
	"github.com/yagihash/rivus/internal/sites"
)

// Options tunes the analysis.
type Options struct {
	// DependencySinks, when set, collects the sinks inside dependencies too (depsinks.go). Off by default, and there is no
	// flag.
	DependencySinks *DependencySinks
	// TrackUnread records in each summary the parameters whose data is passed to a call that is not read
	// (Summary.Unsure), for a caller that has to tell "there is no flow" from "the flow cannot be told".
	TrackUnread bool
	// K is the maximum access path depth.
	K int
	// KGiven: K was chosen by the user (-k). Without it a Dart function of the project cuts its paths one step deeper than
	// K where they have no /cap: step, and its "*" steps do not count (dartTrunc).
	KGiven bool
	// DepK is the access path depth of the functions of the dependencies (-dep-k): the paths are cut at DepK steps there,
	// and at K in the functions of the project. Zero is the same as K (-dep-k 3 with the default K is the depth before
	// the default was changed to 2). A cut path stands for everything below it, so a smaller DepK only adds flows.
	DepK int
	// MaxPasses bounds the number of times the whole program is revisited
	// while summaries change.
	MaxPasses int
	// Timeout bounds the whole run. When it expires, the functions not yet
	// analysed are left out and the result says so (depth_limit), as are the
	// flows not yet made into findings (engine_build.go). Zero means no limit.
	Timeout time.Duration
	// MemoryStop, when set and true, stops the run the way Timeout does: the functions that were not analysed yet are left
	// out, one that is being analysed (or summarized) is cut, and the result says so (stats.memory_stopped). Whoever sets it watches the memory
	// of the process (cmd/rivus: -stop-memory); the engine only reads it, so the result up to the stop does not depend on how
	// it was decided.
	MemoryStop *atomic.Bool
	// MemoryStopAt, when set, says when MemoryStop was set (zero: it was not): the building of the findings ends
	// runlimit.BuildWithin after that at the latest.
	MemoryStopAt func() time.Time
	// TimeUp, when set and true, stops the run as the end of Timeout does, and AfterFunc is called each time the analysis of a
	// function is published: with them a test stops a run at a chosen point, not by the clock or the memory of the machine
	// (cmd/rivus, RIVUS_INTERNAL_STOP_AFTER_FUNCS; no flag).
	TimeUp    *atomic.Bool
	AfterFunc func()
	// AfterFinding is AfterFunc for the findings: it is called each time one is built (RIVUS_INTERNAL_STOP_AFTER_FINDINGS).
	AfterFinding func()
	// BeforeFindings, when set, is called once, when the analysis is over and the findings are about to be built.
	BeforeFindings func()
	// FuncTimeout bounds the time of the analysis of one function, whatever
	// the budget; a function that exceeds it is treated like one that
	// exceeded the budget (depth_limit). Zero means the default.
	FuncTimeout time.Duration
	// DepFuncTimeout, when not zero, is the time of the analysis of one function of a dependency, in place of FuncTimeout.
	// cmd/rivus sets it from RIVUS_INTERNAL_DEP_FUNC_TIMEOUT, so that a test can have the clock stop a dependency and
	// nothing of the project; there is no flag.
	DepFuncTimeout time.Duration
	// Budget bounds the number of elements added while analysing one
	// function. A function that exceeds it is cut short and recorded as
	// depth_limit; its summary may then miss flows. Zero means the default.
	Budget int
	// SlowFunc, if set, is called for functions whose analysis took longer
	// than SlowThreshold. It is a development aid. d is the wall time; cpu is the CPU time of the
	// goroutine's own thread over the same span (0 when the system has no per-thread clock): wall time
	// grows with the collector and with the other workers, so a wall time well over the CPU time is not
	// the function's work. While SlowFunc is set, compute locks its goroutine to its OS thread to read it.
	// Workers is the number of functions analysed at the same time: the
	// strongly connected components of one level of the call graph (the ones
	// that do not call each other) run together. Zero is the number of CPUs.
	// The result does not depend on it.
	Workers int
	// NumericTaint follows taint through values of a number or bool type.
	// By default it stops there: the sinks of the injection categories take
	// text, and a number made from a request has no text to inject. Turn it
	// on for rules whose sinks are quantities (a size, a count, a delay).
	NumericTaint bool
	// CharTaint follows taint through one character read out of a text (a byte, a rune, a code unit: the instructions
	// the extractor marks CharRead), the arithmetic of it with a constant, and back into a text. A length, an index, a
	// comparison and a number made of it still stop. It does nothing with NumericTaint (that follows all numbers).
	CharTaint bool
	// PassStats adds to the stats what changed in the summaries in each pass, and the functions without a
	// model that tainted values reached the most. TraceElement is a site ID: where its
	// elements first leave their function is printed to stderr. Neither changes the findings.
	PassStats    bool
	TraceElement string
	// FuncCosts puts into Result.FuncCosts what each function cost, and into Result.Cycles the large cycles; nothing else differs.
	FuncCosts bool
	// PassStatsTop is how many packages packages_top lists (0: all of them), and PassStatsSort is what they are
	// ordered by: "reanalyses" (the default), "time", "functions" or "elems"; equal values go by name.
	PassStatsTop  int
	PassStatsSort string
	// FlowStops marks the notes of the calls with no model that stop a flow of the data of a source (flowstops.go).
	// It does not change the findings.
	FlowStops     bool
	SlowFunc      func(fn string, d, cpu time.Duration, outputs, roots int)
	SlowThreshold time.Duration
	// SCCCoarsenN (-scc-coarsen): a strongly connected component with N functions of the dependencies or more has them
	// solved at access path depth 0 from the start. Zero: none.
	SCCCoarsenN int
}

// DefaultSCCCoarsen is the default of -scc-coarsen: the number of dependency functions in one component from which they are
// solved at depth 0 (above what converges at depth 2, below what does not).
const DefaultSCCCoarsen = 5500

// DefaultOptions are the defaults.
func DefaultOptions() Options {
	return Options{K: 3, DepK: 2, SCCCoarsenN: DefaultSCCCoarsen, MaxPasses: 12, Budget: 400000, FuncTimeout: 60 * time.Second, PassStatsTop: 20}
}

// Engine runs the whole-program analysis.
type Engine struct {
	// root names the files of the project without its directory, for what is hashed (sites.Result.ProjectRoot).
	root ir.ProjectRoot

	seqKept   seqDecisions           // whether a note of the order stays, decided when a finding is built (seqdrop.go)
	funcFlows map[*sg.Func]*funcFlow // what guardedby.go reads of a function, made when a finding asks
	// the diagnostics
	pass        int
	passChanges []PassChange
	passSizes   []PassSize
	// expansions and mappedElems count the work of applying summaries in the current pass (PassSize)
	expansions, mappedElems atomic.Int64
	// heldSteps counts the cells that the walk of the copies of a struct visits and the places that it merges
	// (heldReach): the growth of that walk shows in no other counter
	heldSteps atomic.Int64
	// heldPlaces counts the places that the searches behind a held value visit (heldsearch.go): their growth shows in no
	// other counter either
	heldPlaces atomic.Int64
	seenEver   map[*sg.Func]map[uint64]struct{}
	unmodeled  unmodeledCount
	traced     map[*sg.Func]bool
	pkgs       map[string]*pkgAcc
	slow       map[*sg.Func]*slowAcc
	largestSCC []*sg.Func // the functions of the largest component (-pass-stats only)
	cycles     []Cycle    // the large components (Options.FuncCosts only)
	// dispatch caches dispatchGuards by call: what it makes depends on the call
	// alone, and it is asked at every analysis of the function.
	dispatch sync.Map // *sg.Instr -> map[*sg.Func][]Guard
	// capBases caches capBaseOfOrigin: string (a function ID) -> string
	capBases sync.Map
	// capFresh caches handsOnlyMade: freshKey -> bool
	capFresh sync.Map
	// madeResults caches returnsMade: freshKey -> bool
	madeResults sync.Map
	// shared is the result of sharedGlobals
	sharedOnce sync.Once
	shared     map[string]bool
	// ifaceTypes is the result of interfaceTypes
	ifaceTypesOnce sync.Once
	ifaceTypes     map[ir.TypeID]bool
	// strongPlaces caches strongPlacesOf by function.
	strongPlaces sync.Map // *sg.Func -> []strongPlace
	// ctorKept caches ctorKeepsThis by function.
	ctorKept sync.Map // *sg.Func -> bool
	// valueGuards is the same for the calls of function values (valueGuards).
	valueGuards sync.Map // *sg.Instr -> map[string][]Guard
	// applied is, for each call through an interface, a trait or a function value, the candidates that were applied (noteApplied).
	applied sync.Map // *sg.Instr -> *appliedSet
	// cellCalls is, for the calls of function values that read functions from a cell (funccells.go), the functions: *sg.Instr -> *cellCands
	cellCalls sync.Map
	// assumedCalls are the closures that were applied where they are made (assumedcalls.go): *sg.Instr -> the ID of the closure
	assumedCalls sync.Map
	// appliedBy are the calls that apply a closure made in the code (appliedby.go): *sg.Instr (the make_closure) -> []*sg.Instr
	appliedBy sync.Map
	// streamCtl is, for the StreamController that a function makes (the value of the call that makes it), the calls of listen and
	// add that name it (synclisten.go): *sg.Value -> *streamCtl
	streamCtl sync.Map
	// pausedSubs are the values that a call of StreamSubscription.pause is made on: *sg.Value -> true
	pausedSubs sync.Map
	// anyPause: a call of StreamSubscription.pause was seen on a subscription that is not the result of a listen in the same function; fieldSyncOnce and fieldSyncMap are the controllers held
	// in fields that are read to be sync (fieldSync)
	anyPause      atomic.Bool
	fieldSyncOnce sync.Once
	fieldSyncMap  map[string]bool
	// fieldClassOnce, fieldClassMap: the type that stands for each class family in a field key (fieldClassOf)
	fieldClassOnce sync.Once
	fieldClassMap  map[string]string
	// specCalls is the same for the analyses with function values given (funcspec.go), kept apart from cellCalls
	specCalls sync.Map
	// specs are the analyses of a function with function values given (funcspec.go), and specUsers, for a function whose
	// summary they read, the functions that used them
	specMu sync.Mutex
	// specRuns is how many times a function was analysed with the function values it was given (funcspec.go): counted in
	// Stats.Reanalyses, so that the scale watch sees the work that grows with the number of callers.
	specRuns atomic.Int64
	// candSites holds the table of each call site of a function value (candSite), made once
	candSites sync.Map // *sg.Instr -> func() *candSite
	// candidatesExamined and captureScanElems count work that must stay linear (Stats)
	candidatesExamined, captureScanElems atomic.Int64
	// specValueApplies is how many summaries a call of a function value applied inside an analysis with function values given
	// (specCandidates): it grows with the number of callers, not with their square.
	specValueApplies atomic.Int64
	// cellPathsTotal and cellPathsLargest count the (root, path) cells that the analyses built: all of them summed, and the most in one
	// analysis (Stats.CellPathsTotal, LargestCellPaths)
	cellPathsTotal, cellPathsLargest atomic.Int64
	specs                            map[string]*specEntry
	specUsers                        map[*sg.Func]map[*sg.Func]bool
	// specKeyMu: one analysis of a key at a time (a key is a lock; see specOf)
	specKeyMu sync.Map
	// specKeys writes the keys of specs and specKeyMu (funcspec.go)
	specKeys specKeys
	// originUse: whether what a parameter or captured variable holds can reach a call (decidesCalls, originuse.go)
	originUse originMemo

	// boundOnce, boundCalls: for each closure, how its calls are bound (callscovered.go)
	boundOnce  sync.Once
	boundCalls map[ir.FuncID]*closureCalls
	// paramCalls: for a parameter of a function, the calls of function values that what is passed there reaches (capcovered.go)
	paramCalls sync.Map

	// keyIdx are the searches that find an element of a slice by a key (keyindex.go), found once
	keyIdxOnce sync.Once
	keyIdx     *keyIndexes
	keyedOnce  sync.Once
	keyedEl    *keyedElems
	// elemCanonTable is the canon the cells of keys read the types with (elemname.go), made once
	elemCanonOnce  sync.Once
	elemCanonTable ir.TypeCanon
	kindOnce       sync.Once
	kinds          *kindTags // kindtag.go

	// consts is what the program says of the constants its fields hold (fieldconsts.go)
	constsOnce  sync.Once
	consts      *fieldConsts
	objectsOnce sync.Once // objects is made when first asked for (fieldguards.go)
	objects     *fieldAnswers
	builtOnce   sync.Once // built is made when first asked for (builttype.go)
	built       *builtTypes

	// implsIndex are the implementations of the trait methods that the program has, by the last name of the
	// trait and the method (callrows.go, methodImpls)
	implsOnce  sync.Once
	implsIndex map[string][]*sg.Func
	// projectUnits are the packages that have a function of the code of the project (bodyreplaced.go)
	projectOnce  sync.Once
	projectUnits map[string]bool
	methodsOnce  sync.Once
	// typeInfoOnce makes typeInfo and subtypes (loadTypes): the types of the program by ID, and the types that extend each.
	typeInfoOnce sync.Once
	typeInfo     map[string]*ir.TypeInfo
	// fieldDeclsOnce makes fieldDecls (Engine.allDeclarations).
	fieldDeclsOnce sync.Once
	fieldDecls     ir.Declarations
	// unsafeOnce makes unsafe (Engine.unsafeConversions).
	unsafeOnce sync.Once
	unsafe     unsafeConversions
	// sdkClasses is what the classes of the program that are types of the SDK too may hold (futurefield.go).
	sdkClasses sdkClasses
	subtypes   map[string][]string
	// typeClasses: the class of each type that a value of the program has (gocopied.go)
	typeClassOnce sync.Once
	typeClasses   map[ir.TypeID]ir.TypeClass
	methodsByType map[string][]*sg.Func
	// identityStores are the closures made (the make_closure instructions) whose write of a global was left out because it
	// writes back the value that was read from it (stats.identity_global_stores).
	identityStores sync.Map // *sg.Instr -> struct{}
	prog           *sg.Program
	// returned are the closures of Go dependencies that carry what they captured (capreturned.go).
	returnedOnce sync.Once
	returned     *returnedCaps
	// dropped are the parameters of the functions of the Go and Dart dependencies whose values a closure does not carry (capdropped.go)
	droppedOnce sync.Once
	dropped     *depDrops
	// written are the parameters of the functions of the Go dependencies through which an escaping closure writes (capwritten.go)
	writtenOnce sync.Once
	written     map[string]uint64
	// filledOnce and filled are the interface fields that the program fills with a made object (filledFields)
	filledOnce sync.Once
	filled     map[fieldKey]bool

	// makers says where each closure is made (the function and the place): made once, when first asked.
	makersOnce sync.Once
	makers     map[string]closureSite
	// cutCaptures are the closures whose captured values a call in a recursion did not get (capcycle_cut.go).
	cutCaptures sync.Map // *sg.Func -> bool

	// namedCycles are the functions of a cycle of named calls and closures (inNamedCycle).
	namedCyclesOnce sync.Once
	namedCycles     map[*sg.Func]int
	// chanIx is who calls whom, for the sends of a channel that is given to other functions (seqchan.go)
	chanOnce sync.Once
	chanIx   *chanIndex
	// recoverIx is what the program says of recover() (recover.go)
	recoverOnce sync.Once
	recoverIx   *recoverIndex
	// fieldNames are the field names that the instructions of the program use (the sinks that name a
	// field check theirs against it: fieldsink.go).
	// fields: the fields of each type (capcut.go)
	fields         fieldIndex
	holders        ptrHolderIndex // the structs that may hold a pointer (ptrholders.go)
	fieldNamesOnce sync.Once
	fieldNames     map[string]bool
	// reach is what the program can reach from its entry points (nil: unknown).
	reach map[*sg.Func]bool
	// reachCB is reach with the methods that a framework calls as entry points too.
	reachCB map[*sg.Func]bool
	texts   ir.Texts
	sites   *sites.Result
	rules   *model.Rules
	// namedFields is model.FieldsNamed of the field rules that the sites are made of (wholesource.go).
	namedFields map[string]map[string]bool
	// receivedEmpty are the types whose sources keep the type for the fields a received value usually does not carry
	// (emptyreceived.go).
	receivedEmpty map[string]bool
	// made are the rules that pair the sink of a call that makes an object with a sink of a field of it (madeplace.go).
	made *madePairs
	// fieldSaidNone is model.SaysFieldNone of the same rows (markedBy)
	fieldSaidNone bool
	// runSites says where the body of a Dart generator runs, for the paths (runsite_path.go); nil without Dart.
	runSites runSiteLookup
	opts     Options
	// aliasArgs: the calls whose result is the same storage as an argument
	// (a model flow with alias), by symbol.
	aliasArgs map[string]model.Selector
	// aliasValueCells: the calls whose alias result is the cell of the values of a map, not the whole map (a model flow with alias from `arg0[]`).
	aliasValueCells map[string]bool
	// elementResults: the calls whose result is an element of an operand (model.Rules.ElementResults).
	elementResults map[string][]model.Selector
	// sharedFields: the fields of the result of a call that are the same memory (a model with shared_fields), by
	// symbol and field name (sharedcells.go).
	sharedFields map[string]map[string]bool
	// namedParts: a flow of the rules writes a named part (partiface.go: writesNamedParts).
	namedParts bool
	// appliedChecks are the items of already_checked that were put on a value (appliedCheck, unchecked.go).
	appliedChecks sync.Map
	// table says which values that reach which sink are a finding (ruletable.go). Read only.
	table *ruleTable
	// deps is the state of Options.DependencySinks, nil without it (depsinks.go).
	deps *dependencySinks
	// responses is what the writes of rows are asked about, and rowWrites the sites made for them, by ID
	// (rowwrite.go). The functions are analysed at the same time.
	responses *responseSinks
	rowWrites sync.Map

	// mu guards what the analyses of the functions of one level write together:
	// the summaries, the states, the marks of the functions to analyse again,
	// the time spent and the notes. The global state is not written during a
	// level: what a function writes to it waits in pendingGlobals and
	// pendingReaders, and is merged when the level is done, so that what a
	// function reads of it does not depend on who ran first.
	mu             sync.RWMutex
	pendingGlobals []globalWrite
	pendingReaders []globalReader
	dirty          map[*sg.Func]bool
	summaries      map[*sg.Func]*Summary
	// ropes are the steps that the summaries hold, one node for each (rope_share.go)
	ropes ropeTable
	// columns are the columns of elements that the summaries hold, one for each content (elem_share.go)
	columns elemTable
	states  map[*sg.Func]*state
	globals *globalStore

	// notConverged lists the functions whose local analysis did not reach a
	// fixed point, each once (however many times it was analysed again).
	notConverged    []string
	notConvergedSet map[string]bool
	// degraded lists the functions whose analysis hit a limit, with which (the
	// deg* bits). They are analysed once and then left alone.
	degraded map[*sg.Func]uint8
	// clockSkips are the functions whose second analysis (funcspec, resultseed) a clock stopped (noteClockSkip), under specMu.
	clockSkips map[*sg.Func]uint8
	// memoryCut says that -stop-memory stopped the analysis of a function, so the run is stopped too.
	memoryCut atomic.Bool
	// spent is the time each function has used so far.
	spent map[*sg.Func]time.Duration
	// addsTotal is the number of elements each function has put into its sets over all its analyses (the sum of
	// state.adds); addsMaxRun is the largest of one analysis. They are only counted: nothing reads them to decide.
	addsTotal  map[*sg.Func]int64
	addsMaxRun int64
	// the work of applying summaries, summed over the analyses of all functions: the destinations looked at for
	// "nothing to add", and those placed for it (place). Read by tests only.
	dstsChecked, dstsPlaced int
	// guardLimit lists the functions with a flow that had more guards than
	// maxGuards: the flow is kept without the guards of its branches (capGuards).
	guardLimit map[*sg.Func]bool
	// coarsened lists the functions in which an access path was cut at the depth
	// k, or the cell of a parameter was merged into the whole of it: the cells are
	// coarser than the code (more than the truth, never less, but for capMerged).
	coarsened map[*sg.Func]string
	// capMerged lists the functions among them where such a merge took in the part of a captured value, whose flows
	// can be lost by it.
	capMerged map[*sg.Func]bool
	// aliasCut, mirrorCut and ptrCut are the functions where a limit left flows out (limitcuts.go).
	aliasCut, mirrorCut, ptrCut map[*sg.Func]bool
	aliasDeep                   map[*sg.Func]bool
	// coarse are the dependency functions that are solved at depth 0 (coarse.go), coarseList the components they are in.
	// Both are made before the run and not changed during it.
	coarse     map[*sg.Func]*coarseSCC
	coarseList []*coarseSCC
	// recursive are the functions in a call cycle, with the number of the cycle (recursiveFuncs). Made before the run and
	// not changed during it.
	recursive map[*sg.Func]int
	// usingResults are those of them that go down in a result of their cycle (usingResults); made and read like recursive.
	usingResults map[*sg.Func]bool
	// iterDumpDir is the directory for the dump of the summaries after each round of a large component
	// (RIVUS_INTERNAL_SUMMARY_DUMP_EACH_ITER; empty: none). iterDumps are the large components, by their first
	// function. Both are set before the run and not changed during it.
	iterDumpDir string
	iterDumps   map[*sg.Func]*iterDump
	// funcOvershoot is the longest time an analysis that -func-timeout stopped ran past the limit (stats.func_timeout_overshoot_ms).
	funcOvershoot time.Duration
	// deadline is when the whole run has to stop (zero: no limit).
	deadline time.Time
	// lateGrace is how long the findings are built for after a limit that the analysis already reached (runlimit.Grace).
	lateGrace time.Duration
	// writers lists, for each package variable, the functions that store to it.
	writers map[*sg.Value][]string
	// loadErrors are the problems the loading of the code had.
	loadErrors  []ir.LoadError
	skippedOnce sync.Once                // skippedBody indexes ir.FnSkipped once
	skipped     map[string]*ir.FnSkipped // the functions whose body the extractor could not read, by ID
	loadOnce    sync.Once                // indexLoadErrors runs once (buildFinding may run in several goroutines)
	recovered   map[string]string        // recoveredFiles
	errFuncs    map[string]string        // errorFunctions, made once
	// called is the functions that a call of another function may reach (calledByOthers), read-only after Run sets it.
	called map[*sg.Func]bool
	// callSites lists, for each function, the calls that may reach it.
	callSites map[*sg.Func][]*sg.Instr
	// heldNothing: for each package variable that holds nothing, the functions that wrote to it.
	heldMu      sync.Mutex
	heldNothing map[string]map[*sg.Func]bool

	// roundTripDetail is the detail of the note on a call of http.Client, "" without a RoundTripper of the project (roundtripper.go).
	roundTripOnce   sync.Once
	roundTripDetail string
}
