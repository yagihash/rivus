package taint

// The values that a closure captured, carried by the closure value (a flow through a captured value is not lost where the closure is called away from the place that made it).
//
// A closure that is called in another function than the one that made it (returned, passed as an argument, the body of
// a range over a function) is called where the values it captured are not at hand. So that they are, the place that
// makes the closure puts each value it captured in the cell of the closure value, at the step capSeg(<closure>, i): a
// value as it is, a variable that the closure captured by reference (a pointer to the cell of the variable) as what the
// pointer points to, at the step itself (not below a "/*": the step is one step of the path, whatever is captured). The
// steps of the captured values do not count in the depth of a path (-k), up to maxCapSegs of them (pathTruncFree): a closure
// that captures a closure (a helper that wraps the function it is given) is not cut short. The cell of the closure value is carried
// as data is (copies, φ, fields, containers, the results and the arguments of calls), and the summary of a function
// that returns the closure or is given it says what is at these steps.
//
// A closure value that does not leave the function that makes it (sg.Instr.Escapes) and that only calls which bind the
// captured values reach (coveredByCalls) is the exception: its cell is never read, so nothing is copied into it. The copy
// is all the content of every captured value, again for every such closure of the function.
//
// A call of a function value that reaches the closure with no binding of its own (CandidateBindings, the closure called
// where it is made) binds the captured values to these steps of the called value (capBindings): what the closure reads
// of them is read from there, and what it writes to them is written there. The step names the closure, so a value that
// may hold several closures (a container, a φ) binds each to its own values.
//
// A variable captured by reference is the same variable for the closure and for the function that made it: the step
// remembers where the pointer pointed (capAlias, as ptrAlias does for a pointer stored in a cell), so what a callee writes
// there through the closure (the body of a range over a function, which writes the variables of the loop) is written to
// the variable as well (mirror). The cell holds a copy besides, which a closure that leaves the function reads.
//
// What the cells do not tell apart is over-approximated: the closures that one make_closure makes (the turns of a loop)
// share the steps, and a container mixes the closures it holds. The closures of the standard library carry what they
// captured too (an iterator such as maps.Keys is read by another function of the library, where only the cell of the
// value tells the closure what it captured). Those that another dependency makes do not, but for a part of what some of
// them captured (capCarried): the options a Go dependency returns (capreturned.go), and some closures of a Dart package.
// Not where a closure has an environment of its own (Rust, sg.Program.ClosureEnvs).

import (
	"hash/fnv"
	"slices"
	"strconv"
	"strings"

	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/sg"
)

// capSeg is the step, in the cell of a closure value, of the i-th value that the closure fn captured. The name of the
// closure is hashed: a name holds "/", which separates the steps of a path.
func capSeg(fn closureName, i int) string { return capBase(fn) + ":" + strconv.Itoa(i) }

// capBase is the step, beside the ones of the captured values, that holds the closure itself (a funcLabel element): the
// value carries the closure, whether what it captured holds anything or not (a constant), and a call that finds neither
// is unbound (unboundCaptures).
func capBase(fn closureName) string {
	h := fnv.New64a()
	h.Write([]byte(fn))
	return "cap:" + strconv.FormatUint(h.Sum64(), 36)
}

// capBaseOfOrigin is capBase of the closure that a function value names by its ID. capCutMirror asks for it for every
// function value of every cell it looks at, and naming and hashing the closure again each time was a large part of its
// work, so it is made once for each ID. The name depends on the program alone, so the workers share the engine's map:
// two that miss at once store the same string.
func (s *state) capBaseOfOrigin(id string) string {
	if b, ok := s.eng.capBases.Load(id); ok {
		return b.(string)
	}
	b, _ := s.eng.capBases.LoadOrStore(id, capBase(s.closureOfID(id)))
	return b.(string)
}

