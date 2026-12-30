package taint

import (
	"runtime"
	"slices"
	"sort"
	"sync"
	"sync/atomic"
	"time"
	"unsafe"

	"github.com/yagihash/rivus/internal/runlimit"
	"github.com/yagihash/rivus/internal/sg"

	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/model"
	"github.com/yagihash/rivus/internal/sites"
)

// New creates an engine. graph may be nil: calls through interfaces and
// function values are then reported as unresolved.
func New(p *sg.Program, texts ir.Texts, st *sites.Result, rules *model.Rules, opts Options) *Engine {
	if opts.K <= 0 {
		opts.K = DefaultOptions().K
	}
	if opts.DepK < 0 {
		opts.DepK = 0
	}
	if opts.MaxPasses <= 0 {
		opts.MaxPasses = DefaultOptions().MaxPasses
	}
	if opts.Budget <= 0 {
		opts.Budget = DefaultOptions().Budget
	}
	if opts.FuncTimeout <= 0 {
		opts.FuncTimeout = DefaultOptions().FuncTimeout
	}
	var deps *dependencySinks
	if d := opts.DependencySinks; d != nil && st != nil {
		deps = newDependencySinks(d)
		st = st.WithDependencySinks(d.Sites)
	}
	// the loaders have checked the rules (Rules.Validate, after the expansion too): what is wrong there
	// costs its own symbol, not the alias models of the others
	aliasArgs, _ := rules.AliasArgs()
	e := &Engine{
		prog: p, texts: texts, sites: st, rules: rules, opts: opts,
		lateGrace:       runlimit.Grace,
		summaries:       map[*sg.Func]*Summary{},
		states:          map[*sg.Func]*state{},
		degraded:        map[*sg.Func]uint8{},
		spent:           map[*sg.Func]time.Duration{},
		addsTotal:       map[*sg.Func]int64{},
		guardLimit:      map[*sg.Func]bool{},
		coarsened:       map[*sg.Func]string{},
		capMerged:       map[*sg.Func]bool{},
		aliasCut:        map[*sg.Func]bool{},
		aliasDeep:       map[*sg.Func]bool{},
		mirrorCut:       map[*sg.Func]bool{},
		ptrCut:          map[*sg.Func]bool{},
		coarse:          map[*sg.Func]*coarseSCC{},
		globals:         newGlobalStore(),
		aliasArgs:       aliasArgs,
		aliasValueCells: rules.AliasValueCells(),
		elementResults:  rules.ElementResults(),

		sharedFields: rules.SharedFields(),
		namedParts:   writesNamedParts(rules),
		table:        newRuleTable(rules, st),
		deps:         deps,
		responses:    newResponseSinks(rules),
	}
	if st != nil {
		e.root = st.ProjectRoot
		e.namedFields = model.FieldsNamed(st.Fields)
		e.fieldSaidNone = model.SaysFieldNone(st.Fields)
		// what a function that is not read had is asked only at a sink that reads a part of a value: a program with
		// no such sink keeps none of it
		if slices.ContainsFunc(st.Sites, func(x *sites.Site) bool { return len(partsRead(x.Sink)) > 0 }) {
			e.receivedEmpty = receivedEmptyTypes(rules)
			e.made = newMadePairs(rules)
		}
	}
	return e
}

func (e *Engine) funcID(fn *sg.Func) string { return fn.ID }

// SetLoadErrors tells the engine what the loading of the code could not see:
// they become missing_source uncertainties.
func (e *Engine) SetLoadErrors(errs []ir.LoadError) { e.loadErrors = errs }

