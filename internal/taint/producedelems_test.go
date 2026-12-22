package taint

import (
	"slices"
	"testing"
)

// A summary takes the elements that the function produced, in the order of the whole cell, and leaves the whole cell to
// the readers of elemsOf.
func TestProducedElemsOf(t *testing.T) {
	a, b, c, d := RealElem("l", "a"), RealElem("l", "b"), RealElem("l", "c"), ParamElem(0, "")
	for _, tc := range []struct {
		name string
		set  Set
		want []Elem
	}{
		{"all produced", Set{d: {}, b: {}, a: {}}, []Elem{a, b, d}},
		{"some read only", Set{d: {}, c: nil, b: {}, a: nil}, []Elem{b, d}},
		{"all read only", Set{b: nil, a: nil}, []Elem{}},
	} {
		s := &state{}
		if got := s.producedElemsOf(Root{}, "", tc.set); !slices.Equal(got, tc.want) {
			t.Errorf("%s: producedElemsOf = %v, want %v", tc.name, got, tc.want)
		}
		if got := s.elemsOf(Root{}, "", tc.set); !slices.Equal(got, tc.set.sorted()) {
			t.Errorf("%s: elemsOf after it = %v, want the whole cell %v", tc.name, got, tc.set.sorted())
		}
	}
}