// capCellsOn says whether every call of a function value in this function reads what the called closure carries: not in a
// dependency, but for the Go standard library and Dart (capReads says which others do, in a Go dependency). A function of a Dart package that calls a callback and returns its result would
// otherwise drop what the callback of the project captured.
func (s *state) capCellsOn() bool {
	return !s.eng.prog.ClosureEnvs(s.fn) && (!s.fn.Dep || isGoStdFunc(s.fn.ID) || ir.LangOf(ir.FuncID(s.fn.ID)) == ir.LangDart)
}

// capMakeOn says whether the closures made in this function carry everything they captured: where capCellsOn does, but
// not in a Dart package (capCarried says what they carry there, and in a Go dependency).
func (s *state) capMakeOn() bool {
	return s.capCellsOn() && (!s.fn.Dep || isGoStdFunc(s.fn.ID))
}

// isGoStdFunc: the ID is of a function of the Go standard library ("maps.Keys$1", "(*net/http.Client).Do": the package path
// has no dot in its first element and no colon). Another Go dependency does not carry all its closures capture: the cells
// of every closure of a large dependency (github.com/goccy/go-json's vm.Run, 3600 roots) made the analysis of the Google
// Cloud clients take much longer than the standard library's iterators needed.
func isGoStdFunc(id string) bool {
	id = strings.TrimLeft(id, "(*")
	// the type arguments of an instance ("maps.Keys[map[example.com/app.Key]int, ...]$1") name packages of the project: only the package path before them says where the function is
	if i := strings.IndexByte(id, '['); i >= 0 {
		id = id[:i]
	}
	first := id
	if i := strings.IndexByte(id, '/'); i >= 0 {
		first = id[:i]
	} else if j := strings.IndexByte(id, '.'); j >= 0 {
		first = id[:j]
	}
	return first != "" && !strings.ContainsAny(first, ".:")
}

// capCarried says whether the closure value made by in, of the closure fn, carries the i-th value it captured: every
// value where capMakeOn does. Carrying every value of every closure of a Dart package did not come to an end (the decoders
// of package:archive: objects that hold closures, captured by closures, in methods that call each other). There, only a
// closure that is nothing but an argument of calls (a function that wraps the one it is given: run(() => f())) carries,
// and only what it captured by value and is a function or a parameter of the function that makes it. A closure that a
// Dart package returns or stores, and what it captured otherwise, are therefore without cells. So is every closure made
// in a function of a recursion (inNamedCycle): a recursion that wraps the function it passes on wraps it once more on
// every turn, and what the cells held of it grew exponentially with the number of functions of the cycle. What a closure
// of a Go dependency carries is decided in capreturned.go.
func (s *state) capCarried(in *sg.Instr, fn *sg.Func, i int) bool {
	if s.capMakeOn() {
		return true
	}
	if s.inGoDep() {
		c := s.eng.returnedCaps().makes[in]
		return c != nil && c[i]
	}
	v, a := fn.FreeVars[i], in.Args[i]
	if !s.capCellsOn() || s.eng.inNamedCycle(s.fn) || v == nil || a == nil || pointerLike(v) {
		return false
	}
	return (v.Class == ir.ClassFunc || a.Kind == sg.KParam && a.Func == s.fn) && s.onlyArgument(in)
}

// onlyArgument reports whether every use of the closure value that in makes, and of its copies and φ, is as an argument
// of a call (not as the value called). It is asked at every visit of the instruction, so the answer is kept.
func (s *state) onlyArgument(in *sg.Instr) bool {
	if r, ok := s.argOnly[in]; ok {
		return r
	}
	use := s.uses()
	r, passed := true, false
	seen := map[*sg.Value]bool{}
	work := []*sg.Value{in.Dsts[0]}
	for len(work) > 0 && r {
		x := work[len(work)-1]
		work = work[:len(work)-1]
		if seen[x] {
			continue
		}
		seen[x] = true
		for _, u := range use[x] {
			switch {
			case u.Op == sg.OpPhi, u.Op == ir.OpCopy && u.IR != nil && !u.IR.View && len(u.Args) == 1:
				work = append(work, u.Dsts...)
			case u.Op == ir.OpCall && u.Callee != nil && (u.Callee.Kind != ir.CalleeValue || u.Args[0] != x):
				passed = true
			default:
				r = false
			}
		}
	}
	r = r && passed
	if s.argOnly == nil {
		s.argOnly = map[*sg.Instr]bool{}
	}
	s.argOnly[in] = r
	return r
}

