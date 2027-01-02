package taint

import (
	"go/constant"
	"go/token"
	"slices"
	"sort"
	"strconv"
	"strings"

	"github.com/yagihash/rivus/internal/constcmp"
	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/sg"
)

// maxGuards bounds the guards of one flow. Beyond it the flow loses the conditions of its branches (capGuards),
// which says "under any of them": more than the truth, never less.
const maxGuards = 4

// capGuards is the guards of one flow, made of the lists: all of them, or, when there are more than maxGuards (or over
// says that what one of the lists was cut from had more), the ones of calls through an interface or a function value
// only. Those are what a caller leaves candidates out by (feasible): without them every candidate of the call is
// connected to the flow. A branch guard left out only widens the flow, so the second result says that guards were left out.
//
// There are at most maxGuards of those too: first the ones that a caller of the function can still decide (no Call), in
// the order of the keys.
//
// The guards of a field or of a bound value (dispatchSpec.spare) take only the room that the others leave, so none of the others is pushed out
// by them, and their loss is not told: without one a candidate stays connected. The lists are not written to.
func capGuards(over bool, lists ...[]Guard) ([]Guard, bool) {
	if !over {
		all := unionGuards(lists...)
		if len(all) <= maxGuards {
			return all, false
		}
		lists = [][]Guard{all}
	}
	var open, given, fieldOpen, fieldGiven, branches []Guard
	for _, l := range lists {
		for _, g := range l {
			switch {
			case g.disp == nil:
				branches = append(branches, g)
			case g.disp.spare() && g.Call == nil:
				fieldOpen = append(fieldOpen, g)
			case g.disp.spare():
				fieldGiven = append(fieldGiven, g)
			case g.Call == nil:
				open = append(open, g)
			default:
				given = append(given, g)
			}
		}
	}
	open, given = unionGuards(open), unionGuards(given)
	kept := append(slices.Clip(open), given...)
	// all but the field guards fit: none was too many
	if !over && len(kept)+len(unionGuards(branches)) <= maxGuards {
		kept = append(kept, unionGuards(branches)...)
	} else {
		over, kept = true, kept[:min(len(kept), maxGuards)]
	}
	for _, g := range append(unionGuards(fieldOpen), unionGuards(fieldGiven)...) {
		if len(kept) < maxGuards {
			kept = append(kept, g)
		}
	}
	return unionGuards(kept), over
}

// Guard is a branch condition that decides whether a flow happens, and that
// depends on a parameter of the function: the caller controls it. rivus does
// not evaluate it. It writes down which flow goes with which outcome.
type Guard struct {
	// Func is the function the condition is in.
	Func string
	// Params are the parameters the condition depends on.
	Params []int
	// Cond is the condition as written in the source.
	Cond string
	// Polarity is the branch taken: true for the "then" side.
	Polarity bool
	// Call is set for a guard seen from a caller: the call that gives the
	// parameters their values.
	Call *GuardCall

	// disp is set for a guard that is not a branch: the call goes through an
	// interface, and the flow is real only if the value of the parameter has
	// the type whose method it goes through (see dispatchSpec).
	disp *dispatchSpec

	fn    *sg.Func
	pos   ir.Pos    // where the condition is
	block int       // the block holding the branch
	cond  *sg.Value // the condition itself, to evaluate it for constants
	k     string    // the key, computed once
}

// dispatchSpec says which implementation of an interface method a flow went
// through: the one whose receiver has the type recv, among the implementations
// of the call, whose receivers are all.
type dispatchSpec struct {
	recv string
	all  []string
	// field is set beside recv when the receiver is read from a field of the parameter, not the parameter itself: recv is
	// then the type that the field holds (fieldguards.go).
	field string
	// captured is set when the receiver is the value that the method value bound (boundguards.go): the parameter of the
	// guard is that captured value. boundBy and bound are set instead once the guard is lifted onto a parameter that holds
	// the method value: the function of the wrapper, and the index of the value it bound.
	captured bool
	boundBy  string
	bound    int
	// heirs are the classes that declare no such method and run the one of recv (ir.Callee.Inherit); all has them too.
	heirs []string
	// fnID is set instead of recv for a call of a function value: the flow went
	// through the function with this ID.
	fnID string
	// env is set instead of fnID when the function is held by a field of the environment of the closure that is called, not
	// given as a parameter: it is the name of the field, and ids are the functions that the flow went through (one of them, when
	// flows that went through each were joined: orGuards). The caller of the closure says which functions the environment held
	// (ir.Callee.EnvGiven).
	env string
	ids []string
}

