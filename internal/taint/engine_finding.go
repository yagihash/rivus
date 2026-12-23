package taint

import (
	"encoding/json"
	"slices"
	"sort"
	"strings"
	"sync"

	"github.com/yagihash/rivus/internal/fingerprint"
	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/model"
	"github.com/yagihash/rivus/internal/sites"
)

// position converts a position of the IR to the one the output has.
func position(p ir.Pos) ir.Position { return p.Position() }

func (e *Engine) siteRef(s *sites.Site) SiteRef {
	return SiteRef{ID: s.ID, Symbol: s.Symbol, Func: s.Func, Position: s.Position, Snippet: s.Snippet, Fingerprint: s.Fingerprint}
}

// wholePath gives the steps of the whole path: the ones a long path does not show are read too.
func wholePath(rf *rawFinding, agg []Step, omitted int) []Step {
	if omitted == 0 {
		return agg
	}
	full, _ := rf.steps.flattenOmitted(rf.steps.len())
	return full
}

func (e *Engine) buildFinding(rf *rawFinding) *Finding {
	src := e.sites.ByID[rf.origin]
	if src == nil || rf.site == nil {
		return nil
	}
	f := &Finding{
		Source:     e.siteRef(src),
		Sink:       e.siteRef(rf.site),
		Category:   rf.site.Category,
		Categories: rf.site.Categories,
		Confidence: ConfidenceReview,
	}
	for l := range rf.labels {
		f.Labels = append(f.Labels, l)
	}
	sort.Strings(f.Labels)

	// Steps without a position (compiler generated hops) tell a reader
	// nothing, unless they carry an uncertainty.
	steps, omitted := e.shownSteps(rf.steps)
	// What the path says (uncertainties, models, reachability) is read from every step, also from the ones
	// that a long path does not show: what is left out of the view is not left out of the facts.
	agg := steps
	if omitted > 0 {
		agg = nil
		full, _ := rf.steps.flattenOmitted(rf.steps.len())
		full = e.keepSeqNotes(full)
		for i, st := range full {
			if shownStep(st, full, i) {
				agg = append(agg, st)
			}
		}
	}
	// a function of a file that was read on a recovered tree (a syntax error: the extractor says so in a load error that
	// names the file): the finding is not a clear one
	if byFunc := e.errorFunctions(); len(byFunc) > 0 {
		ids := []string{src.Func, rf.site.Func}
		for i := range agg {
			ids = append(ids, agg[i].Func)
		}
		seenFn := map[string]bool{}
		for _, id := range ids {
			// a closure ("f$1") counts as the function around it (ir.ParentFuncIDs: the ID itself first, then the ones
			// around it, a trailing "$<digits>" at a time: a name with a "$" of its own is not cut)
			for _, base := range ir.ParentFuncIDs(id) {
				if msg, ok := byFunc[base]; ok {
					if !seenFn[base] {
						seenFn[base] = true
						f.Uncertainties = append(f.Uncertainties, newUncertainty(KindMissingSource, msg, base))
					}
					break
				}
			}
		}
	}
	if rec := e.recoveredFiles(); len(rec) > 0 {
		ids := []string{src.Func, rf.site.Func}
		for i := range agg {
			ids = append(ids, agg[i].Func)
		}
		seenRec := map[string]bool{}
		for _, id := range ids {
			fn := e.prog.ByID[id]
			if fn == nil || seenRec[fn.Pos.File] {
				continue
			}
			if msg, ok := rec[fn.Pos.File]; ok {
				seenRec[fn.Pos.File] = true
				f.Uncertainties = append(f.Uncertainties, newUncertainty(KindMissingSource, msg, fn.Pos.File))
			}
		}
	}
	var funcs []string // the steps that are shown (the fingerprint of the path)
	for i := range steps {
		funcs = append(funcs, steps[i].Func)
	}
	var allFuncs []string
	seen := map[string]bool{}
	throughSeen := map[string]bool{}
	cuts := 0
	for i := range agg {
		st := &agg[i]
		allFuncs = append(allFuncs, st.Func)
		f.FlatCauses = addFlatCause(f.FlatCauses, st.Flat)
		for _, n := range st.ReferenceNotes {
			e.fill(n)
			k := n.Kind + "|" + n.Symbol + "|" + posKey(n.pos)
			if !seen[k] {
				seen[k] = true
				f.ReferenceNotes = append(f.ReferenceNotes, n)
			}
		}
		for _, n := range st.Notes {
			if n.Kind == KindContextDependentSanitizer && rf.site.Category != CategoryXSS {
				// the escaping is for HTML: for a sink of another category it is no caveat of its own
				continue
			}
			e.fill(n)
			if n.CoarsenedSCC != nil && !throughSeen[n.CoarsenedSCC.ID] {
				throughSeen[n.CoarsenedSCC.ID] = true
				f.ThroughCoarsenedSCC = append(f.ThroughCoarsenedSCC, n.CoarsenedSCC.ID)
			}
			k := n.Kind + "|" + n.Symbol + "|" + posKey(n.pos)
			if n.Kind == KindAccessPathTruncated {
				// each cut is told on its own (where and how deep), up to a cap
				k += "|" + n.Detail
				if !seen[k] {
					seen[k] = true
					if cuts++; cuts > maxCutNotes {
						continue
					}
					f.Uncertainties = append(f.Uncertainties, n)
				}
				continue
			}
			if !seen[k] {
				seen[k] = true
				f.Uncertainties = append(f.Uncertainties, n)
				if n.Kind == KindDynamicDispatch && len(n.Candidates) > 1 {
					f.DispatchWidened++
					if len(n.Candidates) > f.DispatchCandidates {
						f.DispatchCandidates = len(n.Candidates)
					}
				}
			}
		}
	}
	if cuts > maxCutNotes {
		f.Uncertainties = append(f.Uncertainties, newUncertainty(KindAccessPathTruncated, "access_path_truncated: "+itoa(cuts-maxCutNotes)+
			" more cuts on the path are not listed (the first "+itoa(maxCutNotes)+" are)", ""))
	}
	sort.Strings(f.ThroughCoarsenedSCC)
	sort.Strings(f.FlatCauses)
	// the path keeps the rope, not its own copy of the steps: the findings of one sink share the parts of it, and a copy
	// for each is what made the memory grow with the cube of the size (the steps are made again where they are read)
	f.Paths = []Path{{OmittedSteps: omitted, steps: &pathRef{eng: e, rope: rf.steps, n: len(steps)}}}
	f.PathSteps = len(steps)
	if omitted > 0 {
		// the middle of a long path is not shown: say so (it is not a path that was read in full)
		f.Uncertainties = append(f.Uncertainties, newUncertainty(KindDepthLimit, "path_steps_omitted: "+itoa(omitted)+
			" steps in the middle of the path were left out (the first "+itoa(maxPathSteps/2)+" and the last "+itoa(maxPathSteps/2)+" are shown)", ""))
	}
	if e.reach != nil {
		f.Reachability = ReachFromEntry
		for _, id := range append([]string{src.Func, rf.site.Func}, allFuncs...) {
			if fn := e.prog.ByID[id]; fn != nil && !e.reach[fn] {
				if e.reachCB[fn] {
					f.Reachability = ReachFromFrameworkCallback
					f.ReachabilityNote = FrameworkCallbackNote
					continue
				}
				f.Reachability = ReachNotFromEntry
				f.ReachabilityNote = NotFromEntryNote
				break
			}
		}
	}
	e.noteGuardedBy(f, e.guardedBy(rf, src, wholePath(rf, agg, omitted)))
	if len(f.Uncertainties) == 0 {
		f.Confidence = ConfidenceClear
	}
	f.ConditionalNodes = e.conditionalNodes(rf.guards)
	f.SharedState = e.sharedState(rf.origin, f.Uncertainties)

	// Which models decided something on the path, and who decided them.
	seenModel := map[string]bool{}
	addModel := func(m ModelRef) {
		k := m.Role + "|" + m.Symbol + "|" + m.Origin
		if seenModel[k] {
			return
		}
		seenModel[k] = true
		f.Models = append(f.Models, m)
		if m.Origin == "llm" {
			f.LLMInfluenced = true
		}
	}
	for _, s := range src.Src {
		addModel(*modelRef(src.Symbol, model.RoleSource, s.Provenance))
	}
	for _, st := range agg {
		if st.Model != nil {
			addModel(*st.Model)
		}
	}
	for _, k := range rf.site.Sink {
		addModel(*modelRef(rf.site.Symbol, model.RoleSink, k.Provenance))
	}

	// a model decided by an LLM that cut another way from this source, in a function of this path: the finding
	// stands, but what it shows was decided in part by that model
	for _, sp := range e.suppressions {
		if sp.Model.Origin != "llm" || !slices.Contains(sp.Origins, rf.origin) || !slices.Contains(allFuncs, sp.Func) {
			continue
		}
		addModel(sp.Model)
	}

	fp := fingerprint.Combine(src.Fingerprint, rf.site.Fingerprint)
	fp[fingerprint.Path] = e.pathFingerprint(src.Func, funcs, rf.site.Func)
	f.Fingerprint = fp
	f.ID = "f1:" + fp[fingerprint.Structural]
	return f
}

