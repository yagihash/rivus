// Package valuecalls finds the functions a call of a function value may
// reach, on the IR, so that everything that reads the program sees the same
// ones: the enumeration of the sites (a rule can name the function that a
// variable holds: `rm := os.Remove; rm(p)`) and the graph the analysis runs on.
//
// A call of a function value has candidates in two ways. The extractor of Go
// gives the ones its call graph (VTA) found. For the others, the functions that
// flow to the value are found here: through copies, φ functions and the
// parameters of the function (the arguments its callers pass). It follows no
// memory: a function kept in a field or a list is not found, and the call stays
// unresolved.
//
// The function that holds the call may reach the value only through one of its
// parameters. Which candidate is called then depends on the caller (the call
// graph does not tell the callers apart), so the candidate says which parameter
// it came through (ValueCand.Param): the analysis keeps that with the flow, and
// the caller, which knows what it passed, can leave out the flows that go
// through another function.
package valuecalls

import (
	"container/list"
	"sort"
	"strings"

	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/irssa"
)

// most is the number of candidates beyond which a call is left unresolved: a
// value that many functions flow to says little. (The narrowing of Rust's Fn::call has its own limit,
// ir.NarrowOriginMost.)
const most = ir.ValueEnumerateMost

// maxDepth is how many calls up the arguments are followed.
//
// The stop at this depth is intended, and it is not raised for the router shape of Rust: a local function value is
// passed as `&h` to a function, and the closure that `chain(..)` returns is called (`h(..)`). Resolving that callee
// takes more calls up than this depth. Raised far enough to resolve it, the rows that differ only in the key or the
// path of a context's slots can no longer be told apart from the ones that should be found, so a control row becomes a
// false positive with a caveat. Finding the shape needs a way to tell paths and keys apart; until then the depth stays.
const maxDepth = ir.ValueCallerDepth

// FormCacheBytes is the most that the forms of the functions read lately may take in memory (an estimate: FormBytesPerInstr
// for each instruction). A form that was let go is made again when the walk comes back to the function.
const FormCacheBytes = 64 << 20

// FormBytesPerInstr is what a form takes for each instruction of its function, as far as the cache counts.
const FormBytesPerInstr = 200

// Resolve sets ValueCands of the calls of function values. It does it once. What it sets is told to the Source
// (ir.Update), which gives it back when the function is read again: the functions are not kept here.
func Resolve(src ir.Source) {
	if src == nil {
		return
	}
	prog := src.Header()
	if prog == nil || prog.ValuesResolved {
		return
	}
	prog.ValuesResolved = true
	r := &resolver{src: src, prog: prog, forms: newFormCache(FormCacheBytes)}
	var retry []valueCall
	ir.WalkMarked(src, ir.MarkValueCall, func(ref ir.Ref, f *ir.Func) {
		for bi := range f.Blocks {
			for ii := range f.Blocks[bi].Instrs {
				in := &f.Blocks[bi].Instrs[ii]
				if in.Op != ir.OpCall || in.Callee == nil || in.Callee.Kind != ir.CalleeValue || len(in.Args) == 0 {
					continue
				}
				r.resolve(f, bi, ii, in)
				if in.Callee.ValueCands != nil || in.Callee.ValueLimit != "" || in.Callee.ValueUnresolvedParams != nil {
					ir.Update(src, ref, f, bi, ii)
				}
				if len(in.Callee.Candidates) == 0 {
					retry = append(retry, valueCall{callSite{ref, bi, ii}})
				}
			}
		}
	})
	r.resolveAgain(retry)
	narrowCalls(r)
	r.forms = nil
	r.sited, r.extra = nil, nil
}

// valueCall is a call of a function value that the extractor gave no candidate.
type valueCall struct{ at callSite }

// maxRounds is how many more times the calls with no candidate are tried after the first walk.
const maxRounds = 2

