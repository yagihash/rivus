package taint

import (
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/yagihash/rivus/internal/testutil"
)

// A flow from a field (`from: arg0.URL`) moves what the field holds and nothing of the fields beside it, also where the
// whole argument is a source and where the call is in a function that is summarized.
func TestFlowFromAField(t *testing.T) {
	data, err := os.ReadFile(testutil.Testdata() + "/cases/fromfield/fromfield.go")
	if err != nil {
		t.Fatal(err)
	}
	const rows = `model: a/b
language: go
entries:
- function: zz.Get
  value_from: [{label: http.request, at: result}]
- function: zz.GetReq
  value_from: [{label: http.request, at: result}]
- function: zz.GetPtr
  value_from: [{label: http.request, at: result}]
- function: zz.URLOf
  moves: [{from: arg0.URL, to: result}]
- function: zz.URLPtr
  moves: [{from: arg0.URL, to: result}]
- function: zz.NestedOf
  moves: [{from: arg0.In.URL, to: result}]
- function: zz.HostOf
  moves: [{from: arg0.Base.Host, to: result}]
- function: zz.PromotedOf
  moves: [{from: arg0.Host, to: result}]
- function: zz.ValueOf
  moves: [{from: 'arg0."value"', to: result}]
- function: zz.Second
  moves: [{from: arg0.URL, to: result1}]
- function: zz.Into
  moves: [{from: arg0.URL, to: arg1}]
- function: (*zz.Client).Addr_
  moves: [{from: recv.Addr, to: result}]
- function: (zz.Client).AddrValue
  moves: [{from: recv.Addr, to: result}]
- function: zz.Copy
  moves: [{from: arg1.Addr, to: arg0}]
- function: (*zz.Client).Take
  moves: [{from: arg0.URL, to: recv}]
`
	got := wholeSourceRun(t, map[string]string{"go.mod": "module zz\n\ngo 1.27\n", "zz.go": string(data)}, rows, ".")
	var want []string
	for _, line := range strings.Split(string(data), "\n") {
		if rest, ok := strings.CutPrefix(line, "func want"); ok {
			name, _, _ := strings.Cut(rest, "(")
			want = append(want, "want"+name)
		}
	}
	slices.Sort(want)
	if len(want) == 0 || !slices.Equal(got, want) {
		t.Errorf("missing %q\nextra %q", diffStrings(want, got), diffStrings(got, want))
	}
}
