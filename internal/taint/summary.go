package taint

import (
	"sort"
	"strings"
	"sync"

	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/sg"

	"github.com/yagihash/rivus/internal/fingerprint"
)

// Output kinds of a summary.
const (
	OutResult = "result"
	OutParam  = "param"
	OutGlobal = "global"
	// OutThrow is what the function throws: the values of its throw statements
	// and of the calls that may throw. The caller reads it where it catches.
	OutThrow = "throw"
)

// excIdx is the result slot of the value a function throws (a function has
// its results at 0, 1, ...). All the exceptions of a function are one value:
// which throw a handler receives is not told apart (more than the truth, never
// less).
const excIdx = -2

func excRoot() Root { return Root{nil, excIdx} }

// OutElem is an element of an output with the steps that led to it inside
// the function.
type OutElem struct {
	E     Elem
	Steps *rope
	// Lead is the first part of Steps when the element was read from a global variable: the steps of the function that wrote it
	// (traceWithLead). A caller shows it before its call. nil for the rest.
	Lead *rope
	// Guards are the conditions, depending on parameters, under which this
	// element reaches the output.
	Guards []Guard
	// CutNames: the names of the last field that the cut of a write of this element dropped (capcut.go); "" says a cut that named
	// none. Empty: the write was not cut. Internal, like Output.Widened; it is in signature().
	// passedOn among them says only that a callee cut the write (splitCut).
	CutNames []string
	// KeepShape: an element of a result, or of what is written back to a parameter (`d.rows = append(d.rows, r)`), that the
	// function got from a parameter by plain steps only (a return, a param, a copy, a phi, a load, a store, an append, a read
	// of a field, or the application of a summary that kept the shape itself), with no model and no unmodeled call in between
	// (flatCauseOf; the notes of the container elements do not stop it, nor those of a dynamic call when the cell is small:
	// maxDynamicKeepCell; the note of a pointer alias does): the output has the shape of what was read, so a caller puts what
	// it finds below the part it read at the same part of the output
	// (summary_apply.go). A model or an unmodeled call carries everything into one cell, and then the places are not kept;
	// nor does an element that widen made of parts it does not name (flattenMerged).
	KeepShape bool
	// mark: what happened to the value on the way (flowmark.go).
	mark flowMark
	// Flat is why KeepShape is false (flatcause.go), not in signature(). A diagnostic, except flatWidened, which a join reads
	// to keep the shape away (flattenWithMerged).
	Flat flatCause
}

// Output says which taint ends up in a result, in (the object behind) a
// parameter, or in a global variable.
type Output struct {
	Kind   string
	Index  int       // result or parameter index
	Global *sg.Value // OutGlobal
	Path   string
	Elems  []OutElem
	// Widened: widen merged elements of this output (into the whole parameter, or into a step of a captured value), in this
	// summary or in one it was joined from. Internal, like Summary.LimitedParams: not in signature(), the result or the index.
	Widened bool
	// Trimmed: dropRepeatedParts dropped parts of this output, in this summary or in one it was joined from: a join keeps
	// dropping them, or the rounds would take turns. Internal, like Widened.
	Trimmed bool
}

