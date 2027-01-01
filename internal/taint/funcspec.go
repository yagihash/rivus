package taint

// A function that calls a function value it reads from what it was given, analysed with the function values that a
// caller gives it.
//
// The summary of a function says what flows from its parameters, and a call of a value that was read from a parameter
// (a function kept in a field of the object it was given: `saved()`, `r.h(ev)`, `next(ev)`) has no function to apply
// when the summary is made: the functions are in the cells of the caller (funccells.go). So the summary says which
// parameters hold a function value that the function calls (Summary.FuncCallParams), and a caller whose argument holds
// functions (the elements of funcLabel, at which step of the argument) has the callee analysed again with those
// elements put in the cells of the parameters: the call of the value finds them as it finds the ones that the function
// made itself, and the summary that comes of it, which has what the called functions do, is applied at the call
// instead of the general one. What the called function reads of its parameters (and of what a closure captured,
// capcells.go) stays symbolic, and the caller's cells fill it in, as for any summary: only the function values are given.
//
// A constant that a caller gives for a parameter used as a map key (funcspec_const.go) goes the same way: the key of the analysis holds it.
// A constant that decides a branch of a function (funcspec_branch.go) leaves the arms that cannot run out of the analysis: the
// key of the analysis holds those arms. One that is only passed on to such a function is in the key itself (Summary.BranchParams).
//
// The analysis is made once for a function, the function values given and the depth it is made at (specKeys: the depth is in the
// key, as an analysis made deeper stops passing the function values on sooner) and is kept while the summaries it
// read are the same (specEntry); the functions that used it are analysed again when one of them changes
// (Engine.specUsers). It reads the summaries of the other functions as the engine has them, and writes nothing else:
// the notes (but that of maxSpecSeeds, funcspec_cut.go) and the cells of this analysis are dropped. Its findings, some of which only it can make, are kept
// (funcspec_found.go). The depth (maxSpecDepth: a function that is given functions and passes them on) and the number of
// function values one analysis is given (maxSpecSeeds) are limited, each by what the call has alone (a limit on the number of
// analyses of one function would depend on which caller came first, and the result on -workers); beyond them the general summary is applied, as before (the
// functions that the call may reach are not followed there: a limit of rivus').
//
// What this does not follow: a write that a called function makes through an object that was stored in a field or a list
// (the constructor of `Quiet(st)` keeps a copy of what `st` holds under "/st/*", ptrcells.go: only a program with closure
// environments remembers where the pointer pointed), is not seen by whoever reads the same object through another holder
// (the reader of `st.last`, the `db` that a closure captured and that the repository holds, the receivers of a list that a
// function calls through). The function values are found; the aliasing of the objects the called functions read and write
// is a limit of the cells, not of the functions that are called. The programs of rivus-bench (`benchcmp programs`) that
// stay silent for it are the rows that name such a holder.

import (
	"encoding/binary"
	"go/constant"
	"sort"
	"strings"
	"sync"

	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/sg"
)

const (
	// maxSpecDepth is how many functions deep the function values are passed on to be analysed with.
	maxSpecDepth = 4
	// maxSpecSeeds is how many function values one analysis is given.
	maxSpecSeeds = 64
)

// funcSeed is a function value given to a parameter: the step of the parameter's cell that holds it, and the function.
type funcSeed struct {
	param int
	path  string
	id    string
}

// constSeed is a constant key (the cell segment of a string or an integer literal, constKeySeg) that a call gives to a parameter
// the callee uses as the key of a map (Summary.KeyParams).
type constSeed struct {
	param int
	seg   string
}

// specCtx is what the analysis of a function with function values or constant keys given has.
type specCtx struct {
	seeds []funcSeed
	// consts are the constant keys given to the parameters (constSeeds): the key of a map that is read from such a parameter
	// has the cell of that key (keySegOf), as a literal there would
	consts map[int]string
	// live is which blocks can run with the constants given to the parameters that decide a branch of the function (liveArms);
	// the others are not analysed. nil: all of them
	live []bool
	// passed are the string constants given to the parameters that the function passes on to a branch of a callee
	// (branchSeeds)
	passed map[int]constant.Value
	// origins are the functions that the parameters and captured variables may be (funcorigin.go)
	origins map[int]*originSet
	depth   int
	// deps are the summaries that the analysis read (the function and the signature it had), with those that the
	// analyses it made read
	deps map[*sg.Func]string
}

