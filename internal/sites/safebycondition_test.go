package sites

import (
	"slices"
	"testing"

	"github.com/yagihash/rivus/internal/model"
)

// Two sinks of one category that conditions take away from one call: the call is safe only when both conditions were
// read, in either order.
func TestSafeByConditionNeedsEveryRead(t *testing.T) {
	t.Parallel()
	call := IRInstr{Func: "p.f"}
	first := Operand{Call: CallShape{N: 2}, Place: 0}
	for _, tc := range []struct {
		reads []bool
		safe  bool
	}{
		{[]bool{true}, true},
		{[]bool{true, true}, true},
		{[]bool{false}, false},
		{[]bool{true, false}, false},
		{[]bool{false, true}, false},
	} {
		e := &entryEnv{}
		for _, read := range tc.reads {
			e.saySafe(call, []takenSink{{model.Sink{Category: "xss", Args: []int{0}}, read}})
		}
		res := &Result{safeByCondition: e.safe}
		if got := res.SafeByCondition(call, "xss", first); got != tc.safe {
			t.Errorf("reads %v: safe %v", tc.reads, got)
		}
		if res.SafeByCondition(call, "sql_injection", first) {
			t.Errorf("reads %v: another category is safe", tc.reads)
		}
	}
}

// The rows of a call speak of the operands that they read, whole or a part, and of no other.
func TestOperandSpokenBy(t *testing.T) {
	t.Parallel()
	one := 1
	method := CallShape{N: 3, HasRecv: true}
	for _, tc := range []struct {
		name   string
		row    model.Sink
		places []int // of the operands -1 (not known) to 2
	}{
		{"an argument", model.Sink{Args: []int{1}}, []int{-1, 2}},
		{"every argument, not the receiver", model.Sink{}, []int{-1, 1, 2}},
		{"the receiver alone", model.Sink{Args: model.NoArgs(), Recv: true}, []int{-1, 0}},
		{"a part of an argument", model.Sink{Args: model.NoArgs(), Parts: []model.SinkPart{{Arg: &one, Field: "A"}}}, []int{-1, 2}},
		{"a part of the receiver", model.Sink{Args: model.NoArgs(), Parts: []model.SinkPart{{Recv: true, Field: "A"}}}, []int{-1, 0}},
		{"a variadic element", model.Sink{Args: model.NoArgs(), Varargs: model.VarargSet{Index: []int{0}}}, []int{-1, 2}},
	} {
		var got []int
		for place := -1; place < method.N; place++ {
			if (Operand{Call: method, Place: place}).spokenBy([]model.Sink{tc.row}) {
				got = append(got, place)
			}
		}
		if !slices.Equal(got, tc.places) {
			t.Errorf("%s: speaks of %v, want %v", tc.name, got, tc.places)
		}
	}
}