// Summary is what the rest of the program needs to know about a function.
type Summary struct {
	Func string
	// mergeMark is the mark that widen gives an element which stands for parts it does not name: 0 in a run without marks.
	mergeMark flowMark
	Outputs   []Output
	Sinks     []*SinkReach
	// Opaque are the parameters whose memory a function that is not read had (opaqueParams)
	Opaque []int
	// Had are the parameters, and the other symbolic elements (an index below zero), whose data a function that is not
	// read had (unreadhad.go)
	Had []int
	// LimitedParams are the parameters whose value this function (or a function it passes the parameter to) calls through a
	// call that has more candidates than rivus keeps (candidate_limit): what a caller passes there is not followed, and
	// the caller is told. Internal: it is not in the result, nor in the index file.
	LimitedParams []int
	// ReorderedParams are the parameters whose elements this function (or a function it passes the parameter to) moved (a sort, an
	// insert, a remove: Propagator.Reorders, a pure row): what a caller's constant index named in them is not there after the call,
	// so the caller does what mixElems does for the call itself. In signature(), not in the result or the index file.
	ReorderedParams []int
	// WidenedOutputs is how many outputs of this summary had more than maxOutElems elements, and had the parts of a
	// parameter merged into the whole of it, or into the step of a captured value (widen). Internal, like LimitedParams: it
	// is not in signature(), the result's summaries or any index file; the engine reads it from the final summaries to
	// record out_limit.
	WidenedOutputs int
	// AliasesCut says that boundAliases left entries out of Aliases, here or in a summary that was joined into this one.
	// Internal, like WidenedOutputs: the engine records alias_limit for such a function.
	AliasesCut bool
	// AliasesDeep is the same for the aliases that are longer than aliasDepth.
	AliasesDeep bool
	// UnresolvedParams are the parameters that this function (or a function it passes the parameter to) holds a function in
	// that it calls, with no candidate: which function it is, is not known. A caller that passes something there is told.
	UnresolvedParams []int
	// FuncCallParams are the parameters whose cell holds a function value that this function (or a function it passes the
	// parameter to) calls (funcspec.go): a caller whose argument holds functions has the function analysed again with them.
	FuncCallParams []int
	// KeyParams are the parameters that this function (or a function it passes the parameter to) uses as the key of a map, with
	// no constant given for it (funcspec_const.go): a caller whose argument there is a constant has the function analysed again with it.
	KeyParams []int
	// BranchParams are the parameters that this function passes, as they are, to a parameter that decides a branch of the function
	// it calls, or to one that is passed on so (funcspec_branch.go): a caller whose argument there is a string constant has this
	// function analysed again with it. The parameters that decide a branch of this function are not here (sg.Func.BranchParams).
	BranchParams []int
	// NilParams are the parameters that this function passes on, as BranchParams, to a parameter that a function compares
	// with nil: a caller whose argument is not nil has this function analysed again with that. The parameters that this
	// function itself compares with nil are not here (sg.Func.NilTestedParams).
	NilParams []int
	// CharStopped are the parameters whose data stopped at a character read (s[i], range s: the IR attribute char_read) in
	// this function or in one it passes the parameter to, with a function where it stopped (the smallest id of those the
	// analysis heard of, so that the order of the work does not matter; in a recursion it need not be the smallest of
	// the cycle, see signature()). A caller that passes data of a source there is told (numeric_stop,
	// char_read_in_callee). Internal, like LimitedParams: in signature() (the parameter), not in the result or the index.
	// Empty with -numeric-taint (nothing stops).
	CharStopped []CharStop
	// NumberStopped are the parameters whose data stopped at a number or a bool (a comparison, a parse, a length that a model
	// gives; a character read too, in a function that carries nothing out, which CharStopped leaves out) in this function or in one it passes
	// the parameter to, and went nowhere else (no output, no sink). A caller that
	// passes data of a source there is told (numeric_stop, number_stop_in_callee) when this function has a sink (SinkInside): with
	// -numeric-taint the number would have gone on to it. Internal, like CharStopped. Empty with -numeric-taint (nothing stops).
	NumberStopped []CharStop
	// SinkInside: this function, or one it calls, has a sink (whether or not data reaches it). Internal.
	SinkInside bool
	// Descends: this function, or one of its call cycle that it calls, is not seen to only pass on: it gives a function of
	// the cycle a part of a parameter (passesPart) or does more with its result than returning it (usesResult). Such a
	// cycle can make parts of parts in its outputs, which are then dropped at any size (dropRepeats). In signature(), so that the callers in the cycle hear of it.
	Descends bool
	// Aliases are the cells of the result and of the parameters that hold a pointer to a parameter (aliassum.go). Internal, like
	// LimitedParams: in signature(), not in the result or the index.
	Aliases []AliasOut
	// Unfollowed are the aliases of the result of a Go method that are not applied to its callers: they only say where a
	// note is due (unfollowed.go). Internal, like Aliases.
	Unfollowed []AliasOut
	// ResultIsParam says that the first result is never anything but the parameters that the aliasRet entries of Aliases name
	// (retparam.go). Internal, like Aliases.
	ResultIsParam bool
	// Coarse is set on the summary of a dependency function that is solved at depth 0 because its component is large
	// (coarse.go). Internal: not in signature(), the result or the index.
	Coarse *coarseSCC
	// Unsure are the parameters whose data is passed to a call that is not read, here or in a callee (only with
	// Options.TrackUnread).
	Unsure []int
	Sig    string
	// paramsOnce makes highestParam at the first application (usesCaptures). Outputs and Sinks name the same
	// parameters from the time the summary is published.
	paramsOnce   sync.Once
	highestParam int
}