// capClosure is the closure that the make_closure makes, when it carries a value it captured.
func (s *state) capClosure(in *sg.Instr) *sg.Func {
	if s.eng.prog.ClosureEnvs(s.fn) || len(in.Dsts) == 0 || len(in.Args) == 0 || in.IR == nil || in.IR.Func == "" {
		return nil
	}
	fn := s.eng.prog.ByID[string(in.IR.Func)]
	if fn == nil || len(fn.FreeVars) != len(in.Args) {
		return nil
	}
	for i := range fn.FreeVars {
		if s.capCarried(in, fn, i) {
			return fn
		}
	}
	return nil
}

// capSlot is the cell of the closure value that holds the i-th captured value (what a pointer points to, for a variable
// captured by reference).
func capSlot(l Loc, fn closureName, i int) Loc {
	return Loc{l.Root, pathJoin(l.Path, capSeg(fn, i))}
}

// maxCapSegs is how many steps of captured values a path may have that do not count in its depth (pathTruncFree).
const maxCapSegs = 2

// capAllowance is how many steps of the path are steps of captured values, up to maxCapSegs.
func capAllowance(p string) int {
	n := strings.Count(p, "/cap:")
	return min(n, maxCapSegs)
}

// seedCaptures puts the values that the closure captured in the cell of the closure value.
func (s *state) seedCaptures(in *sg.Instr) {
	fn := s.capClosure(in)
	if fn == nil {
		return
	}
	dst := Loc{own(in.Dsts[0]), ""}
	s.seedFunc(Loc{dst.Root, pathJoin("", capBase(s.nameOfClosure(fn)))}, fn.ID, in.Pos, "closure: what it captured")
	if !in.Escapes && s.coveredByCalls(in, fn) {
		return // the cell is never read
	}
	for i, a := range in.Args {
		if a == nil || !s.capCarried(in, fn, i) {
			continue
		}
		to := []Loc{capSlot(dst, s.nameOfClosure(fn), i)}
		if ir.LangOf(ir.FuncID(s.fn.ID)) != ir.LangGo && s.capturesOnlyFields(in, fn, i) {
			s.copyLocsKeepingShape(s.locs(a), to, "closure capture", in, nil)
		} else {
			s.copyLocs(s.locs(a), to, "closure capture", in)
		}
	}
}

// capAliases adds to capAlias the steps of the closure values that hold a variable captured by reference: the step
// stands for the variable (buildPtrAlias). It is by the step (the closure and the place of the value), not by the cell
// of the closure value: the value is copied (a local function named by a variable, a φ) before it is passed, and what a
// callee writes there is written in the copy.
func (s *state) capAliases(add func(seg string, target Loc)) {
	for _, in := range s.capMakes {
		fn := s.eng.prog.ByID[string(in.IR.Func)]
		for i, a := range in.Args {
			if a == nil || !pointerLike(fn.FreeVars[i]) {
				continue
			}
			seg := capSeg(s.nameOfClosure(fn), i)
			for _, t := range s.locs(a) {
				add(seg, t)
			}
		}
	}
}

// collectCapMakes lists the make_closure of this function that capture a variable by reference (capAliases).
func (s *state) collectCapMakes() {
	s.capMakes = s.capMakes[:0]
	if !s.capMakeOn() { // no other carries a variable captured by reference
		return
	}
	for _, b := range s.fn.Blocks {
		for _, in := range b.Instrs {
			if in.Op != ir.OpMakeClosure {
				continue
			}
			fn := s.capClosure(in)
			if fn == nil {
				continue
			}
			for _, fv := range fn.FreeVars {
				if pointerLike(fv) {
					s.capMakes = append(s.capMakes, in)
					break
				}
			}
		}
	}
}