// sameBase reports whether two types are one type, a pointer to it or not: the
// method of a value type is in the method set of the pointer to it.
func sameBase(a, b string) bool {
	return baseType(a) == baseType(b)
}

// baseType is the type without the pointer or the reference to it (`*T` of Go, `&T` and
// `&mut T` of Rust).
func baseType(t string) string {
	t = strings.TrimPrefix(t, "*")
	t = strings.TrimPrefix(t, "&mut ")
	return strings.TrimPrefix(t, "&")
}

// excludes reports whether a value of the concrete type c cannot take this
// way. It does only when c is, by its type, another of the implementations the
// call has: a type that is none of them (a method promoted from an embedded
// field, say) leaves the question open.
func (d *dispatchSpec) excludes(c string) bool {
	if c == "" || sameBase(d.recv, c) || slices.ContainsFunc(d.heirs, func(h string) bool { return sameBase(h, c) }) {
		return false
	}
	for _, r := range d.all {
		if sameBase(r, c) {
			return true
		}
	}
	return stdLeafType(c)
}

// stdLeafType: the type is one of the standard library that writes by itself and holds no writer (a `Vec<u8>`, a `File`):
// the implementations of the program are of other types. A type that may delegate to what it holds (`Box<W>`, `Rc`, `Arc`,
// `RefCell`, `Mutex`, `BufWriter`, ...: the type arguments are not in the type) is not excluded, nor is one that is not
// listed: when in doubt the flow stays.
func stdLeafType(t string) bool {
	if !isStdType(t) {
		return false
	}
	name := baseType(withoutGenerics(t))
	name = name[strings.LastIndex(name, "::")+2:]
	switch name {
	case "Vec", "String", "VecDeque", "File", "Stdout", "Stderr", "StdoutLock", "StderrLock", "Sink", "Cursor", "TcpStream", "ChildStdin":
		return true
	}
	return false
}

// GuardCall is the call site that instantiates the parameters of a guard.
type GuardCall struct {
	Caller  string
	Snippet string // the call as written
	Args    []GuardArg

	fn    *sg.Func
	instr *sg.Instr
	pos   ir.Pos
}

// GuardArg is the argument passed for a parameter the guard depends on.
type GuardArg struct {
	Param int
	// ArgIndex is the position of the argument in the call as written
	// (the receiver is not counted; -1 for the receiver).
	ArgIndex int

	value *sg.Value
}

// key identifies the condition (without the branch taken).
func (g Guard) condKey() string {
	return g.Func + "|" + strconv.Itoa(g.block) + "|" + posKey(g.pos)
}

func (g Guard) key() string {
	if g.k != "" {
		return g.k
	}
	return g.computeKey()
}

func (g Guard) computeKey() string {
	k := g.condKey() + "|" + strconv.FormatBool(g.Polarity)
	if g.disp != nil {
		if g.disp.captured || g.disp.boundBy != "" {
			k += "|bound|" + strconv.FormatBool(g.disp.captured) + g.disp.boundBy + "|" + strconv.Itoa(g.disp.bound)
		}
		k += "|dispatch|" + g.disp.field + "|" + g.disp.recv + strings.Join(g.disp.heirs, ",") + g.disp.fnID + g.disp.env + strings.Join(g.disp.ids, ",")
		for _, p := range g.Params { // the guards that liftDispatch makes differ only in the parameter
			k += "|" + strconv.Itoa(p)
		}
	}
	if g.Call != nil {
		k += "|" + posKey(g.Call.pos)
	}
	return k
}

func guardsKey(gs []Guard) string {
	if len(gs) == 0 {
		return ""
	}
	keys := make([]string, len(gs))
	for i, g := range gs {
		keys[i] = g.key()
	}
	sort.Strings(keys)
	return strings.Join(keys, ";")
}

func sameGuards(a, b []Guard) bool {
	if len(a) != len(b) {
		return false
	}
	if len(a) == 0 || &a[0] == &b[0] {
		return true
	}
	for _, x := range a {
		found := false
		for _, y := range b {
			if x.key() == y.key() {
				found = true
				break
			}
		}
		if !found {
			return false
		}
	}
	return true
}

