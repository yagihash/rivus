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

// A check on one variadic argument of a function whose body is read leaves what the body writes to the others to be reported.
// The body does not tell the elements apart, so out[0] alone and every element give the same answer.
func TestCheckOnOneVariadicArgumentBesideABody(t *testing.T) {
	const src = `package zz

func Src() string { return "" }
func Sink(s string) {}

func FillAll(s string, out ...*string) {
	for _, o := range out {
		*o = s
	}
}

func FillFirst(s string, out ...*string) { *out[0] = s }

type T struct{}

func (T) Fill(s string, out ...*string) {
	for _, o := range out {
		*o = s
	}
}

func Use() {
	var a, b string
	CALL
	Sink(a) // a
	Sink(b) // b
}
`
	const direct, spread = "(Src(), &a, &b)", "(Src(), []*string{&a, &b}...)"
	run := func(t *testing.T, call, fn, at string) []string {
		src := strings.Replace(src, "CALL", call, 1)
		lines := map[int]string{}
		for i, l := range strings.Split(src, "\n") {
			if _, name, ok := strings.Cut(l, "// "); ok {
				lines[i+1] = name
			}
		}
		rows := "model: t/va\nlanguage: go\nentries:\n" +
			"- function: zz.Src\n  value_from: [{label: http.request, at: result}]\n" +
			"- function: zz.Sink\n  used_as: [{label: file.path, at: arg0}]\n"
		if at != "" {
			// the row moves to the place that it checks only, so that what is reported of the others is what the body writes
			to := at
			if moveTo, checkAt, ok := strings.Cut(at, " "); ok {
				to, at = moveTo, checkAt
			}
			rows += "- function: " + fn + "\n  moves: [{from: arg0, to: " + to + "}]\n  adds_check: [{label: checked.for_every_rule, at: " + at + "}]\n"
		}
		sets := layeredSets(t, map[string]string{"c.yaml": rows, "bundled-rules.yaml": ownRowsRules})
		var got []string
		for _, f := range runGo(t, src, model.Merge(sets...), nil, 1).Findings {
			got = append(got, lines[f.Sink.Position.Line])
		}
		slices.Sort(got)
		return slices.Compact(got)
	}
	both := []string{"a", "b"}
	type tc struct {
		name, call, fn, at string
		want               []string
	}
	var cases []tc
	for _, body := range []string{"FillAll", "FillFirst"} {
		for _, args := range []struct{ name, args string }{{"direct", direct}, {"spread", spread}} {
			for _, c := range []struct {
				at   string
				want []string
			}{{"vararg0", []string{"b"}}, {"vararg1", []string{"a"}}, {"varargs", nil}} {
				cases = append(cases, tc{body + " " + args.name + " " + c.at, body + args.args, "zz." + body, c.at, c.want})
			}
		}
	}
	cases = append(cases,
		tc{"no row", "FillAll" + direct, "", "", both},
		tc{"method vararg0", "T{}.Fill" + direct, "(zz.T).Fill", "vararg0", []string{"b"}},
		tc{"method varargs", "T{}.Fill" + direct, "(zz.T).Fill", "varargs", nil},
		tc{"checked at varargs, moved to one", "FillAll" + direct, "zz.FillAll", "vararg0 varargs", nil},
		tc{"one place twice", "FillAll(Src(), &a, &a)", "zz.FillAll", "vararg0", []string{"a"}},
		tc{"the slice is not made here", "p := []*string{&a, &b}\n\tFillAll(Src(), p...)\n\t_ = p[0]", "zz.FillAll", "vararg0", both},
		tc{"an element that is not given", "FillAll(Src(), &a, &b)", "zz.FillAll", "vararg2", both},
	)
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := run(t, c.call, c.fn, c.at); !slices.Equal(got, c.want) {
				t.Errorf("reported %v, want %v", got, c.want)
			}
		})
	}
}