// CharStop is one entry of Summary.CharStopped.
type CharStop struct {
	Param int
	Func  string
}

// summarize turns the final state of the analysis into a summary.
func (s *state) summarize() *Summary {
	s.startSummary()
	sum := &Summary{Func: s.eng.funcID(s.fn), Descends: s.descends || s.eng.usingResults[s.fn], mergeMark: s.markEvent(markWidened)}

	roots := make([]Root, 0, len(s.cells))
	for r := range s.cells {
		roots = append(roots, r)
	}
	sort.Slice(roots, func(i, j int) bool {
		a, b := roots[i], roots[j]
		if s.rootNum(a) != s.rootNum(b) {
			return s.rootNum(a) < s.rootNum(b)
		}
		if a.Idx != b.Idx {
			return a.Idx < b.Idx
		}
		// package variables have no number: by name
		if a.V != nil && b.V != nil {
			return a.V.Less(b.V)
		}
		return false
	})
	envCopies := s.envCopyParams()
	for _, r := range roots {
		var kind string
		var idx int
		var glob *sg.Value
		switch {
		case r.V == nil && r.Idx == excIdx:
			kind, idx = OutThrow, 0
		case r.V == nil:
			kind, idx = OutResult, r.Idx
		case s.paramRoot[r] != 0 || s.isParamRoot(r):
			kind, idx = OutParam, s.paramRoot[r]
		case envCopies[r] != 0 || hasRoot(envCopies, r):
			kind, idx = OutParam, envCopies[r]
		default:
			if r.V.Kind != sg.KGlobal {
				continue
			}
			if s.eng.rules.HoldsNothing(r.V.Name) {
				continue // read back by nobody outside the function (dropsWrite)
			}
			kind, glob = OutGlobal, r.V
		}
		cm := s.cells[r]
		for _, p := range s.pathsOf(r, cm) {
			if s.summaryStops() {
				break
			}
			var elems []OutElem
			for _, e := range s.producedElemsOf(r, p, cm[p]) {
				if kind == OutParam && p == "" && (e == ParamElem(idx, "") || e == ParamElem(idx, "").WithChar(true)) {
					continue // the parameter's own taint: no flow
				}
				if i, ok := resultIndex(e.Param); ok && e.Kind == Param && kind == OutResult && i == idx && e.Path() == p {
					continue // what the result holds of itself (resultseed.go): no flow
				}
				if kind == OutParam && cm[p][e].isParamSeed() {
					// A `kind: param` source says something about the value the
					// function received: the seed is not written back.
					// What the function writes itself (a store, a send, a callee's
					// summary) carries a reason of its own and is kept.
					continue
				}
				if kind == OutParam && s.seededFunc(e, cm[p][e]) {
					continue // a function value the function was given, not one that it writes (funcseed.go)
				}
				if s.fn.Dep && isFuncElem(e) {
					// the function values of the project are not carried through the summaries of dependencies (funccells.go)
					continue
				}
				if s.summaryStops() {
					break // what was made so far is published, and the function says that it was cut
				}
				gs, over := s.guardsOfChain(Loc{r, p}, e)
				if over {
					s.guardOverflow = true
				}
				tr := s.traceWithLead(Loc{r, p}, e)
				oe := OutElem{E: e, Steps: tr.steps, Lead: tr.lead, Guards: gs, CutNames: s.cutNamesOf(Loc{r, p}, e), mark: s.arrivedMark(e, s.marks.get(ref{Loc{r, p}, e}), nil)}
				if kind == OutResult || kind == OutParam {
					if e.Kind != Param {
						oe.Flat = flatNotParam
					} else {
						oe.Flat = s.flatCauseOf(Loc{r, p}, e, countedElems(cm[p]) <= maxDynamicKeepCell)
					}
					oe.KeepShape = oe.Flat == flatNone
				}
				elems = append(elems, oe)
			}
			if len(elems) > 0 {
				w, merged, trimmed := widen(elems, s.eng.recursive[s.fn] != 0, sum.Descends, sum.mergeMark)
				if merged {
					sum.WidenedOutputs++
				}
				sum.Outputs = append(sum.Outputs, Output{Kind: kind, Index: idx, Global: glob, Path: p, Elems: w, Widened: merged, Trimmed: trimmed})
			}
		}
	}

	sum.Outputs = s.foldKeepShape(sum.Outputs)

	keys := make([]sinkKey, 0, len(s.sinkReaches))
	for k := range s.sinkReaches {
		keys = append(keys, k)
	}
	sort.Slice(keys, func(i, j int) bool { return lessSinkKey(keys[i], keys[j]) })
	for _, k := range keys {
		sum.Sinks = append(sum.Sinks, s.sinkReaches[k])
	}
	sum.Sinks = s.rowWriteWays(sum.Sinks)
	sum.Opaque = s.opaqueParams()
	sum.Had = s.hadParams()
	for p := range s.limited {
		sum.LimitedParams = append(sum.LimitedParams, p)
	}
	sort.Ints(sum.LimitedParams)
	for p := range s.reordered {
		sum.ReorderedParams = append(sum.ReorderedParams, p)
	}
	sort.Ints(sum.ReorderedParams)
	for p := range s.unresolved {
		sum.UnresolvedParams = append(sum.UnresolvedParams, p)
	}
	sort.Ints(sum.UnresolvedParams)
	for p := range s.funcParams {
		sum.FuncCallParams = append(sum.FuncCallParams, p)
	}
	sort.Ints(sum.FuncCallParams)
	for p := range s.keyParams {
		sum.KeyParams = append(sum.KeyParams, p)
	}
	sort.Ints(sum.KeyParams)
	for p := range s.branchParams {
		sum.BranchParams = append(sum.BranchParams, p)
	}
	sort.Ints(sum.BranchParams)
	for p := range s.nilParams {
		sum.NilParams = append(sum.NilParams, p)
	}
	sort.Ints(sum.NilParams)
	for p, f := range s.charStopped {
		sum.CharStopped = append(sum.CharStopped, CharStop{p, f})
	}
	sort.Slice(sum.CharStopped, func(i, j int) bool { return sum.CharStopped[i].Param < sum.CharStopped[j].Param })
	sum.NumberStopped = s.numberStopped(sum)
	sum.Unsure = s.unsureParams()
	sum.SinkInside = s.sinkInside
	sum.Aliases = s.summaryAliases(sum)
	if s.staleMarks {
		sum.dropMarks(s.lowestMark())
	}
	sum.Sig = sum.signature()
	return sum
}

