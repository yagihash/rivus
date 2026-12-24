package sites

import (
	"strings"

	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/irssa"
	"github.com/yagihash/rivus/internal/model"
)

// The writes through an io.Writer that the function is given are decided by its callers, in the analysis of the flow
// of data (taint/writercond.go). Two things about them are read here, from the whole program, before it.

// HeaderKeeps reports whether the operand k of the call at `at` is a response that had a Content-Type set that keeps off
// the sink that the call reaches through the function it calls.
func (res *Result) HeaderKeeps(at IRInstr, k int) bool {
	return k < 64 && res.headerKept[at]&(1<<k) != 0
}

// keepHeaders reads unless_header_set at the calls that are given a response: a helper that writes to an io.Writer has
// no header of its own to set, so the condition of a sink that is decided by the caller holds where the caller set it.
func (res *Result) keepHeaders(irsrc ir.Source, entries *entryEnv) {
	var conds []*model.HeaderSetCond
	seen := map[*model.HeaderSetCond]bool{}
	for _, s := range res.Sites {
		for _, k := range s.Sink {
			if c := k.UnlessHeaderSet; k.UndecidedArg && c != nil && !seen[c] {
				seen[c] = true
				conds = append(conds, c)
			}
		}
	}
	if len(conds) == 0 {
		return
	}
	ir.WalkProject(irsrc, func(ref ir.Ref, fn *ir.Func) bool {
		var h *headerFn
		for _, c := range conds {
			if !calls(fn, c.Via) {
				continue
			}
			if h == nil {
				h = newHeaderFn(fn)
			}
			for bi, b := range fn.Blocks {
				for ii, in := range b.Instrs {
					if in.Op != ir.OpCall || in.Callee == nil {
						continue
					}
					// a helper that is called more than once on the object only writes to it
					writers := map[string]bool{in.Callee.Symbol: true}
					for w := range entries.writers {
						writers[w] = true
					}
					for k, a := range in.Args {
						key, ok := h.key(a)
						if ok && k < 64 && h.setDominates(instrLoc{bi, ii}, key, c, writers) {
							if res.headerKept == nil {
								res.headerKept = map[IRInstr]uint64{}
							}
							res.headerKept[IRInstr{Func: ref.ID, Block: bi, Instr: ii}] |= 1 << k
						}
					}
				}
			}
		}
		return true
	})
}

func calls(fn *ir.Func, symbol string) bool {
	for _, b := range fn.Blocks {
		for _, in := range b.Instrs {
			if in.Op == ir.OpCall && in.Callee != nil && in.Callee.Symbol == symbol {
				return true
			}
		}
	}
	return false
}

// A field of an interface type cannot be told apart by the caller of the method that writes to it. It holds what c names
// only where the program stores into it in one place, and the value stored there is one.

type fieldOf struct{ base, field string }

type fieldStores struct {
	n     int
	ref   ir.Ref
	block int
	instr int
	other bool // written in a way that is not a store: its address is taken
}

func fieldKey(typ ir.TypeID, field string) fieldOf {
	return fieldOf{strings.TrimLeft(string(typ), "*"), field}
}

// fieldHolds says whether every value of the field of the type base is of the type that c names.
func (e *entryEnv) fieldHolds(base ir.TypeID, field string, c *model.ArgTypeCond, key string, canon ir.TypeCanon) bool {
	of := fieldKey(base, field)
	memo := key + "\x00" + of.base + "\x00" + of.field
	if v, ok := e.fields[memo]; ok {
		return v
	}
	if e.fields == nil {
		e.fields = map[string]bool{}
		e.stores = map[fieldOf]*fieldStores{}
		e.readFieldStores()
	}
	e.fields[memo] = false // a value that is stored from the field itself shows nothing
	s := e.stores[of]
	if s == nil || s.n != 1 || s.other {
		return false
	}
	fn, err := e.irsrc.Func(s.ref)
	if err != nil {
		return false
	}
	form, err := irssa.Build(fn)
	if err != nil {
		return false
	}
	g := newOriginGraph(form, key, c, canon)
	g.field = e.fieldHolds
	v := g.operandValue(s.block, s.instr, 1)
	e.fields[memo] = v.holds && len(v.open) == 0
	return e.fields[memo]
}

func (e *entryEnv) readFieldStores() {
	of := func(k fieldOf) *fieldStores {
		if e.stores[k] == nil {
			e.stores[k] = &fieldStores{}
		}
		return e.stores[k]
	}
	ir.Walk(e.irsrc, func(ref ir.Ref, fn *ir.Func) {
		for bi, b := range fn.Blocks {
			for ii, in := range b.Instrs {
				switch {
				case in.Op == ir.OpFieldStore && len(in.Args) == 2:
					s := of(fieldKey(fn.Locals[in.Args[0]].Type, in.Field))
					s.n++
					s.ref, s.block, s.instr = ref, bi, ii
				case in.Op == ir.OpAddrOf && len(in.Args) > 0 && len(in.Path) > 0 && in.Path[0].Kind == ir.StepField:
					of(fieldKey(fn.Locals[in.Args[0]].Type, in.Path[0].Field)).other = true
				}
			}
		}
	})
}