// unionGuards merges guard lists without duplicates, in a stable order.
func unionGuards(lists ...[]Guard) []Guard {
	// Most flows have no guard at all, and most of the rest have one list.
	nonEmpty := 0
	var only []Guard
	for _, l := range lists {
		if len(l) > 0 {
			nonEmpty++
			only = l
		}
	}
	switch nonEmpty {
	case 0:
		return nil
	case 1:
		if len(only) == 1 {
			return only
		}
	}
	total := 0
	for _, l := range lists {
		total += len(l)
	}
	out := make([]Guard, 0, total)
	seen := make(map[string]bool, total)
	for _, l := range lists {
		for _, g := range l {
			if !seen[g.key()] {
				seen[g.key()] = true
				out = append(out, g)
			}
		}
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].key() < out[j].key() })
	if cap(out) > len(out)+len(out)/2 {
		out = append(make([]Guard, 0, len(out)), out...) // the result is kept: no room to spare
	}
	return out
}

// condParams returns the parameters (and free variables) the value is
// computed from, within the function. The recursion stays inside the
// function: it follows operands only.
func (s *state) condParams(v *sg.Value) []int {
	set := map[int]bool{}
	seen := map[*sg.Value]bool{}
	var walk func(v *sg.Value, depth int)
	walk = func(v *sg.Value, depth int) {
		if v == nil || seen[v] || depth > 10 {
			return
		}
		seen[v] = true
		switch v.Kind {
		case sg.KParam, sg.KFreeVar:
			if i, ok := s.paramRoot[own(v)]; ok {
				set[i] = true
			}
			return
		case sg.KConst, sg.KGlobal, sg.KFunc, sg.KUndef:
			return
		}
		if v.Instr == nil {
			return
		}
		for _, op := range v.Instr.Args {
			walk(op, depth+1)
		}
	}
	walk(v, 0)
	out := make([]int, 0, len(set))
	for i := range set {
		out = append(out, i)
	}
	sort.Ints(out)
	return out
}

// branchGuard builds the guard of the branch that ends block d, for the
// side taken (true: the "then" successor). The result is empty when the
// condition does not depend on a parameter.
func (s *state) branchGuard(d *sg.Block, side bool) (Guard, bool) {
	if len(d.Instrs) == 0 {
		return Guard{}, false
	}
	ifi := d.Instrs[len(d.Instrs)-1]
	if ifi.Op != sg.OpBranch || len(d.Succs) != 2 {
		return Guard{}, false
	}
	if s.condCache == nil {
		s.condCache = map[*sg.Block]*condBase{}
	}
	base, cached := s.condCache[d]
	if !cached {
		params := s.condParams(ifi.Args[0])
		var deadOnly verdict
		if len(params) == 0 {
			params, deadOnly = s.decidedParams(ifi.Args[0])
		}
		if len(params) == 0 {
			s.condCache[d] = nil
		} else {
			g := &Guard{Func: s.eng.funcID(s.fn), Params: params, fn: s.fn, block: d.Index, cond: ifi.Args[0]}
			g.pos, g.Cond = s.condSource(d)
			// the key of each side is built once, with the condition (it was built at every use)
			cb := &condBase{g: g, decided: deadOnly}
			for i, pol := range [2]bool{false, true} {
				x := *g
				x.Polarity = pol
				cb.k[i] = x.computeKey()
			}
			s.condCache[d] = cb
		}
		base = s.condCache[d]
	}
	if base == nil || (base.decided == verdictTrue && side) || (base.decided == verdictFalse && !side) {
		return Guard{}, false
	}
	g := *base.g
	g.Polarity = side
	if side {
		g.k = base.k[1]
	} else {
		g.k = base.k[0]
	}
	return g, true
}

// condBase is the guard of a branch, with the key of each of its two sides.
type condBase struct {
	g *Guard
	k [2]string // the key of the false side, of the true side
	// decided is set for a condition that depends on a parameter only through the variable the parameter is kept in, and
	// that the constants of the fields decide: the guard is made for the side that is never taken only.
	decided verdict
}

// decidedParams are the parameters that a condition reads through the variable a parameter is kept in (Go keeps a struct
// that it reads by field so), when the constants of the fields decide the condition: the caller drops the flows of the side
// that is not taken. Other conditions read so have no guard.
func (s *state) decidedParams(v *sg.Value) ([]int, verdict) {
	d := s.eng.fieldConsts().condVerdict(v, nil)
	if d == verdictUnknown {
		return nil, d
	}
	for n := 0; v.Instr != nil && len(v.Instr.Args) > 0 && n < 8; n++ {
		v = v.Instr.Args[0]
	}
	if v.Instr == nil || v.Instr.Op != ir.OpAlloc {
		return nil, d
	}
	var out []int
	for _, b := range s.fn.Blocks {
		for _, in := range b.Instrs {
			if in.Op == ir.OpStore && len(in.Args) == 2 && in.Args[0] == v && in.Args[1].Kind == sg.KParam {
				if i, ok := s.paramRoot[own(in.Args[1])]; ok {
					out = append(out, i)
				}
			}
		}
	}
	return out, d
}