// maxOutElems bounds the elements of one output. Beyond it, the symbolic
// elements that stand for different parts of the same parameter are merged
// into one that stands for the whole parameter, or, below a step that holds a captured value (/cap:), into one that
// stands for everything below the last such step (capScope; so the number of elements may pass maxOutElems by the number
// of paths that end at such a step).
// That says "may come from anywhere in this parameter (or below that step)", which is more than the truth and never
// less, and it keeps the summaries of pointer-heavy code from growing with the number of fields. In a function of a call
// cycle, and when summaries are joined, dropRepeats comes first and can say less than the truth (the record
// out_trimmed).
const maxOutElems = 24

// outWidenedDetail is the note on a hop that applied an element of a widened output (Output.Widened) that stands for
// the whole parameter, or for everything below a step that holds a captured value: the caller's value went through a merge of parts that the code tells apart (more flows than
// there are, never fewer). The note belongs to the hop (the hop of the call), like access_path_truncated; it is not in
// the elements, the signature or the summary. The finding that has the hop has it in its uncertainties (so it is
// requires_review), like access_path_truncated. One call makes the note once and the hops of the call share it.
const outWidenedDetail = "out_widened: the value was taken from an output of the callee that was widened (too many elements; see out_limit), where the parts of a parameter were merged into the whole of it (or, below a step that holds a captured value, into everything below that step): the flow from here may exist only because of the merge (more flows than there are, never fewer)"

