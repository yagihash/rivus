package sg

import "github.com/yagihash/rivus/internal/ir"

// ThroughMethod reports whether the functions the call runs may be named other than the method it names, as the
// implementations of a method of an interface, an abstract class or a trait are: a dynamic call, or a static call of a
// function that is not the one of the symbol (the only implementation the extractor saw; a method of a trait held as a
// value).
func (in *Instr) ThroughMethod() bool {
	if in.Callee == nil {
		return false
	}
	if in.StaticID != "" {
		return string(in.StaticID) != in.Callee.Symbol
	}
	return in.Callee.Kind == ir.CalleeDynamic
}
