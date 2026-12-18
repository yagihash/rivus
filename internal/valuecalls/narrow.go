package valuecalls

// The candidates of a call through Fn::call (Rust) are, as the extractor makes them, every closure whose
// arguments have the types the call passes (XTALK). Here they are narrowed to the closures that can be the
// receiver of the call: the functions that flow to it.
//
// The rule is "only when everything was followed" (the narrowing by the origin of the
// receiver). A narrowing can only lose a flow, never invent one, so the walk gives up, and the call keeps every
// candidate it had, at the first thing it cannot follow: an instruction it has no rule for, a field of a
// struct, a result of a call, a global, a trait object; a parameter whose callers are not all known; a
// limit (more than ir.NarrowOriginMost functions, deeper than `maxDepth` calls). What is followed:
//
//   - the alloc of the environment of a closure (the function at the place its type names, ir.ClosureIndex) and
//     a make_closure: the function;
//   - a copy, a convert, a φ: what it is made of;
//   - a cell (an alloc that the function takes the address of: `&f` of a parameter `f`) that is only stored
//     to, loaded from, copied and given as the receiver of a call of a closure: the values that are stored;
//   - a field of the environment of a closure (named for the closure, so that the stores of it are the stores to
//     that name, in any function), when nothing takes its address to write through it;
//   - a parameter of a function whose callers are all known: it is not a closure (std calls those with
//     calls that are not in the code), not a method of a trait or called through one, not used as a value
//     (a pointer to it is a caller that is not a call); and the program does not start anywhere that the
//     callers are not all in what is read (Func.Private, or Func.Entry in the program and no
//     Func.ExternalEntry in it: the closed world).

import (
	"sort"
	"strings"

	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/irssa"
)

// whyNot is why a call kept its candidates.
const (
	notOpen    = "open_callers"
	notUnknown = "unknown_origin"
	notLimit   = "limit"
)

func isFnCall(c *ir.Callee) bool {
	if c == nil || c.Kind != ir.CalleeDynamic {
		return false
	}
	switch c.Symbol {
	case "std::ops::Fn::call", "std::ops::FnMut::call_mut", "std::ops::FnOnce::call_once":
		return true
	}
	return false
}

type narrowing struct {
	site  callSite // the call that is narrowed (the function is read again to write to it)
	keep  []ir.FuncID
	basis string
	from  string
	param map[ir.FuncID]int
	// same: every candidate flows to the receiver, so nothing is left out (the parameters are still told)
	same bool
}

type narrower struct {
	r      *resolver
	idx    *ir.ClosureIndex
	closed bool
	// linked: the crates that the program (what starts at its entry) reaches. The closed world is these crates: a
	// crate of the workspace that the program does not reach (a library that is published, beside a tool that is not
	// linked to it) is called from outside, whatever the program that is read starts with.
	linked map[string]bool
	// valueRef: the functions that a make_closure names (used as a value: a call of them is not a caller we see).
	valueRef map[ir.FuncID]bool
	// inCands: the functions that a dynamic call that is not a call of a closure may reach.
	inCands map[ir.FuncID]bool
	fields  map[string]*fieldInfo
	typed   map[typedField]*fieldInfo
	lists   map[typedField]*listFieldInfo
	indexed bool
	cells   map[cellKey]*cellInfo
	stats   ir.NarrowStats
	// arity: how many closures take each number of parameters (boxedfn.go)
	arity map[int]int
	// envs: for a closure that a function returned, the fields of its environment through which candidates were added to a
	// call in it, and where each gets its value (envfield.go)
	envs map[ir.FuncID]map[string]envSource
	// staticFnCall: aliasUses takes a call that the extractor made static (the closure that a generic function returned is
	// named) for a call of a closure too (envfield.go)
	staticFnCall bool
	// boxedMade: for each function that is made as a value, the calls through a box that are all it is used by (boxedcallers.go)
	boxedMade map[ir.FuncID]*boxedUse
}

type fieldInfo struct {
	stores []stored
	// addrs are the places that take the address of the field (`&mut self.f`): whether one of them writes is worked out
	// when the field is asked for (a form is made for each), not for every field of the program
	addrs   []stored
	mutated bool
	// deep: an address of something inside the field is taken (`&mut self.f.g`), which the stores and the addresses do not say
	deep bool
}

type stored struct {
	ref  ir.Ref
	b, i int
}

type cellKey struct {
	fn  *ir.Func
	ref irssa.Ref
}

// maxCells is how many cells the table of what is stored to them holds (it keeps the functions that have them).
const maxCells = 1 << 14

type cellInfo struct {
	values []irssa.Ref
	ok     bool
}

// crateOf is the crate of a function of Rust ("krate::path::f", "<krate::T as krate::Tr>::m").
func crateOf(id string) string {
	s := strings.TrimLeft(id, "<&*(")
	if i := strings.Index(s, "::"); i > 0 {
		return s[:i]
	}
	return ""
}

