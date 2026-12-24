package sites

import (
	"strings"

	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/irssa"
	"github.com/yagihash/rivus/internal/model"
)

// when_arg_type asks what the value of an argument is, and an interface hides it: an http.ResponseWriter received as an
// io.Writer is still the response. The value is followed back inside the function, through conversions, variables and
// merges, with no limit on the steps: every place is visited once. One way that gives a value of the type is enough.
// Where it ends in a parameter, the callers decide (internal/taint/writercond.go).

type argType int

const (
	argOther     argType = iota // no way gives a value of the type
	argHolds                    // some way gives one
	argUndecided                // some way ends in a value made elsewhere (a parameter, a field, a result) that may be one
)

// argType says whether the operand k of the instruction at `at`, the local l, may be a value that c names.
func (e *entryEnv) argType(fn *ir.Func, at *IRRef, l ir.LocalID, c *model.ArgTypeCond, canon ir.TypeCanon) argType {
	if c.HoldsWith(string(fn.Locals[l].Type), canon) {
		return argHolds
	}
	if e == nil || at == nil {
		return argOther
	}
	form := e.formOf(fn)
	if form == nil {
		return argOther
	}
	k := -1
	for i, a := range fn.Blocks[at.Block].Instrs[at.Instr].Args {
		if a == l {
			k = i
			break
		}
	}
	if k < 0 {
		return argOther
	}
	key := strings.Join(c.Types, "\x00")
	if e.origins == nil || e.origins.form != form || e.origins.key != key {
		e.origins = newOriginGraph(form, key, c, canon)
		e.origins.field = e.fieldHolds
	}
	v := e.origins.operandValue(at.Block, at.Instr, k)
	if v.holds {
		return argHolds
	}
	for t := range v.open {
		if e.mayCarry(c, t, canon) {
			return argUndecided
		}
	}
	return argOther
}

// originGraph is where the values of one function come from, for one condition. It is kept while the calls of the
// function are asked about, so that each place is followed once however many calls read it.
type originGraph struct {
	form  *irssa.Form
	key   string
	c     *model.ArgTypeCond
	canon ir.TypeCanon
	refs  map[irssa.Ref]*originValue
	cells map[ir.LocalID]*originValue
	uses  map[ir.LocalID]*cellUse // made at the first variable that is followed
	added []*originValue          // the places met since the last answer
	// field says whether every value of a field is of the type (writerwrap.go).
	field func(base ir.TypeID, field string, c *model.ArgTypeCond, key string, canon ir.TypeCanon) bool
}

// originValue is what is known of the values of one place.
type originValue struct {
	holds bool
	open  map[string]bool // the types of the values whose origin the function does not show
	users []*originValue  // the places that may get a value from this one
}

// add puts what o gives into v, and says whether v changed.
func (v *originValue) add(o *originValue) bool {
	changed := o.holds && !v.holds
	v.holds = v.holds || o.holds
	for t := range o.open {
		if !v.open[t] {
			v.opened(t)
			changed = true
		}
	}
	return changed
}

func (v *originValue) opened(typ string) {
	if v.open == nil {
		v.open = map[string]bool{}
	}
	v.open[typ] = true
}

// cellUse is how a function uses one variable that stayed in memory.
type cellUse struct {
	stores       [][2]int // block and instruction of each store into it
	alloc, other bool
}

func newOriginGraph(form *irssa.Form, key string, c *model.ArgTypeCond, canon ir.TypeCanon) *originGraph {
	return &originGraph{form: form, key: key, c: c, canon: canon, refs: map[irssa.Ref]*originValue{}, cells: map[ir.LocalID]*originValue{}}
}

// operandValue follows the operand, then carries what the places give to those that read them, until nothing changes.
func (g *originGraph) operandValue(block, instr, k int) *originValue {
	v := &originValue{}
	g.operand(v, block, instr, k)
	work := g.added
	g.added = nil
	for len(work) > 0 {
		from := work[len(work)-1]
		work = work[:len(work)-1]
		for _, to := range from.users {
			if to.add(from) {
				work = append(work, to)
			}
		}
	}
	return v
}

// read makes to a user of from.
func (g *originGraph) read(to, from *originValue) {
	from.users = append(from.users, to)
	to.add(from)
}

// local says that a value of the local l is on the way to v: true when it is of the type, which ends the way.
func (g *originGraph) local(v *originValue, l ir.LocalID) bool {
	if !g.c.HoldsWith(string(g.form.Func.Locals[l].Type), g.canon) {
		return false
	}
	v.holds = true
	return true
}

func (g *originGraph) end(v *originValue, l ir.LocalID) {
	v.opened(string(g.form.Func.Locals[l].Type))
}

func (g *originGraph) operand(v *originValue, block, instr, k int) {
	l := g.form.Func.Blocks[block].Instrs[instr].Args[k]
	if g.local(v, l) {
		return
	}
	g.ref(v, g.form.Operand(block, instr, k), l)
}