// Run analyses every function with a body, callees before callers, until the
// summaries stop changing.
func (e *Engine) Run() *Result {
	start := time.Now()
	e.reach = e.prog.Reachable()
	e.reachCB = e.prog.ReachableWithCallbacks()
	fns := e.prog.Funcs
	base := func(ci *sg.Instr) []*sg.Func {
		if ci.Op == ir.OpMakeClosure {
			// a closure that is not only called where it is made has its summary applied at the
			// place it is made (C-7): the function that makes it depends on it
			if ci.Escapes && ci.IR != nil {
				if f := e.prog.ByID[string(ci.IR.Func)]; f != nil {
					return []*sg.Func{f}
				}
			}
			return nil
		}
		// the functions that the callback rows of a model make concrete here (a library function that calls
		// what it was given): this function needs their summaries
		cb := append(e.callbackFuncs(ci), e.implicitFuncs(ci)...)
		if len(cb) == 0 {
			if ci.StaticID != "" {
				if ci.Static != nil {
					return []*sg.Func{ci.Static}
				}
				return nil
			}
			return ci.CandidateFns
		}
		if ci.StaticID != "" {
			if ci.Static != nil {
				return append([]*sg.Func{ci.Static}, cb...)
			}
			return cb
		}
		return append(append([]*sg.Func(nil), ci.CandidateFns...), cb...)
	}
	// the functions that the function values of the code of the project name (funccells.go): the call that reads them
	// from a cell needs their summaries, so the function that makes them is analysed after them
	refs := funcRefs(fns)
	callees := func(ci *sg.Instr) []*sg.Func {
		if ci.Op != ir.OpCall && ci.Op != ir.OpMakeClosure {
			return refs[ci]
		}
		out := base(ci)
		if r := refs[ci]; len(r) > 0 {
			out = append(out[:len(out):len(out)], r...)
		}
		return out
	}
	sccs, callers := order(fns, callees)
	e.called = calledByOthers(fns)
	if e.opts.FuncCosts {
		e.cycles = largeCycles(sccs)
	}
	e.recursive = recursiveFuncs(sccs, callees)
	e.usingResults = usingResults(e.recursive, callees)
	levels := levelsOf(sccs, callees)
	st0 := Stats{Levels: len(levels), LargestSCCDeps: e.coarsenBySize(sccs)}
	for _, lv := range levels {
		if len(lv) > st0.WidestLevel {
			st0.WidestLevel = len(lv)
		}
		for _, scc := range lv {
			if len(scc) > st0.LargestSCC {
				st0.LargestSCC = len(scc)
				if e.opts.PassStats {
					e.largestSCC = scc
				}
			}
		}
	}
	e.iterDumps = e.planIterDumps(levels)
	e.writersOf(nil) // made now: the analyses read it together

	e.dirty = map[*sg.Func]bool{}
	for _, fn := range fns {
		e.dirty[fn] = true
	}
	st := st0
	st.Functions = len(fns)
	var deadline time.Time
	if e.opts.Timeout > 0 {
		deadline = start.Add(e.opts.Timeout)
		e.deadline = deadline
	}
	var memHit atomic.Bool
	expired := func() bool {
		if e.opts.MemoryStop != nil && e.opts.MemoryStop.Load() {
			memHit.Store(true)
			return true
		}
		if e.deps != nil && e.deps.over.Load() {
			return true // the run is given up: what is left is not analysed
		}
		return e.opts.TimeUp != nil && e.opts.TimeUp.Load() || !deadline.IsZero() && time.Now().After(deadline)
	}
	workers := e.opts.Workers
	if workers <= 0 {
		workers = runtime.NumCPU()
	}
	var timedOut atomic.Bool
	var reanalyses atomic.Int64
	var lastUnstable []string
	var lastChanged int
	for pass := 0; pass < e.opts.MaxPasses; pass++ {
		st.Passes = pass + 1
		e.pass = pass + 1
		var anyDone atomic.Bool
		var changedNow []string
		var changedMu sync.Mutex
		for _, level := range levels {
			// the components of a level do not call each other: they run
			// together, and what they write to the global state is merged
			// after them
			runLevel(level, workers, func(scc []*sg.Func) {
				if len(scc) >= parallelSCC {
					// A large component: its functions are analysed together, each
					// against the summaries the last round left, and published
					// in the order of the component after the round.
					// This is so for any number of workers (with one, the round runs one
					// function after the other): the output does not depend on -workers.
					for iter := 0; iter < 8; iter++ {
						var todo []*sg.Func
						for _, fn := range scc {
							if expired() {
								timedOut.Store(true)
								break
							}
							if e.takeDirty(fn) {
								todo = append(todo, fn)
							}
						}
						if len(todo) == 0 {
							break
						}
						anyDone.Store(true)
						reanalyses.Add(int64(len(todo)))
						results := make([]*fnResult, len(todo))
						// the clock is looked at before each function: after the limit the rest of the round is not
						// computed (its result stays nil and is not published)
						runParallel(len(todo), workers, func(i int) {
							if expired() {
								timedOut.Store(true)
								return
							}
							results[i] = e.compute(todo[i])
						})
						progress := false
						var roundChanged map[*sg.Func]bool
						if e.iterDumps[scc[0]] != nil {
							roundChanged = map[*sg.Func]bool{}
						}
						for i, fn := range todo {
							if results[i] == nil {
								e.markDirty(fn) // not computed: it is still to be analysed (unfinished)
								continue
							}
							if e.commit(fn, results[i], callers) {
								progress = true
								if roundChanged != nil {
									roundChanged[fn] = true
								}
								changedMu.Lock()
								changedNow = append(changedNow, e.funcID(fn))
								changedMu.Unlock()
							}
						}
						if roundChanged != nil {
							e.dumpRound(scc, pass+1, len(todo), roundChanged)
						}
						if !progress {
							break
						}
					}
					return
				}
				for iter := 0; iter < 8; iter++ {
					progress := false
					for _, fn := range scc {
						if expired() {
							timedOut.Store(true)
							break
						}
						if !e.takeDirty(fn) {
							continue
						}
						anyDone.Store(true)
						reanalyses.Add(1)
						if e.analyzeFunc(fn, callers) {
							progress = true
							changedMu.Lock()
							changedNow = append(changedNow, e.funcID(fn))
							changedMu.Unlock()
						}
					}
					if !progress || len(scc) == 1 && !selfCalls(scc[0], callees) {
						break
					}
				}
			})
			e.commitGlobals()
		}
		e.notePassSize(pass + 1)
		sort.Strings(changedNow)
		lastChanged = len(changedNow)
		if len(changedNow) > 10 {
			changedNow = changedNow[:10]
		}
		lastUnstable = changedNow
		if e.memoryCut.Load() {
			// a function was stopped in its analysis: the run is stopped even when no function was left to skip
			memHit.Store(true)
			timedOut.Store(true)
		}
		if timedOut.Load() {
			if memHit.Load() {
				st.MemoryStopped = true
			} else {
				st.TimedOut = true
			}
			break
		}
		if !anyDone.Load() {
			st.Converged = true
			break
		}
		if !e.anyDirty(e.dirty) {
			st.Converged = true
			break
		}
	}
	if e.deps != nil && e.deps.over.Load() {
		return &Result{DependencySinksOverLimit: true, DependencySinkReaches: e.deps.reach.Load()}
	}
	st.Reanalyses = int(reanalyses.Load() + e.specRuns.Load())
	st.SpecValueApplies = int(e.specValueApplies.Load())
	st.ValueCandidatesExamined, st.CaptureScanElems = e.candidatesExamined.Load(), e.captureScanElems.Load()
	st.CellPathsTotal, st.LargestCellPaths = e.cellPathsTotal.Load(), int(e.cellPathsLargest.Load())
	st.DroppedGlobals = e.droppedGlobals()
	e.identityStores.Range(func(_, _ any) bool { st.IdentityGlobalStores++; return true })
	// the functions that changed in the last pass say what is not settled, and only a run that did not
	// converge has any (a run that converged may have changed them in its last pass: that is settling)
	if !st.Converged {
		st.Unstable, st.UnstableCount = lastUnstable, lastChanged
	}
	sort.Strings(e.notConverged)
	st.NotConverged = e.notConverged
	st.PassChanges = e.passChanges
	st.PassSizes = e.passSizes
	st.SCCCoarsened = len(e.coarseList)
	for _, sum := range e.summaries {
		n, steps := 0, 0
		for _, o := range sum.Outputs {
			n += len(o.Elems)
			for _, oe := range o.Elems {
				steps += oe.Steps.len()
				countFlatOutput(&st, e.opts.PassStats, o.Kind, oe)
			}
		}
		st.SummaryElems += n
		st.SummarySinkReaches += len(sum.Sinks)
		st.SummaryElemBytesEst += int64(n) * int64(unsafe.Sizeof(OutElem{}))
		st.SummarySteps += steps
		// The summaries are in a map: ties go to the smaller name, so that
		// the same code always gives the same answer.
		if n > st.LargestElems || (n == st.LargestElems && n > 0 && sum.Func < st.LargestSummary) {
			st.LargestElems, st.LargestSummary = n, sum.Func
		}
	}
	if u, funcs, outputs := e.outLimitRecord(); u != nil {
		st.OutWidenedFuncs, st.OutWidenedOutputs = funcs, outputs
	}
	var depSpent, ownSpent time.Duration
	for fn, d := range e.spent {
		if fn.Dep {
			depSpent += d
		} else {
			ownSpent += d
		}
	}
	e.addsStats(&st)
	st.DepSpentMilli, st.OwnSpentMilli = depSpent.Milliseconds(), ownSpent.Milliseconds()
	for _, d := range e.degraded {
		switch {
		case d&degFuncTimeout != 0:
			st.FuncTimeouts++
		case d&degRunTimeout != 0:
			st.RunTimeouts++
		case d&degMemoryStop != 0: // said by MemoryStopped
		default:
			st.BudgetExhausted++
		}
	}
	// A function that only its second analysis was stopped by a clock is counted too; one the first stopped is counted once.
	for fn, by := range e.clockSkips {
		if e.degraded[fn]&degClocks != 0 {
			continue
		}
		switch {
		case by&degFuncTimeout != 0:
			st.FuncTimeouts++
		case by&degRunTimeout != 0:
			st.RunTimeouts++
		}
	}
	// What stopped on the clock depends on the load of the machine: the same run on a quieter
	// one may find more.
	st.LoadDependent = st.FuncTimeouts > 0 || st.RunTimeouts > 0 || st.TimedOut || st.MemoryStopped
	st.DurationMilli = time.Since(start).Milliseconds()
	st.FuncTimeoutOvershootMilli = e.funcOvershoot.Milliseconds()
	if over := st.DurationMilli - e.opts.Timeout.Milliseconds(); e.opts.Timeout > 0 && over > 0 {
		st.TimeoutOvershootMilli = over
	}
	e.ropes.drop()
	e.columns.drop()
	res := e.collect(st)
	if e.deps != nil {
		res.DependencySinkReaches = e.deps.reach.Load()
	}
	if st.TimedOut || st.MemoryStopped {
		res.Unfinished = e.unfinished()
	}
	return res
}