// linkedCrates are the crates of the functions that the entries of the program reach: by calls (static, the
// candidates of dynamic calls and of function values) and by closures that are made.
func linkedCrates(src ir.Source) map[string]bool {
	idx := ir.NewClosureIndexOf(src)
	seen := map[ir.FuncID]bool{}
	var work []ir.FuncID
	visit := func(id ir.FuncID) {
		if id != "" && !seen[id] {
			if _, ok := src.Lookup(id); !ok {
				return
			}
			seen[id] = true
			work = append(work, id)
		}
	}
	ir.Walk(src, func(_ ir.Ref, f *ir.Func) {
		if f.Entry && !f.Init {
			visit(f.ID)
		}
	})
	for len(work) > 0 {
		f, _ := ir.Get(src, work[len(work)-1])
		work = work[:len(work)-1]
		for bi := range f.Blocks {
			for ii := range f.Blocks[bi].Instrs {
				in := &f.Blocks[bi].Instrs[ii]
				if in.Op == ir.OpMakeClosure {
					visit(in.Func)
				}
				if in.Op == ir.OpAlloc && ir.IsEnvType(string(in.Type)) {
					if id := idx.FuncOf(string(in.Type), in.Func); id != "" {
						visit(id)
					}
				}
				if in.Op != ir.OpCall || in.Callee == nil {
					continue
				}
				visit(in.Callee.Func)
				if isFnCall(in.Callee) {
					// every closure of the program that takes such arguments: the closures that are made are followed
					// at the make_closure, and a library's closure is not the program's for having the same types
					continue
				}
				for _, c := range in.Callee.Candidates {
					visit(c)
				}
				for _, c := range in.Callee.ValueCands {
					visit(c.ID)
				}
			}
		}
	}
	out := map[string]bool{}
	for id := range seen {
		out[crateOf(string(id))] = true
	}
	return out
}

// narrowCalls narrows the candidates of the calls of closures of the program. The callers index of the resolver
// is the one of the candidates as the extractor made them: every decision is taken on it, and applied after.
func narrowCalls(r *resolver) {
	prog := r.prog
	any := false
	for i, n := 0, r.src.Len(); i < n; i++ {
		if h := r.src.Head(i); !h.Gone && ir.IsClosureID(string(h.ID)) {
			any = true
			break
		}
	}
	if !any {
		return
	}
	n := &narrower{r: r, idx: ir.NewClosureIndexOf(r.src), valueRef: map[ir.FuncID]bool{}, inCands: map[ir.FuncID]bool{},
		fields: map[string]*fieldInfo{}, cells: map[cellKey]*cellInfo{}}
	// the closed world: the program starts somewhere (main), nothing in it is called from outside by its symbol, and the
	// extractor says it marks what is (without that, "no mark" says nothing)
	entry, external := false, false
	ir.Walk(r.src, func(_ ir.Ref, f *ir.Func) {
		external = external || f.ExternalEntry
		entry = entry || (f.Entry && !f.Init)
	})
	n.closed = entry && !external && prog.CallerMarks
	if n.closed {
		n.linked = linkedCrates(r.src)
	}
	var calls, fnCalls, boxed, recvBox []*callSite
	ir.Walk(r.src, func(ref ir.Ref, f *ir.Func) {
		for bi := range f.Blocks {
			for ii := range f.Blocks[bi].Instrs {
				in := &f.Blocks[bi].Instrs[ii]
				switch {
				case in.Op == ir.OpMakeClosure:
					n.valueRef[in.Func] = true
				case in.Op == ir.OpCall && in.Callee != nil && in.Callee.Kind == ir.CalleeDynamic && !isFnCall(in.Callee):
					for _, c := range in.Callee.Candidates {
						n.inCands[c] = true
					}
				}
				if in.Op == ir.OpCall && isFnCall(in.Callee) && len(in.Args) > 0 {
					fnCalls = append(fnCalls, &callSite{ref, bi, ii})
					// a generic box (`(self.f)()` with `f: Box<dyn Fn() -> T>`, or `FnMut` through `&mut self`) is not resolved to a box call by the
					// extractor, but its receiver is still the address of the box, not of the closure's environment
					if a := int(in.Args[0]); a >= 0 && a < len(f.Locals) && isBoxRefType(string(f.Locals[a].Type)) && !in.Callee.RecvBox {
						recvBox = append(recvBox, &callSite{ref, bi, ii})
					}
					if len(in.Callee.Candidates) > 1 {
						calls = append(calls, &callSite{ref, bi, ii})
					}
				}
				if in.Op == ir.OpCall && isBoxedFnCall(in.Callee) && len(in.Args) > 0 {
					boxed = append(boxed, &callSite{ref, bi, ii})
				}
			}
		}
	})
	for _, c := range recvBox {
		// written on the function as it is read again: the one that Walk hands out may be a copy that is not kept
		fn := r.fn(c.ref)
		fn.Blocks[c.b].Instrs[c.i].Callee.RecvBox = true
		ir.Update(r.src, c.ref, fn, c.b, c.i)
	}
	var done []narrowing
	for _, c := range calls {
		in := &r.fn(c.ref).Blocks[c.b].Instrs[c.i]
		if nr, why := n.decide(c, in); why != "" {
			switch why {
			case notOpen:
				n.stats.OpenCallers++
			case notLimit:
				n.stats.Limit++
			default:
				n.stats.UnknownOrigin++
			}
		} else if nr != nil {
			done = append(done, *nr)
		}
	}
	for _, d := range done {
		fn := r.fn(d.site.ref)
		in := &fn.Blocks[d.site.b].Instrs[d.site.i]
		if d.same {
			in.Callee.CandParam = d.param
		} else {
			n.stats.Narrowed++
			n.stats.CandidatesOld += len(in.Callee.Candidates)
			n.stats.CandidatesNew += len(d.keep)
			in.Callee.NarrowedFrom = len(in.Callee.Candidates)
			in.Callee.NarrowBasis = d.basis
			in.Callee.NarrowFrom = d.from
			in.Callee.CandParam = d.param
			in.Callee.Candidates = d.keep
		}
		ir.Update(r.src, d.site.ref, fn, d.site.b, d.site.i)
	}
	// the narrowing above needs all the callers; the closures that were given to a function of another crate need only those that are read
	n.extendCalls(fnCalls)
	n.fillEnvGiven()
	n.resolveBoxedCalls(boxed)
	prog.Narrowing = &n.stats
}