// condSource finds the source text of the condition of the branch ending d,
// from a position inside one of its successors.
func (s *state) condSource(d *sg.Block) (ir.Pos, string) {
	for _, succ := range d.Succs {
		for _, in := range succ.Instrs {
			if p := in.Pos; !p.IsZero() {
				if txt := s.eng.texts.Cond(p); txt != "" {
					return p, txt
				}
			}
		}
	}
	return ir.Pos{}, ""
}

// blockGuards are the parameter dependent conditions every execution of the
// block has passed: those of the branches whose side leads only to it.
func (s *state) blockGuards(b *sg.Block) []Guard {
	if len(s.guardBranches()) == 0 {
		return nil
	}
	if s.blockGuardCache == nil {
		s.blockGuardCache = map[*sg.Block][]Guard{}
	}
	if gs, ok := s.blockGuardCache[b]; ok {
		return gs
	}
	// The branches whose side dominates b are on the chain of immediate dominators of b: walk it once, instead
	// of asking every branch whether its sides dominate b (that is quadratic in the blocks of a large function).
	var hits []guardSide
	for x := b; x != nil; x = x.Idom {
		hits = append(hits, s.guardSidesAt()[x]...)
	}
	// In the order of the branches, then of the sides, as the loop over the branches gave them.
	sort.Slice(hits, func(i, j int) bool {
		if hits[i].branch != hits[j].branch {
			return hits[i].branch < hits[j].branch
		}
		return hits[i].side < hits[j].side
	})
	var out []Guard
	for _, h := range hits {
		if g, ok := s.branchGuard(s.guardBranches()[h.branch], h.side == 0); ok {
			out = append(out, g)
		}
	}
	s.blockGuardCache[b] = out
	return out
}

// guardSide is one side of a branch on a parameter that can be entered from the branch alone: the blocks it
// dominates are passed only through the branch's condition being true or false.
type guardSide struct {
	branch int // the index in guardBranches
	side   int // 0: Succs[0] (the true side), 1: Succs[1]
}

// guardSidesAt maps the first block of such a side to the side.
func (s *state) guardSidesAt() map[*sg.Block][]guardSide {
	if s.guardSides != nil {
		return s.guardSides
	}
	m := map[*sg.Block][]guardSide{}
	for i, d := range s.guardBranches() {
		if len(d.Succs) != 2 || d.Succs[0] == d.Succs[1] {
			continue
		}
		for side, succ := range d.Succs {
			if len(succ.Preds) == 1 {
				m[succ] = append(m[succ], guardSide{i, side})
			}
		}
	}
	s.guardSides = m
	return m
}

// guardBranches lists the blocks that end in a branch on a parameter. Most
// blocks do not, and the guards of every block are looked for among them.
func (s *state) guardBranches() []*sg.Block {
	if s.branches != nil {
		return *s.branches
	}
	var out []*sg.Block
	for _, d := range s.fn.Blocks {
		if len(d.Succs) != 2 || d.Succs[0] == d.Succs[1] {
			continue
		}
		if _, ok := s.branchGuard(d, true); ok {
			out = append(out, d)
		}
	}
	s.branches = &out
	return out
}

// edgeGuards are the guards of the control flow edge from pred to b: those of
// pred and the branch that leads from pred to b, if there is one.
func (s *state) edgeGuards(pred, b *sg.Block) []Guard {
	if len(s.guardBranches()) == 0 {
		return nil // no condition of the function depends on a parameter
	}
	k := [2]*sg.Block{pred, b}
	if gs, ok := s.edgeGuardCache[k]; ok {
		return gs
	}
	if s.edgeGuardCache == nil {
		s.edgeGuardCache = map[[2]*sg.Block][]Guard{}
	}
	gs := s.computeEdgeGuards(pred, b)
	s.edgeGuardCache[k] = gs
	return gs
}

func (s *state) computeEdgeGuards(pred, b *sg.Block) []Guard {
	out := append([]Guard(nil), s.blockGuards(pred)...)
	if len(pred.Succs) == 2 && pred.Succs[0] != pred.Succs[1] {
		for side, succ := range pred.Succs {
			if succ == b {
				if g, ok := s.branchGuard(pred, side == 0); ok {
					out = append(out, g)
				}
			}
		}
	}
	return unionGuards(out)
}