// resolveAgain tries the calls that have no candidate again, now that the functions that the other calls reach are
// known. A closure that is given to a call of a function value (`outer((x) => ...)`, where `outer` is a parameter) is
// called there, so the callers of the closure include that call: the closure that calls its own parameter (`(g) => g(a)`)
// finds what it is given. A call is a caller only for the functions it has as candidates, so nothing is added that the
// call does not reach.
func (r *resolver) resolveAgain(retry []valueCall) {
	for round := 0; round < maxRounds; round++ {
		if r.sited == nil {
			r.indexCallers()
		}
		added := false
		var left []valueCall
		touched := map[ir.FuncID]bool{}
		for _, c := range retry {
			f := r.fn(c.at.ref)
			in := &f.Blocks[c.at.b].Instrs[c.at.i]
			if len(in.Callee.ValueCands) == 0 {
				left = append(left, c)
				continue
			}
			for _, vc := range in.Callee.ValueCands {
				if r.hasExtra(vc.ID, c.at) {
					continue
				}
				r.extra[vc.ID] = append(r.extra[vc.ID], c.at)
				touched[vc.ID] = true
				added = true
			}
		}
		if !added {
			return
		}
		for id := range touched {
			e := r.extra[id]
			sort.SliceStable(e, func(a, b int) bool {
				x, y := e[a], e[b]
				if x.ref.Seq != y.ref.Seq {
					return x.ref.Seq < y.ref.Seq
				}
				if x.b != y.b {
					return x.b < y.b
				}
				return x.i < y.i
			})
		}
		retry = nil
		for _, c := range left {
			f := r.fn(c.at.ref)
			in := &f.Blocks[c.at.b].Instrs[c.at.i]
			cal := in.Callee
			cal.ValueCands, cal.ValueLimit, cal.ValueFound, cal.ValueLimitParams, cal.ValueUnresolvedParams, cal.ValueWhy = nil, "", 0, nil, nil, nil
			r.resolve(f, c.at.b, c.at.i, in)
			if cal.ValueCands != nil || cal.ValueLimit != "" || cal.ValueUnresolvedParams != nil {
				ir.Update(r.src, c.at.ref, f, c.at.b, c.at.i)
			}
			retry = append(retry, c)
		}
	}
}

func (r *resolver) hasExtra(id ir.FuncID, at callSite) bool {
	for _, c := range r.extra[id] {
		if c == at {
			return true
		}
	}
	return false
}

// callSite is a call (or a make_closure) in the function that ref names. The function is r.fn(ref): the index of the
// callers does not hold the functions of a Source that keeps them out of memory.
type callSite struct {
	ref  ir.Ref
	b, i int
}

// fn is the function that ref names. The Source gives the same pointer for as long as a reader has the function (the
// walks compare the functions by it), and what was written to its calls is on it.
func (r *resolver) fn(ref ir.Ref) *ir.Func { return ir.Must(r.src, ref) }

// formCache holds the forms of the functions read lately, up to a limit of bytes (an estimate), the latest first.
type formCache struct {
	limit, used int
	at          map[*ir.Func]*list.Element
	lru         *list.List // of *formEntry
}

type formEntry struct {
	f    *ir.Func
	form *irssa.Form
	w    int
}

func newFormCache(limit int) *formCache {
	return &formCache{limit: limit, at: map[*ir.Func]*list.Element{}, lru: list.New()}
}

func (c *formCache) get(f *ir.Func) (*irssa.Form, bool) {
	if el, ok := c.at[f]; ok {
		c.lru.MoveToFront(el)
		return el.Value.(*formEntry).form, true
	}
	return nil, false
}

func (c *formCache) put(f *ir.Func, form *irssa.Form) {
	n := 1
	for bi := range f.Blocks {
		n += len(f.Blocks[bi].Instrs)
	}
	w := n * FormBytesPerInstr
	c.at[f] = c.lru.PushFront(&formEntry{f, form, w})
	c.used += w
	for c.used > c.limit && c.lru.Len() > 1 {
		el := c.lru.Back()
		e := el.Value.(*formEntry)
		c.lru.Remove(el)
		delete(c.at, e.f)
		c.used -= e.w
	}
}

