package taint

import (
	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/model"
	"github.com/yagihash/rivus/internal/sg"
)

// isErrorOperand reports whether v, an operand of a variadic call, is of the static type error, before or after the
// conversions that put it in the slice of the arguments.
func isErrorOperand(v *sg.Value) bool {
	for i := 0; i < 8 && v != nil; i++ {
		if v.Type == "error" {
			return true
		}
		if v.Kind != sg.KResult || v.Instr == nil || (v.Instr.Op != ir.OpConvert && v.Instr.Op != ir.OpCopy) || len(v.Instr.Args) != 1 {
			return false
		}
		v = v.Instr.Args[0]
	}
	return false
}

// operandElem is an element without the marks of how it was read, so that what an operand holds and what is read of the
// slice it was put in compare equal.
func operandElem(e Elem) Elem {
	e.whole, e.bare, e.char = false, false, false
	return e
}

// readParts applies what a flow says of the named parts to what was read of v. With no rule that writes a named part there
// is none to leave out (partiface.go: writesNamedParts).
func (s *state) readParts(fl model.Flow, v *sg.Value, fs []found) []found {
	switch {
	case !s.eng.namedParts:
		return fs
	case fl.Bare:
		return bareFounds(fs)
	case fl.ErrorOperands != "":
		return s.errorOperandReads(fl.ErrorOperands, v, fs)
	}
	return fs
}

// errorOperandReads applies the error_operands of a flow (model.Flow) to what was read of v. The operands are told apart
// only in a slice made at the call: a slice that is passed on (`args...`) is read as it is.
//
//   - ErrorOperandsBare: what only error operands hold is read as (error).Error reads it, without the named parts.
//   - ErrorOperandsParts: only what error operands hold is left: what is below a named part, and the elements of a
//     parameter, which the caller may hold parts in.
func (s *state) errorOperandReads(mode string, v *sg.Value, fs []found) []found {
	errs, others := map[Elem]bool{}, map[Elem]bool{}
	for _, op := range s.variadicElems(v) {
		set := others
		if isErrorOperand(op) {
			set = errs
		}
		for _, f := range s.flatten(s.locs(op)) {
			set[operandElem(f.E)] = true
		}
	}
	out := make([]found, 0, len(fs))
	for _, f := range fs {
		k := operandElem(f.E)
		switch mode {
		case model.ErrorOperandsBare:
			if errs[k] && !others[k] {
				if hasPartSeg(f.Rel) {
					continue
				}
				f.E = f.E.WithBare()
			}
		case model.ErrorOperandsParts:
			if !errs[k] || (f.E.Kind == Real && !hasPartSeg(f.Rel)) {
				continue
			}
		}
		out = append(out, f)
	}
	return out
}

// printedReads applies to what a sink reads of its argument v what the model of the called symbol says of an operand of the
// type error: a printer that writes an error as its text into the sink (fmt.Fprintf to a response) does not write the named
// parts either.
func (s *state) printedReads(symbol string, v *sg.Value, fs []found) []found {
	for _, p := range s.eng.rules.Propagators[symbol] {
		for _, fl := range p.Flows {
			if fl.From == "args" && fl.ErrorOperands == model.ErrorOperandsBare {
				return s.readParts(fl, v, fs)
			}
		}
	}
	return fs
}