// guardsOfChain collects the guards recorded along the reasons that led to
// the element in the cell. More than maxGuards of them is too many to be
// told apart: some are left out (capGuards), and the caller is told.
func (s *state) guardsOfChain(l Loc, e Elem) ([]Guard, bool) {
	if !s.guarded {
		return nil, false // no chain has a guard (guardsOfChainFrom): the memo need not be looked in
	}
	key := ref{l, e}
	if m, ok := s.guardMemo[key]; ok && m.epoch == s.guardEpoch {
		return m.gs, m.overflow
	}
	gs, over := s.guardsOfChainUncached(l, e)
	if s.whyOf(key) != nil {
		if s.guardMemo == nil {
			s.guardMemo = map[ref]guardAnswer{}
		}
		s.guardMemo[key] = guardAnswer{s.guardEpoch, gs, over}
	}
	return gs, over
}

func (s *state) guardsOfChainUncached(l Loc, e Elem) (gs []Guard, overflow bool) {
	return s.guardsOfChainFrom(s.whyOf(ref{l, e}), ref{l, e})
}

// guardsOfChainFrom is guardsOfChain for the reason w, which is that of the
// element at start (or of one that is about to be put there).
func (s *state) guardsOfChainFrom(w *why, start ref) (gs []Guard, overflow bool) {
	if !s.guarded {
		// no hop of this analysis has guards (and an unguarded one only stops the walk): the chain has none to collect
		return nil, false
	}
	gs, overflow = s.walkChain(w, &start, nil)
	return gs, overflow
}

// walkChain walks the chain of reasons from w. The places that end the walk when it comes to them again are start (if not
// nil) and the ones the walk passed. When visited is not nil, the places the walk passed (not start) are copied to it:
// the list stays in the walk's own array, which does not leave the stack, unless a caller asks to keep it.
func (s *state) walkChain(w *why, start *ref, visited *[]ref) (gs []Guard, overflow bool) {
	// the chain is at most maxPathSteps long: a list is cheaper than a map to look in, and costs no allocation
	var seenBuf [16]ref
	seen := seenBuf[:0]
	if start != nil {
		seen = append(seen, *start)
	}
	skip := len(seen)
	if visited != nil {
		defer func() { *visited = slices.Clone(seen[skip:]) }()
	}
	var lists [][]Guard
	for i := 0; i < maxPathSteps; i++ {
		if w == nil {
			break
		}
		if w.unguarded() {
			// The guards of the hops before this one (further from the element) do not describe it: it came here by
			// other ways too. The guards that were collected so far (nearer to the element) are of the hops that it
			// must go through, and they hold.
			break
		}
		if len(w.guards()) > 0 {
			lists = append(lists, w.guards())
		}
		if len(w.calleeGuards()) > 0 {
			lists = append(lists, s.instantiate(w.call(), w.calleeGuards()))
		}
		if w.from == nil {
			break
		}
		cur := *w.from
		if slices.Contains(seen, cur) {
			break
		}
		seen = append(seen, cur)
		w = s.whyOf(cur)
	}
	return capGuards(false, lists...)
}

// chainAnswer is the walk of the chain of one reason, kept for the next question about the same reason: a summary that
// is applied to hundreds of cells puts one reason in all of them, and each of them asks for the guards of its chain.
type chainAnswer struct {
	w        *why
	epoch    int // guardEpoch and adds when the walk was made: the chain it read is the one that is there now
	adds     int
	gs       []Guard
	overflow bool
	visited  []ref // the places the walk passed (not the one it started from)
}

// guardsOfChainShared is guardsOfChainFrom with the walk of w shared between the places it is asked for, in the memo c of
// the caller (one that adds the same reason to hundreds of cells). The walk does not depend on where the element is put,
// except that it ends at that place if the chain comes back to it: a place that the walk passed is left to
// guardsOfChainFrom. The memo is the caller's and not a field of state: a field that every add writes makes the summary of
// add, and so of everything that adds, much larger when rivus analyses itself.
func (s *state) guardsOfChainShared(c *chainAnswer, w *why, start ref) ([]Guard, bool) {
	if c == nil {
		return s.guardsOfChainFrom(w, start)
	}
	if !s.guarded || w == nil {
		return nil, false
	}
	if c.w != w || c.epoch != s.guardEpoch || c.adds != s.adds {
		var visited []ref
		gs, over := s.walkChain(w, nil, &visited)
		*c = chainAnswer{w: w, epoch: s.guardEpoch, adds: s.adds, gs: gs, overflow: over, visited: visited}
	}
	if slices.Contains(c.visited, start) {
		return s.guardsOfChainFrom(w, start)
	}
	return c.gs, c.overflow
}