type resolver struct {
	src   ir.Source
	prog  *ir.Program // the header of src: what is not a function
	forms *formCache
	// sited says where the functions are called and the closures made; extra are the calls that call a function that
	// the value is (a function held in a variable and called), found by walking the functions that have a call of a
	// function value
	sited ir.Sited
	extra map[ir.FuncID][]callSite
	// cut is set when a walk up the callers stopped at maxDepth
	cut bool
	// partial holds the reasons why a walk could not follow every caller's value (the functions it
	// found are then not known to be all of them)
	partial map[string]bool
	// typeOut: the functions that a call of a value of a static type cannot reach (functype.go)
	typeOut map[string]map[ir.FuncID]bool
}

func (r *resolver) notePartial(why string) {
	if r.partial == nil {
		r.partial = map[string]bool{}
	}
	r.partial[why] = true
}

func (r *resolver) form(f *ir.Func) *irssa.Form {
	if fm, ok := r.forms.get(f); ok {
		return fm
	}
	fm, err := irssa.Build(f)
	if err != nil {
		fm = nil
	}
	r.forms.put(f, fm)
	return fm
}

func (r *resolver) candOf(id ir.FuncID, via int) ir.ValueCand {
	c := ir.ValueCand{ID: id, Symbol: string(id), Param: via}
	if h, ok := ir.HeadOf(r.src, id); ok {
		c.Symbol, c.Recv = h.Symbol, h.Recv
	} else {
		c.Recv = strings.HasPrefix(string(id), "(")
	}
	return c
}

func (r *resolver) resolve(fn *ir.Func, bi, ii int, in *ir.Instr) {
	form := r.form(fn)
	if form == nil {
		// the function has no SSA form, so the value that is called cannot be followed: not "the call reaches no function"
		// (funcsOf says the same where its walk meets such a function)
		in.Callee.ValueLimit, in.Callee.ValueFound = ir.ValuePartial, 0
		in.Callee.ValueWhy = []string{ir.ValueWhyNoForm}
		return
	}
	root := form.Operand(bi, ii, 0)
	if id := r.directFunc(fn, bi, ii); id != "" {
		// The value is a function (or a closure made right there): the graph
		// calls it, whatever the call graph of the extractor says.
		in.Callee.ValueCands = []ir.ValueCand{r.candOf(id, -1)}
		return
	}
	if cs := in.Callee.Candidates; len(cs) > 0 {
		// The extractor's call graph says. Which parameter they came through is
		// worth knowing only when there are several.
		cs = r.narrowElem(fn, form, root, cs) // an element read by a constant index (elemstore.go)
		// a slice or a channel that the function keeps to itself (localstore.go)
		cs, in.Callee.ValueElems = r.narrowLocal(fn, form, root, cs)
		cs = r.dropGenericBodies(cs)
		in.Callee.Candidates = cs
		via := -1
		if len(cs) > 1 {
			via = r.onlyParam(fn, form, root)
		}
		for _, id := range cs {
			c := r.candOf(id, via)
			c.Bind = r.madeHere(fn, id)
			in.Callee.ValueCands = append(in.Callee.ValueCands, c)
		}
		return
	}
	found := map[ir.FuncID]*found{}
	r.cut = false
	r.partial = nil
	r.funcsOf(fn, root, fn, found, map[funcsKey]bool{}, 0, -1, nil)
	r.dropByType(in.Callee, found)
	r.dropFoundGenericBodies(found) // before the count: a body that is left out is not a function the call may reach
	if len(found) > most {
		// the functions are known, rivus leaves them out: not "the callee is not known"
		in.Callee.ValueLimit, in.Callee.ValueFound = ir.ValueCandidateLimit, len(found)
		if p := r.onlyParam(fn, form, root); p >= 0 {
			// the value came through the parameter p: a caller that passes a function there is told (taint, LimitedParams)
			in.Callee.ValueLimitParams = []int{p}
		}
		return
	}
	if len(found) == 0 {
		if r.cut {
			in.Callee.ValueLimit = ir.ValueCallerDepthLimit
		} else if p := r.paramThroughFields(fn, form, root); p >= 0 {
			// no function is known, and the value is what a parameter holds: a caller that passes something there is told
			// (taint, UnresolvedParams)
			in.Callee.ValueUnresolvedParams = []int{p}
		}
		return
	}
	if r.cut {
		r.notePartial(ir.ValueWhyDepth)
	}
	if len(r.partial) > 0 {
		// The functions that were found stay the candidates (nothing that is found now is lost), but
		// they are not said to be all of them: the call has an uncertainty, and nothing narrows the
		// candidates because it looks as if they were every one.
		in.Callee.ValueLimit, in.Callee.ValueFound = ir.ValuePartial, len(found)
		for why := range r.partial {
			in.Callee.ValueWhy = append(in.Callee.ValueWhy, why)
		}
		sort.Strings(in.Callee.ValueWhy)
	}
	ids := make([]string, 0, len(found))
	for id := range found {
		ids = append(ids, string(id))
	}
	sort.Strings(ids)
	for _, id := range ids {
		f := found[ir.FuncID(id)]
		c := r.candOf(ir.FuncID(id), f.via)
		c.Bind = f.bind
		c.Returned = f.returned && f.bind == nil
		in.Callee.ValueCands = append(in.Callee.ValueCands, c)
	}
}