// capCall is the value that a call of a function value calls, when the closure fn may be bound to what that value
// carries (capBindings): a call of a value (not the place where the closure is made, nor a callback of a row), in
// code whose closures carry what they captured.
// Whether the call binds them is the caller's: not in a recursion of a Dart dependency (cutsCaptures).
func (s *state) capCall(cc *callCtx, fn *sg.Func) *sg.Value {
	ci := cc.in
	if cc.made || cc.rd != nil || len(fn.FreeVars) == 0 || !s.capReads(fn) || ci.Callee == nil ||
		ci.Callee.Kind != ir.CalleeValue || len(ci.Args) == 0 || ci.Args[0] == nil {
		return nil
	}
	if _, ok := s.eng.closureMakers()[fn.ID]; !ok {
		return nil // not a closure that a make_closure of the program makes
	}
	return ci.Args[0]
}

type capKey struct {
	in *sg.Instr
	fn *sg.Func
}

// capturedValue and cellValue name the values that no instruction makes and that are arguments of an applied function
// (notFollowed tells them apart): one that a closure captured, and one that fills a parameter of a callback with a cell.
const (
	capturedValue = "capture"
	cellValue     = "cell"
)

// capBindings are the values that the closure fn captured, as the called value carries them: one value for each,
// whose locations are the steps of the closure in the cells of the called value. They are made once for the call and
// the closure (the memos of the call know them).
func (s *state) capBindings(cc *callCtx, fn *sg.Func, called *sg.Value) []*sg.Value {
	k := capKey{cc.in, fn}
	if b, ok := s.capVals[k]; ok {
		return b
	}
	base := s.locs(called)
	if called.Instr != nil && called.Instr.Op == ir.OpGlobalLoad && called.Instr.IR != nil {
		// The value was read from a package variable: what the closure writes to a variable it captured is written to the
		// package variable's cell as well, so that the summary says it (a caller that holds the variable's alias of the
		// closure, which this function does not, mirrors it: capMirror).
		base = append(base[:len(base):len(base)], s.locs(s.eng.prog.Global(called.Instr.IR.Global))...)
	}
	out := make([]*sg.Value, len(fn.FreeVars))
	for i := range fn.FreeVars {
		ls := make([]Loc, 0, len(base))
		for _, l := range base {
			ls = append(ls, capSlot(l, s.nameOfClosure(fn), i))
		}
		v := &sg.Value{Kind: sg.KResult, Func: s.fn, Name: capturedValue}
		if s.capLocs == nil {
			s.capLocs = map[*sg.Value][]Loc{}
		}
		s.capLocs[v] = ls
		out[i] = v
	}
	if s.capVals == nil {
		s.capVals = map[capKey][]*sg.Value{}
	}
	s.capVals[k] = out
	return out
}

// capUnbound reports whether the called value carries nothing of the closure fn: neither the closure (capBase) nor a
// value it captured is at its steps (the value came from a place that does not carry them: a library, reflection). What
// is found above the steps does not count, except the element of a parameter (a caller passes the closure: it binds it).
func (s *state) capUnbound(cc *callCtx, fn *sg.Func, bs []*sg.Value) bool {
	held := func(l Loc) bool {
		for _, f := range s.collect(l) {
			if f.E.Kind == Param || hasCapSeg(f.Cell.Path) {
				return true
			}
		}
		return false
	}
	for _, l := range s.locs(cc.in.Args[0]) {
		if held(Loc{l.Root, pathJoin(l.Path, capBase(s.nameOfClosure(fn)))}) {
			return false
		}
	}
	for _, b := range bs {
		for _, l := range s.capLocs[b] {
			if held(l) {
				return false
			}
		}
	}
	return true
}

