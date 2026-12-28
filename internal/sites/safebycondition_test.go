package sites

import "testing"

// Two sinks of one category that conditions take away from one call: the call is safe only when both conditions were
// read, in either order.
func TestSafeByConditionNeedsEveryRead(t *testing.T) {
	t.Parallel()
	call := IRInstr{Func: "p.f"}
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
			e.saySafe(call, []takenSink{{"xss", read}})
		}
		res := &Result{safeByCondition: e.safe}
		if got := res.SafeByCondition(call, "xss"); got != tc.safe {
			t.Errorf("reads %v: safe %v", tc.reads, got)
		}
		if res.SafeByCondition(call, "sql_injection") {
			t.Errorf("reads %v: another category is safe", tc.reads)
		}
	}
}
