package modelfile

import (
	"strings"
	"testing"
)

// A name after a dot in moves[].to is a part that the engine gives a meaning to, or the flow is refused: any other name
// would load as a part that nothing reads, though its writer meant a field.
func TestMovesToNames(t *testing.T) {
	const field = "a flow into a field cannot be written yet"
	for to, want := range map[string]string{
		"result": "", "arg1": "", "recv": "", "results": "",
		"arg0.content": "", "recv.content": "", "arg0.value": "", "recv.wrapped": "",
		"result.value": "", "result1.wrapped": "", "result[].value": "",
		"result.0": "", "result.Some.0.1": "", "result1.Err.0": "",

		"arg0.Foo": field, "recv.Foo": field, "result.Foo": field, "result1.Foo": field, "result[].Foo": field,
		"arg0[].Foo": field, "arg0.Value": field, "arg0.contents": field, "result.error": field,
		"arg0.Foo.value": field, "arg0.value.Foo": field, "arg0.Foo.content": field, "result.0.Foo": field,
		"arg0.Foo[]": field, "arg0.Some.0": field, `arg0."Foo"`: field, `result."value"`: field,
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
