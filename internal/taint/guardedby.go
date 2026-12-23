package taint

// The checks of a tainted value that return before the sink (Finding.GuardedBy). They are read from the control flow of
// the functions on the path when a finding is made: they change neither what is found nor the path. Whether a check is
// enough is not judged (it is not a sanitizer).
//
// A check is a branch that (1) depends on a value that the path carries to the point where it leaves the function (the
// sink, or the call that goes on to it), (2) has one side that reaches that point and one side that cannot. In a function
// that the path leaves by returning, only a side that cannot return (throw, panic) counts: an early return there does not
// stop the caller. The test of a loop is not one. The names of the functions and the shape of the check play no part.
//
// What is not read: a check in a function that is not on the path other than through its result, a check in a loop that
// skips to the next turn when the sink is in the same loop (the sink is still reached from that side), and a branch on a
// value that the IR does not model (a discriminant of Rust: `?`, `match` on a Result).

import (
	"slices"
	"sort"
	"strings"

	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/sg"
	"github.com/yagihash/rivus/internal/sites"
)

const guardedByDetail = "a check of the tainted value before the sink returns: read whether the check is enough"

// valueParts says which parts of a value are meant: all of it, or some of its fields.
type valueParts struct {
	whole  bool
	fields map[string]bool
}

type partSet map[*sg.Value]*valueParts

// add says whether the part was not in the set yet. An empty field is the whole value.
func (s partSet) add(v *sg.Value, field string) bool {
	p := s[v]
	if p == nil {
		p = &valueParts{}
		s[v] = p
	}
	switch {
	case p.whole || (field != "" && p.fields[field]):
		return false
	case field == "":
		p.whole = true
	default:
		if p.fields == nil {
			p.fields = map[string]bool{}
		}
		p.fields[field] = true
	}
	return true
}

func (p *valueParts) overlaps(o *valueParts) bool {
	if p.whole || o.whole {
		return true
	}
	for f := range p.fields {
		if o.fields[f] {
			return true
		}
	}
	return false
}

type writtenValue struct {
	val   *sg.Value
	field string // the field of the base that it was stored in ("": not a field)
}

// funcFlow is what the search reads of a function, made once.
type funcFlow struct {
	byPos    map[ir.Position][]*sg.Instr
	writes   map[*sg.Value][]writtenValue // what is stored into a value (by the base of the address)
	branches []*sg.Block                  // the blocks that end in a branch that is not a loop's test
	conds    map[*sg.Block]partSet        // what the condition of a branch depends on
}

func (e *Engine) flowOf(fn *sg.Func) *funcFlow {
	if f := e.funcFlows[fn]; f != nil {
		return f
	}
	f := &funcFlow{byPos: map[ir.Position][]*sg.Instr{}, writes: map[*sg.Value][]writtenValue{}, conds: map[*sg.Block]partSet{}}
	for _, b := range fn.Blocks {
		for _, in := range b.Instrs {
			if !in.Pos.IsZero() {
				p := in.Pos.Position()
				f.byPos[p] = append(f.byPos[p], in)
			}
			switch in.Op {
			case ir.OpStore, ir.OpFieldStore, ir.OpIndexStore:
				if len(in.Args) < 2 {
					continue
				}
				base, field := addressBase(in.Args[0])
				if in.Op == ir.OpFieldStore && field == "" {
					field = in.IR.Field
				}
				for _, a := range in.Args[1:] {
					f.writes[base] = append(f.writes[base], writtenValue{a, field})
				}
			}
		}
		if t := b.Terminator(); t != nil && t.Op == sg.OpBranch && len(t.Args) > 0 && len(b.Succs) == 2 && !loopTest(b) {
			f.branches = append(f.branches, b)
		}
	}
	if e.funcFlows == nil {
		e.funcFlows = map[*sg.Func]*funcFlow{}
	}
	e.funcFlows[fn] = f
	return f
}

// addressBase follows an address down to the value it is in, and the field of it.
func addressBase(v *sg.Value) (*sg.Value, string) {
	field := ""
	for i := 0; i < 16; i++ {
		in := v.Instr
		if in == nil || len(in.Args) == 0 || (in.Op != ir.OpAddrOf && !(in.Op == ir.OpCopy && in.IR.View)) {
			break
		}
		if in.Op == ir.OpAddrOf {
			field = firstField(in)
		}
		v = in.Args[0]
	}
	return v, field
}

func firstField(in *sg.Instr) string {
	if len(in.IR.Path) > 0 && in.IR.Path[0].Kind == ir.StepField {
		return in.IR.Path[0].Field
	}
	return in.IR.Field
}

