package ir_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/yagihash/rivus/internal/ir"
)

// The end of a function means something only beside its start: a stream that states another one is refused, by both readers.
func TestReadRefusesAnEndThatDoesNotFollowTheStart(t *testing.T) {
	t.Parallel()
	const start = `"pos":{"file":"a.dart","line":10,"col":3},`
	for _, c := range []struct {
		name, places string
		ok           bool
	}{
		{"a later line", start + `"end":{"file":"a.dart","line":15,"col":2}`, true},
		{"the same line", start + `"end":{"file":"a.dart","line":10,"col":9}`, true},
		{"no end", `"pos":{"file":"a.dart","line":10,"col":3}`, true},
		{"the file of the function fills both", `"file":"a.dart","pos":{"line":10,"col":3},"end":{"line":15,"col":2}`, true},
		{"another file", start + `"end":{"file":"b.dart","line":90,"col":2}`, false},
		{"an earlier line", start + `"end":{"file":"a.dart","line":3,"col":2}`, false},
		{"a negative line", start + `"end":{"file":"a.dart","line":-3,"col":2}`, false},
		{"a negative column", start + `"end":{"file":"a.dart","line":15,"col":-2}`, false},
		{"only a file", start + `"end":{"file":"a.dart"}`, false},
		{"no start", `"end":{"file":"a.dart","line":15,"col":2}`, false},
		{"a start with no line", `"pos":{"file":"a.dart"},"end":{"file":"a.dart","line":15,"col":2}`, false},
	} {
		stream := fmt.Sprintf(`{"schema_version":%q}`+"\n"+`{"kind":"func","func":{"id":"f","blocks":[{"id":0,"term":{"kind":"return"}}],%s}}`+"\n", ir.SchemaVersion, c.places)
		_, whole := ir.Read(strings.NewReader(stream))
		_, each := ir.ReadFuncs(strings.NewReader(stream), func(*ir.Func) error { return nil })
		for reader, err := range map[string]error{"Read": whole, "ReadFuncs": each} {
			if c.ok && err != nil || !c.ok && (err == nil || !strings.Contains(err.Error(), "function f: the end")) {
				t.Errorf("%s: %s: %v", c.name, reader, err)
			}
		}
	}
}