// analyzeFunc analyses one function and reports whether its summary or the
// global state changed. Dependents are marked dirty.
func (e *Engine) analyzeFunc(fn *sg.Func, callers map[*sg.Func][]*sg.Func) bool {
	return e.commit(fn, e.compute(fn), callers)
}

// fnResult is what the analysis of a function leaves, before it is published.
type fnResult struct {
	s       *state
	sum     *Summary
	took    time.Duration
	changed bool // the global state would grow
	writes  []globalWrite
	reads   []globalReader
}

// newState is the state of an analysis of a function.
func (e *Engine) newState(fn *sg.Func) *state {
	return &state{
		eng: e, fn: fn, coarse: e.coarse[fn] != nil,
		isGo:        fn != nil && ir.LangOf(ir.FuncID(fn.ID)) == ir.LangGo,
		cells:       map[Root]map[string]Set{},
		paramRoot:   map[Root]int{},
		findings:    map[findingKey]*rawFinding{},
		sinkReaches: map[sinkKey]*SinkReach{},
	}
}

// compute analyses a function. It writes nothing that another function reads:
// it reads the summaries of the callees and the global state as they are.
func (e *Engine) compute(fn *sg.Func) *fnResult {
	s := e.newState(fn)
	var cpu0 time.Duration
	var haveCPU bool
	if e.opts.SlowFunc != nil {
		runtime.LockOSThread()
		defer runtime.UnlockOSThread()
		cpu0, haveCPU = threadCPU()
	}
	began := time.Now()
	s.analyze()
	e.noteCellPaths(s)
	s = e.withResultSeeds(fn, s)
	s.unfollowedNotes()
	s.keptRowNotes()
	took := time.Since(began)
	// the summary is joined with the one of the earlier visits
	sum := joinSummaries(e.summaryOf(fn), s.summarize())
	sum.clip()
	e.ropes.share(sum)
	e.columns.share(sum)
	if sum.AliasesCut {
		e.noteAliasCut(fn)
	}
	if sum.AliasesDeep {
		e.noteAliasDeep(fn)
	}
	if c := e.coarse[fn]; c != nil {
		sum.Coarse = c
	}
	// Too many guards matter only where taint is told apart by them: where
	// something is sanitized, or a source's own label is returned.
	if s.guardOverflow && sanitizes(sum) {
		e.noteGuardLimit(fn)
	}
	if s.truncated || s.widened {
		e.noteCoarsened(fn, s.truncated, s.widened)
	}
	if s.capMerged {
		e.noteCapMerged(fn)
	}
	if e.opts.SlowFunc != nil {
		if d := time.Since(began); d > e.opts.SlowThreshold {
			var cpu time.Duration
			if haveCPU {
				if c1, ok := threadCPU(); ok {
					cpu = c1 - cpu0
				}
			}
			e.opts.SlowFunc(e.funcID(fn), d, cpu, len(sum.Outputs), len(s.cells))
		}
	}
	// What the function writes to global variables waits for the end of the
	// level; whether it adds anything is read from the global state, which
	// does not change while a level runs.
	r := &fnResult{s: s, sum: sum, took: took}
	for root, cm := range s.cells {
		g := root.V
		if g == nil || g.Kind != sg.KGlobal {
			continue
		}
		if e.rules.HoldsNothing(g.Name) {
			continue // what is written to it is read back by nobody outside the function (dropsWrite): not stored, not read
		}
		r.reads = append(r.reads, globalReader{g, fn})
		for path, set := range cm {
			for el := range set {
				if el.Kind != Real {
					continue
				}
				if set[el] == nil {
					continue // read from the global state, not produced here
				}
				if s.summaryStops() {
					break
				}
				gw := globalWrite{g: g, path: path, e: el, fn: e.funcID(fn)}
				if e.tracing(el) {
					s.traceWrite(fn, g, root, path, el)
				}
				if !e.globals.has(g, path, el) {
					r.changed = true
					// the steps the writer took, for the path of whoever reads it
					gw.steps = s.trace(Loc{root, path}, el)
				}
				r.writes = append(r.writes, gw)
			}
		}
	}
	r.s = s.kept()
	return r
}