// dropFoundGenericBodies removes from found the bodies that dropGenericBodies leaves out (generic.go), so that the number of
// functions that is judged against `most` and reported (ValueFound) is of the ones that stay.
func (r *resolver) dropFoundGenericBodies(found map[ir.FuncID]*found) {
	ids := make([]ir.FuncID, 0, len(found))
	for id := range found {
		ids = append(ids, id)
	}
	sort.Slice(ids, func(i, j int) bool { return ids[i] < ids[j] })
	keep := map[ir.FuncID]bool{}
	for _, id := range r.dropGenericBodies(ids) {
		keep[id] = true
	}
	for _, id := range ids {
		if !keep[id] {
			delete(found, id)
		}
	}
}

// madeHere is the make_closure of the closure id in fn when the program makes it at that one place and nowhere else: a call in fn that
// may reach the closure (the extractor's call graph says so, by the type of the value: a slice, a map, a channel, a field)
// reaches the one that this place made, and the values it captured are the ones that place was given. nil if the closure
// captures nothing, or is made at more than one place of the program (this function or another) (the values are then not known).
func (r *resolver) madeHere(fn *ir.Func, id ir.FuncID) *ir.Binding {
	var here *callSite
	for _, m := range r.makersOf(id) {
		if r.fn(m.ref) != fn || here != nil {
			// another function makes it too (a method value `x.M` is the same closure wherever it is written): a closure
			// that came from outside is not the one made here
			return nil
		}
		m := m
		here = &m
	}
	if here == nil || len(fn.Blocks[here.b].Instrs[here.i].Args) == 0 {
		return nil
	}
	return &ir.Binding{Block: here.b, Instr: here.i}
}

// callersOf lists the calls that reach the function with the ID, in the order of the program: the static ones and the
// candidates of the others (the Source knows them), and the calls of a function held in a variable and called.
func (r *resolver) callersOf(id ir.FuncID) []callSite {
	if r.sited == nil {
		r.indexCallers()
	}
	base := r.sited.CallersOf(id)
	extra := r.extra[id]
	out := make([]callSite, 0, len(base)+len(extra))
	k := 0
	for _, s := range base {
		for k < len(extra) && before(extra[k].ref.Seq, extra[k].b, extra[k].i, s) {
			out = append(out, extra[k])
			k++
		}
		out = append(out, r.siteOf(s))
	}
	return append(out, extra[k:]...)
}