// loopTest says whether the branch of the block is the test of a loop: the block, or the straight line that leads to it,
// is the head of a loop.
func loopTest(b *sg.Block) bool {
	for i := 0; i < 8 && b != nil; i++ {
		for _, p := range b.Preds {
			if b.Dominates(p) {
				return true
			}
		}
		if len(b.Preds) != 1 || len(b.Preds[0].Succs) != 1 {
			return false
		}
		b = b.Preds[0]
	}
	return false
}

// dependsOn is what the values are made of, inside their function.
func (f *funcFlow) dependsOn(values []*sg.Value) partSet {
	set := partSet{}
	type item struct {
		v     *sg.Value
		field string
	}
	var work []item
	push := func(v *sg.Value, field string) {
		if v == nil || v.Kind == sg.KConst || v.Kind == sg.KFunc || v.Kind == sg.KUndef {
			return
		}
		if set.add(v, field) {
			work = append(work, item{v, field})
		}
	}
	for _, v := range values {
		push(v, "")
	}
	for len(work) > 0 {
		it := work[len(work)-1]
		work = work[:len(work)-1]
		for _, w := range f.writes[it.v] {
			if it.field == "" || w.field == "" || it.field == w.field {
				push(w.val, "")
			}
		}
		in := it.v.Instr
		if in == nil || len(in.Args) == 0 {
			continue
		}
		switch in.Op {
		case ir.OpFieldLoad:
			push(in.Args[0], in.IR.Field)
		case ir.OpAddrOf:
			push(in.Args[0], firstField(in))
			for _, a := range in.Args[1:] {
				push(a, "")
			}
		case ir.OpCopy, ir.OpLoad, ir.OpConvert, ir.OpTypeAssert, sg.OpPhi:
			for _, a := range in.Args {
				push(a, it.field)
			}
		default:
			for _, a := range in.Args {
				push(a, "")
			}
		}
	}
	return set
}

// spread adds to tainted all that is made from it inside the function.
func spread(fn *sg.Func, tainted map[*sg.Value]bool) {
	for changed := true; changed; {
		changed = false
		mark := func(v *sg.Value) {
			if v != nil && !tainted[v] {
				tainted[v] = true
				changed = true
			}
		}
		for _, b := range fn.Blocks {
			for _, in := range b.Instrs {
				switch in.Op {
				case ir.OpStore, ir.OpFieldStore, ir.OpIndexStore:
					for _, a := range in.Args[min(1, len(in.Args)):] {
						if tainted[a] {
							base, _ := addressBase(in.Args[0])
							mark(base)
							mark(in.Args[0])
						}
					}
				default:
					if slices.ContainsFunc(in.Args, func(a *sg.Value) bool { return tainted[a] }) {
						for _, d := range in.Dsts {
							mark(d)
						}
					}
				}
			}
		}
	}
}

// pathFunc is what the path does in one of its functions.
type pathFunc struct {
	fn  *sg.Func
	idx int // the place in the order in which the path comes to the functions
	// seeds are the values that the path carries in the function.
	seeds map[*sg.Value]bool
	// last is where the path leaves the function: the instructions at the position of its last step there.
	last     []*sg.Instr
	lastSeed []*sg.Value // what the step before added: taken back when another step follows
	returned bool
}

// pathWalk carries the values of a path through its functions, a step at a time, in the order of the path.
type pathWalk struct {
	e     *Engine
	funcs map[string]*pathFunc
	order []*pathFunc
	prev  *pathFunc // the function of the step before (nil: none, or one that the program does not have)
	grown int       // how many times a value was added to the seeds of a function
}

func (e *Engine) newPathWalk(src *sites.Site) *pathWalk {
	w := &pathWalk{e: e, funcs: map[string]*pathFunc{}}
	// a source that is a parameter has no instruction that a step could name
	if pf := w.at(src.Func); pf != nil && src.IR != nil && src.IR.Param >= 0 && src.IR.Param < len(pf.fn.Params) {
		w.seed(pf, pf.fn.Params[src.IR.Param])
	}
	return w
}

func (w *pathWalk) at(id string) *pathFunc {
	if pf := w.funcs[id]; pf != nil {
		return pf
	}
	fn := w.e.prog.ByID[id]
	if fn == nil {
		return nil
	}
	pf := &pathFunc{fn: fn, idx: len(w.order), seeds: map[*sg.Value]bool{}}
	w.funcs[id] = pf
	w.order = append(w.order, pf)
	return pf
}

