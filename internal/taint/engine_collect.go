package taint

import (
	"cmp"
	"slices"
	"sort"

	"github.com/yagihash/rivus/internal/sg"
)

func (e *Engine) collect(st Stats) *Result {
	res := &Result{Stats: st, Findings: []*Finding{}, Uncertainties: []*Uncertainty{}}

	merged := map[findingKey]*rawFinding{}
	fnList := make([]*sg.Func, 0, len(e.states))
	for fn := range e.states {
		fnList = append(fnList, fn)
	}
	sort.Slice(fnList, func(i, j int) bool { return fnList[i].ID < fnList[j].ID })

	e.markFlowStops() // before the notes are read: the same note of two functions is one, marked if any of them is
	seenU := map[string]*Uncertainty{}
	stops := modelStopCounts{}
	charNotes := map[string]*Uncertainty{} // char_read_in_callee: one for each (caller, callee)
	fvNotes := map[string]*fvNote{}        // func_value_into_dependency and capDroppedDetail: one for each callee (funccells.go, capdropped.go)
	overDep := depLimits{}                 // the limits on function values in a dependency: one for each function (deplimit.go)
	for _, fn := range fnList {
		s := e.states[fn]
		keys := make([]findingKey, 0, len(s.findings))
		for k := range s.findings {
			keys = append(keys, k)
		}
		sort.Slice(keys, func(i, j int) bool {
			if keys[i].origin != keys[j].origin {
				return keys[i].origin < keys[j].origin
			}
			return keys[i].sink < keys[j].sink
		})
		for _, k := range keys {
			rf := s.findings[k]
			mark := rf.markIn(s.staleMarks)
			cur := merged[k]
			if cur == nil {
				cp := *rf
				cp.labels = map[string]bool{}
				for l := range rf.labels {
					cp.labels[l] = true
				}
				cp.mark = mark
				merged[k] = &cp
				continue
			}
			for l := range rf.labels {
				cur.labels[l] = true
			}
			cur.mark = cur.mark.meet(mark)
			if rf.decision > cur.decision || rf.decision == cur.decision && rf.steps.len() < cur.steps.len() {
				cur.steps, cur.guards, cur.decision = rf.steps, rf.guards, rf.decision
			}
		}
		if fn.Dep {
			overDep.add(s)
			continue
		}
		for _, sp := range s.suppressions {
			sp.Position = position(sp.pos)
			sp.Snippet = e.texts.Snippet(sp.pos)
			if sp.listed() {
				res.Suppressions = append(res.Suppressions, sp)
			}
			stops.add(sp)
		}
		for _, u := range s.uncertain {
			if isCharStopNote(u) {
				// one for each pair of the function that calls and the function that read the characters (not one for every
				// call): the place is the smallest of the pair's, so that the order of the work does not matter
				k := u.Func + "|" + u.Symbol
				if have := charNotes[k]; have == nil {
					cp := *u
					charNotes[k] = &cp
				} else if posBefore(u.pos, have.pos) {
					have.pos = u.pos
				}
				continue
			}
			key := u.Kind + "|" + u.Symbol + "|" + u.Func + "|" + posKey(u.pos)
			if u.Kind == KindFuncValueIntoDependency || u.Detail == capDroppedDetail || u.Detail == capWrittenDetail || u.Detail == dartDroppedDetail {
				// one for each function of the dependency (the places are many: a generated message registers its fields with
				// the same few functions): the first place is the note, and the detail says how many there are. The note
				// of each place stays on the findings that go through it (the hops).
				k := u.Symbol
				if k == "" {
					k = "|" + u.Func
				}
				switch u.Detail {
				case capDroppedDetail, dartDroppedDetail:
					k += "|capture_unbound"
				case capWrittenDetail:
					k += "|capture_written"
				}
				n := fvNotes[k]
				if n == nil {
					cp := *u
					n = &fvNote{note: &cp, funcs: map[string]bool{}, sites: map[string]bool{}}
					fvNotes[k] = n
				}
				if !n.sites[key] {
					n.sites[key] = true
					n.funcs[u.Func] = true
					if posBefore(u.pos, n.note.pos) {
						n.note.pos, n.note.Func = u.pos, u.Func
					}
				}
				continue
			}
			if have := seenU[key]; have != nil {
				have.StopsFlow = have.StopsFlow || u.StopsFlow
				continue
			}
			seenU[key] = u
			e.fill(u)
			res.Uncertainties = append(res.Uncertainties, u)
		}
	}
	res.Uncertainties = append(res.Uncertainties, e.undecidedSinkNotes(merged)...)
	fvKeys := make([]string, 0, len(fvNotes))
	for k := range fvNotes {
		fvKeys = append(fvKeys, k)
	}
	sort.Strings(fvKeys)
	for _, k := range fvKeys {
		n := fvNotes[k]
		n.note.Detail += " [" + itoa(len(n.sites)) + " places in " + itoa(len(n.funcs)) + " functions of the project; the place here is the first]"
		e.fill(n.note)
		res.Uncertainties = append(res.Uncertainties, n.note)
	}
	res.Uncertainties = append(res.Uncertainties, overDep.notes(e)...)
	charKeys := make([]string, 0, len(charNotes))
	for k := range charNotes {
		charKeys = append(charKeys, k)
	}
	sort.Strings(charKeys)
	for _, k := range charKeys {
		u := charNotes[k]
		e.fill(u)
		res.Uncertainties = append(res.Uncertainties, u)
	}
	for _, pe := range e.loadErrors {
		u := newUncertainty(KindMissingSource, pe.Message, pe.Package)
		res.Uncertainties = append(res.Uncertainties, u)
	}
	var limited []*sg.Func
	for fn := range e.guardLimit {
		limited = append(limited, fn)
	}
	sort.Slice(limited, func(i, j int) bool { return limited[i].ID < limited[j].ID })
	for _, fn := range limited {
		u := newUncertainty(KindDepthLimit, "guard_limit: a flow in this function depends on more than "+itoa(maxGuards)+
			" conditions on parameters; it is kept without them, as possible under any condition", "")
		u.Func = e.funcID(fn)
		u.pos = fn.Pos
		e.fill(u)
		res.Uncertainties = append(res.Uncertainties, u)
	}
	res.Uncertainties = append(res.Uncertainties, e.pathLimitRecords()...)
	res.Uncertainties = append(res.Uncertainties, e.capCutRecords()...)
	for fn, st := range e.states {
		if st.numericCount > 0 || st.charCount > 0 {
			res.NumericStops = append(res.NumericStops, NumericStopCount{Func: e.funcID(fn), Dependency: fn.Dep, Other: st.numericCount, Char: st.charCount})
		}
	}
	sort.Slice(res.NumericStops, func(i, j int) bool { return res.NumericStops[i].Func < res.NumericStops[j].Func })
	res.ValueCandidates = e.valueCandidateCounts()
	res.DispatchApplied = e.dispatchApplied()
	// the functions whose summary has an output that was widened: one record, with the list
	if u, _, _ := e.outLimitRecord(); u != nil {
		res.Uncertainties = append(res.Uncertainties, u)
	}
	if u := e.outTrimmedRecord(); u != nil {
		res.Uncertainties = append(res.Uncertainties, u)
	}
	res.Uncertainties = append(res.Uncertainties, e.cutRecords()...)
	// the large components whose dependency functions are solved at depth 0: one record each
	res.Uncertainties = append(res.Uncertainties, e.coarseRecords()...)
	// where the data of a source became a number or a bool: one record for each source site
	if stops := e.numericStopRecords(); len(stops) > 0 {
		res.Uncertainties = append(res.Uncertainties, stops...)
	}
	// the package variables that a rule says hold nothing, and that functions wrote to: one record for each variable
	res.Uncertainties = append(res.Uncertainties, e.heldNothingRecords()...)
	// The functions a limit stopped: the first analysis's stop, or else the clock stop of a second analysis (clockSkips). One
	// record for each function: the stats count by the kind of stop, so a function whose first analysis hit the work limit and whose
	// second one hit a clock is in budget_exhausted and in func_timeouts / run_timeouts (two) but has one record here.
	why := make(map[*sg.Func]uint8, len(e.degraded)+len(e.clockSkips))
	for fn, d := range e.degraded {
		why[fn] = d
	}
	for fn, by := range e.clockSkips {
		if e.degraded[fn]&degClocks == 0 {
			why[fn] = by
		}
	}
	degraded := make([]*sg.Func, 0, len(why))
	for fn := range why {
		degraded = append(degraded, fn)
	}
	sort.Slice(degraded, func(i, j int) bool { return degraded[i].ID < degraded[j].ID })
	for _, fn := range degraded {
		u := newUncertainty(KindDepthLimit, degradedDetail(why[fn], e.opts), "")
		u.Func = e.funcID(fn)
		u.Dependency = fn.Dep
		u.pos = fn.Pos
		e.fill(u)
		res.Uncertainties = append(res.Uncertainties, u)
	}
	if len(e.notConverged) > 0 {
		u := newUncertainty(KindRecursionApproximation, "the local analysis of these functions did not reach a fixed point", "")
		u.Candidates = append([]string(nil), e.notConverged...)
		res.Uncertainties = append(res.Uncertainties, u)
	}
	switch {
	case st.TimedOut:
		res.Uncertainties = append(res.Uncertainties, newUncertainty(KindDepthLimit,
			"the time limit was reached; functions not analysed yet are missing from the result", ""))
	case st.MemoryStopped:
		res.Uncertainties = append(res.Uncertainties, newUncertainty(KindDepthLimit,
			"the memory limit (-stop-memory) was reached; functions not analysed yet are missing from the result", ""))
	case !st.Converged:
		res.Uncertainties = append(res.Uncertainties, newUncertainty(KindRecursionApproximation, "the summaries did not stabilise within the pass limit", ""))
	}
	// the records of one function come from a map: the order is total, so that the output does not depend on it
	slices.SortFunc(res.Suppressions, func(a, b *Suppression) int {
		return cmp.Or(
			cmp.Compare(a.Position.File, b.Position.File),
			cmp.Compare(a.Position.Offset, b.Position.Offset),
			cmp.Compare(a.Model.Symbol, b.Model.Symbol),
			cmp.Compare(a.Model.Role, b.Model.Role),
			cmp.Compare(a.Model.Origin, b.Model.Origin),
			cmp.Compare(a.Func, b.Func),
		)
	})

	res.ModelStops = stops.list()
	res.CheckedFlows, res.AppliedChecks = e.takeUnchecked(merged)
	if e.opts.BeforeFindings != nil {
		e.opts.BeforeFindings()
	}
	e.leaveOutMade(merged)
	built := e.buildFindings(merged)
	res.Findings = built.findings
	res.noteNotBuilt(built)
	e.settleDependencyFindings(res)
	sort.SliceStable(res.Uncertainties, func(i, j int) bool {
		a, b := res.Uncertainties[i], res.Uncertainties[j]
		if a.Position.File != b.Position.File {
			return a.Position.File < b.Position.File
		}
		if a.Position.Offset != b.Position.Offset {
			return a.Position.Offset < b.Position.Offset
		}
		return a.Kind < b.Kind
	})
	res.Stats.FindingsBuilt = len(res.Findings)
	res.Findings = e.mergeParamSources(res.Findings)
	for _, f := range res.Findings {
		for _, p := range f.Paths {
			res.Stats.PathStepsTotal += p.Len()
		}
	}
	sort.SliceStable(res.Findings, func(i, j int) bool {
		a, b := res.Findings[i], res.Findings[j]
		// the findings that went through no group solved at depth 0 come first; inside each, the order is the same
		if ca, cb := len(a.ThroughCoarsenedSCC) > 0, len(b.ThroughCoarsenedSCC) > 0; ca != cb {
			return cb
		}
		if a.Sink.Position.File != b.Sink.Position.File {
			return a.Sink.Position.File < b.Sink.Position.File
		}
		if a.Sink.Position.Offset != b.Sink.Position.Offset {
			return a.Sink.Position.Offset < b.Sink.Position.Offset
		}
		return a.ID < b.ID
	})
	if nr := e.prog.IR.Narrowing; nr != nil && (nr.OpenCallers+nr.UnknownOrigin+nr.Limit > 0) {
		res.Stats.DispatchNotNarrowed = &NotNarrowed{OpenCallers: nr.OpenCallers, UnknownOrigin: nr.UnknownOrigin, Limit: nr.Limit}
	}
	if e.opts.FuncCosts {
		res.FuncCosts, res.Cycles = e.funcCosts(), e.cycles
	}
	if e.opts.PassStats {
		res.Stats.UnmodeledTop = e.unmodeledTop(res.Findings)
		res.Stats.PackagesTop = e.packagesTop()
		res.Stats.SlowestFuncs = e.slowestFuncs()
		res.Stats.SummarySizes = e.summarySizes()
		res.Stats.LargestSCCPackages = e.largestSCCPackages()
		res.Stats.DispatchCandidates = e.dispatchCandidates()
	}
	e.readRunSites(res.Findings)
	return res
}

func (e *Engine) fill(u *Uncertainty) {
	if !u.pos.IsZero() {
		u.Position = position(u.pos)
		u.Snippet = e.texts.Snippet(u.pos)
	}
}