// before says whether the place (seq, b, i) is before the site (a site of the Source goes first when the places are the same).
func before(seq, b, i int, s ir.CallSite) bool {
	if int32(seq) != s.Seq {
		return int32(seq) < s.Seq
	}
	if int32(b) != s.Block {
		return int32(b) < s.Block
	}
	return int32(i) < s.Instr
}

func (r *resolver) siteOf(s ir.CallSite) callSite {
	return callSite{ref: ir.Ref{ID: r.src.Head(int(s.Seq)).ID, Seq: int(s.Seq)}, b: int(s.Block), i: int(s.Instr)}
}

// indexCallers finds the calls of a function held in a variable and called: the functions that have a call of a function
// value are the ones read.
func (r *resolver) indexCallers() {
	r.sited = ir.SitedOf(r.src)
	r.extra = map[ir.FuncID][]callSite{}
	ir.WalkMarked(r.src, ir.MarkValueCall, func(ref ir.Ref, f *ir.Func) {
		for bi := range f.Blocks {
			for ii := range f.Blocks[bi].Instrs {
				in := &f.Blocks[bi].Instrs[ii]
				if in.Op != ir.OpCall || in.Callee == nil {
					continue
				}
				if in.Callee.Kind == ir.CalleeValue && len(in.Callee.Candidates) == 0 && len(in.Args) > 0 {
					// a function held in a variable and called: it is the callee
					if id := r.directFunc(f, bi, ii); id != "" {
						r.extra[id] = append(r.extra[id], callSite{ref, bi, ii})
					}
				}
			}
		}
	})
}

// makersOf lists the make_closure instructions of each closure.
func (r *resolver) makersOf(id ir.FuncID) []callSite {
	if r.sited == nil {
		r.indexCallers()
	}
	base := r.sited.MakersOf(id)
	out := make([]callSite, len(base))
	for i, s := range base {
		out[i] = r.siteOf(s)
	}
	return out
}

// directFunc is the function that a call of a function value calls, when the
// value is a function (or a closure made right there), perhaps copied.
func (r *resolver) directFunc(f *ir.Func, bi, ii int) ir.FuncID {
	form := r.form(f)
	if form == nil {
		return ""
	}
	ref := form.Operand(bi, ii, 0)
	for i := 0; i < 8; i++ {
		k, in, from := r.classify(f, form, ref)
		switch {
		case k == refClosure:
			return in.Func
		case k == refFrom && ref.Kind == irssa.RefInstr && len(from) == 1:
			ref = from[0]
		default:
			return ""
		}
	}
	return ""
}

type found struct {
	via      int
	returned bool // reached as the value that a called function returned
	bind     *ir.Binding
}

type seenKey struct {
	fn  *ir.Func
	ref irssa.Ref
}

// declared is the number of parameters that are declared (the others are
// captured variables).
func declared(f *ir.Func) int {
	n := 0
	for _, p := range f.Params {
		if !p.Captured {
			n++
		}
	}
	return n
}

// step looks at what a reference is: a function (a closure, with the
// instruction that made it), a parameter, or something it comes from (a copy,
// a φ). Anything else is nothing the analysis can follow.
type refKind int

const (
	refOther refKind = iota
	refClosure
	refParam
	refFrom
	refCaptured
	refCall  // the result of a call: what the called function returns
	refCell  // a load of a variable that the closure took from the function that made it, held in a cell
	refField // a read of a field or a constant element of a variable of the function (fieldstore.go)
)