// callInfo is what a call site contributes to the guards that come from the
// callee: the parameters get its arguments.
type callInfo struct {
	fn       *sg.Func
	instr    *sg.Instr
	pos      ir.Pos
	argv     []*sg.Value
	hasRecv  bool
	anyConst bool // some argument is a constant: the guards may be decided
	anyTyped bool // the type that some argument was made with is known: so may the dispatch guards
	assumed  bool // the call is the assumed_call of a closure made here (callCtx.made): its parameters are not given anything
	written  bool // argv are the operands of the call as written (callCtx.written)
	consts   *fieldConsts
	built    *builtTypes
	fields   *fieldAnswers
}

// callKey is one callee of one call instruction.
type callKey struct {
	in     *sg.Instr
	callee *sg.Func
}

// callInfoOf is the callInfo of the call of callee at cc. A call that is applied again only because what a function that is
// not read had grew (state.hadOnly) gets the one made before, for the same callee and arguments: the hops of two
// applications are compared by the pointer (state.go), and a new one would make the same flow look as if it came through
// another call, which loses its conditions.
func (s *state) callInfoOf(cc *callCtx, callee *sg.Func, argv []*sg.Value) *callInfo {
	k := callKey{cc.in, callee}
	i := slices.IndexFunc(s.callInfos[k], func(ci *callInfo) bool {
		return ci.hasRecv == (cc.recv != nil) && ci.assumed == cc.made && ci.written == cc.written && slices.EqualFunc(ci.argv, argv, sameArg)
	})
	if i >= 0 && s.hadOnly {
		return s.callInfos[k][i]
	}
	ci := s.newCallInfo(cc, argv)
	switch {
	case i >= 0:
		s.callInfos[k][i] = ci
	case s.callInfos == nil:
		s.callInfos = map[callKey][]*callInfo{k: {ci}}
	default:
		s.callInfos[k] = append(s.callInfos[k], ci)
	}
	return ci
}

// sameArg says whether two applications of a call give a parameter the same value. What a call leaves out is filled in
// with a new undefined value each time.
func sameArg(a, b *sg.Value) bool {
	return a == b || a.Kind == sg.KUndef && b.Kind == sg.KUndef
}

func (s *state) newCallInfo(cc *callCtx, argv []*sg.Value) *callInfo {
	ci := &callInfo{fn: s.fn, instr: cc.in, pos: cc.in.Pos, argv: argv, hasRecv: cc.recv != nil, consts: s.eng.fieldConsts(), built: s.eng.builtTypes(), fields: s.eng.fieldAnswers(), assumed: cc.made, written: cc.written}
	for _, a := range argv {
		if a.Kind == sg.KConst && a.Const != nil {
			ci.anyConst = true
		}
		if ci.built.of(a) != "" {
			ci.anyTyped = true
		}
	}
	return ci
}