// pendCapUnbound keeps a call that may be unbound: it is said at the end of the analysis of the function (unboundCaptures): a call whose called value held
// nothing of what the closure captured, when the cells are final.
func (s *state) pendCapUnbound(cc *callCtx, fn *sg.Func, bs []*sg.Value) {
	k := capKey{cc.in, fn}
	for _, p := range s.capPending {
		if p.k == k {
			return
		}
	}
	s.capPending = append(s.capPending, capPend{k: k, cc: cc, bs: bs})
}

type capPend struct {
	k  capKey
	cc *callCtx
	bs []*sg.Value
}

// unboundCaptures says capture_unbound for the calls whose called value carries nothing of what the closure captured,
// once the analysis of the function is done (a cell that a later step fills is not unbound).
func (s *state) unboundCaptures() {
	for _, p := range s.capPending {
		if s.capUnbound(p.cc, p.k.fn, p.bs) {
			s.noteUnboundCell(p.cc, p.k.fn)
		}
	}
}

// hasCapSeg reports whether the path goes through a step that holds a captured value (no field of Go or Dart has ":").
func hasCapSeg(p string) bool { return strings.Contains(p, "/cap:") }

// dropCaps leaves out what was found below a step that holds a captured value: a read of the whole value (an operation,
// a sink, a library call that takes the value) does not read what the closure it is captured, only a call of it does.
func dropCaps(fs []found) []found {
	n := 0
	for i := range fs {
		if hasCapSeg(fs[i].Rel) {
			n++
		}
	}
	if n == 0 {
		return fs
	}
	out := make([]found, 0, len(fs)-n)
	for _, f := range fs {
		if !hasCapSeg(f.Rel) {
			out = append(out, f)
		}
	}
	return out
}

// capDsts are the destinations of an element that a summary read below a step that holds a captured value (Rel): it
// goes to the same step below each destination, not to the destination itself (what the closure captured stays with
// the closure).
func capDsts(dsts []Loc, rel string) []Loc {
	out := make([]Loc, len(dsts))
	for i, d := range dsts {
		out[i] = Loc{d.Root, d.Path + rel}
	}
	return out
}

// addCapAlias records that the step seg of the closure values of this function stands for the variable at t.
func (s *state) addCapAlias(seg string, t Loc) bool {
	m := s.capAlias[seg]
	if m == nil {
		if s.capAlias == nil {
			s.capAlias = map[string]map[Loc]struct{}{}
		}
		m = map[Loc]struct{}{}
		s.capAlias[seg] = m
	}
	if _, ok := m[t]; ok {
		return false
	}
	m[t] = struct{}{}
	s.capAliasGen++
	return true
}

// addMadeCapAlias is addCapAlias for a closure that this function makes (capMade).
func (s *state) addMadeCapAlias(seg string, t Loc) bool {
	added := s.addCapAlias(seg, t)
	if _, ok := s.capMade[seg][t]; ok {
		return added
	}
	if s.capMade == nil {
		s.capMade = map[string]map[Loc]struct{}{}
	}
	if s.capMade[seg] == nil {
		s.capMade[seg] = map[Loc]struct{}{}
	}
	s.capMade[seg][t] = struct{}{}
	s.capAliasGen++
	return true
}

// capTargets are the objects that the steps of the closure base captured, sorted: the same until capAlias grows, so the
// sorted list is kept (capCutMirror asks for it once for each closure of each cell it looks at). Only the closures made here
// (capMade): a write that was cut is written to whole objects, which for the closures of a callee, whose targets are every
// argument that any call gave it, would be too many.
func (s *state) capTargets(base string) []Loc {
	if c, ok := s.capTargetsOf[base]; ok && c.gen == s.capAliasGen {
		return c.locs
	}
	var ts []Loc
	for key, set := range s.capMade {
		// the step of the i-th value that the closure captured
		if strings.HasPrefix(key, base+":") {
			for t := range set {
				ts = append(ts, t)
			}
		}
	}
	slices.SortFunc(ts, cmpLoc)
	if s.capTargetsOf == nil {
		s.capTargetsOf = map[string]capTargetList{}
	}
	s.capTargetsOf[base] = capTargetList{s.capAliasGen, ts}
	return ts
}