func (r *resolver) classify(f *ir.Func, form *irssa.Form, ref irssa.Ref) (refKind, *ir.Instr, []irssa.Ref) {
	switch ref.Kind {
	case irssa.RefPhi:
		for _, ph := range form.Phis[ref.Block] {
			if ph.Var == ref.Var {
				return refFrom, nil, ph.Args
			}
		}
	case irssa.RefInstr:
		in := &f.Blocks[ref.Block].Instrs[ref.Index]
		switch in.Op {
		case ir.OpMakeClosure:
			return refClosure, in, nil
		case ir.OpCall:
			return refCall, in, nil
		case ir.OpParam:
			if in.Index < declared(f) {
				return refParam, in, nil
			}
			return refCaptured, in, nil
		case ir.OpFieldLoad, ir.OpIndexLoad:
			if _, ok := r.fieldReadOf(f, form, ref); ok {
				return refField, in, nil
			}
		case ir.OpLoad:
			if len(in.Args) == 1 && !form.IsPromotedAccess(*in) {
				return refCell, in, []irssa.Ref{form.Operand(ref.Block, ref.Index, 0)}
			}
		case ir.OpCopy:
			if !in.View && len(in.Args) == 1 {
				return refFrom, nil, []irssa.Ref{form.Operand(ref.Block, ref.Index, 0)}
			}
		case ir.OpConvert:
			// a function made a value of another function type (a function item
			// that becomes a function pointer): the same function
			if len(in.Args) == 1 && len(in.Dsts) == 1 && f.Locals[in.Dsts[0]].Class == ir.ClassFunc && f.Locals[in.Args[0]].Class == ir.ClassFunc {
				return refFrom, nil, []irssa.Ref{form.Operand(ref.Block, ref.Index, 0)}
			}
		}
	}
	return refOther, nil, nil
}

// onlyParam is the parameter of the function that the value is, through copies
// and φ functions, and nothing else; -1 if it is anything else too.
func (r *resolver) onlyParam(fn *ir.Func, form *irssa.Form, root irssa.Ref) int {
	param := -1
	ok := true
	seen := map[irssa.Ref]bool{}
	var walk func(ref irssa.Ref)
	walk = func(ref irssa.Ref) {
		if seen[ref] || !ok {
			return
		}
		seen[ref] = true
		k, in, from := r.classify(fn, form, ref)
		switch k {
		case refParam:
			if param >= 0 && param != in.Index {
				ok = false
			}
			param = in.Index
		case refFrom:
			for _, a := range from {
				walk(a)
			}
		default:
			ok = false
		}
	}
	walk(root)
	if !ok {
		return -1
	}
	return param
}

// enteredCall is a call whose returned value the walk is following into the called function: a parameter that the walk
// reaches there is the argument of this call, not of every caller of the function.
type enteredCall struct {
	callee ir.FuncID
	site   callSite
}

// funcsKey is what funcsOf has seen: the same value reached through another call is another walk.
type funcsKey struct {
	seenKey
	via callSite
}

