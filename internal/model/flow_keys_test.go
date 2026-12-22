package model

import (
	"strings"
	"testing"
)

// A key of a flow that would not do what it says where it is written is refused, with the reason.
func TestFlowKeysRefused(t *testing.T) {
	const (
		oneResult = "through_pointer goes with one result"
		plainArgs = "error_operands goes with a plain flow from args"
	)
	for _, tc := range []struct {
		flow string
		want string // a part of the error; "" where the flow is accepted
	}{
		{"{from: arg0, to: result, keep_shape: true, through_pointer: true}", ""},
		{"{from: arg0, to: result1, keep_shape: true, through_pointer: true}", ""},
		{"{from: arg0, to: arg1, keep_shape: true, through_pointer: true}", oneResult},
		{"{from: arg0, to: recv, keep_shape: true, through_pointer: true}", oneResult},
		{"{from: arg0, to: results, keep_shape: true, through_pointer: true}", oneResult},

		{"{from: args, to: result, error_operands: bare}", ""},
		{"{from: args, to: result.wrapped, error_operands: parts}", ""},
		{"{from: args, to: result, error_operands: text}", `error_operands is "bare" or "parts", not "text"`},
		{"{from: arg0, to: result, error_operands: bare}", plainArgs},
		{"{from: recv, to: result, error_operands: bare}", plainArgs},
		{"{from: args, to: result, error_operands: parts}", `error_operands "parts" goes with a named part of the destination`},
	} {
		_, err := Parse(strings.NewReader("propagators:\n  - symbol: a.F\n    flows: ["+tc.flow+"]\n"), "t")
		switch {
		case tc.want == "" && err != nil:
			t.Errorf("%s: %v", tc.flow, err)
		case tc.want != "" && (err == nil || !strings.Contains(err.Error(), tc.want)):
			t.Errorf("%s: error %v, want one with %q", tc.flow, err, tc.want)
		}
	}
}