// kept is what commit takes of a finished analysis: the findings, the suppressions, the
// uncertainties and the counts, with what the budget check reads. The cells and the caches are the bulk
// of the memory and nothing reads them after the result is made. The results of a large
// component are all held until the round is committed, so the result holds this and not the whole state.
func (s *state) kept() *state {
	return &state{
		eng: s.eng, fn: s.fn,
		findings: s.findings, suppressions: s.suppressions, uncertain: s.uncertain,
		numericStops: s.numericStops, numericCount: s.numericCount, charCount: s.charCount, staleMarks: s.staleMarks,
		adds: s.adds, exceeded: s.exceeded, exceededBy: s.exceededBy, flow: s.flow,
	}
}

// commit publishes the result of the analysis of a function, and reports
// whether its summary or the global state changed. Dependents are marked.
func (e *Engine) commit(fn *sg.Func, r *fnResult, callers map[*sg.Func][]*sg.Func) bool {
	s, sum, changed := r.s, r.sum, r.changed
	e.mu.Lock()
	defer e.mu.Unlock()
	e.spent[fn] += r.took
	e.addsTotal[fn] += int64(s.adds)
	if a := int64(s.adds); a > e.addsMaxRun {
		e.addsMaxRun = a
	}
	e.notePackage(fn, r.took)
	e.noteFuncTime(fn, r.took, int64(s.adds))
	if s.exceeded {
		e.degraded[fn] |= s.exceededBy
		if s.exceededBy&degMemoryStop != 0 {
			e.memoryCut.Store(true)
		}
		if over := r.took - e.opts.FuncTimeout; s.exceededBy == degFuncTimeout && over > e.funcOvershoot {
			e.funcOvershoot = over
		}
	}
	// A function that keeps costing time (its callees' summaries change and
	// it is visited again) is not visited again once it has used what one
	// analysis is allowed (four times the limit of one): its summary may miss flows,
	// and says so.
	if e.spent[fn] > 4*e.opts.FuncTimeout {
		e.degraded[fn] |= degFuncTimeout
	}
	if old := e.summaries[fn]; old == nil || old.Sig != sum.Sig {
		e.notePassChange(fn, old, sum)
		e.traceSummary(fn, sum)
		changed = true
		for _, c := range callers[fn] {
			e.dirty[c] = true
		}
		e.markSpecUsers(fn)
	}
	e.countInside(e.summaries[fn], sum)
	e.summaries[fn] = sum
	e.pendingGlobals = append(e.pendingGlobals, r.writes...)
	e.pendingReaders = append(e.pendingReaders, r.reads...)
	// What the result needs of the analysis is the findings, the
	// suppressions and the uncertainties. The cells and the caches are the
	// bulk of the memory, and the function is analysed afresh if it is
	// visited again.
	// A visit that was cut short (the budget, the time limit) saw part of the
	// function: it does not take away what an earlier visit found. A complete
	// visit replaces the earlier one, as before.
	if prev := e.states[fn]; s.exceeded && prev != nil {
		keepEarlier(s, prev)
	}
	e.states[fn] = s.kept()
	if e.opts.AfterFunc != nil {
		e.opts.AfterFunc()
	}
	return changed
}