// funcsOf collects the functions that reach a value. via is the parameter of
// home that the walk has gone through (-1 before it has). entered are the calls
// whose returned value the walk follows, the latest last.
func (r *resolver) funcsOf(f *ir.Func, ref irssa.Ref, home *ir.Func, out map[ir.FuncID]*found, seen map[funcsKey]bool, depth, via int, entered []enteredCall) {
	if depth > maxDepth {
		r.cut = true
		return
	}
	key := funcsKey{seenKey: seenKey{f, ref}}
	if n := len(entered); n > 0 {
		key.via = entered[n-1].site
	}
	if seen[key] {
		return
	}
	seen[key] = true
	form := r.form(f)
	if form == nil {
		r.notePartial(ir.ValueWhyNoForm)
		return
	}
	k, in, from := r.classify(f, form, ref)
	switch k {
	case refOther:
		r.notePartial(ir.ValueWhyUntraced)
	case refClosure:
		id := in.Func
		cur, ok := out[id]
		if !ok {
			cur = &found{via: via}
			out[id] = cur
		} else if cur.via != via {
			cur.via = -1
		}
		// The values it captured go with it when the closure is made in the
		// function that calls it (they are values of that function); from
		// another function they are not at hand.
		if len(entered) > 0 {
			cur.returned = true
		}
		if f == home && len(in.Args) > 0 && cur.bind == nil {
			cur.bind = &ir.Binding{Block: ref.Block, Instr: ref.Index}
		}
	case refFrom:
		for _, a := range from {
			r.funcsOf(f, a, home, out, seen, depth, via, entered)
		}
	case refCaptured:
		// a variable that the closure took from the function that made it: the value that the make_closure was given
		k := in.Index - declared(f)
		for _, m := range r.makersOf(f.ID) {
			mfn := r.fn(m.ref)
			min := &mfn.Blocks[m.b].Instrs[m.i]
			if len(min.Args) != len(f.Params)-declared(f) {
				// the extractor left out a variable it did not find: the places do not tell which is which
				r.notePartial(ir.ValueWhyArgs)
				continue
			}
			mf := r.form(mfn)
			if mf == nil {
				r.notePartial(ir.ValueWhyNoForm)
				continue
			}
			r.funcsOf(mfn, mf.Operand(m.b, m.i, k), home, out, seen, depth+1, via, nil)
		}
	case refCall:
		r.funcsOfCall(f, ref, in, home, out, seen, depth, via, entered)
	case refCell:
		r.funcsOfCell(f, form, ref, from[0], home, out, seen, depth, via)
	case refField:
		rd, _ := r.fieldReadOf(f, form, ref)
		r.funcsOfField(f, form, rd, home, out, seen, depth, via)
	case refParam:
		if depth == 0 && f == home {
			via = in.Index
		}
		callers := r.callersOf(f.ID)
		if n := len(entered); n > 0 && entered[n-1].callee == f.ID {
			// the walk came into f through one call: the parameter is what that call passes
			callers = []callSite{entered[n-1].site}
			entered = entered[:n-1]
		} else {
			entered = nil
		}
		for _, c := range callers {
			cfn := r.fn(c.ref)
			cin := &cfn.Blocks[c.b].Instrs[c.i]
			off := 0
			if cin.Callee.Kind == ir.CalleeValue {
				off = 1
			}
			k := in.Index + off
			if k >= len(cin.Args) {
				r.notePartial(ir.ValueWhyArgs)
				continue
			}
			cf := r.form(cfn)
			if cf == nil {
				r.notePartial(ir.ValueWhyNoForm)
				continue
			}
			r.funcsOf(cfn, cf.Operand(c.b, c.i, k), home, out, seen, depth+1, via, entered)
		}
	}
}

// funcsOfCell follows a load of a variable that the closure f took from the function that made it and that is held in a
// cell (cellValues): the values that the cell may hold where the closure was made.
func (r *resolver) funcsOfCell(f *ir.Func, form *irssa.Form, load, addr irssa.Ref, home *ir.Func, out map[ir.FuncID]*found, seen map[funcsKey]bool, depth, via int) {
	if isAlloc(f, form, addr) {
		// the cell is the variable of this function (a call of the function that it holds, in the function that made the
		// closures that share it): what was stored to it before the load
		values, ok := r.cellValues(f, form, addr, load.Block, load.Index, false)
		if !ok {
			r.notePartial(ir.ValueWhyUntraced)
		}
		for _, v := range values {
			r.funcsOf(f, v, home, out, seen, depth, via, nil)
		}
		return
	}
	for n := 0; n < 8; n++ {
		k, in, from := r.classify(f, form, addr)
		if k == refFrom && len(from) == 1 {
			addr = from[0]
			continue
		}
		if k != refCaptured {
			r.notePartial(ir.ValueWhyUntraced)
			return
		}
		c := in.Index - declared(f)
		for _, m := range r.makersOf(f.ID) {
			mfn := r.fn(m.ref)
			min := &mfn.Blocks[m.b].Instrs[m.i]
			if len(min.Args) != len(f.Params)-declared(f) {
				r.notePartial(ir.ValueWhyArgs)
				continue
			}
			mf := r.form(mfn)
			if mf == nil {
				r.notePartial(ir.ValueWhyNoForm)
				continue
			}
			values, ok := r.cellValues(mfn, mf, mf.Operand(m.b, m.i, c), m.b, m.i, true)
			if !ok {
				r.notePartial(ir.ValueWhyUntraced)
			}
			for _, v := range values {
				r.funcsOf(mfn, v, home, out, seen, depth+1, via, nil)
			}
		}
		return
	}
	r.notePartial(ir.ValueWhyUntraced)
}