// pathFingerprint is the fingerprint of the functions a path goes through, each named without the directory of the
// project (ir.ProjectRoot).
func (e *Engine) pathFingerprint(source string, funcs []string, sink string) string {
	chain := append([]string{source}, append(funcs, sink)...)
	for i := range chain {
		chain[i] = e.root.Relative(chain[i])
	}
	return fingerprint.Hash(chain...)
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	neg := n < 0
	if neg {
		n = -n
	}
	var b [20]byte
	i := len(b)
	for n > 0 {
		i--
		b[i] = byte('0' + n%10)
		n /= 10
	}
	if neg {
		i--
		b[i] = '-'
	}
	return string(b[i:])
}

// distinctSources keeps the first finding of each place of a source, in order: the sources at one place (the same
// parameter of the same function) are one source. The twin that a method value makes (`F$bound`) has the position of
// the function it binds, and is not another input.
func distinctSources(g []*Finding) []*Finding {
	seen := map[srcPlace]bool{}
	var out []*Finding
	for _, f := range g {
		p := srcPlace{f.Source.Position, f.Source.Symbol}
		if !seen[p] {
			seen[p] = true
			out = append(out, f)
		}
	}
	return out
}

// srcPlace is where a source is (its position and symbol): sources at one place are one source.
type srcPlace struct {
	pos ir.Position
	sym string
}

