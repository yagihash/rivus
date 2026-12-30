package taint

// Sinks inside dependencies. A sink is looked for in the functions of the project only, unless the run is given
// Options.DependencySinks: then the sinks of the dependencies are sites too, their summaries carry the ways to them as
// they carry the ways to any sink, and where such a way reaches a call of the project (applySummary) it becomes a way to
// a site at that call (sites.AtCall). A finding is made of that site only, never of the one inside the dependency.
//
// The ways to sinks inside dependencies that the summaries hold are counted. Over the limit, the run is given up
// (Result.DependencySinksOverLimit) and the caller runs it again without them, so that what the run finds otherwise is
// not lost to what the sinks of the dependencies cost. The count does not depend on the clock or the memory of the
// machine.
//
// Such a run also carries, beside each element, the mark of how it got there (flowmark.go). A flow to a sink inside a
// dependency whose every way was widened and after that carried by a call with no body and no model is a note and no
// finding (settleDependencyFindings).

import (
	"cmp"
	"fmt"
	"slices"
	"sort"
	"strings"
	"sync"
	"sync/atomic"

	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/sg"
	"github.com/yagihash/rivus/internal/sites"
)

// DefaultDependencySinkLimit is the number of ways to sinks inside dependencies that the summaries of a run may hold.
// It is chosen to be above what the programs that the analysis finishes hold (up to a few hundred thousand, for a
// program whose database driver has many sinks) and to give up on one whose dependencies make them grow without
// end (generated protobuf and gRPC code that no model stands for).
const DefaultDependencySinkLimit = 500000

// DependencySinks is the setting that collects the sinks inside dependencies.
type DependencySinks struct {
	// Sites are the sinks of the functions of the dependencies (sites.EnumerateDependencySinks).
	Sites *sites.Result
	// Limit is the most ways to them that the summaries may hold.
	Limit int
}

// DependencySink is where the sink of a finding really is, when the finding is at a call of the project that goes into a
// dependency.
type DependencySink struct {
	Symbol   string      `json:"symbol"`
	Func     string      `json:"func"`
	Position ir.Position `json:"position"`
}

// dependencySinks is the state of the setting in one run.
type dependencySinks struct {
	inside map[string]*sites.Site // the sinks of the dependencies by ID; read only
	limit  int
	reach  atomic.Int64 // the ways that the summaries hold now
	over   atomic.Bool
	// lifted are the sites made at the calls of the project, by ID. The functions are analysed at the same time.
	lifted sync.Map
}

func newDependencySinks(d *DependencySinks) *dependencySinks {
	out := &dependencySinks{inside: map[string]*sites.Site{}, limit: d.Limit}
	for _, s := range d.Sites.Sites {
		out.inside[s.ID] = s
	}
	return out
}

// liftedSep is between the ID of a sink of a dependency and the call, in the ID of the site at a call. No ID of a site
// that is listed has it.
const liftedSep = "@"

// listedSite is the ID of the listed site that the site of id is of: id itself, but for a site at a call.
func listedSite(id string) string {
	if i := strings.Index(id, liftedSep); i >= 0 {
		return id[:i]
	}
	return id
}

// siteOf is the site of id, listed or made at a call.
func (e *Engine) siteOf(id string) *sites.Site {
	if s := e.sites.ByID[id]; s != nil {
		return s
	}
	if s, ok := e.rowWrites.Load(id); ok {
		return s.(*sites.Site)
	}
	if e.deps == nil {
		return nil
	}
	if s, ok := e.deps.lifted.Load(id); ok {
		return s.(*sites.Site)
	}
	return nil
}

// isInside says whether the site of id is a sink of a dependency, at it or at a call.
func (e *Engine) isInside(id string) bool {
	return e.deps != nil && e.deps.inside[listedSite(id)] != nil
}

// countInside notes that the summary of a function went from old to sum.
func (e *Engine) countInside(old, sum *Summary) {
	if e.deps == nil {
		return
	}
	count := func(s *Summary) (n int64) {
		if s == nil {
			return 0
		}
		for _, sr := range s.Sinks {
			if e.isInside(sr.Site) {
				n++
			}
		}
		return n
	}
	if d := count(sum) - count(old); d != 0 && e.deps.reach.Add(d) > int64(e.deps.limit) {
		e.deps.over.Store(true)
	}
}

