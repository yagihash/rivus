package taint

import (
	"github.com/yagihash/rivus/internal/sg"
)

// The places that a model writes through an operand which holds its pointers in a container: what is in the container was
// put there as an interface, so the pointer is not an operand of the call (`json.Unmarshal(b, dst[0])`,
// `fmt.Sscanf(s, "%s", dst...)` with a dst that is not made here).

// loadedPointees is where the pointers point to that an interface value was loaded with, out of a container or a struct.
func (s *state) loadedPointees(v *sg.Value) []Loc {
	slots := s.ifaceSlots(v)
	return append(suffix(slots, "*"), s.elemPointees(slots)...)
}

// sliceElemDests are the places that writing through the elements of the slice v writes: the pointers that were stored in
// it here, or, for a slice of interfaces that is not made here (a parameter, the result of append), what its slots point to.
func (s *state) sliceElemDests(v *sg.Value) []Loc {
	var out []Loc
	elems := s.variadicElems(v)
	for _, e := range elems {
		out = append(out, s.locs(e)...)
		out = append(out, s.pointeeOfInterface(e)...)
		out = append(out, s.loadedPointees(e)...)
	}
	if len(elems) == 0 && v != nil && interfaceSlice(string(v.Type)) {
		slots := suffix(s.locs(v), "[]")
		out = append(out, suffix(slots, "*")...)
		out = append(out, s.elemPointees(slots)...)
	}
	return out
}

func interfaceSlice(typ string) bool {
	return typ == "[]any" || typ == "[]interface{}" || typ == "[]interface {}"
}