type trace struct {
	n     *narrower
	found map[ir.FuncID]bool
	// home is the function that holds the call; cur is the parameter of it that the walk is going through
	// (-1 when it is not); via is, for each function found, that parameter if every way to it goes through
	// the same one, else -1: the callers that pass the parameter know which function they gave.
	home  *ir.Func
	cur   int
	via   map[ir.FuncID]int
	fail  string
	basis string
	named []string
	seen  map[narrowSeen]bool
	// seenElems: the lists that the walk has been to (boxedelems.go)
	seenElems map[narrowSeen]bool
	// proj is the field of the elements that the walk of a list wants: a list of pairs is read through the field of the pair
	// that the loop takes out (`for (name, h) in self.hs.iter_mut()`), so the values are those stored to that field of
	// every pair that was pushed. Empty: the elements themselves.
	proj string
	// lenient: a function whose callers are not all known is walked through the callers that are read. What is found is then a
	// part of what can flow here (the callers that are not read may pass others), which is enough to name the closures that
	// were given, and not to narrow the candidates.
	lenient bool
}

// narrowSeen is a value that the walk has been to, and the parameter of the home function it went through: the
// same value reached through another parameter tells the callers another thing (via), so it is walked again.
type narrowSeen struct {
	seenKey
	cur int
}

// found records that the value may be the function id, through the parameter the walk is in.
func (t *trace) add(id ir.FuncID) {
	t.found[id] = true
	if p, ok := t.via[id]; !ok {
		t.via[id] = t.cur
	} else if p != t.cur {
		t.via[id] = -1
	}
}

func (t *trace) stop(why string) {
	if t.fail == "" {
		t.fail = why
	}
}

func (n *narrower) decide(c *callSite, in *ir.Instr) (*narrowing, string) {
	cfn := n.r.fn(c.ref)
	form := n.r.form(cfn)
	if form == nil {
		return nil, notUnknown
	}
	t := &trace{n: n, found: map[ir.FuncID]bool{}, seen: map[narrowSeen]bool{}, home: cfn, cur: -1, via: map[ir.FuncID]int{}}
	t.origins(cfn, form.Operand(c.b, c.i, 0), 0)
	if t.fail != "" {
		return nil, t.fail
	}
	if len(t.found) > ir.NarrowOriginMost {
		return nil, notLimit
	}
	// a function item (not a closure) is not among the candidates of Fn::call: when the walk finds one that the
	// candidates do not list, the list is not the complete one, and what was left out cannot be told from what was
	// not there: nothing is narrowed
	listed := make(map[ir.FuncID]bool, len(in.Callee.Candidates))
	for _, id := range in.Callee.Candidates {
		listed[id] = true
	}
	for id := range t.found {
		if !listed[id] && !ir.IsClosureID(string(id)) {
			return nil, notUnknown
		}
	}
	var keep []ir.FuncID
	for _, id := range in.Callee.Candidates {
		if t.found[id] {
			keep = append(keep, id)
		}
	}
	if len(keep) == 0 {
		// what flows here is not among the candidates the extractor found (a type it could not tell): not a reason to
		// call nothing
		return nil, notUnknown
	}
	sort.Slice(keep, func(i, j int) bool { return keep[i] < keep[j] })
	from := "the closure is made in the function"
	if len(t.named) > 0 {
		sort.Strings(t.named)
		from = "the function given as " + strings.Join(dedup(t.named), ", ") + ", from the callers that pass it"
	}
	var param map[ir.FuncID]int
	for _, id := range keep {
		if p, ok := t.via[id]; ok && p >= 0 {
			if param == nil {
				param = map[ir.FuncID]int{}
			}
			param[id] = p
		}
	}
	return &narrowing{site: *c, keep: keep, basis: t.basis, from: from, param: param, same: len(keep) == len(in.Callee.Candidates)}, ""
}

// extendCalls adds to the candidates of a call of a closure the closures of another crate that were given to the function that
// holds it (`zoo_dep::wrap_fn(|s| s)`, whose `f(s)` is in the crate of `wrap_fn`, and so is the call). The extractor lists the
// closures of the crate that it reads, one crate at a time, so the closure of the project is not among them and the call has no
// way to reach it. The closures that the callers that are read pass there are the ones that can be the callee: only these are added
// (a type that matches would add the closures of the project that were never given to the function).
//
// Nothing is added when the walk cannot follow the receiver to the end, or when more than ir.NarrowOriginMost closures reach it: a
// closure that is not named is not guessed at. A closure of the crate of the call is not added either: the extractor lists those (the
// ones it left out are the ones whose types it could not tell, which stay out as they did).
func (n *narrower) extendCalls(calls []*callSite) {
	for _, c := range calls {
		fn := n.r.fn(c.ref)
		in := &fn.Blocks[c.b].Instrs[c.i]
		add, via, env := n.givenFromOtherCrates(c, in)
		if len(add) == 0 {
			continue
		}
		if env.field != "" {
			in.Callee.Candidates = nil
		}
		in.Callee.Candidates = append(in.Callee.Candidates, add...)
		sort.Slice(in.Callee.Candidates, func(i, j int) bool { return in.Callee.Candidates[i] < in.Callee.Candidates[j] })
		for id, p := range via {
			if in.Callee.CandParam == nil {
				in.Callee.CandParam = map[ir.FuncID]int{}
			}
			in.Callee.CandParam[id] = p
		}
		if env.field != "" {
			in.Callee.CandEnv = map[ir.FuncID]string{}
			for _, id := range add {
				in.Callee.CandEnv[id] = env.field
			}
			if n.envs == nil {
				n.envs = map[ir.FuncID]map[string]envSource{}
			}
			if n.envs[fn.ID] == nil {
				n.envs[fn.ID] = map[string]envSource{}
			}
			n.envs[fn.ID][env.field] = env.src
		}
		ir.Update(n.r.src, c.ref, fn, c.b, c.i)
	}
}

