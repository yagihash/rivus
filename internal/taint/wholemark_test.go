package taint

import (
	"fmt"
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/yagihash/rivus/internal/testutil"
)

// The mark of a value whose type is forgotten crosses any number of calls, so a field with a rule of its own is found
// behind them as it is in one function (testdata/go/cases/absorbwhole/crosscalls.go). Without the mark (Plain) the rule
// keeps the field out, and without the rule every field is found.
func TestWholeMarkCrossesCalls(t *testing.T) {
	// wholeSourceRun names the functions of zz.go: the two files are read as one
	var src string
	for i, name := range []string{"absorbwhole.go", "crosscalls.go"} {
		data, err := os.ReadFile(testutil.Testdata() + "/cases/absorbwhole/" + name)
		if err != nil {
			t.Fatal(err)
		}
		if i > 0 {
			_, after, _ := strings.Cut(string(data), "package absorbwhole\n")
			data = []byte(after)
		}
		src += string(data)
	}
	files := map[string]string{"go.mod": "module zz\n\ngo 1.27\n", "zz.go": src}
	const source = `model: a/b
language: go
entries:
- function: zz.Get
  value_from: [{label: http.request, at: result0}]
- function: zz.Move
  moves: [{from: arg0, to: result0}]
`
	const hostRow = `- field: zz.Box.Host
  value_from: none
`
	for _, row := range []bool{true, false} {
		t.Run(fmt.Sprintf("hostRow=%v", row), func(t *testing.T) {
			file := source
			if row {
				file += hostRow
			}
			got := wholeSourceRun(t, files, file, ".")
			var want []string
			for _, shape := range []string{"ret", "arg", "clo"} {
				for _, callee := range []string{"Opaque", "Move", "Plain"} {
					for depth := range 4 {
						for _, field := range []string{"Host", "Path"} {
							if !row || callee != "Plain" || field != "Host" {
								want = append(want, fmt.Sprintf("%s%s%d%s", shape, callee, depth, field))
							}
						}
					}
				}
			}
			want = append(want, "recFrame0Host", "recFrame0Path")
			// the functions of absorbwhole.go are TestAbsorbKeepsTheCollectedPart's
			got = slices.DeleteFunc(got, func(n string) bool {
				return len(n) < 5 || n[:3] != "ret" && n[:3] != "arg" && n[:3] != "clo" && n[:3] != "rec"
			})
			slices.Sort(want)
			if !slices.Equal(got, want) {
				t.Errorf("missing %q\nextra %q", diffStrings(want, got), diffStrings(got, want))
			}
		})
	}
}

func diffStrings(a, b []string) []string {
	var out []string
	for _, x := range a {
		if !slices.Contains(b, x) {
			out = append(out, x)
		}
	}
	return out
}