// widen returns the elements, whether it merged any (false when there are maxOutElems or fewer, or when no two elements
// stood for parts of the same parameter) and whether it dropped any: in a function of a call cycle (recursive) the
// repeated parts go first (dropRepeats; descends is Summary.Descends).
func widen(elems []OutElem, recursive, descends bool, mergeMark flowMark) (out []OutElem, merged, trimmed bool) {
	if recursive {
		elems, trimmed = dropRepeats(elems, descends)
	}
	if !overMaxOutElems(elems) {
		return elems, false, trimmed
	}
	type key struct {
		param int
		mods  string
		cap   string
	}
	into := map[key]OutElem{}
	stands := map[key]bool{} // the element of this key stands for a part that it does not name
	var order []key
	for _, oe := range elems {
		if oe.E.Kind != Param {
			out = append(out, oe)
			continue
		}
		// the parts below a step that holds a captured value are merged into the last such step, not into the whole
		// parameter or an earlier step (the number of elements is bounded by the number of paths that end at such a
		// step, not by maxOutElems): a read of those leaves out what is below a later one (dropCaps), so the merge would
		// lose the flow of what a closure captured
		cp := capScope(oe.E.Path())
		k := key{int(oe.E.Param), oe.E.Mods(), cp}
		// the mark of the merged element is what the ways of its members have in common: a part is widened by the merge,
		// an element that was at the whole already is not
		mark := oe.mark
		if oe.E.Path() != cp {
			stands[k] = true
			mark = mark.then(mergeMark)
		}
		cur, ok := into[k]
		if ok && oe.Flat == flatWidened {
			cur.flattenMerged()
		}
		if !ok {
			order = append(order, k)
			w := oe
			w.E.path = intern(cp)
			w.E = readingToo(w.E, oe.E)
			w.mark = mark
			into[k] = w
			continue
		}
		if oe.Steps.len() < cur.Steps.len() {
			cur.Steps, cur.Lead = oe.Steps, oe.Lead
		}
		cur.E = readingToo(cur.E, oe.E)
		cur.mark = cur.mark.meet(mark)
		cur.CutNames = unionNames(cur.CutNames, oe.CutNames)
		cur.Guards, _ = orGuards(cur.Guards, oe.Guards) // not told as one condition: none describes them (nil)
		into[k] = cur
	}
	for _, k := range order {
		m := into[k]
		if stands[k] {
			m.flattenMerged()
		}
		out = append(out, m)
	}
	return out, len(out) < len(elems), trimmed
}

// overMaxOutElems reports whether an output has more elements than it holds. The function values (funccells.go) and the
// second values of already_checked (unchecked.go) are not counted, or they would make the elements that stand for the
// parts of a parameter be merged where nothing of the parameter grew.
func overMaxOutElems(elems []OutElem) bool {
	n := 0
	for _, oe := range elems {
		if !isFuncElem(oe.E) && !oe.E.unchecked() {
			n++
		}
	}
	return n > maxOutElems
}

// flattenMerged takes the shape away from an element that stands for parts it does not name: a caller that kept the shape
// would put what it finds below the whole argument at the same places below the output, and so copy every field of the
// argument into an output that only one of them reached (a field of a struct below another field of the same struct).
func (oe *OutElem) flattenMerged() {
	oe.KeepShape, oe.Flat = false, flatWidened
}

