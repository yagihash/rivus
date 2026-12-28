package modelfile

import (
	"strings"
	"testing"
)

// A name after a dot in moves[].to is a part that the engine gives a meaning to or a field of the position; where neither
// can be written the flow is refused, never read as a part that nothing reads.
func TestMovesToNames(t *testing.T) {
	const field = "a flow into a field is written as"
	for to, want := range map[string]string{
		"result": "", "arg1": "", "recv": "", "results": "",
		"arg0.content": "", "recv.content": "", "arg0.value": "", "recv.wrapped": "",
		"result.value": "", "result1.wrapped": "", "result[].value": "",
		"result.0": "", "result.Some.0.1": "", "result1.Err.0": "",
		"arg0.Foo": "", "recv.Foo.bar": "", "result.Foo": "", "result1.Foo": "", "result.error": "",
		"arg0.Value": "", "arg0.contents": "", `arg0."Foo"`: "", `result."value"`: "",

		"result[].Foo": field, "arg0[].Foo": field, "arg0.Foo.value": field, "arg0.value.Foo": field,
		"arg0.Foo.content": field, "result.0.Foo": field, "result.Foo.0": field, "result.Foo[]": field,
		"arg0.Foo[]": field, "arg0.Some.0": field, "results.Foo": field, "args.Foo": field,
	} {
		got := loadText(t, userModel("entries:\n- function: a.F\n  moves: [{from: arg0, to: '"+to+"'}]\n"))
		if want == "" {
			if got != "" {
				t.Errorf("to %s: got %q", to, got)
			}
		} else if !strings.Contains(got, string(CodePositionUnimplemented)) || !strings.Contains(got, want) {
			t.Errorf("to %s: got %q, want %q", to, got, want)
		}
	}
}