// feasible reports whether the flow can happen through this call: it cannot
// when every parameter a guard depends on is given a constant that makes the
// condition take the other side.
func (ci *callInfo) feasible(gs []Guard) bool {
	// a condition that the constants of the fields decide, whatever the call passes
	for _, g := range gs {
		if g.cond != nil && ci.consts.never(g, ci.argv) {
			return false
		}
	}
	if !ci.anyConst && !ci.anyTyped && !hasCallerGuard(gs) {
		return true
	}
	for _, g := range gs {
		if g.Call != nil {
			continue
		}
		if g.disp != nil {
			if len(g.Params) != 1 || g.Params[0] >= len(ci.argv) {
				continue
			}
			if g.disp.boundBy != "" {
				if v, ok := g.disp.boundValue(ci.argv[g.Params[0]]); ok && ci.written && ci.boundExcludes(g.disp, v) {
					return false
				}
				continue
			}
			if g.disp.captured {
				if v := ci.argv[g.Params[0]]; ci.written && ci.boundByCalled(g.fn, v) && ci.boundExcludes(g.disp, v) {
					return false
				}
				continue
			}
			if g.disp.field != "" {
				// (the object, not the receiver, is what is passed: its own type says nothing here)
				if ci.written && ci.heldExcludes(g.disp, ci.argv[g.Params[0]]) {
					return false
				}
				continue
			}
			if g.disp.env != "" {
				// the call that made the environment gave these functions, and the one this flow went through is not one
				if ci.instr.Callee != nil {
					if given, ok := ci.instr.Callee.EnvGiven[g.disp.env]; ok && !anyFunc(given, g.disp.ids) {
						return false
					}
				}
				continue
			}
			if g.disp.fnID != "" {
				if ci.assumed && ci.argv[g.Params[0]].Kind == sg.KUndef {
					// The closure made here is called where it is not seen, with nothing given to its parameters: which
					// function it calls through one of them is told by the calls that pass it (capcells.go), and the
					// candidates of the call graph (every function any caller passes) are not all called from here.
					return false
				}
				// the caller passed a function it made right there, and it is another one
				if cs, ok := sg.ExactClosures(ci.argv[g.Params[0]]); ok {
					// (a closure of Rust that captured values is its environment: the function is the same)
					other := true
					for _, c := range cs {
						other = other && c.ID != g.disp.fnID
					}
					if other {
						return false
					}
				}
			} else if ci.written && g.disp.excludes(ci.built.of(ci.argv[g.Params[0]])) {
				// (the type of a stand-in, callCtx.written, says nothing of the value that a callback gets)
				return false
			}
			continue
		}
		if env, ok := constEnv(g, ci.argv); ok {
			if val, ok := evalCond(g.cond, env); ok && val != g.Polarity {
				return false
			}
		}
	}
	return true
}

// hasCallerGuard reports whether one of the guards can be decided by the caller with no constant and no type of an
// argument: which function a flow went through (a call of a function value), or what a field of an argument holds.
func hasCallerGuard(gs []Guard) bool {
	for _, g := range gs {
		if g.disp != nil && (g.disp.fnID != "" || g.disp.env != "" || g.disp.spare()) {
			return true
		}
	}
	return false
}

// instantiate puts the call around the guards that come from the callee. It
// is done when the guards are read, not when the summary is applied: most of
// the elements applied are never asked about their guards.
func (s *state) instantiate(ci *callInfo, gs []Guard) []Guard {
	if len(gs) == 0 {
		return nil
	}
	out := make([]Guard, len(gs))
	var call *GuardCall
	var callKey string // "|" and the position of the call: the end of the key of every guard given the call
	for i, g := range gs {
		if lifted, ok := s.liftDispatch(ci, g); ok {
			out[i] = lifted
			continue
		}
		if g.Call == nil {
			if call == nil {
				call = &GuardCall{Caller: s.eng.funcID(ci.fn), fn: ci.fn, instr: ci.instr, pos: ci.pos}
				callKey = "|" + posKey(ci.pos)
			}
			c := *call
			for _, p := range g.Params {
				if p < len(ci.argv) {
					idx := p
					if ci.hasRecv {
						idx = p - 1
					}
					c.Args = append(c.Args, GuardArg{Param: p, ArgIndex: idx, value: ci.argv[p]})
				}
			}
			// the key of a guard with no call, and then the position of the call (computeKey says the same)
			g.k = g.key() + callKey
			g.Call = &c
		}
		out[i] = g
	}
	return out
}

// constEnv maps the parameters of the guard to the constants the call passes,
// when all of them are constants.
func constEnv(g Guard, argv []*sg.Value) (map[int]constant.Value, bool) {
	env := map[int]constant.Value{}
	for _, p := range g.Params {
		if p >= len(argv) {
			return nil, false
		}
		a := argv[p]
		if a.Kind != sg.KConst || a.Const == nil {
			return nil, false
		}
		cv := constValue(a.Const)
		if cv == nil {
			return nil, false
		}
		env[p] = cv
	}
	return env, true
}

// constValue turns a literal of the IR into a constant to evaluate with. A
// literal that is not an integer, a string or a boolean is not evaluated.
func constValue(c *ir.Const) constant.Value {
	switch c.Kind {
	case ir.ConstBool:
		return constant.MakeBool(c.Value == "true")
	case ir.ConstString:
		return constant.MakeString(c.Value)
	case ir.ConstInt:
		v := constant.MakeFromLiteral(c.Value, token.INT, 0)
		if v.Kind() == constant.Unknown {
			return nil
		}
		return v
	}
	return nil
}