// ref follows a definition into v; l is the local it was read as.
func (g *originGraph) ref(v *originValue, r irssa.Ref, l ir.LocalID) {
	switch r.Kind {
	case irssa.RefZero:
		return
	case irssa.RefUndef:
		g.end(v, l)
		return
	}
	n := g.refs[r]
	if n == nil {
		n = &originValue{}
		g.refs[r] = n
		g.added = append(g.added, n)
		g.define(n, r, l)
	}
	g.read(v, n)
}

func (g *originGraph) define(n *originValue, r irssa.Ref, l ir.LocalID) {
	switch r.Kind {
	case irssa.RefPhi:
		for _, p := range g.form.Phis[r.Block] {
			if p.Var != r.Var {
				continue
			}
			for _, a := range p.Args {
				g.ref(n, a, l)
			}
		}
	case irssa.RefInstr:
		in := g.form.Func.Blocks[r.Block].Instrs[r.Index]
		dst := in.Dsts[r.Dst]
		if g.local(n, dst) {
			return
		}
		switch {
		case in.Op == ir.OpConst:
		case in.Op == ir.OpConvert && in.Operator == "make_interface" && len(in.Args) == 1:
			// the converted value is of a concrete type: it says what the interface holds
			g.local(n, in.Args[0])
		case (in.Op == ir.OpConvert || in.Op == ir.OpCopy || in.Op == ir.OpTypeAssert) && len(in.Args) == 1:
			g.operand(n, r.Block, r.Index, 0)
		case in.Op == ir.OpLoad && len(in.Args) == 1:
			g.cell(n, in.Args[0], dst)
		case in.Op == ir.OpFieldLoad && len(in.Args) == 1 && g.field != nil &&
			g.field(g.form.Func.Locals[in.Args[0]].Type, in.Field, g.c, g.key, g.canon):
			n.holds = true
		default:
			g.end(n, dst)
		}
	}
}

// cell follows a variable that stayed in memory (captured, or its address taken): every store of the function into it,
// and, when the variable is used in another way or is not of the function, what others may put there.
func (g *originGraph) cell(v *originValue, cell, read ir.LocalID) {
	n := g.cells[cell]
	if n == nil {
		n = &originValue{}
		g.cells[cell] = n
		g.added = append(g.added, n)
		use := g.cellUses()[cell]
		if use == nil {
			use = &cellUse{}
		}
		for _, at := range use.stores {
			g.operand(n, at[0], at[1], 1)
		}
		if !use.alloc || use.other {
			g.end(n, read)
		}
	}
	g.read(v, n)
}

func (g *originGraph) cellUses() map[ir.LocalID]*cellUse {
	if g.uses != nil {
		return g.uses
	}
	g.uses = map[ir.LocalID]*cellUse{}
	of := func(l ir.LocalID) *cellUse {
		if g.uses[l] == nil {
			g.uses[l] = &cellUse{}
		}
		return g.uses[l]
	}
	for bi, b := range g.form.Func.Blocks {
		for ii, in := range b.Instrs {
			for k, a := range in.Args {
				switch {
				case in.Op == ir.OpStore && k == 0:
					of(a).stores = append(of(a).stores, [2]int{bi, ii})
				case in.Op == ir.OpLoad:
				default:
					of(a).other = true
				}
			}
			if in.Op == ir.OpAlloc && len(in.Dsts) == 1 {
				of(in.Dsts[0]).alloc = true
			}
		}
	}
	return g.uses
}

// mayCarry says whether an interface value of the type typ can hold a value that c names: the program converts one to
// typ, or to an interface that it then converts or asserts to typ. A program that never does so has nothing to say about the
// writers that it receives from elsewhere.
func (e *entryEnv) mayCarry(c *model.ArgTypeCond, typ string, canon ir.TypeCanon) bool {
	key := strings.Join(c.Types, "\x00")
	set, ok := e.carriers[key]
	if !ok {
		set = map[string]bool{}
		edges := map[string][]string{}
		var queue []string
		add := func(t string) {
			if !set[t] {
				set[t] = true
				queue = append(queue, t)
			}
		}
		ir.Walk(e.irsrc, func(_ ir.Ref, fn *ir.Func) {
			for _, b := range fn.Blocks {
				for _, in := range b.Instrs {
					toInterface := in.Op == ir.OpConvert && (in.Operator == "make_interface" || in.Operator == "change_interface")
					if !toInterface && in.Op != ir.OpTypeAssert || len(in.Args) != 1 || len(in.Dsts) == 0 {
						continue
					}
					from, to := string(fn.Locals[in.Args[0]].Type), canon.Canon(string(fn.Locals[in.Dsts[0]].Type))
					switch {
					case c.HoldsWith(from, canon):
						add(to)
					case in.Operator != "make_interface":
						edges[canon.Canon(from)] = append(edges[canon.Canon(from)], to)
					}
				}
			}
		})
		for len(queue) > 0 {
			t := queue[0]
			queue = queue[1:]
			for _, to := range edges[t] {
				add(to)
			}
		}
		if e.carriers == nil {
			e.carriers = map[string]map[string]bool{}
		}
		e.carriers[key] = set
	}
	return set[canon.Canon(typ)]
}