type capTargetList struct {
	gen  int
	locs []Loc
}

// capMirror are the cells that a write at l (below the step of a variable captured by reference) is also a write at:
// the variable, at the same place below it.
func (s *state) capMirror(c Loc, add func(Loc)) {
	p := c.Path
	for i := 0; i+5 <= len(p); i++ {
		if p[i] != '/' || p[i+1:i+5] != "cap:" {
			continue
		}
		j := i + 1
		for j < len(p) && p[j] != '/' {
			j++
		}
		// In an order fixed by the cells (not the map's): the loop of mirror stops once it has seen 64 cells, and the order in which add
		// is called decides the order of its work stack, so which cells it reaches before it stops must not change between runs.
		// a closure value that one call handed back stands for what that call says, not for what the other calls of the
		// same function say (they share the step), unless it may be a closure of another call (capfresh.go)
		seg := p[i+1 : j]
		from := copyOrigin(c.Root)
		ts, ok := s.capOfCall[Loc{from, seg}]
		if !ok || s.givenClosure(from, seg) {
			ts = s.capAlias[seg]
		}
		for _, t := range sortedLocs(ts) {
			add(Loc{t.Root, t.Path + p[j:]})
		}
	}
}

// copyOrigin is the root of the value that the value of r is a copy of (a variable of Dart that is named after a call is a
// copy of its result), or r itself. A closure value is not written into, so its copy holds the same closures.
func copyOrigin(r Root) Root {
	for r.V != nil && r.V.Instr != nil && r.V.Instr.Op == ir.OpCopy && r.V.Class == ir.ClassFunc && len(r.V.Instr.Args) == 1 && r.V.Instr.Args[0] != nil {
		r = own(r.V.Instr.Args[0])
	}
	return r
}

// heldCaps are what the closures that a container holds captured: the elements below a step of a captured value that is
// itself below an element of the container (not the closure that the locations hold themselves: a model that reads the whole
// value does not read what it captured, see dropCaps).
func (s *state) heldCaps(locs []Loc) []found {
	var out []found
	for _, l := range locs {
		for _, f := range s.collect(l) {
			if i := strings.Index(f.Rel, "/cap:"); i > 0 {
				out = append(out, f)
			}
		}
	}
	return out
}

// putHeldCaps writes what the closures of a container captured (heldCaps) at the same step below the destination, as the
// closures themselves are kept in the cell of an element: a model that moves the elements of a list into another
// (`addAll`) keeps the closures callable with what they captured. The step carries the notes of the flow
// (approx: approximate, assumed, channel) and, for a destination that is a cell of a map (toCell), the container note, as the
// step of the elements themselves does: the two are one step of the model. A destination that is a cell of a map ends in an
// element step (`[k]`, `[]`), and dl only adds to d.Path, so judging by d.Path or by dl.Path gives the same note.
func (s *state) putHeldCaps(d Loc, fs []found, kind string, in *sg.Instr, mref *ModelRef, approx []*Uncertainty, toCell bool, reach aliasReach) {
	for _, f := range fs {
		dl := Loc{d.Root, d.Path + f.Rel}
		e := s.carried(f)
		if s.plainExists(dl, e, ref{f.Cell, f.Orig}, true, s.markOf(f)) {
			continue
		}
		wm := newWhyFrom(s.fn, kind, f.Cell, f.Orig)
		wm.pos = packPos(in.Pos)
		wm.mark = s.markOf(f)
		wm.setModel(mref)
		if toCell {
			wm = s.withContainerNote(wm, "", f.Cell.Path, d.Path)
		}
		if approx != nil {
			wm.setNotes(append(append([]*Uncertainty(nil), wm.notes()...), approx...))
		}
		if reach == aliasTold {
			wm = s.withToldAliasNote(wm, in.Pos)
		}
		s.add(dl, e, wm)
	}
}
