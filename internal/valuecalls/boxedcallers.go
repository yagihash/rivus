package valuecalls

import (
	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/irssa"
)

// A closure that a middleware is made of (`Box::new(|next| Box::new(move |r| next(r)))`, held as `Box<dyn Fn(Handler) -> Handler>`) is
// called by nobody the walk can see: its parameter `next` is what `m(h)` passes, and `m` is a box. param() gives a closure or
// a function item no callers, because std calls closures with calls that are not in the code and a function that is used as a
// value may be called from anywhere.
//
// It is given the callers that it has when all that the program does with it is box it and keep the box in a variable that
// is only called: every make of the function is followed forward to the calls of the variables that hold it, and the callers
// are those calls, with the calls by name that the function has. A value that goes anywhere else (a list, a field, an argument, a
// return) is a use that the walk does not see, so the function has no such callers then, as before; the box that is given to
// another function or returned from the one that made it is such a use too.

// boxedCallers are the calls through a box that the closure or function item id may be called by, when every use of it is
// that (ok), and the closed world is known.
func (n *narrower) boxedCallers(id ir.FuncID) ([]callSite, bool) {
	if n.boxedMade == nil {
		n.boxedMade = map[ir.FuncID]*boxedUse{}
		ir.Walk(n.r.src, func(ref ir.Ref, f *ir.Func) {
			var form *irssa.Form
			for bi := range f.Blocks {
				for ii := range f.Blocks[bi].Instrs {
					in := &f.Blocks[bi].Instrs[ii]
					var made ir.FuncID
					switch in.Op {
					case ir.OpMakeClosure:
						made = in.Func
					case ir.OpAlloc:
						if ir.IsEnvType(string(in.Type)) {
							made = n.idx.FuncOf(string(in.Type), in.Func)
						}
					}
					if made == "" {
						continue
					}
					u := n.boxedMade[made]
					if u == nil {
						u = &boxedUse{ok: true}
						n.boxedMade[made] = u
					}
					if !u.ok {
						continue
					}
					if form == nil {
						form = n.r.form(f)
					}
					if form == nil {
						u.ok = false
						continue
					}
					sites, ok := n.boxedUses(ref, f, form, bi, ii)
					if !ok {
						u.ok = false
						continue
					}
					u.sites = append(u.sites, sites...)
				}
			}
		})
	}
	u := n.boxedMade[id]
	if u == nil || !u.ok || len(u.sites) == 0 {
		return nil, false
	}
	return u.sites, true
}

type boxedUse struct {
	sites []callSite
	ok    bool
}

// boxedUses follows the value made at (b, i) of f forward: copies, conversions and `Box::new` keep it, and a store of it puts it in a
// variable, which must only be called (aliasUses) and never read from, as a value, by a load. The calls of the variable are
// the sites.
func (n *narrower) boxedUses(ref ir.Ref, f *ir.Func, form *irssa.Form, b, i int) ([]callSite, bool) {
	vals := map[irssa.Ref]bool{{Kind: irssa.RefInstr, Block: b, Index: i}: true}
	cells := map[irssa.Ref]bool{}
	for changed := true; changed; {
		changed = false
		for bi := range form.Phis {
			for _, ph := range form.Phis[bi] {
				for _, a := range ph.Args {
					if vals[a] {
						return nil, false
					}
				}
			}
		}
		for bi := range f.Blocks {
			blk := &f.Blocks[bi]
			for ii := range blk.Instrs {
				in := &blk.Instrs[ii]
				if form.IsPromotedAccess(*in) {
					continue
				}
				for k := range in.Args {
					if !vals[form.Operand(bi, ii, k)] {
						continue
					}
					d := irssa.Ref{Kind: irssa.RefInstr, Block: bi, Index: ii}
					switch {
					case in.Op == ir.OpCopy && !in.View, in.Op == ir.OpConvert, isWrapNew(in) && k == 0:
						if !vals[d] {
							vals[d] = true
							changed = true
						}
					case in.Op == ir.OpFieldStore && k == 0:
						// the make of an environment fills its fields
					case in.Op == ir.OpStore && k == 1:
						cells[form.Operand(bi, ii, 0)] = true
					default:
						return nil, false
					}
				}
			}
			for k := range blk.Term.Values {
				if vals[form.Operand(bi, len(blk.Instrs), k)] {
					return nil, false
				}
			}
		}
	}
	var sites []callSite
	for cell := range cells {
		_, aliases, ok := n.aliasUses(f, form, cell, true)
		if !ok {
			return nil, false
		}
		for bi := range f.Blocks {
			for ii := range f.Blocks[bi].Instrs {
				in := &f.Blocks[bi].Instrs[ii]
				if len(in.Args) == 0 || !aliases[form.Operand(bi, ii, 0)] {
					continue
				}
				switch {
				case in.Op == ir.OpLoad:
					return nil, false
				case in.Op == ir.OpCall && isBoxedFnCall(in.Callee):
					sites = append(sites, callSite{ref, bi, ii})
				}
			}
		}
	}
	return sites, len(sites) > 0
}

// boxedFound is boxedCallers for param(): the sites go to *out.
func (n *narrower) boxedFound(id ir.FuncID, out *[]callSite) bool {
	cs, ok := n.boxedCallers(id)
	*out = cs
	return ok
}

// localField follows a field of a value that this function makes and does nothing else with than store to and read the fields
// of: the arguments of a call that the extractor packs in a tuple (`m(h)` stores `h` to the field 0 of a tuple of its own, and
// loads it again), which a field of the same name in the other tuples of the program, of the same type, would not tell
// apart. The values are those stored to the field of this value, in this function.
func (t *trace) localField(f *ir.Func, form *irssa.Form, obj irssa.Ref, field string, depth int) bool {
	in := envInstr(f, obj)
	if in == nil || in.Op != ir.OpAlloc || ir.IsEnvType(string(in.Type)) {
		return false
	}
	var stored []irssa.Ref
	for bi := range f.Blocks {
		blk := &f.Blocks[bi]
		for ii := range blk.Instrs {
			u := &blk.Instrs[ii]
			if form.IsPromotedAccess(*u) {
				continue
			}
			for k := range u.Args {
				if form.Operand(bi, ii, k) != obj {
					continue
				}
				switch {
				case u.Op == ir.OpFieldStore && k == 0:
					if u.Field == field {
						stored = append(stored, form.Operand(bi, ii, 1))
					}
				case u.Op == ir.OpFieldLoad && k == 0:
				default:
					return false
				}
			}
		}
		for k := range blk.Term.Values {
			if form.Operand(bi, len(blk.Instrs), k) == obj {
				return false
			}
		}
	}
	for _, ph := range form.Phis {
		for _, p := range ph {
			for _, a := range p.Args {
				if a == obj {
					return false
				}
			}
		}
	}
	if len(stored) == 0 {
		return false
	}
	for _, v := range stored {
		t.origins(f, v, depth)
		if t.fail != "" {
			return true
		}
	}
	return true
}