// funcsOfCall follows the result of the call in (made in f) into the functions it calls, to what they return. The
// function that the call reaches is known (a static call, or the candidates of a dynamic one), so what the walk finds
// is what that call returns, and a parameter that it reaches is what this call passes. A call of a function value has no
// callee that is known here, and what it returns is not followed.
func (r *resolver) funcsOfCall(f *ir.Func, at irssa.Ref, in *ir.Instr, home *ir.Func, out map[ir.FuncID]*found, seen map[funcsKey]bool, depth, via int, entered []enteredCall) {
	var ids []ir.FuncID
	switch in.Callee.Kind {
	case ir.CalleeStatic:
		if in.Callee.Func != "" {
			ids = []ir.FuncID{in.Callee.Func}
		}
	case ir.CalleeDynamic:
		ids = in.Callee.Candidates
	}
	if len(ids) == 0 {
		r.notePartial(ir.ValueWhyUntraced)
		return
	}
	fref, ok := r.src.Lookup(f.ID)
	if !ok {
		r.notePartial(ir.ValueWhyUntraced)
		return
	}
	site := callSite{ref: fref, b: at.Block, i: at.Index}
	for _, id := range ids {
		g, _ := ir.Get(r.src, id)
		if g == nil {
			r.notePartial(ir.ValueWhyUntraced)
			continue
		}
		gform := r.form(g)
		if gform == nil {
			r.notePartial(ir.ValueWhyNoForm)
			continue
		}
		next := append(append([]enteredCall(nil), entered...), enteredCall{callee: id, site: site})
		for bi := range g.Blocks {
			t := g.Blocks[bi].Term
			if t.Kind != ir.TermReturn || len(t.Values) == 0 {
				continue
			}
			r.funcsOf(g, gform.Operand(bi, len(g.Blocks[bi].Instrs), 0), home, out, seen, depth+1, via, next)
		}
	}
}

// paramThroughFields is onlyParam for a value that may also be read from a field, an element or a cell of what a
// parameter holds (a function kept in an object, a list or a map that was passed): the parameter is the one that holds
// it. -1 when there is not one such parameter.
func (r *resolver) paramThroughFields(fn *ir.Func, form *irssa.Form, root irssa.Ref) int {
	w := &fieldWalk{r: r, fn: fn, form: form, param: -1, ok: true, seen: map[irssa.Ref]bool{}}
	w.walk(root)
	if !w.ok {
		return -1
	}
	return w.param
}

// fieldWalk is the walk of paramThroughFields. (A method, not a closure that calls itself: the analysis of rivus by
// itself counts a closure that is called through a variable it captured as a capture it did not follow, TestDogfood.)
type fieldWalk struct {
	r     *resolver
	fn    *ir.Func
	form  *irssa.Form
	param int
	ok    bool
	seen  map[irssa.Ref]bool
}

func (w *fieldWalk) walk(ref irssa.Ref) {
	if w.seen[ref] || !w.ok {
		return
	}
	w.seen[ref] = true
	if ref.Kind == irssa.RefInstr {
		if in := &w.fn.Blocks[ref.Block].Instrs[ref.Index]; (in.Op == ir.OpFieldLoad || in.Op == ir.OpIndexLoad || in.Op == ir.OpLoad) && len(in.Args) > 0 {
			w.walk(w.form.Operand(ref.Block, ref.Index, 0))
			return
		}
	}
	k, in, from := w.r.classify(w.fn, w.form, ref)
	switch k {
	case refParam:
		if w.param >= 0 && w.param != in.Index {
			w.ok = false
		}
		w.param = in.Index
	case refFrom:
		for _, a := range from {
			w.walk(a)
		}
	default:
		w.ok = false
	}
}
