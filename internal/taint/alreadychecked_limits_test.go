package taint

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/yagihash/rivus/internal/model"
)

const limitsSrc = `package zz

import (
	"io"
	"net/http"
)

// somewhere a response is written through an io.Writer, so an io.Writer may be one
func asWriter(w http.ResponseWriter) io.Writer { return w }

// Mk has no body: what it makes is made elsewhere
func Mk() io.Writer

func Sha() string       { return "" }
func In() string        { return "" }
func Safe(s string)     {}
func Emit(w io.Writer, s string) {}

type P struct {
	F0, F1, F2, F3, F4, F5, F6, F7, F8, F9, F10, F11, F12, F13, F14, F15, F16, F17, F18, F19, F20, F21, F22, F23, Other string
}

// the checked value and 23 fields are as many elements as an output holds
func full(p *P) string { return Sha() + p.F0 + p.F1 + p.F2 + p.F3 + p.F4 + p.F5 + p.F6 + p.F7 + p.F8 + p.F9 + p.F10 + p.F11 + p.F12 + p.F13 + p.F14 + p.F15 + p.F16 + p.F17 + p.F18 + p.F19 + p.F20 + p.F21 + p.F22 }

// one more field is one element too many
func over(p *P) string { return Sha() + p.F0 + p.F1 + p.F2 + p.F3 + p.F4 + p.F5 + p.F6 + p.F7 + p.F8 + p.F9 + p.F10 + p.F11 + p.F12 + p.F13 + p.F14 + p.F15 + p.F16 + p.F17 + p.F18 + p.F19 + p.F20 + p.F21 + p.F22 + p.F23 }

func atLimit() { p := &P{}; p.Other = In(); Safe(full(p)) }
func overLimit() { p := &P{}; p.Other = In(); Safe(over(p)) }

func put(s string) { Emit(Mk(), s) }
func undecided()   { put(Sha()) }

func copies() { a := Sha(); var b, c [1]string; b[0] = a; c[0] = b[0]; d := c; Safe(d[0]) }
`

const limitsModel = `model: a/b
language: go
labels:
  checks: [{name: a/check.x, means: x}]
entries:
- function: zz.Sha
  value_from: [{label: http.request, at: result0, already_checked: [{label: a/check.x, guaranteed_by: g}]}]
- function: zz.In
  value_from: [{label: http.request, at: result0}]
- function: zz.Safe
  used_as: [{label: sql.statement, at: arg0}]
- function: zz.Emit
  used_as: [{label: sql.statement, at: arg1, only_when: [{fact: argument_type_is, of: arg0, types: [net/http.ResponseWriter]}]}]
`

const limitsRules = `rules:
- rule: sql_injection
  pairs: [{pair: input, value_from: {any_except: [file.content]}, used_as: [{label: sql.statement}]}]
  not_reported_when_checked: [a/check.x]
`

// limitsRun loads limitsSrc and analyses it, with what zz.Sha says of its value or with nothing said of it.
func limitsRun(t *testing.T, claim bool, opts Options) *Result {
	t.Helper()
	return limitsAnalyze(t, limitsLoad(t), claim, opts)
}

// limitsLoad is limitsSrc loaded: what zz.Sha says of its value is of the rules, not of the program.
func limitsLoad(t *testing.T) *loaded {
	t.Helper()
	dir := t.TempDir()
	for name, data := range map[string]string{"go.mod": "module zz\n\ngo 1.27\n", "zz.go": limitsSrc, "zz.s": ""} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(data), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return loadIR(t, dir, "./...")
}

func limitsAnalyze(t *testing.T, l *loaded, claim bool, opts Options) *Result {
	t.Helper()
	m := limitsModel
	if !claim {
		m = strings.Replace(m, ", already_checked: [{label: a/check.x, guaranteed_by: g}]", "", 1)
	}
	rules := model.Merge(layeredSets(t, map[string]string{"m.yaml": m, "r.yaml": limitsRules})...)
	if err := rules.Validate(); err != nil {
		t.Fatal(err)
	}
	return l.engine(l.sites(rules), rules, opts).Run()
}

func notes(res *Result, prefix string) []string {
	var out []string
	for _, u := range res.Uncertainties {
		if strings.HasPrefix(u.Detail, prefix) {
			out = append(out, fmt.Sprintf("%s %s", u.Func, u.Detail))
		}
	}
	slices.Sort(out)
	return out
}

func sinkFuncs(res *Result) []string {
	var out []string
	for _, f := range res.Findings {
		out = append(out, f.Sink.Func)
	}
	slices.Sort(out)
	return slices.Compact(out)
}

// The second value that already_checked sends along takes nothing from the real values and says nothing of its own: no
// limit counts it, and no note is made of it.
func TestAlreadyCheckedSecondValueIsNotCounted(t *testing.T) {
	res := limitsRun(t, true, DefaultOptions())
	// only the output that has one field too many is widened, and only there does the other field's value get out
	if got, want := sinkFuncs(res), []string{"zz.overLimit"}; !slices.Equal(got, want) {
		t.Errorf("findings at %q, want %q", got, want)
	}
	if got := notes(res, "out_limit:"); len(got) != 1 || !strings.Contains(got[0], "in 1 functions") {
		t.Errorf("out_limit notes %q, want one for one function", got)
	}
	if got := notes(res, "tainted data is given to"); len(got) != 0 {
		t.Errorf("a checked value gives %q", got)
	}
	// without already_checked the value is tainted data, and the note is there
	if got := notes(limitsRun(t, false, DefaultOptions()), "tainted data is given to"); len(got) != 1 {
		t.Errorf("notes %q, want one", got)
	}
}

// The budget cuts the same functions with and without already_checked: a checked value and a value are one element
// each, and the second value is not counted.
func TestAlreadyCheckedSecondValueIsNotInTheBudget(t *testing.T) {
	t.Parallel()
	l := limitsLoad(t)
	cut := false
	for budget := 1; budget <= 60; budget++ {
		opts := DefaultOptions()
		opts.Budget = budget
		claimed, plain := notes(limitsAnalyze(t, l, true, opts), "budget:"), notes(limitsAnalyze(t, l, false, opts), "budget:")
		cut = cut || len(plain) > 0
		if !slices.Equal(claimed, plain) {
			t.Fatalf("budget %d: cut with already_checked %q, without %q", budget, claimed, plain)
		}
		if len(plain) == 0 {
			break
		}
	}
	if !cut {
		t.Fatal("no budget cut a function")
	}
}

// The limits that a whole analysis does not easily reach count the elements the same way.
func TestAlreadyCheckedSecondValueIsNotAnElement(t *testing.T) {
	second, real := RealElem("l", uncheckedPrefix+"site"), RealElem("l", "site")
	if got := countedElems(Set{second: nil, real: nil}); got != 1 {
		t.Errorf("countedElems = %d, want 1", got)
	}
	// a function whose only value is a second one has no flow that the guard_limit note would be about
	for e, want := range map[Elem]bool{second: false, real: true} {
		sum := &Summary{Outputs: []Output{{Elems: []OutElem{{E: e}}}}}
		if got := sanitizes(sum); got != want {
			t.Errorf("sanitizes(%s) = %t, want %t", e.Origin(), got, want)
		}
	}
}
