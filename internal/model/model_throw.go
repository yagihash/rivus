package model

import (
	"fmt"
	"slices"
	"strings"
)

// `throw` is what a call throws (a Dart exception, the value of a Go panic), and `throw.name` one field of it: what a
// flow says that a function puts in the exception it raises. Only a destination takes it (ParseDest). The type of what is
// thrown is not said, so the name of a field is not checked against it, and only one step is written: where a second one
// is would depend on the type of the first.

// parseThrow parses `throw` and `throw.name`. ok is false where s does not start at `throw`.
func parseThrow(s string) (sel Selector, ok bool, err error) {
	if s == SelThrow {
		return Selector{Kind: SelThrow}, true, nil
	}
	name, ok := strings.CutPrefix(s, SelThrow+".")
	if !ok {
		return Selector{}, false, nil
	}
	field, fine := fieldStep(name)
	if !fine {
		return Selector{}, true, fmt.Errorf("invalid destination %q (what is thrown is written throw, or throw.name for one field of it)", s)
	}
	return Selector{Kind: SelThrow, Field: field}, true, nil
}

// SaysThrown says whether a move of the rows of symbol writes into what the function throws: with numeric, their
// numeric_moves too.
func (r *Rules) SaysThrown(symbol string, numeric bool) bool {
	throws := func(flows []Flow) bool {
		return slices.ContainsFunc(flows, func(f Flow) bool {
			to, err := ParseDest(f.To)
			return err == nil && to.Kind == SelThrow
		})
	}
	return slices.ContainsFunc(r.Propagators[symbol], func(p Propagator) bool {
		return throws(p.Flows) || numeric && throws(p.NumericFlows)
	}) || slices.ContainsFunc(r.Sanitizers[symbol], func(s Sanitizer) bool { return throws(s.Flows) })
}
