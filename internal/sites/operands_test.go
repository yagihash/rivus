package sites

import (
	"reflect"
	"testing"

	"github.com/yagihash/rivus/internal/model"
)

// Each row of the sinks of a call counts from its own arg0: through a trait, a row with self_first counts the receiver.
func TestSinkOperandsCountFromTheArg0OfTheRow(t *testing.T) {
	arg := func(i int) *int { return &i }
	part := func(self bool, i int) model.Sink {
		return model.Sink{SelfFirst: self, Parts: []model.SinkPart{{Arg: arg(i), Field: "f"}}}
	}
	trait := CallShape{N: 3, Dynamic: true, HasRecv: true}
	direct := CallShape{N: 3}
	method := CallShape{N: 3, HasRecv: true} // a direct call that keeps its receiver apart
	for name, tc := range map[string]struct {
		sinks []model.Sink
		call  CallShape
		whole []int
		parts []int
	}{
		"self_first, direct":         {[]model.Sink{{SelfFirst: true, Args: []int{0, 2}}, part(true, 1)}, direct, []int{0, 2}, []int{1}},
		"self_first, trait":          {[]model.Sink{{SelfFirst: true, Args: []int{0, 2}}, part(true, 1)}, trait, []int{0, 2}, []int{1}},
		"without, trait":             {[]model.Sink{{Args: []int{0, 2}}, part(false, 1)}, trait, []int{1}, []int{2}},
		"without, a method":          {[]model.Sink{{SelfFirst: true, Args: []int{0}}}, method, []int{1}, nil},
		"both kinds of rows":         {[]model.Sink{{SelfFirst: true, Args: []int{0}}, {Args: []int{0}}}, trait, []int{0, 1}, nil},
		"a part taken whole":         {[]model.Sink{{Args: []int{0}}, part(true, 1)}, trait, []int{1}, nil},
		"every argument, self_first": {[]model.Sink{{SelfFirst: true}}, trait, []int{0, 1, 2}, nil},
		"every argument, without":    {[]model.Sink{{}}, trait, []int{1, 2}, nil},
	} {
		if got := SinkArgOperands(tc.sinks, tc.call); !reflect.DeepEqual(got, tc.whole) {
			t.Errorf("%s: whole = %v, want %v", name, got, tc.whole)
		}
		var parts []int
		for _, p := range SinkPartsAt(tc.sinks, tc.call) {
			parts = append(parts, *p.Arg)
		}
		if !reflect.DeepEqual(parts, tc.parts) {
			t.Errorf("%s: parts = %v, want %v", name, parts, tc.parts)
		}
	}
}