type specEntry struct {
	sum  *Summary
	deps map[*sg.Func]string
	// cuts are the notes of the calls in the analysis that gave too many function values (funcspec_cut.go)
	cuts []*Uncertainty
	// found are the findings of an analysis with function values given, and order where it comes among them (funcspec_found.go)
	found map[findingKey]*rawFinding
	order string
}

// sumOf is the summary of a function as the engine has it, and what an analysis with function values given read.
func (s *state) sumOf(fn *sg.Func) *Summary {
	sum := s.eng.summaryOf(fn)
	if s.spec != nil && sum != nil {
		s.spec.deps[fn] = sum.Sig
	}
	return sum
}

// noteFuncParams records the parameters that the cell of the called value is made of: a caller that gives functions
// there has this function analysed with them.
func (s *state) noteFuncParams(called *sg.Value) {
	for _, f := range s.flatten(s.locs(called)) {
		if f.E.Kind == Param {
			if s.funcParams == nil {
				s.funcParams = map[int]bool{}
			}
			s.funcParams[int(f.E.Param)] = true
		}
	}
}

// seedSpec puts the function values that the analysis was given in the cells of the parameters.
func (s *state) seedSpec() {
	if s.spec == nil {
		return
	}
	params := append(append([]*sg.Value(nil), s.fn.Params...), s.fn.FreeVars...)
	for _, sd := range s.spec.seeds {
		if sd.param >= len(params) {
			continue
		}
		v := params[sd.param]
		s.add(Loc{own(v), sd.path}, RealElem(funcLabel, funcOrigin+sd.id), s.origin(v.Pos, funcSeedDesc))
	}
}

// funcSeedsOf are the function values that the arguments at the parameters hold, with the steps they are at.
func (s *state) funcSeedsOf(argv []*sg.Value, params []int) []funcSeed {
	var out []funcSeed
	var seen map[funcSeed]bool
	for _, i := range params {
		if i >= len(argv) || argv[i] == nil {
			continue
		}
		for _, l := range s.locs(argv[i]) {
			cm := s.touchedCells(l.Root)
			for _, p := range s.pathsOf(l.Root, cm) {
				// "[]" (any element, what a callback of forEach and map is given) is each "[k]" too (elemidx.go)
				// and a function that the cell holds above the place (the list, not its element) may be any of its elements
				r, _, po := pathMatch(l.Path, p)
				if r == relNone {
					continue
				}
				rel := ""
				if r == relBelow {
					rel = p[po:]
				}
				for e := range cm[p] {
					if !isFuncElem(e) {
						continue
					}
					sd := funcSeed{i, rel, strings.TrimPrefix(e.Origin(), funcOrigin)}
					if seen == nil {
						seen = map[funcSeed]bool{}
					}
					if !seen[sd] {
						seen[sd] = true
						out = append(out, sd)
					}
				}
			}
		}
	}
	sort.Slice(out, func(a, b int) bool {
		x, y := out[a], out[b]
		if x.param != y.param {
			return x.param < y.param
		}
		if x.path != y.path {
			return x.path < y.path
		}
		return x.id < y.id
	})
	return out
}

// specKeys writes the keys of the analyses with values given (Engine.specs). A key is kept as long as its analysis, and names
// every value given, with strings that the keys of the other callers name too (the IDs of the functions, the paths of the
// cells): each string is kept here once, and a key holds its number.
//
// Two keys are equal only when what they were made of is equal: a number stands for one string (no hash), every part is a
// varint and each list has its length before it. The numbers follow the order in which the strings came, which the workers do
// not fix: a key is only looked up, never ordered or written out.
type specKeys struct {
	mu   sync.Mutex
	nums map[string]uint64
}