// flattenWithMerged takes the shape from two elements of the same taint when one of them is widen's, and reports whether it
// did: a join that gave the shape back would have widen take it again, and the rounds would take turns.
func flattenWithMerged(a, b *OutElem) bool {
	if a.Flat != flatWidened && b.Flat != flatWidened {
		return false
	}
	a.flattenMerged()
	b.flattenMerged()
	return true
}

// standsForMerged reports whether the element of a widened output may stand for parts of a parameter that widen merged:
// one of the whole parameter, or one that ends at a step that holds a captured value (where widen merges what is below
// it). An element that ends there without a merge is counted too: a note too many, never one too few.
func (o Output) standsForMerged(oe OutElem) bool {
	if !o.Widened || oe.E.Kind != Param {
		return false
	}
	p := oe.E.Path()
	return capScope(p) == p
}

// capScope is the path up to and including its last step that holds a captured value, and "" for a path without one:
// the shortest path whose value, read whole, reads what is at p (no such step is between them).
func capScope(p string) string {
	i := strings.LastIndex(p, "/cap:")
	if i < 0 {
		return ""
	}
	j := strings.Index(p[i+1:], "/")
	if j < 0 {
		return p
	}
	return p[:i+1+j]
}

func (s *state) isParamRoot(r Root) bool {
	_, ok := s.paramRoot[r]
	return ok
}

// signature identifies the meaning of a summary, ignoring the steps.
func (sum *Summary) signature() string {
	x := fingerprint.NewHasher()
	for _, o := range sum.Outputs {
		g := ""
		if o.Global != nil {
			g = o.Global.Name
		}
		x.Add("out")
		x.Add(o.Kind)
		x.AddInt(o.Index)
		x.Add(g)
		x.Add(o.Path)
		for _, e := range o.Elems {
			x.Add(e.E.String())
			x.Add(guardsKey(e.Guards))
			x.AddJoined(e.CutNames, ",")
			x.AddBool(e.KeepShape)
			if e.mark != 0 {
				x.Add("mark")
				x.AddInt(int(e.mark))
			}
		}
	}
	for _, k := range sum.Sinks {
		x.Add("sink")
		x.Add(k.Site)
		x.Add(k.Elem.String())
		x.Add(guardsKey(k.Guards))
		x.Add(k.Field)
		x.AddBool(k.Unsure)
		if k.mark != 0 {
			x.Add("mark")
			x.AddInt(int(k.mark))
		}
		if k.Writer != (writerCond{}) {
			x.Add(k.Writer.String())
		}
	}
	for _, i := range sum.Opaque {
		x.Add("opaque")
		x.AddInt(i)
	}
	for _, i := range sum.Had {
		x.Add("had")
		x.AddInt(i)
	}
	for _, i := range sum.LimitedParams {
		x.Add("limited")
		x.AddInt(i)
	}
	for _, i := range sum.ReorderedParams {
		x.Add("reordered")
		x.AddInt(i)
	}
	for _, i := range sum.UnresolvedParams {
		x.Add("unresolved")
		x.AddInt(i)
	}
	for _, i := range sum.Unsure {
		x.Add("unsure")
		x.AddInt(i)
	}
	for _, i := range sum.FuncCallParams {
		x.Add("funccall")
		x.AddInt(i)
	}
	for _, i := range sum.KeyParams {
		x.Add("keyparam")
		x.AddInt(i)
	}
	for _, i := range sum.BranchParams {
		x.Add("branchparam")
		x.AddInt(i)
	}
	for _, i := range sum.NilParams {
		x.Add("nilparam")
		x.AddInt(i)
	}
	// Of a stop, the parameter only: the function only names the place in a note, and the smallest id reaches the others
	// of a recursion one call at a time, so counting it would take passes in proportion to the length of the cycle.
	for _, c := range sum.CharStopped {
		x.Add("charstop")
		x.AddInt(c.Param)
	}
	for _, c := range sum.NumberStopped {
		x.Add("numstop")
		x.AddInt(c.Param)
	}
	if sum.Descends {
		x.Add("descends")
	}
	if sum.SinkInside {
		x.Add("sinkinside")
	}
	if sum.ResultIsParam {
		x.Add("resultisparam")
	}
	for _, a := range sum.Aliases {
		x.Add("alias")
		x.Add(a.Kind)
		x.AddInt(a.Index)
		x.Add(a.Path)
		x.Add(aliasName(a))
		x.Add(a.TPath)
		if a.Kind == aliasResult {
			x.AddInt(a.Result)
		}
		if a.Held {
			x.Add("held")
		}
		if a.Spare != spareNot {
			x.Add("spare")
			x.AddInt(int(a.Spare))
		}
	}
	for _, a := range sum.Unfollowed {
		x.Add("unfollowed")
		x.Add(a.Kind)
		x.AddInt(a.Index)
		x.Add(a.Path)
		x.AddInt(a.Param)
		x.Add(a.TPath)
	}
	return x.Sum()
}