// atProjectCall is the way sr of the summary of the callee fn as the call cc of the function has it: in a function of the
// project, a way to a sink inside a dependency is a way to a site at the call, of the categories that the rows of the
// call do not answer for. false: they answer for all of them, and the sink inside is not reported.
func (s *state) atProjectCall(cc *callCtx, fn *sg.Func, sr *SinkReach) (*SinkReach, bool) {
	d := s.eng.deps
	if d == nil || s.inDep() {
		return sr, true
	}
	dep := d.inside[sr.Site]
	if dep == nil {
		return sr, true
	}
	left := s.unanswered(cc.in, dep, s.operandOf(cc, fn, sr.Elem))
	if len(left) == 0 {
		return nil, false
	}
	c := *sr
	c.Site = s.liftedSite(cc.in, dep, left).ID
	return &c, true
}

// operandOf is the operand of the call that the element e of the summary of fn starts from. It is not known for what is
// no parameter, for a value that a closure captured, and where what is applied is not given the operands of the call (a
// callback that a row of calls makes).
func (s *state) operandOf(cc *callCtx, fn *sg.Func, e Elem) sites.Operand {
	op := sites.Operand{Call: cc.shape(), Place: -1}
	argv, params := cc.argv(), cc.paramOperands(fn)
	if e.Kind == Param && int(e.Param) < len(params) && slices.Equal(argv, s.callOf(cc.in).argv()) {
		op.Place = int(e.Param) + len(argv) - len(params)
	}
	return op
}

// unanswered are the categories of dep that the rows of the call do not answer for, as to the operand: they answer for
// one where a row that reads the operand makes the call a sink of it, or a condition of such a row says that it is safe.
// What the rows say of another operand answers nothing.
func (s *state) unanswered(in *sg.Instr, dep *sites.Site, operand sites.Operand) []string {
	at := sites.IRInstr{Func: s.fn.IR.ID, Block: in.IRBlock, Instr: in.IRIndex}
	sink, undecided := map[string]bool{}, map[string]bool{}
	for _, own := range s.eng.sites.ByIRInstr[at] {
		if own.Role != sites.RoleSink || !own.SpeaksOf(operand) {
			continue
		}
		// a site that only gives a note is no finding that could stand for the one inside
		to := sink
		if own.NoteOnly {
			to = undecided
		}
		for _, c := range own.AllCategories() {
			to[c] = true
		}
	}
	return slices.DeleteFunc(slices.Clone(dep.AllCategories()), func(c string) bool {
		return sink[c] || !undecided[c] && s.eng.sites.SafeByCondition(at, c, operand)
	})
}

func (s *state) liftedSite(in *sg.Instr, dep *sites.Site, categories []string) *sites.Site {
	id := fmt.Sprintf("%s%s%s:%d:%d:%d:%s", dep.ID, liftedSep, s.fn.ID, in.IRBlock, in.IRIndex, in.Pos.Offset, strings.Join(categories, ","))
	if have, ok := s.eng.deps.lifted.Load(id); ok {
		return have.(*sites.Site)
	}
	symbol := calledName(in)
	// the calls of the same name before this one in the function tell the calls of one line of text apart
	before := map[int]bool{}
	for _, b := range s.fn.Blocks {
		for _, other := range b.Instrs {
			if other.Callee != nil && calledName(other) == symbol && other.Pos.OrderFile() == in.Pos.OrderFile() && other.Pos.Offset < in.Pos.Offset {
				before[other.Pos.Offset] = true
			}
		}
	}
	site := s.eng.sites.AtCall(s.eng.texts, sites.Call{Func: s.fn.ID, Symbol: symbol, Pos: in.Pos, Ordinal: len(before) + 1}, dep, categories, id)
	s.eng.table.lift(site) // before the ID can be seen
	have, _ := s.eng.deps.lifted.LoadOrStore(id, site)
	return have.(*sites.Site)
}

// calledName is what the call instruction names: the function or method, "" for a function value.
func calledName(in *sg.Instr) string {
	return cmp.Or(calleeSymbol(in), string(in.StaticID))
}