// envOf is the field of the environment of the closure that holds a call, that the candidates added to it came through.
type envOf struct {
	field string
	src   envSource
}

// givenFromOtherCrates are the closures that the callers that are read pass to the receiver of the call, that its candidates do not
// list and that are of another crate than the function that holds it, with the parameter of the home function that each is given as
// (when every way to it goes through one).
//
// A call in a closure that a function returned (`wrap_fn`'s `f(s)`) gets them too when its receiver is a field of the environment of
// the closure that only that function stores to, from a parameter of it (envfield.go): each is then told by the field it came
// through (the third result), and the caller of the closure says which of them its environment held.
func (n *narrower) givenFromOtherCrates(c *callSite, in *ir.Instr) ([]ir.FuncID, map[ir.FuncID]int, envOf) {
	cfn := n.r.fn(c.ref)
	form := n.r.form(cfn)
	if form == nil {
		return nil, nil, envOf{}
	}
	var env envOf
	if ir.IsClosureID(string(cfn.ID)) {
		// the call is in a closure: the function that returned it made many of them, one function for all, and what each was given
		// is not told apart unless the caller does it
		field, ok := receiverEnvField(cfn, form, c.b, c.i)
		if !ok {
			return nil, nil, envOf{}
		}
		src, ok := n.envSourceOf(field)
		if !ok {
			return nil, nil, envOf{}
		}
		env = envOf{field, src}
	}
	t := &trace{n: n, found: map[ir.FuncID]bool{}, seen: map[narrowSeen]bool{}, home: cfn, cur: -1, via: map[ir.FuncID]int{}, lenient: true}
	t.origins(cfn, form.Operand(c.b, c.i, 0), 0)
	if t.fail != "" || len(t.found) > ir.NarrowOriginMost {
		return nil, nil, envOf{}
	}
	if env.field != "" {
		// the closures that were given are the candidates, and only they: the extractor's list is every closure that has the types
		// (the closure itself, among them), and which of them the environment holds is what the caller says. The walk is lenient
		// (the callers that are read), so a closure that only a caller that is not read gives is left out: the function is
		// reached from the program only through the callers that are read, and what they do not give is not in this program
		var all []ir.FuncID
		for id := range t.found {
			if _, ok := n.r.src.Lookup(id); !ok || !ir.IsClosureID(string(id)) {
				return nil, nil, envOf{}
			}
			all = append(all, id)
		}
		return all, nil, env
	}
	listed := make(map[ir.FuncID]bool, len(in.Callee.Candidates))
	for _, id := range in.Callee.Candidates {
		listed[id] = true
	}
	home := crateOf(string(cfn.ID))
	var add []ir.FuncID
	via := map[ir.FuncID]int{}
	for id := range t.found {
		if listed[id] || !ir.IsClosureID(string(id)) || crateOf(string(id)) == home {
			continue
		}
		if _, ok := n.r.src.Lookup(id); !ok {
			continue
		}
		add = append(add, id)
		if p, ok := t.via[id]; ok && p >= 0 {
			via[id] = p
		}
	}
	return add, via, env
}

func dedup(s []string) []string {
	var out []string
	for i, x := range s {
		if i == 0 || x != s[i-1] {
			out = append(out, x)
		}
	}
	return out
}