// readingToo is the element w, which stands for all of what is at its path, made to read all that p (at that path or
// below it) reads as well: w itself when it does already. This is the one decision of whether a whole may stand for a
// part (absorbWhole, dropRepeatedParts) and of what the element that widen makes of parts reads.
// Three marks of an element change what a caller finds with it (expandParam):
// a bare element does not read the cells below a named part (`#value`), only a character element (-char-taint) makes
// its data a character, which alone enters a number, and only a whole element (Elem.whole) makes a source found there
// forget its type (anyType), without which a read of a field that has a rule of its own drops it (wholesource.go).
// A part without the mark can forget that type too, by reading below a field; that is not looked at here, so a whole
// without the mark still takes such a part.
// The other fields of an OutElem do not narrow what is read: Guards are told apart by the callers, and KeepShape says where
// the data is written, not what is read.
func readingToo(w, p Elem) Elem {
	if w.bare && (!p.bare || hasPartSeg(p.Path()[len(w.Path()):])) {
		w.bare = false
	}
	w.char = w.char || p.char
	w.whole = w.whole || p.whole
	return w
}

// absorbWhole drops the elements that stand for a part of a parameter when an element that
// stands for all of it (what widen makes) is there too, with the same operations (mods) and the same conditions, or
// none, reads all that the part reads (readingToo) and does not keep the shape: the part adds nothing, because the
// whole is read at the same place and below it, and goes into the whole of the output. A whole that keeps the shape
// (OutElem.KeepShape) puts arg.L.A at output.L.A, where the part arg.L puts it at output.A, so the part stays. Without
// the drop, a summary that was widened (its merged whole has no shape) and is joined with one that was not has both, is
// widened again, and the elements go up and down for ever.
// A read of the whole leaves out what is below a step that holds a captured value (/cap:, dropCaps), so "all of it"
// for a part below such steps is the element that ends at the last of them (capScope): never the element of the whole
// parameter or of an earlier step, or the flow of what a closure captured would be lost.
// Under a whole that keeps the shape, no part goes here (see dropRepeatedParts for what goes when there are too many).
func absorbWhole(list []OutElem) []OutElem {
	type key struct {
		param int32
		mods  string
		path  string // capScope: "" for the whole parameter, or a path that ends at a step that holds a captured value
	}
	isWhole := func(e Elem) bool {
		p := e.Path()
		return e.Kind == Param && capScope(p) == p
	}
	wholes := map[key][]int{} // the places of the wholes in list: several may differ in their marks
	for i, oe := range list {
		if isWhole(oe.E) {
			k := key{oe.E.Param, oe.E.Mods(), oe.E.Path()}
			wholes[k] = append(wholes[k], i)
		}
	}
	if len(wholes) == 0 {
		return list
	}
	cut := map[int][]string{}  // by the place of a whole: what the cuts of its parts dropped, its cut may have dropped too
	var marks map[int]flowMark // by the place of a whole that has a mark: what it has in common with its parts'
	dropped := make([]bool, len(list))
	for i, oe := range list {
		if oe.E.Kind != Param || isWhole(oe.E) {
			continue
		}
		for _, j := range wholes[key{oe.E.Param, oe.E.Mods(), capScope(oe.E.Path())}] {
			w := list[j]
			if w.KeepShape || len(w.Guards) != 0 && !sameGuards(w.Guards, oe.Guards) || readingToo(w.E, oe.E) != w.E {
				continue
			}
			cut[j] = unionNames(cut[j], oe.CutNames)
			meetMark(&marks, j, w.mark, oe.mark)
			dropped[i] = true
		}
	}
	out := list[:0:0]
	for i, oe := range list {
		if dropped[i] {
			continue
		}
		oe.CutNames = unionNames(oe.CutNames, cut[i])
		if m, ok := marks[i]; ok {
			oe.mark = m
		}
		out = append(out, oe)
	}
	return out
}