// keepEarlier adds to the state of a visit that was cut short what the earlier
// visit of the function found: a finding by its key (the labels of both, the
// shorter path with its guards, as when the functions' results are merged), the
// suppressions, the uncertainties and the places where data stopped at a number.
func keepEarlier(s, prev *state) {
	if prev.numericCount > s.numericCount {
		s.numericCount = prev.numericCount
	}
	if prev.charCount > s.charCount {
		s.charCount = prev.charCount
	}
	if s.findings == nil {
		s.findings = map[findingKey]*rawFinding{}
	}
	for k, pf := range prev.findings {
		mark := pf.markIn(prev.staleMarks)
		cur := s.findings[k]
		if cur == nil {
			cp := *pf
			cp.mark = mark
			s.findings[k] = &cp
			continue
		}
		cp := *cur
		cp.mark = cur.markIn(s.staleMarks).meet(mark)
		cp.labels = map[string]bool{}
		for l := range cur.labels {
			cp.labels[l] = true
		}
		for l := range pf.labels {
			cp.labels[l] = true
		}
		if pf.steps.len() < cp.steps.len() {
			cp.steps = pf.steps
			cp.guards = pf.guards
		}
		s.findings[k] = &cp
	}
	for k, sp := range prev.suppressions {
		if s.suppressions == nil {
			s.suppressions = map[string]*Suppression{}
		}
		if _, ok := s.suppressions[k]; !ok {
			s.suppressions[k] = sp
		}
	}
	s.uncertain = append(s.uncertain, prev.uncertain...)
	s.flow = s.flow.with(prev.flow)
	for o, st := range prev.numericStops {
		if s.numericStops == nil {
			s.numericStops = map[string]numericStop{}
		}
		if _, ok := s.numericStops[o]; !ok {
			s.numericStops[o] = st
		}
	}
}

// noteCellPaths adds the cells of one analysis to the counts of the run: it is called after every analyze().
func (e *Engine) noteCellPaths(s *state) {
	n := 0
	for r, cm := range s.cells {
		n += s.cellPaths(r, cm)
	}
	e.cellPathsTotal.Add(int64(n))
	for {
		cur := e.cellPathsLargest.Load()
		if int64(n) <= cur || e.cellPathsLargest.CompareAndSwap(cur, int64(n)) {
			return
		}
	}
}