// origins collects the functions that the value at ref may be.
func (t *trace) origins(f *ir.Func, ref irssa.Ref, depth int) {
	if t.fail != "" {
		return
	}
	if depth > maxDepth {
		t.stop(notLimit)
		return
	}
	key := narrowSeen{seenKey{f, ref}, t.cur}
	if t.seen[key] {
		return
	}
	t.seen[key] = true
	form := t.n.r.form(f)
	if form == nil {
		t.stop(notUnknown)
		return
	}
	switch ref.Kind {
	case irssa.RefPhi:
		found := false
		for _, ph := range form.Phis[ref.Block] {
			if ph.Var == ref.Var {
				found = true
				for _, a := range ph.Args {
					t.origins(f, a, depth)
				}
			}
		}
		if !found {
			t.stop(notUnknown)
		}
		return
	case irssa.RefInstr:
	default:
		t.stop(notUnknown)
		return
	}
	in := &f.Blocks[ref.Block].Instrs[ref.Index]
	switch in.Op {
	case ir.OpMakeClosure:
		t.add(in.Func)
	case ir.OpAlloc:
		if ir.IsEnvType(string(in.Type)) {
			id := t.n.idx.FuncOf(string(in.Type), in.Func)
			if id == "" {
				t.stop(notUnknown)
				return
			}
			t.add(id)
			return
		}
		t.cell(f, form, ref, depth)
	case ir.OpParam:
		if in.Index < declared(f) {
			t.param(f, in.Index, depth)
		} else {
			t.stop(notUnknown)
		}
	case ir.OpCopy:
		if in.View || len(in.Args) != 1 {
			t.stop(notUnknown)
			return
		}
		t.origins(f, form.Operand(ref.Block, ref.Index, 0), depth)
	case ir.OpConvert:
		if len(in.Args) != 1 {
			t.stop(notUnknown)
			return
		}
		t.origins(f, form.Operand(ref.Block, ref.Index, 0), depth)
	case ir.OpLoad:
		// the content of what it points to: the pointer and the closure are not told apart (a pointer to a closure
		// has the closure's functions)
		t.origins(f, form.Operand(ref.Block, ref.Index, 0), depth)
	case ir.OpFieldLoad:
		// the item that a loop over a list gives (`for f in self.fs.iter_mut()`): an element of the list
		if in.Field == someField && len(in.Args) == 1 {
			if call, ok := t.n.r.callOf(f, form, form.Operand(ref.Block, ref.Index, 0), nextSymbol); ok {
				t.elemsOf(f, form, form.Operand(call.Block, call.Index, 0), depth)
				return
			}
		}
		if t.itemField(f, form, form.Operand(ref.Block, ref.Index, 0), in.Field, depth) {
			return
		}
		if t.localField(f, form, form.Operand(ref.Block, ref.Index, 0), in.Field, depth) {
			return
		}
		t.field(f, form, in.Field, form.Operand(ref.Block, ref.Index, 0), depth)
	case ir.OpAddrOf:
		// the address of a field of the environment of a closure (a call through `&self` of a closure kept in one)
		if len(in.Path) == 1 && in.Path[0].Kind == ir.StepField && in.Global == "" && len(in.Args) == 1 {
			if t.itemField(f, form, form.Operand(ref.Block, ref.Index, 0), in.Path[0].Field, depth) {
				return
			}
			t.field(f, form, in.Path[0].Field, form.Operand(ref.Block, ref.Index, 0), depth)
			return
		}
		t.stop(notUnknown)
	case ir.OpCall:
		// the copy of a closure is the closure
		if in.Callee != nil && in.Callee.Kind == ir.CalleeStatic && strings.HasPrefix(string(in.Callee.Func), "<{closure@") &&
			strings.HasSuffix(string(in.Callee.Func), " as std::clone::Clone>::clone") && len(in.Args) == 1 {
			t.origins(f, form.Operand(ref.Block, ref.Index, 0), depth)
			return
		}
		// the copy of a function that a generic helper takes (`f.clone()` with `F: Fn + Clone`): the extractor cannot name
		// the impl of a type parameter, so it is a dynamic call whose candidates say nothing. What a `Clone` of a callable
		// gives is what it was given (a closure, a function, a pointer to one)
		if isDynamicClone(in) {
			t.origins(f, form.Operand(ref.Block, ref.Index, 0), depth)
			return
		}
		// an element of a list by its index (`self.fs[0]`)
		if isIndexCall(in) {
			t.elemsOf(f, form, form.Operand(ref.Block, ref.Index, 0), depth)
			return
		}
		// a box (or a reference count) of a function is the function: `Box::new(|v| ..)` kept as a `Box<dyn FnMut>`
		if isWrapNew(in) || isWrapPass(in) {
			t.origins(f, form.Operand(ref.Block, ref.Index, 0), depth)
			return
		}
		// what a function that a box holds returns (`m(h)` with `m: Box<dyn Fn(Handler) -> Handler>`)
		if isBoxedFnCall(in.Callee) {
			t.boxedResult(f, form, ref, in, depth)
			return
		}
		// what a function of the program returns (`count(guard(500, Box::new(click)))`: the closure that `guard` makes)
		if callee := t.n.bodyOf(in); callee != nil {
			t.returned(callee, depth+1)
			return
		}
		t.stop(notUnknown)
	default:
		t.stop(notUnknown)
	}
}

// isWrapNew: `Box::new(x)`, `Rc::new(x)`, `Arc::new(x)`: the value is made of its argument and nothing else.
func isWrapNew(in *ir.Instr) bool {
	if in.Op != ir.OpCall || in.Callee == nil || in.Callee.Kind != ir.CalleeStatic || len(in.Args) != 1 {
		return false
	}
	switch in.Callee.Symbol {
	case "std::boxed::Box::new", "std::rc::Rc::new", "std::sync::Arc::new":
		return true
	}
	return false
}

// isBoxedFnCall is a call of a function that a `Box<dyn FnMut(..)>`, `&dyn Fn(..)` and the like hold (`(self.f)(x)`): the
// extractor names the impl of the box, which has no body, so the call is a static one to a function nobody has written.
// The candidates of such a call are what flows to the receiver (resolveBoxedCalls).
func isBoxedFnCall(c *ir.Callee) bool {
	if c == nil || c.Kind != ir.CalleeStatic {
		return false
	}
	switch c.Symbol {
	case "std::ops::Fn::call", "std::ops::FnMut::call_mut", "std::ops::FnOnce::call_once":
		return strings.Contains(string(c.Func), " as std::ops::Fn")
	}
	return false
}