// identityOfGlobal reports whether what the element of a summary names (the value v of the home
// function, below the path epath of it) is the whole value of the global g, read as it is and nothing
// else: the same path (the whole), by a load of g, through copies and φ, or held in a cell (a variable
// captured by reference) that is stored once, by such a load, and is not written in any other way.
// When it cannot be said so for sure: false (the write is applied). One predicate, for the closure
// made here and for a plain `G = before`.
func identityOfGlobal(home *sg.Func, v *sg.Value, epath string, g *sg.Value) bool {
	if v == nil || g == nil || home == nil {
		return false
	}
	if epath != "" {
		return false
	}
	if isLoadOfGlobal(v, g) {
		return true
	}
	// a cell: the alloc that the closure captured (its content is the element)
	if v.Instr == nil || v.Instr.Op != ir.OpAlloc {
		return false
	}
	var stored *sg.Value
	for _, b := range home.Blocks {
		for _, in := range b.Instrs {
			for i, a := range in.Args {
				if a != v {
					continue
				}
				switch {
				case in.Op == ir.OpMakeClosure:
				case in.Op == ir.OpLoad && i == 0:
				case in.Op == ir.OpStore && i == 0 && len(in.Args) == 2:
					if stored != nil || in.Args[1] == v {
						return false
					}
					stored = in.Args[1]
				default:
					return false // written or given away in another way
				}
			}
		}
	}
	return stored != nil && isLoadOfGlobal(stored, g)
}

// isLoadOfGlobal reports whether v is, through copies and φ only, the whole value of the global g
// read as it is (a load of g, and nothing else mixed in). When it cannot be said so for sure: false.
func isLoadOfGlobal(v *sg.Value, g *sg.Value) bool {
	if v == nil || g == nil {
		return false
	}
	seen := map[*sg.Value]bool{}
	var walk func(x *sg.Value, depth int) bool
	walk = func(x *sg.Value, depth int) bool {
		if x == nil || depth > 8 || seen[x] {
			return seen[x] // a cycle through φ adds nothing
		}
		seen[x] = true
		if x.Instr == nil {
			return false
		}
		in := x.Instr
		switch {
		case in.Op == ir.OpGlobalLoad && in.IR != nil:
			return in.IR.Global == g.Name
		case in.Op == ir.OpLoad && len(in.Args) == 1:
			return in.Args[0] == g
		case in.Op == ir.OpCopy && in.IR != nil && !in.IR.View && len(in.Args) == 1:
			return walk(in.Args[0], depth+1)
		case in.Op == sg.OpPhi && len(in.Args) > 0:
			for _, a := range in.Args {
				if !walk(a, depth+1) {
					return false
				}
			}
			return true
		}
		return false
	}
	return walk(v, 0)
}

// paramPhrase says which parameter a note is about: "the receiver" for the receiver of a method (a function that an
// object holds: a callback kept in a field), "argument k" for the others.
func paramPhrase(fn *sg.Func, i int) string {
	if i == 0 && fn.Recv {
		return "the receiver"
	}
	return "argument " + itoa(i)
}

// plainDst reports whether d is also a destination that does not come from ptrAlias: then the write to it
// is sure, whatever the alias says.
func plainDst(counts, mirrored map[Loc]int, d Loc) bool {
	return counts[d] > mirrored[d]
}

func hasRoot(m map[Root]int, r Root) bool {
	_, ok := m[r]
	return ok
}