// maxOtherSources bounds the other sources a finding lists.
const maxOtherSources = 5

// maxCutNotes bounds the access_path_truncated notes a finding lists (each tells one cut).
const maxCutNotes = 10

// mergeParamSources merges the findings that differ only in the function the
// source parameter is in: a parameter of a request type is a source in every
// function that takes one, so a handler and the helpers it calls (and, when a
// function value is resolved to every candidate, other handlers) each give
// the same flow. The finding that is the best to look at first stays (reachable
// from where the program starts, with the fewest uncertainties and widened calls on
// its path, then the shortest path); the others are listed in it, each with what is known of
// its own path, and none of them has a path that is better by those measures.
func (e *Engine) mergeParamSources(fs []*Finding) []*Finding {
	type key struct{ sink, category, labels, symbol string }
	groups := map[key][]*Finding{}
	var order []key
	var out []*Finding
	for _, f := range fs {
		src := e.sites.ByID[f.Source.ID]
		if src == nil || (src.Kind != model.KindParam && src.Kind != model.KindParamType) {
			out = append(out, f)
			continue
		}
		k := key{f.Sink.ID, f.Category, strings.Join(f.Labels, ","), f.Source.Symbol}
		if _, ok := groups[k]; !ok {
			order = append(order, k)
		}
		groups[k] = append(groups[k], f)
	}
	for _, k := range order {
		g := groups[k]
		sort.SliceStable(g, func(i, j int) bool {
			a, b := g[i], g[j]
			// the framework callbacks do not count as reached here: they were not before they had a name, and the
			// representative path is the same
			if ra, rb := a.Reachability != ReachNotFromEntry && a.Reachability != ReachFromFrameworkCallback, b.Reachability != ReachNotFromEntry && b.Reachability != ReachFromFrameworkCallback; ra != rb {
				return ra
			}
			if ua, ub := notesWithoutChecks(a), notesWithoutChecks(b); ua != ub {
				return ua < ub
			}
			if da, db := a.DispatchWidened, b.DispatchWidened; da != db {
				return da < db
			}
			if la, lb := a.Paths[0].Len(), b.Paths[0].Len(); la != lb {
				return la < lb
			}
			if a.Source.Func != b.Source.Func {
				return a.Source.Func < b.Source.Func
			}
			return a.ID < b.ID
		})
		rep := g[0]
		for _, o := range distinctSources(g)[1:] {
			rep.OtherSourcesCount++
			if len(rep.OtherSources) < maxOtherSources {
				ref := o.Source
				ref.Snippet = ""
				rep.OtherSources = append(rep.OtherSources, OtherSource{
					SiteRef: ref, PathSteps: o.PathSteps, Uncertainties: len(o.Uncertainties),
					DispatchWidened: o.DispatchWidened, DispatchCandidates: o.DispatchCandidates, Reachability: o.Reachability,
					ViaSharedState: sharedPlaceNames(o.SharedState),
				})
			}
		}
		out = append(out, rep)
	}
	return out
}