// isWrapPass: `rc.clone()` of an `Rc`/`Arc` and `*b` (`Deref::deref`) of a `Box`/`Rc`/`Arc`: the value is what the wrapper holds, the
// pointee that isWrapNew put in it. The call is read as the argument, as a load of a pointer is (the pointer and what it points to are
// not told apart here).
func isWrapPass(in *ir.Instr) bool {
	if in.Op != ir.OpCall || in.Callee == nil || in.Callee.Kind != ir.CalleeStatic || len(in.Args) != 1 {
		return false
	}
	fn := string(in.Callee.Func)
	switch in.Callee.Symbol {
	case "std::clone::Clone::clone":
		return strings.HasSuffix(fn, " as std::clone::Clone>::clone") &&
			(strings.HasPrefix(fn, "<std::rc::Rc<") || strings.HasPrefix(fn, "<std::sync::Arc<"))
	case "std::ops::Deref::deref":
		return strings.HasSuffix(fn, " as std::ops::Deref>::deref") &&
			(strings.HasPrefix(fn, "<std::rc::Rc<") || strings.HasPrefix(fn, "<std::sync::Arc<") || strings.HasPrefix(fn, "<std::boxed::Box<"))
	}
	return false
}

func isDynamicClone(in *ir.Instr) bool {
	return in.Op == ir.OpCall && in.Callee != nil && in.Callee.Kind == ir.CalleeDynamic && in.Callee.Symbol == "std::clone::Clone::clone" && len(in.Args) == 1
}

// isCloneOfCallable: a clone that the walk follows (origins): it reads what its argument points to, and gives it back.
func isCloneOfCallable(in *ir.Instr) bool {
	if isDynamicClone(in) {
		return true
	}
	return in.Op == ir.OpCall && in.Callee != nil && in.Callee.Kind == ir.CalleeStatic && strings.HasPrefix(string(in.Callee.Func), "<{closure@") &&
		strings.HasSuffix(string(in.Callee.Func), " as std::clone::Clone>::clone") && len(in.Args) == 1
}

func isClosureField(f string) bool { return strings.Contains(f, "{closure#") }

// field follows a field of the environment of a closure: what is stored to the field of that name.
//
// A field of a struct of the program (`self.f` of a `Box<dyn FnMut>`) is the same: the stores to the field of that name of
// the type of the object (those whose object has a type that is not told are the field's too), and only when the program is
// closed: a struct that code outside what is read makes has a store that is not here.
func (t *trace) field(f *ir.Func, form *irssa.Form, name string, obj irssa.Ref, depth int) {
	typ := ""
	if !isClosureField(name) {
		if !t.n.closed {
			t.stop(notUnknown)
			return
		}
		typ = objType(f, form, obj)
	}
	fi := t.n.fieldInfo(name, typ)
	if fi.mutated || len(fi.stores) == 0 {
		t.stop(notUnknown)
		return
	}
	for _, s := range fi.stores {
		sfn := t.n.r.fn(s.ref)
		form := t.n.r.form(sfn)
		if form == nil {
			t.stop(notUnknown)
			return
		}
		t.origins(sfn, form.Operand(s.b, s.i, 1), depth) // a field of an environment is not a call up: the depth counts the callers that are followed
		if t.fail != "" {
			return
		}
	}
}

// fieldInfo lists, for a field (of the environment of a closure, or of a struct of the program of the type typ), the stores
// to it, and whether an address of it is used to write (the field is then not only what the stores say). typ is empty for a
// field of an environment (its name is its own) and for an object whose type is not known (every field of the name).
func (n *narrower) fieldInfo(name, typ string) *fieldInfo {
	n.indexFields()
	raw := n.fields[name]
	if raw == nil {
		return &fieldInfo{}
	}
	key := typedField{name, typ}
	if fi := n.typed[key]; fi != nil {
		return fi
	}
	fi := &fieldInfo{mutated: raw.deep, deep: raw.deep, addrs: nil}
	if n.typed == nil {
		n.typed = map[typedField]*fieldInfo{}
	}
	n.typed[key] = fi
	same := func(a stored, arg int) bool {
		if typ == "" {
			return true
		}
		f := n.r.fn(a.ref)
		form := n.r.form(f)
		if form == nil {
			return true
		}
		t := objType(f, form, form.Operand(a.b, a.i, arg))
		return t == "" || t == typ
	}
	for _, st := range raw.stores {
		if same(st, 0) {
			fi.stores = append(fi.stores, st)
		}
	}
	for _, a := range raw.addrs {
		if fi.deep {
			break
		}
		if !same(a, 0) {
			continue
		}
		fi.addrs = append(fi.addrs, a)
		f := n.r.fn(a.ref)
		form := n.r.form(f)
		if form == nil {
			fi.mutated = true
			break
		}
		in := &f.Blocks[a.b].Instrs[a.i]
		ref := irssa.Ref{Kind: irssa.RefInstr, Block: a.b, Index: a.i, Dst: 0}
		if _, _, ok := n.aliasUses(f, form, ref, false); !ok && !sharedPointer(f, in) {
			fi.mutated = true
		}
	}
	return fi
}

type typedField struct{ name, typ string }

