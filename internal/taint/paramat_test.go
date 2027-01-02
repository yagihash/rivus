package taint

import (
	"testing"

	"github.com/yagihash/rivus/internal/sg"
)

// The root that paramAt gives for the number of a parameter is the one that the state seeded with that number.
func TestParamAtIsTheSeededRoot(t *testing.T) {
	a, b, c := &sg.Value{}, &sg.Value{}, &sg.Value{}
	s := (&Engine{opts: Options{K: 3}}).newState(&sg.Func{ID: "p.f", Params: []*sg.Value{a, b}, FreeVars: []*sg.Value{c}})
	s.seed()
	for i, v := range []*sg.Value{a, b, c} {
		if got := s.paramAt(i); got != own(v) {
			t.Errorf("paramAt(%d) is not the root of the parameter", i)
		}
	}
	for _, i := range []int{-1, 3} {
		if got := s.paramAt(i); got != unknownRoot {
			t.Errorf("paramAt(%d) = %v, want the unknown root", i, got)
		}
	}
}