// evalCond evaluates a condition made of parameters, constants, negation and
// comparisons. It reports false for anything else: then nothing is decided.
func evalCond(v *sg.Value, env map[int]constant.Value) (bool, bool) {
	val, ok := evalValue(v, env, 0)
	if !ok || val.Kind() != constant.Bool {
		return false, false
	}
	return constant.BoolVal(val), true
}

func evalValue(v *sg.Value, env map[int]constant.Value, depth int) (constant.Value, bool) {
	if depth > 8 {
		return nil, false
	}
	switch v.Kind {
	case sg.KConst:
		if v.Const == nil {
			return nil, false
		}
		if cv := constValue(v.Const); cv != nil {
			return cv, true
		}
		return nil, false
	case sg.KParam:
		for i, c := range env {
			if v.Func != nil && i < len(v.Func.Params) && v.Func.Params[i] == v {
				return c, true
			}
		}
		return nil, false
	case sg.KResult:
	default:
		return nil, false
	}
	in := v.Instr
	if in == nil || in.IR == nil {
		return nil, false
	}
	switch in.Op {
	case ir.OpConvert:
		// A conversion may change the value (int8(n), string(r)): it is
		// passed through only when the type does not change.
		if in.IR.Operator == "convert" && len(in.Args) == 1 && in.Args[0].Type != "" && in.Args[0].Type == v.Type {
			return evalValue(in.Args[0], env, depth+1)
		}
	case ir.OpUnop:
		if in.IR.Operator == "!" {
			if b, ok := evalValue(in.Args[0], env, depth+1); ok && b.Kind() == constant.Bool {
				return constant.MakeBool(!constant.BoolVal(b)), true
			}
		}
	case ir.OpBinop:
		if op, ok := constcmp.Operators[in.IR.Operator]; ok {
			l, ok1 := evalValue(in.Args[0], env, depth+1)
			r, ok2 := evalValue(in.Args[1], env, depth+1)
			if ok1 && ok2 {
				lang := ir.LangGo
				if in.Block != nil && in.Block.Func != nil {
					lang = ir.LangOf(ir.FuncID(in.Block.Func.ID))
				}
				if res, ok := constcmp.Fold(lang, l, op, r); ok {
					return constant.MakeBool(res), true
				}
			}
		}
	}
	return nil, false
}

func anyFunc(given []ir.FuncID, ids []string) bool {
	for _, f := range given {
		for _, id := range ids {
			if string(f) == id {
				return true
			}
		}
	}
	return false
}

// orGuards are the guards of an element that is seen under a and under b: the same, or (when each is the one guard that says
// which function the environment of a closure held, for the same call) that guard for either function. Other guards cannot be
// told as one condition: nothing is, and the caller drops them.
func orGuards(a, b []Guard) ([]Guard, bool) {
	if sameGuards(a, b) {
		return a, true
	}
	if len(a) != 1 || len(b) != 1 {
		return nil, false
	}
	x, y := a[0], b[0]
	if x.disp == nil || y.disp == nil || x.disp.env == "" || x.disp.env != y.disp.env || x.Call != nil || y.Call != nil ||
		x.condKey() != y.condKey() || len(x.Params) != 1 || len(y.Params) != 1 || x.Params[0] != y.Params[0] {
		return nil, false
	}
	have := map[string]bool{}
	var ids []string
	for _, id := range append(append([]string(nil), x.disp.ids...), y.disp.ids...) {
		if !have[id] {
			have[id] = true
			ids = append(ids, id)
		}
	}
	sort.Strings(ids)
	m := x
	m.disp = &dispatchSpec{env: x.disp.env, ids: ids}
	m.Cond = "the function held in the environment of this closure as " + x.disp.env + " is one of " + strings.Join(ids, ", ")
	m.k = m.computeKey()
	return []Guard{m}, true
}

// orHop is the guards of a hop that the same element came to under the guards of another hop (the same call, two candidates of
// it): they are told as one when the hops differ in nothing but the function that the environment of a closure held. Hops that
// came from different places differ in the guards of their chains too, which one guard does not tell: those are not joined.
func orHop(old, w *why) ([]Guard, bool) {
	if !sameFrom(old.from, w.from) || old.unguarded() || w.unguarded() || !sameGuards(old.calleeGuards(), w.calleeGuards()) || old.call() != w.call() {
		return nil, false
	}
	og, ng := old.guards(), w.guards()
	if len(og) != 1 || og[0].disp == nil || og[0].disp.env == "" || sameGuards(og, ng) {
		return nil, false
	}
	return orGuards(og, ng)
}