// objType is the type of the object that a field is read from or written to, when the function says it: the type of the
// variable (a reference is the type it refers to), or of the alloc that it is a copy of. Empty when it is not told.
func objType(f *ir.Func, form *irssa.Form, ref irssa.Ref) string {
	for n := 0; n < 8; n++ {
		if ref.Kind != irssa.RefInstr {
			return ""
		}
		in := &f.Blocks[ref.Block].Instrs[ref.Index]
		if in.Op == ir.OpAlloc {
			return string(in.Type)
		}
		if ref.Dst < len(in.Dsts) {
			if id := in.Dsts[ref.Dst]; int(id) < len(f.Locals) {
				if t := strings.TrimPrefix(strings.TrimPrefix(string(f.Locals[id].Type), "&"), "mut "); t != "" {
					return t
				}
			}
		}
		if (in.Op == ir.OpCopy || in.Op == ir.OpConvert) && len(in.Args) == 1 {
			ref = form.Operand(ref.Block, ref.Index, 0)
			continue
		}
		return ""
	}
	return ""
}

func (n *narrower) fieldOf(name string) *fieldInfo {
	fi := n.fields[name]
	if fi == nil {
		fi = &fieldInfo{}
		n.fields[name] = fi
	}
	return fi
}

func (n *narrower) indexFields() {
	if n.indexed {
		return
	}
	n.indexed = true
	ir.Walk(n.r.src, func(ref ir.Ref, f *ir.Func) {
		for bi := range f.Blocks {
			for ii := range f.Blocks[bi].Instrs {
				in := &f.Blocks[bi].Instrs[ii]
				switch {
				case in.Op == ir.OpFieldStore && in.Field != "":
					fi := n.fieldOf(in.Field)
					fi.stores = append(fi.stores, stored{ref, bi, ii})
				case in.Op == ir.OpAddrOf && len(in.Path) >= 1 && in.Path[len(in.Path)-1].Kind == ir.StepField && in.Path[len(in.Path)-1].Field != "":
					fi := n.fieldOf(in.Path[len(in.Path)-1].Field)
					if len(in.Path) != 1 {
						fi.deep = true
						continue
					}
					fi.addrs = append(fi.addrs, stored{ref, bi, ii})
				}
			}
		}
	})
}

// sharedLocal: the local is typed as a shared reference (`&T`, not `&mut T`).
func sharedLocal(f *ir.Func, id ir.LocalID) bool {
	if int(id) < 0 || int(id) >= len(f.Locals) {
		return false
	}
	t := string(f.Locals[id].Type)
	return strings.HasPrefix(t, "&") && !strings.HasPrefix(t, "&mut ")
}

// sharedPointer: the address is a shared reference (`&F`, a copy of the address is typed so): nothing can be written
// through it (a function value has no interior that makes it another function), so where the address goes (stored in
// the environment of a closure, given to a call) is not a way to change the field.
func sharedPointer(f *ir.Func, addr *ir.Instr) bool {
	if len(addr.Dsts) != 1 {
		return false
	}
	cur := addr.Dsts[0]
	if sharedLocal(f, cur) {
		return true
	}
	// the copy of the address (the address is made into a local, and copied to the one that has the type)
	found := false
	for bi := range f.Blocks {
		for ii := range f.Blocks[bi].Instrs {
			in := &f.Blocks[bi].Instrs[ii]
			if in.Op == ir.OpCopy && len(in.Args) == 1 && len(in.Dsts) == 1 && in.Args[0] == cur {
				if in.View || !sharedLocal(f, in.Dsts[0]) {
					return false // a copy that is not a shared reference (a `&mut`, a raw pointer, untyped): it may write
				}
				found = true
			}
		}
	}
	return found
}

// aliasUses looks at what a function does with a pointer: it is copied (the copy is the same pointer), loaded
// from, converted, or the receiver of a call of a closure; it is stored to (the values are returned, when
// stores are allowed); anything else (given to another function, stored as a value, returned, a field of it
// taken, written through) lets it escape, and ok is false.
//
// Passing the address to another function stops here (unknown origin) on purpose, even to one that only reads or
// calls through it: the router shape (`chain(&h)` returning a closure that calls `h`) would then need a deeper walk
// than maxDepth, and that walk cannot tell contexts that differ only in the key or the path of their slots (see maxDepth).
func (n *narrower) aliasUses(f *ir.Func, form *irssa.Form, start irssa.Ref, allowStore bool) (values []irssa.Ref, aliases map[irssa.Ref]bool, ok bool) {
	aliases = map[irssa.Ref]bool{start: true}
	for changed := true; changed; {
		changed = false
		// a φ of which an argument is the pointer is the pointer too (`let p = if c { &mut r1 } else { &mut r2 }; *p = ..`):
		// a store through it is a store to the cell (and, the φ being more than the pointer, to the other cell too)
		for bi := range form.Phis {
			for _, ph := range form.Phis[bi] {
				d := irssa.Ref{Kind: irssa.RefPhi, Block: bi, Var: ph.Var}
				if aliases[d] {
					continue
				}
				for _, a := range ph.Args {
					if aliases[a] {
						aliases[d] = true
						changed = true
						break
					}
				}
			}
		}
		for bi := range f.Blocks {
			b := &f.Blocks[bi]
			for ii := range b.Instrs {
				in := &b.Instrs[ii]
				if form.IsPromotedAccess(*in) {
					continue
				}
				for k := range in.Args {
					if !aliases[form.Operand(bi, ii, k)] {
						continue
					}
					switch in.Op {
					case ir.OpLoad:
						// reads it
					case ir.OpStore:
						if k != 0 || !allowStore {
							return nil, nil, false
						}
					case ir.OpCopy, ir.OpConvert:
						if (in.Op == ir.OpCopy && in.View) || len(in.Args) != 1 {
							return nil, nil, false
						}
						d := irssa.Ref{Kind: irssa.RefInstr, Block: bi, Index: ii, Dst: 0}
						if !aliases[d] {
							aliases[d] = true
							changed = true
						}
					case ir.OpCall:
						if !(k == 0 && (isFnCall(in.Callee) || (n.staticFnCall && isStaticFnCall(in.Callee)) || isBoxedFnCall(in.Callee) || isCloneOfCallable(in) || isWrapPass(in) || isIterNext(in))) {
							return nil, nil, false
						}
					default:
						return nil, nil, false
					}
				}
			}
			for k := range b.Term.Values {
				if aliases[form.Operand(bi, len(b.Instrs), k)] {
					return nil, nil, false
				}
			}
		}
	}
	if allowStore {
		for bi := range f.Blocks {
			b := &f.Blocks[bi]
			for ii := range b.Instrs {
				in := &b.Instrs[ii]
				if in.Op == ir.OpStore && !form.IsPromotedAccess(*in) && aliases[form.Operand(bi, ii, 0)] {
					values = append(values, form.Operand(bi, ii, 1))
				}
			}
		}
	}
	return values, aliases, true
}