func (w *pathWalk) seed(pf *pathFunc, v *sg.Value) {
	if !pf.seeds[v] {
		pf.seeds[v] = true
		w.grown++
	}
}

// move goes to the function of the next step.
func (w *pathWalk) move(id string) *pathFunc {
	pf := w.at(id)
	if pf != nil && w.prev != nil && w.prev != pf {
		w.enter(w.prev, pf)
	}
	w.prev = pf
	return pf
}

// stepAt is the instructions of the function at the step (none: the step tells nothing of the values).
func (w *pathWalk) stepAt(pf *pathFunc, pos ir.Pos) []*sg.Instr {
	if pos.IsZero() {
		return nil
	}
	return w.e.flowOf(pf.fn).byPos[pos.Position()]
}

func (w *pathWalk) step(id string, pos ir.Pos, kind stepKind) {
	pf := w.move(id)
	if pf == nil {
		return
	}
	ins := w.stepAt(pf, pos)
	if len(ins) == 0 {
		return
	}
	// what an earlier step here made is carried on; the last step is where the path leaves
	for _, v := range pf.lastSeed {
		w.seed(pf, v)
	}
	pf.leave(ins, kind == stepReturn)
}

// leave makes the instructions the last step of the path in the function.
func (pf *pathFunc) leave(ins []*sg.Instr, returned bool) {
	pf.lastSeed = pf.lastSeed[:0]
	for _, in := range ins {
		for _, d := range in.Dsts {
			if d != nil && d.Type != "error" {
				pf.lastSeed = append(pf.lastSeed, d)
			}
		}
	}
	pf.last = ins
	pf.returned = returned
}

// guardedBy lists the checks on the path of a finding: the steps are the whole path, or, when whole is given, the rope of
// the whole path is read instead (a long path, of which steps has only the ends).
func (e *Engine) guardedBy(src *sites.Site, steps []Step, whole *rope) []SinkCheck {
	w := e.newPathWalk(src)
	if whole != nil {
		w.rope(whole)
	} else {
		for i := range steps {
			w.step(steps[i].Func, steps[i].pos, steps[i].kind)
		}
	}

	var out []SinkCheck
	for _, pf := range w.order {
		if len(pf.last) == 0 {
			continue
		}
		out = append(out, e.checksBefore(pf)...)
	}
	sort.SliceStable(out, func(i, j int) bool {
		a, b := out[i].Position, out[j].Position
		if a.File != b.File {
			return a.File < b.File
		}
		return a.Offset < b.Offset
	})
	// the sides of `a || b` are two branches that read the same: one check, with the name if one of them has it
	type line struct {
		file, snippet string
		line          int
	}
	seen := map[line]int{}
	n := 0
	for _, c := range out {
		k := line{c.Position.File, c.Snippet, c.Position.Line}
		if i, ok := seen[k]; ok {
			if out[i].Check == "" {
				out[i].Check = c.Check
			}
			continue
		}
		seen[k] = n
		out[n] = c
		n++
	}
	return out[:n]
}

// enter carries the tainted arguments of the calls in from into the parameters of to (the path goes from the one to the
// other by a call).
func (w *pathWalk) enter(from, to *pathFunc) {
	tainted := map[*sg.Value]bool{}
	for v := range from.seeds {
		tainted[v] = true
	}
	spread(from.fn, tainted)
	for _, b := range from.fn.Blocks {
		for _, in := range b.Instrs {
			if in.Op != ir.OpCall || !callsFunc(in, to.fn) {
				continue
			}
			for i, a := range in.Args {
				if tainted[a] && i < len(to.fn.Params) {
					w.seed(to, to.fn.Params[i])
				}
			}
		}
	}
}

func callsFunc(in *sg.Instr, fn *sg.Func) bool {
	return in.Static == fn || slices.Contains(in.CandidateFns, fn)
}