func (k *specKeys) key(fn *sg.Func, seeds []funcSeed, consts []constSeed, passed []branchSeed, live []bool, origins map[int]*originSet, depth int) string {
	k.mu.Lock()
	defer k.mu.Unlock()
	var buf [128]byte
	b := buf[:0]
	num := func(n int) { b = binary.AppendUvarint(b, uint64(n)) }
	str := func(v string) {
		n, ok := k.nums[v]
		if !ok {
			if k.nums == nil {
				k.nums = map[string]uint64{}
			}
			n = uint64(len(k.nums))
			// a part of a longer string would keep all of it
			k.nums[strings.Clone(v)] = n
		}
		b = binary.AppendUvarint(b, n)
	}
	str(fn.ID)
	// the depth is part of the key: an analysis made deeper stops passing the function values on sooner (maxSpecDepth), so its
	// result is not the one a shallower user is owed, and which of the users made it first (they run together) must not matter
	num(depth)
	num(len(seeds))
	for _, sd := range seeds {
		num(sd.param)
		str(sd.path)
		str(sd.id)
	}
	num(len(consts))
	for _, c := range consts {
		num(c.param)
		str(c.seg)
	}
	num(len(passed))
	for _, c := range passed {
		num(c.param)
		str(c.val.ExactString())
	}
	// the blocks that cannot run, by number
	dead := 0
	for _, ok := range live {
		if !ok {
			dead++
		}
	}
	num(dead)
	for i, ok := range live {
		if !ok {
			num(i)
		}
	}
	slots := make([]int, 0, len(origins))
	for i := range origins {
		slots = append(slots, i)
	}
	sort.Ints(slots)
	num(len(slots))
	for _, i := range slots {
		num(i)
		str(origins[i].key)
	}
	return string(b)
}

// specSummary is the summary to apply for a call of fn: the one that the analysis of fn with the function values and the
// constant keys that the arguments hold has, or sum itself when the arguments hold none or a limit is met.
func (s *state) specSummary(in *sg.Instr, fn *sg.Func, sum *Summary, argv []*sg.Value) *Summary {
	s.noteBranchParams(fn, sum, argv)
	depth := 0
	if s.spec != nil {
		depth = s.spec.depth
	}
	if depth >= maxSpecDepth {
		return sum
	}
	var seeds []funcSeed
	if len(sum.FuncCallParams) > 0 && s.funcCellsOn() && !fn.Dep && ir.LangOf(ir.FuncID(fn.ID)) == ir.LangDart {
		seeds = s.funcSeedsOf(argv, sum.FuncCallParams)
		if len(seeds) > maxSpecSeeds {
			s.noteSeedCut(in, fn)
			return sum
		}
	}
	consts := s.constSeedsOf(fn, sum, argv)
	live := s.liveArms(fn, argv)
	passed := s.branchSeedsOf(sum, argv)
	origins := s.originSeeds(fn, argv, s.calledEnv)
	if len(seeds) == 0 && len(consts) == 0 && len(passed) == 0 && live == nil && len(origins) == 0 {
		return sum
	}
	got := s.eng.specOf(s.fn, fn, seeds, consts, passed, live, origins, depth)
	if got == nil {
		return sum
	}
	for _, u := range got.cuts {
		s.sayCut(u)
	}
	if s.spec != nil {
		for d, sig := range got.deps {
			s.spec.deps[d] = sig
		}
	}
	return got.sum
}

