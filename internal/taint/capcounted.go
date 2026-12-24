package taint

import (
	"slices"
	"strings"

	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/sg"
)

// countedCaps are the closures whose /cap: steps count in the depth of a path (-k) as the other steps do, by their
// capBase: those made in a function of a recursion (inNamedCycle), and those given as an argument to one
// (givenToRecursion). With a free step, such a closure copies what it captured one level deeper on every turn of the
// recursion, and the work grows exponentially with the fields and the captured values. What is cut is put on the whole
// of the cell above it and said (path_limit), and the cell is marked (capCutElem): a read of what a closure captured
// takes what is on the whole of a marked cell, or of a copy of one, so a closure held at the depth keeps what it
// captured, and more may be reported. nil counts none.
type countedCaps map[string]struct{}

// counts reports whether the step seg ("cap:<closure>" or "cap:<closure>:<i>") is of a closure of c.
func (c countedCaps) counts(seg string) bool {
	if len(c) == 0 {
		return false
	}
	if i := strings.LastIndexByte(seg, ':'); i > len("cap:") {
		seg = seg[:i]
	}
	_, ok := c[seg]
	return ok
}

// any reports whether a step of the path p is of a closure of c.
func (c countedCaps) any(p string) bool {
	for len(c) > 0 && p != "" {
		seg, end := segAt(p, 0)
		if strings.HasPrefix(seg, "cap:") && c.counts(seg) {
			return true
		}
		p = p[end:]
	}
	return false
}

// countedCaps is made once from the program alone, so that what is counted does not depend on the order in which the
// functions are analysed.
func (e *Engine) countedCaps() countedCaps {
	e.countedCapsOnce.Do(func() {
		if e.prog == nil {
			return
		}
		c := countedCaps{}
		count := func(id string) { c[capBase(closureName(e.root.Relative(id)))] = struct{}{} }
		for id, site := range e.closureMakers() {
			if site.fn != nil && e.inNamedCycle(site.fn) {
				count(id)
			}
		}
		for _, id := range e.givenToRecursion() {
			count(id)
		}
		e.counted = c
	})
	return e.counted
}

// givenToRecursion are the IDs of the closures that a call gives as an argument to a function of a recursion: it may
// wrap what it is given in a closure of its own on every turn. A closure is seen when the argument is the value that
// makes it, through copies, conversions and φ; one that comes through memory is not.
func (e *Engine) givenToRecursion() []string {
	var ids []string
	for _, f := range e.prog.Funcs {
		for _, b := range f.Blocks {
			for _, in := range b.Instrs {
				if !slices.ContainsFunc(namedCallees(in), e.inNamedCycle) {
					continue
				}
				seen := map[*sg.Value]bool{}
				for args := slices.Clone(in.CallArgs()); len(args) > 0; {
					v := args[len(args)-1]
					args = args[:len(args)-1]
					if v == nil || v.Instr == nil || seen[v] {
						continue
					}
					seen[v] = true
					switch d := v.Instr; {
					case d.Op == ir.OpMakeClosure && d.IR != nil && d.IR.Func != "":
						ids = append(ids, string(d.IR.Func))
					case v.Kind == sg.KPhi, d.Op == ir.OpCopy, d.Op == ir.OpConvert, d.Op == ir.OpTypeAssert:
						args = append(args, d.Args...)
					}
				}
			}
		}
	}
	return ids
}

// capCutElem is the mark of a cell that a cut of a counted closure's capture was put on (targetOf). It is an element of
// funcLabel, so it is carried as data is and is never taint or a finding; its origin names no function.
var capCutElem = Elem{Kind: Real, label: funcLabelID, origin: intern("cut:")}