func (e *Engine) checksBefore(pf *pathFunc) []SinkCheck {
	flow := e.flowOf(pf.fn)
	if len(flow.branches) == 0 {
		return nil
	}
	target := map[*sg.Block]bool{}
	var used []*sg.Value
	for _, in := range pf.last {
		if in.Block != nil {
			target[in.Block] = true
		}
		used = append(used, in.Args...)
	}
	tainted := map[*sg.Value]bool{}
	for v := range pf.seeds {
		tainted[v] = true
	}
	spread(pf.fn, tainted)
	var carried partSet
	var out []SinkCheck
	for _, b := range flow.branches {
		// a sink that is made before the branch on every way to it is not one the branch checks for
		if slices.ContainsFunc(pf.last, func(in *sg.Instr) bool { return in.Block != nil && in.Block.Dominates(b) }) {
			continue
		}
		r0, r1 := blockReaches(b.Succs[0], b, target), blockReaches(b.Succs[1], b, target)
		if r0 == r1 {
			continue
		}
		away := b.Succs[0]
		if r0 {
			away = b.Succs[1]
		}
		if blockReaches(away, nil, target) || pf.returned && canReturn(away) {
			continue
		}
		if carried == nil {
			carried = flow.dependsOn(used)
		}
		cond := flow.conds[b]
		term := b.Terminator()
		if cond == nil {
			cond = flow.dependsOn(term.Args[:1])
			flow.conds[b] = cond
		}
		at := branchPos(term)
		if at.IsZero() {
			continue
		}
		for v, p := range cond {
			if q := carried[v]; q != nil && tainted[v] && p.overlaps(q) {
				out = append(out, SinkCheck{
					Position: at.Position(),
					Snippet:  strings.TrimSpace(e.texts.Snippet(at)),
					Check:    checkName(term.Args[0]),
					pos:      at,
				})
				break
			}
		}
	}
	return out
}

// branchPos is where the branch is. go/ssa gives an If no position: that of the condition stands for it, or of the first
// of what the condition is made of that has one.
func branchPos(term *sg.Instr) ir.Pos {
	if !term.Pos.IsZero() {
		return term.Pos
	}
	work := []*sg.Value{term.Args[0]}
	for i := 0; i < len(work) && i < 16; i++ {
		in := work[i].Instr
		if in == nil {
			continue
		}
		if !in.Pos.IsZero() {
			return in.Pos
		}
		work = append(work, in.Args...)
	}
	return ir.Pos{}
}

// blockReaches says whether a block of target can be run from b without going through avoid.
func blockReaches(b, avoid *sg.Block, target map[*sg.Block]bool) bool {
	return anyBlock(b, avoid, func(x *sg.Block) bool { return target[x] })
}

func canReturn(b *sg.Block) bool {
	return anyBlock(b, nil, func(x *sg.Block) bool { t := x.Terminator(); return t != nil && t.Op == sg.OpReturn })
}

func anyBlock(from, avoid *sg.Block, is func(*sg.Block) bool) bool {
	seen := map[*sg.Block]bool{avoid: true}
	work := []*sg.Block{from}
	for len(work) > 0 {
		b := work[len(work)-1]
		work = work[:len(work)-1]
		if seen[b] {
			continue
		}
		seen[b] = true
		if is(b) {
			return true
		}
		work = append(work, b.Succs...)
	}
	return false
}

// checkName is the function whose result the condition tests, if it tests one.
func checkName(v *sg.Value) string {
	for i := 0; i < 8 && v != nil && v.Instr != nil; i++ {
		in := v.Instr
		switch {
		case in.Op == ir.OpCall:
			// the steps that the IR writes as calls (a range, len) are not functions of the program
			if in.Callee == nil || strings.HasPrefix(in.Callee.Symbol, "iter.") || strings.HasPrefix(in.Callee.Symbol, "builtin.") {
				return ""
			}
			return in.Callee.Symbol
		case in.Op == ir.OpBinop:
			v = nil
			for _, a := range in.Args {
				if a != nil && a.Instr != nil {
					v = a
					break
				}
			}
		case (in.Op == ir.OpUnop || in.Op == ir.OpConvert || in.Op == ir.OpCopy || in.Op == ir.OpFieldLoad) && len(in.Args) > 0:
			v = in.Args[0]
		default:
			return ""
		}
	}
	return ""
}

// noteGuardedBy puts the checks on the finding, with the note that says to read them.
func (e *Engine) noteGuardedBy(f *Finding, checks []SinkCheck) {
	if len(checks) == 0 {
		return
	}
	f.GuardedBy = checks
	n := newUncertainty(KindGuardedByCheck, guardedByDetail, checks[0].Check)
	n.pos = checks[0].pos
	e.fill(n)
	f.Uncertainties = append(f.Uncertainties, n)
}

// notesWithoutChecks is the count of the notes of a finding that choosing between findings of one sink reads: the note
// of a check does not change which source stands for them.
func notesWithoutChecks(f *Finding) int {
	n := len(f.Uncertainties)
	if len(f.GuardedBy) > 0 {
		n--
	}
	return n
}