// sharedPlaceNames are the names of the package variables of a finding's shared_state (nil when it has none).
func sharedPlaceNames(ss []SharedState) []string {
	var out []string
	for _, s := range ss {
		if n := s.Place.Name; len(out) == 0 || out[len(out)-1] != n {
			out = append(out, n)
		}
	}
	return out
}

// shownSteps are the steps of the rope that a path shows: the first and the last maxPathSteps/2 of a long one, without the
// notes of the order that cannot matter, and without the steps that have neither a position nor a note (compiler generated
// hops tell a reader nothing, unless they carry an uncertainty). omitted is what the middle of a long path left out.
func (e *Engine) shownSteps(r *rope) (steps []Step, omitted int) {
	var flat []Step
	flat, omitted = r.flattenOmitted(maxPathSteps)
	flat = e.keepSeqNotes(flat)
	steps = flat[:0]
	for i, st := range flat {
		if shownStep(st, flat, i) {
			steps = append(steps, st)
		}
	}
	return steps, omitted
}

// shownStep: a step that tells a reader something: it has a position or a note, or it is a call that goes into another function
// (a call that the source does not show, such as the one of a function that a range statement runs, still is the hop from the
// caller into the callee: without it the path goes from one function into another with no call between).
func shownStep(st Step, flat []Step, i int) bool {
	if !st.pos.IsZero() || len(st.Notes) > 0 || len(st.ReferenceNotes) > 0 {
		return true
	}
	return i+1 < len(flat) && flat[i+1].Func != st.Func && st.kind == stepCall
}

// pathRef is what a Path keeps of its steps: the rope (shared with the other findings) and how many steps it shows. It
// keeps the engine, which makes them again (the decisions about the notes of the order are the engine's, seqdrop.go).
// Keeping only what that needs was tried: the live heap (live_heap_max_bytes) did not change, since its peak is in the
// analysis, before any output is written.
type pathRef struct {
	eng  *Engine
	rope *rope
	n    int

	// the outcome of putting the hops at their run sites, made once (atRunSite is not cheap): moved is the list when the path
	// changed, plain says it did not.
	mu    sync.Mutex
	moved []Step
	plain bool
}

func (r *pathRef) list() []Step {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.moved != nil {
		return slices.Clone(r.moved)
	}
	e := r.eng
	steps, _ := e.shownSteps(r.rope)
	for i := range steps {
		st := &steps[i]
		if !st.pos.IsZero() {
			st.Position = position(st.pos)
			st.Snippet = e.texts.Snippet(st.pos)
		}
	}
	if r.plain {
		return steps
	}
	out, changed := e.pathAtRunSites(steps)
	if !changed {
		r.plain = true
		return steps
	}
	r.moved = slices.Clone(out)
	return out
}

func (r *pathRef) len() int { return r.n }

// pathSteps is the steps of a Path, in the one of two ways it has them: a list that was given (stepList: a path that was
// read from JSON or made by a test), or a reference to the rope that the engine built them from (*pathRef).
type pathSteps interface {
	list() []Step
	len() int
}

type stepList []Step

func (l stepList) list() []Step { return l }
func (l stepList) len() int     { return len(l) }

// NewPath is a Path with the steps that are given.
func NewPath(steps []Step, omitted int) Path {
	return Path{OmittedSteps: omitted, steps: stepList(steps)}
}

// Len is the number of steps the path shows.
func (p *Path) Len() int {
	if p.steps == nil {
		return 0
	}
	return p.steps.len()
}

// StepList makes the steps of the path, with their positions and snippets. A path made by the engine keeps no list of its
// own, so the list is made again at each call and is the caller's to drop.
func (p *Path) StepList() []Step {
	if p.steps == nil {
		return nil
	}
	return p.steps.list()
}

// pathJSON is the JSON of a Path.
type pathJSON struct {
	Steps        []Step `json:"steps"`
	OmittedSteps int    `json:"omitted_steps,omitempty"`
}

// JSONShape tells the shape of the JSON that MarshalJSON writes (schema_shape_test.go reads it).
func (Path) JSONShape() any { return pathJSON{} }

// MarshalJSON writes the steps that StepList makes.
func (p Path) MarshalJSON() ([]byte, error) {
	return json.Marshal(pathJSON{p.StepList(), p.OmittedSteps})
}

// UnmarshalJSON reads the list that MarshalJSON wrote.
func (p *Path) UnmarshalJSON(b []byte) error {
	var j pathJSON
	if err := json.Unmarshal(b, &j); err != nil {
		return err
	}
	*p = NewPath(j.Steps, j.OmittedSteps)
	return nil
}
