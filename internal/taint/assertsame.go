package taint

import (
	"github.com/yagihash/rivus/internal/sg"
)

// assertedSame are the places, beside those below the interface value's "/*", that the pointer v, asserted out of the
// interface value x, refers to (Go). "/*" of a value converted in this function is a copy of what was converted, so a
// write through v is said to the original too: the pointer that was made an interface (`any(a).(*T)`, which is what
// `any(x).(*T)` is in the body of a generic function read for `E` = *T), or what an interface parameter that was
// converted to another interface type holds. A pointer of another type than v is left out: that assertion fails. Two
// spellings of one type (through an alias) are one type (ir.Program.CanonType).
func (s *state) assertedSame(v, x *sg.Value) []Loc {
	var out []Loc
	canon := s.eng.prog.IR.CanonType()
	for _, p := range ifacePointers(x) {
		if canon.Canon(string(p.Type)) == canon.Canon(string(v.Type)) {
			out = append(out, s.locs(p)...)
		}
	}
	for _, p := range s.ifaceParams(x) {
		if p != x {
			out = append(out, suffix(s.locs(p), "*")...)
		}
	}
	return out
}