// specOf is the analysis of fn with the function values or constant keys given, made if it is not kept or what it read changed.
//
// One analysis of a key is made at a time (a lock for each key): two users of the key that run together (the components of a
// level run together) make it once, and the second finds the entry of the first fresh, so the number of analyses
// (Stats.Reanalyses) does not depend on which came first. The analysis reads only the summaries of the functions below the level;
// were one to have read an older summary, its entry names that signature in deps, specFresh fails for it, and the next user makes
// the analysis again and joins it with the entry (joinSummaries). A chain of analyses has the depth in its keys, which grows
// along it, so no two of them wait for each other.
func (e *Engine) specOf(user, fn *sg.Func, seeds []funcSeed, consts []constSeed, passed []branchSeed, live []bool, origins map[int]*originSet, depth int) *specEntry {
	key := e.specKeys.key(fn, seeds, consts, passed, live, origins, depth)
	km, _ := e.specKeyMu.LoadOrStore(key, &sync.Mutex{})
	km.(*sync.Mutex).Lock()
	defer km.(*sync.Mutex).Unlock()
	e.specMu.Lock()
	ent := e.specs[key]
	e.specMu.Unlock()
	if ent != nil && e.specFresh(ent) {
		e.noteSpecUser(user, ent)
		return ent
	}
	e.specRuns.Add(1)
	sp := &specCtx{seeds: seeds, live: live, origins: origins, depth: depth + 1, deps: map[*sg.Func]string{}}
	if len(consts) > 0 {
		sp.consts = make(map[int]string, len(consts))
		for _, c := range consts {
			sp.consts[c.param] = c.seg
		}
	}
	if len(passed) > 0 {
		sp.passed = make(map[int]constant.Value, len(passed))
		for _, c := range passed {
			sp.passed[c.param] = c.val
		}
	}
	s := e.newState(fn)
	s.spec = sp
	s.analyze()
	e.noteCellPaths(s)
	if s.exceeded {
		e.noteClockSkip(fn, s.exceededBy)
		return nil
	}
	sum := s.summarize()
	s.noteStop() // a walk of the aliases leaves off without a word
	if s.exceeded {
		e.noteClockSkip(fn, s.exceededBy) // the summary is not whole: not kept, as when analyze is stopped
		return nil
	}
	if ent != nil {
		sum = joinSummaries(ent.sum, sum)
	}
	if sum.AliasesCut {
		e.noteAliasCut(fn)
	}
	if sum.AliasesDeep {
		e.noteAliasDeep(fn)
	}
	e.noteGuardLimit(s, sum)
	sum.clip()
	e.ropes.share(sum)
	e.columns.share(sum)
	if g := e.summaryOf(fn); g != nil {
		sp.deps[fn] = g.Sig
	}
	fresh := &specEntry{sum: sum, deps: sp.deps, cuts: seedCuts(s.uncertain)}
	if len(seeds) > 0 {
		fresh.found = specFound(s, ent)
		fresh.order = specOrder(fn.ID, seeds, consts, passed, live, origins, depth)
	}
	e.specMu.Lock()
	if e.specs == nil {
		e.specs = map[string]*specEntry{}
	}
	e.specs[key] = fresh
	e.specMu.Unlock()
	e.noteSpecUser(user, fresh)
	return fresh
}

// specFresh says whether the summaries that the analysis read are the ones the engine has now.
func (e *Engine) specFresh(ent *specEntry) bool {
	for d, sig := range ent.deps {
		if cur := e.summaryOf(d); cur == nil || cur.Sig != sig {
			return false
		}
	}
	return true
}

// noteSpecUser records that the function used the analysis: it is analysed again when a summary that the analysis read changes.
func (e *Engine) noteSpecUser(user *sg.Func, ent *specEntry) {
	e.specMu.Lock()
	defer e.specMu.Unlock()
	if e.specUsers == nil {
		e.specUsers = map[*sg.Func]map[*sg.Func]bool{}
	}
	for d := range ent.deps {
		m := e.specUsers[d]
		if m == nil {
			m = map[*sg.Func]bool{}
			e.specUsers[d] = m
		}
		m[user] = true
	}
}

// markSpecUsers marks the functions that used an analysis that read the summary of fn.
func (e *Engine) markSpecUsers(fn *sg.Func) {
	e.specMu.Lock()
	users := e.specUsers[fn]
	e.specMu.Unlock()
	for u := range users {
		e.dirty[u] = true
	}
}