// widenedPath says whether a hop of the path of the finding says that the value was widened.
func widenedPath(f *Finding) bool {
	return slices.ContainsFunc(f.Uncertainties, saysWidened)
}

// settleDependencyFindings keeps, of the findings of sinks inside dependencies, one for each source, call and category:
// the shortest of those whose path was not widened, else the shortest of the widened ones. A flow whose every way was
// widened and then guessed (markWidenedThenGuessed) is no finding: where a group has only such flows, each call,
// category and sink of them is told in a note.
func (e *Engine) settleDependencyFindings(res *Result) {
	if e.deps == nil {
		return
	}
	type group struct{ source, sink, category string }
	type place struct {
		sink, category string
		dep            DependencySink
	}
	groupOf := func(f *Finding) group { return group{f.Source.ID, f.Sink.ID, f.Category} }
	var out, inside []*Finding
	for _, f := range res.Findings {
		if f.DependencySink == nil {
			out = append(out, f)
		} else {
			inside = append(inside, f)
		}
	}
	widened := map[*Finding]int{}
	for _, f := range inside {
		if widenedPath(f) {
			widened[f] = 1
		}
	}
	// the built findings are in the order of their flows, which a stable sort keeps among equals
	slices.SortStableFunc(inside, func(a, b *Finding) int {
		return cmp.Or(cmp.Compare(widened[a], widened[b]), cmp.Compare(a.PathSteps, b.PathSteps),
			cmp.Compare(a.DependencySink.Position.File, b.DependencySink.Position.File),
			cmp.Compare(a.DependencySink.Position.Offset, b.DependencySink.Position.Offset))
	})
	kept := map[group]bool{}
	for _, f := range inside {
		if g := groupOf(f); !kept[g] && f.mark&markWidenedThenGuessed == 0 {
			kept[g] = true
			out = append(out, f)
		}
	}
	notes := map[place]*Finding{}
	for _, f := range inside {
		if !kept[groupOf(f)] {
			k := place{f.Sink.ID, f.Category, *f.DependencySink}
			if notes[k] == nil {
				notes[k] = f
			}
		}
	}
	keys := make([]place, 0, len(notes))
	for k := range notes {
		keys = append(keys, k)
	}
	sort.Slice(keys, func(i, j int) bool {
		a, b := keys[i], keys[j]
		return cmp.Or(cmp.Compare(a.sink, b.sink), cmp.Compare(a.category, b.category),
			cmp.Compare(a.dep.Position.File, b.dep.Position.File), cmp.Compare(a.dep.Position.Offset, b.dep.Position.Offset),
			cmp.Compare(a.dep.Symbol, b.dep.Symbol), cmp.Compare(a.dep.Func, b.dep.Func)) < 0
	})
	for _, k := range keys {
		f := notes[k]
		at := k.dep.Func
		if p := k.dep.Position; p.File != "" { // a function that the compiler made (`F$bound`) has no place
			at = fmt.Sprintf("%s, %s:%d", at, p.File, p.Line)
		}
		u := newUncertainty(KindDepthLimit, fmt.Sprintf("dependency_sink_guessed: tainted data may reach a %s sink inside a dependency from this call (%s in %s), "+
			"but only through a value that was widened and after that carried by a call with no body and no model: it is not reported as a finding",
			k.category, k.dep.Symbol, at), f.Sink.Symbol)
		u.Func, u.Position, u.Snippet = f.Sink.Func, f.Sink.Position, f.Sink.Snippet
		res.Uncertainties = append(res.Uncertainties, u)
	}
	res.Findings = out
}

// NoteDependencySinksGivenUp adds, to the result of a run without the sinks inside dependencies, that they were given up
// because there were more ways to them than limit.
func (r *Result) NoteDependencySinksGivenUp(limit int) {
	r.Uncertainties = append(r.Uncertainties, newUncertainty(KindDepthLimit, fmt.Sprintf(
		"dependency_sink_limit: the summaries had more than %d ways to sinks inside dependencies: the sinks inside dependencies are not reported by this run; "+
			"the rest of the result is as without them", limit), ""))
}
