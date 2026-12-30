package taint

import (
	"slices"

	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/sg"
)

// The interface fields that a struct fills with an object it makes (Go): `x.stem = text.For("stem")`, `x.i = &A{}`, where x
// is a parameter or the receiver.
//
// Such an object has no other name, so a write through the field (`x.stem.Apply(tok)`) is only read through the field again:
// it is written below the field's "/*" as well (ifaceTargets), for the function that reads the field to see it. A field that
// is only given what comes from outside (`x.out = out`), or that is set where the struct itself is built (`&wrap{next: d}`,
// which passes on an object that already exists), is left as it is: the caller knows that object by its own name, and
// following every write to it makes the summaries of a program much larger for what rarely reads it through the field.
//
// The fields are told by the type of the struct and the name, whichever function of the project stores into them.

// filledFields finds the fields that a function of the project stores a made object into, in a struct that it was handed. It
// is made once for the program.
func (e *Engine) filledFields() map[fieldKey]bool {
	e.filledOnce.Do(func() {
		e.filled = map[fieldKey]bool{}
		for _, f := range e.prog.Funcs {
			if f.Dep {
				continue
			}
			for _, b := range f.Blocks {
				for _, in := range b.Instrs {
					if in.Op == ir.OpFieldStore && len(in.Args) == 2 && in.Args[0].Kind == sg.KParam && madeObject(in.Args[1]) {
						if k, ok := placeOf(in); ok {
							e.filled[k] = true
						}
					}
				}
			}
		}
	})
	return e.filled
}

// madeObject says whether the interface value v may be an object made right there: an allocation or what a call gave.
func madeObject(v *sg.Value) bool {
	if v == nil || v.Class != ir.ClassInterface {
		return false
	}
	return slices.ContainsFunc(collectIfacePointers(v, map[*sg.Value]bool{}, nil), func(p *sg.Value) bool {
		return isAlloc(p) || isCallResult(p)
	})
}

// fromFilledField says whether v was loaded out of a field that the program fills (filledFields).
func (s *state) fromFilledField(v *sg.Value) bool {
	if v.Instr.Op != ir.OpFieldLoad {
		return false
	}
	k, ok := placeOf(v.Instr)
	return ok && s.eng.filledFields()[k]
}
