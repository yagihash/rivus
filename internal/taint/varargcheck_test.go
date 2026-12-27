package taint

import (
	"slices"
	"strings"
	"testing"

	"github.com/yagihash/rivus/internal/model"
)

// A check on one variadic argument leaves what is written to the others to be reported.
func TestCheckOnOneVariadicArgumentKeepsTheOthers(t *testing.T) {
	const src = `package zz

import (
	"fmt"
	"os"
)

func Use() {
	var a, b string
	fmt.Sscan(os.Getenv("y"), &a, &b)
	os.Remove(a) // first
	os.Remove(b) // second
}
`
	lines := map[int]string{}
	for i, l := range strings.Split(src, "\n") {
		if _, name, ok := strings.Cut(l, "// "); ok {
			lines[i+1] = name
		}
	}
	for _, c := range []struct {
		name, moves, at string
		want            []string // the uses that are reported
	}{
		{"one element", "{from: arg0, to: vararg0}, {from: arg0, to: vararg1}", "vararg0", []string{"second"}},
		{"the other element", "{from: arg0, to: vararg0}, {from: arg0, to: vararg1}", "vararg1", []string{"first"}},
		{"every element", "{from: arg0, to: vararg0}, {from: arg0, to: vararg1}", "varargs", nil},
		{"a move to every element", "{from: arg0, to: varargs}", "vararg1", nil},
		{"a move to every element, checked as such", "{from: arg0, to: varargs}", "varargs", nil},
	} {
		t.Run(c.name, func(t *testing.T) {
			sets := layeredSets(t, map[string]string{
				"m.yaml":             ownRowsSources,
				"bundled-rules.yaml": ownRowsRules,
				"c.yaml": "model: t/scan\nlanguage: go\nentries:\n- function: fmt.Sscan\n  moves: [" + c.moves + "]\n" +
					"  adds_check: [{label: checked.for_every_rule, at: " + c.at + "}]\n",
			})
			var got []string
			for _, f := range runGo(t, src, model.Merge(sets...), nil, 1).Findings {
				got = append(got, lines[f.Sink.Position.Line])
			}
			slices.Sort(got)
			if !slices.Equal(got, c.want) {
				t.Errorf("reported %v, want %v", got, c.want)
			}
		})
	}
}
