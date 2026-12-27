package model

import (
	"slices"
	"testing"
)

// A sink names the places of its variadic argument; with them, leaving args out does not take all the arguments.
func TestSinkVarargs(t *testing.T) {
	for _, c := range []struct {
		name string
		sink Sink
		want []int
	}{
		{"all", Sink{Varargs: VarargSet{All: true}}, []int{2}},
		{"places", Sink{Varargs: VarargSet{Index: []int{0, 2}}}, nil},
		{"args beside places", Sink{Args: []int{0}, Varargs: VarargSet{Index: []int{1}}}, []int{0}},
	} {
		c.sink.Symbol, c.sink.Category = "a.F", "sql"
		s := &built(t, "t", RuleSet{Sinks: []Sink{c.sink}}).Sinks[0]
		if got := s.WholeArgs(3); !slices.Equal(got, c.want) {
			t.Errorf("%s: whole arguments %v, want %v", c.name, got, c.want)
		}
	}
}