// cell follows a pointer to a variable that the function takes the address of: what is stored to it.
func (t *trace) cell(f *ir.Func, form *irssa.Form, ref irssa.Ref, depth int) {
	key := cellKey{f, ref}
	ci := t.n.cells[key]
	if ci == nil {
		if len(t.n.cells) >= maxCells {
			// what was worked out is worked out again when it is asked for: the table holds the functions it names
			t.n.cells = map[cellKey]*cellInfo{}
		}
		ci = &cellInfo{}
		vals, _, ok := t.n.aliasUses(f, form, ref, true)
		ci.values, ci.ok = vals, ok && len(vals) > 0
		t.n.cells[key] = ci
	}
	if !ci.ok {
		t.stop(notUnknown)
		return
	}
	for _, v := range ci.values {
		t.origins(f, v, depth)
		if t.fail != "" {
			return
		}
	}
}

// param follows a parameter to the arguments of its callers, when the callers are all known.
func (t *trace) param(f *ir.Func, idx, depth int) {
	t.paramWith(f, idx, depth, false)
}

// paramWith is param with what is done to the argument of each caller: the function that the argument is (origins), or, when elems
// is set, the elements of the list that it is (elemsOf). It is a flag, not a function value, so that the analysis of rivus
// itself does not see a function passed inside a recursive group.
func (t *trace) paramWith(f *ir.Func, idx, depth int, elems bool) {
	n := t.n
	var boxed []callSite
	switch {
	case !strings.HasPrefix(string(f.ID), "<") && !n.inCands[f.ID] && !f.ExternalEntry && n.closed && n.linked[crateOf(string(f.ID))] && n.boxedFound(f.ID, &boxed):
		t.basis = ir.BasisClosedWorldEntry
	case ir.IsClosureID(string(f.ID)), strings.HasPrefix(string(f.ID), "<"), n.inCands[f.ID], n.valueRef[f.ID], f.ExternalEntry:
		t.stop(notOpen)
		return
	case f.Private:
	case n.closed && n.linked[crateOf(string(f.ID))]:
		t.basis = ir.BasisClosedWorldEntry
	case t.lenient:
		// the callers that are read, though others may exist (see lenient)
	default:
		t.stop(notOpen)
		return
	}
	cs := n.r.callersOf(f.ID)
	viaBox := map[callSite]bool{}
	for _, c := range boxed {
		viaBox[c] = true
		cs = append(cs, c)
	}
	if len(cs) == 0 {
		t.stop(notUnknown)
		return
	}
	pname := ""
	if idx < len(f.Params) {
		pname = f.Params[idx].Name
	}
	if pname == "" {
		pname = "an argument"
	}
	t.named = append(t.named, pname)
	if depth == 0 && f == t.home {
		old := t.cur
		t.cur = idx
		defer func() { t.cur = old }()
	}
	for _, c := range cs {
		cfn := n.r.fn(c.ref)
		cin := &cfn.Blocks[c.b].Instrs[c.i]
		off := 0
		if cin.Callee.Kind == ir.CalleeValue {
			off = 1
		}
		if viaBox[c] {
			// the box is the receiver: a closure takes it as its environment, a function item does not take it
			off = boxedRecvOf(f.ID)
		}
		k := idx + off
		if k >= len(cin.Args) {
			t.stop(notUnknown)
			return
		}
		cf := n.r.form(cfn)
		if cf == nil {
			t.stop(notUnknown)
			return
		}
		if elems {
			t.elemsOf(cfn, cf, cf.Operand(c.b, c.i, k), depth+1)
		} else {
			t.origins(cfn, cf.Operand(c.b, c.i, k), depth+1)
		}
		if t.fail != "" {
			return
		}
	}
}

// isBoxRefType tells the address of a box (`&Box<dyn Fn>` of `Fn`, `&mut Box<dyn FnMut>` of `FnMut`). A box held by value
// (`FnOnce`) is not one: it is read through the closure's environment as it is.
func isBoxRefType(t string) bool {
	return strings.HasPrefix(t, "&std::boxed::Box") || strings.HasPrefix(t, "&mut std::boxed::Box")
}
