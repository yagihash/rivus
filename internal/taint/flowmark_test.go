package taint

import (
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/yagihash/rivus/internal/model"
	"github.com/yagihash/rivus/internal/sites"
)

// every mark an element can have
var allMarks = []flowMark{0, markWidened, markGuessed, markWidened | markGuessed, markWidenedThenGuessed}

func TestFlowMarkThen(t *testing.T) {
	const w, g, d = markWidened, markGuessed, markWidenedThenGuessed
	for _, c := range []struct{ first, later, want flowMark }{
		{0, w, w}, {0, g, g}, {0, 0, 0},
		{w, g, d},         // widened, then guessed
		{g, w, g | w},     // guessed, then widened: not the third mark
		{g | w, g, d},     // and guessed again after that
		{w, w, w},         //
		{g, g, g},         //
		{w, g | w, d},     // a callee that guessed and then widened what the caller had widened
		{g, g | w, g | w}, //
		{d, w, d}, {d, g, d}, {0, d, d}, {w, d, d},
	} {
		if got := c.first.then(c.later); got != c.want {
			t.Errorf("%q then %q = %q, want %q", c.first, c.later, got, c.want)
		}
	}
}

// One entry for two ways says the same as two entries would: after any steps before and after, the entry is widened and
// then guessed exactly when both ways are, whether the steps are what happened in a caller or in a callee.
func TestFlowMarkMeetKeepsTheAnswer(t *testing.T) {
	d := func(m flowMark) bool { return m == markWidenedThenGuessed }
	for _, a := range allMarks {
		for _, b := range allMarks {
			for _, x := range allMarks {
				for _, y := range allMarks {
					met := x.then(a.meet(b)).then(y)
					if want := d(x.then(a).then(y)) && d(x.then(b).then(y)); d(met) != want {
						t.Errorf("%q, the ways %q and %q, then %q: widened then guessed = %t, want %t", x, a, b, y, d(met), want)
					}
				}
			}
		}
	}
}

// markModule has a call that is not followed (G has no implementation) and a write that is cut at the depth limit (deep).
const markModule = `package zz

import "strconv"

type G interface{ G(string) string }

type L4 struct{ v string }
type L3 struct{ d *L4 }
type L2 struct{ c *L3 }
type L1 struct{ b *L2 }
type Top struct{ a *L1 }

func deep(v string) *Top { return &Top{a: &L1{b: &L2{c: &L3{d: &L4{v: v}}}}} }

func read(t *Top) string { return t.a.b.c.d.v }

func plain(s string) string { return s }

func guessed(x G, s string) string { return x.G(s) }

func widenedThenGuessed(x G, s string) string { return x.G(deep(s).a.b.c.d.v) }

func guessedThenWidened(x G, s string) *Top { return deep(x.G(s)) }

func guessedWidenedGuessed(x G, s string) string { return x.G(read(guessedThenWidened(x, s))) }

// the caller widened, the callee guesses
func guessesWhatWasWidened(x G, s string) string { return guessed(x, read(deep(s))) }

// the callee widened, the caller guesses
func widenedByCallee(s string) string { return read(deep(s)) }
func guessesAfterCallee(x G, s string) string { return x.G(widenedByCallee(s)) }

func sink(s string) {}

func sinkPlain(s string)                { sink(s) }
func sinkGuessed(x G, s string)         { sink(x.G(s)) }
func sinkWidened(s string)              { sink(read(deep(s))) }
func sinkWidenedThenGuessed(x G, s string) { sink(x.G(read(deep(s)))) }
func callsSinkGuessed(x G, s string)    { sinkGuessed(x, read(deep(s))) }

// a model moves the mark with the value
func modeled(x G, s string) string { return strconv.Quote(x.G(s)) }

// an output with more elements than it holds is widened
type Big struct {
	f0 string
	f1 string
	f2 string
	f3 string
	f4 string
	f5 string
	f6 string
	f7 string
	f8 string
	f9 string
	f10 string
	f11 string
	f12 string
	f13 string
	f14 string
	f15 string
	f16 string
	f17 string
	f18 string
	f19 string
	f20 string
	f21 string
	f22 string
	f23 string
	f24 string
	f25 string
	f26 string
	f27 string
	f28 string
	f29 string
}

func many(b *Big, i int) string {
	v := ""
	switch i {
	case 0:
		v = b.f0
	case 1:
		v = b.f1
	case 2:
		v = b.f2
	case 3:
		v = b.f3
	case 4:
		v = b.f4
	case 5:
		v = b.f5
	case 6:
		v = b.f6
	case 7:
		v = b.f7
	case 8:
		v = b.f8
	case 9:
		v = b.f9
	case 10:
		v = b.f10
	case 11:
		v = b.f11
	case 12:
		v = b.f12
	case 13:
		v = b.f13
	case 14:
		v = b.f14
	case 15:
		v = b.f15
	case 16:
		v = b.f16
	case 17:
		v = b.f17
	case 18:
		v = b.f18
	case 19:
		v = b.f19
	case 20:
		v = b.f20
	case 21:
		v = b.f21
	case 22:
		v = b.f22
	case 23:
		v = b.f23
	case 24:
		v = b.f24
	case 25:
		v = b.f25
	case 26:
		v = b.f26
	case 27:
		v = b.f27
	case 28:
		v = b.f28
	case 29:
		v = b.f29
	}
	return v
}

// the callee reads two cells of its caller that hold one element, by a marked way and by an unmarked one
type Pair struct{ a, b string }
type H interface{ H(*Pair) string }

func viaH(h H, p *Pair) string { return h.H(p) }

func twoCells(h H, x G, s string) string {
	p := &Pair{}
	p.a = x.G(read(deep(s)))
	p.b = s
	return viaH(h, p)
}

// one way without a mark takes the mark away
func either(x G, s string, b bool) string {
	r := x.G(read(deep(s)))
	if b {
		r = s
	}
	return r
}
`

func markRun(t *testing.T, src string, rules *model.Rules, marking bool) (*Engine, *Result) {
	t.Helper()
	l := loadModule(t, src)
	opts := DefaultOptions()
	if marking {
		// no sinks of dependencies: only the marks of such a run
		opts.DependencySinks = &DependencySinks{Sites: &sites.Result{}, Limit: DefaultDependencySinkLimit}
	}
	e := l.engine(l.sites(rules), rules, opts)
	return e, e.Run()
}

func markRules() *model.Rules {
	r := emptyRules()
	r.Propagators = map[string][]model.Propagator{"strconv.Quote": {{Symbol: "strconv.Quote", Flows: []model.Flow{{From: "arg0", To: "result"}}}}}
	r.CallSources = map[string][]model.Source{"zz.input": {{Kind: model.KindCallResult, Symbol: "zz.input", Labels: []string{"http_param"}}}}
	r.Sinks["zz.sink"] = []model.Sink{{Symbol: "zz.sink", Args: []int{0}}}
	return r
}

// summaryMarks is, for the function zz.name, the marks of the elements of the parameter p in its first result and in its
// sinks ("none" for an element without a mark).
func summaryMarks(t *testing.T, e *Engine, name string, p int32) (result, sink []string) {
	t.Helper()
	text := func(m flowMark) string {
		if m == 0 {
			return "none"
		}
		return m.String()
	}
	for fn, sum := range e.summaries {
		if fn.ID != "zz."+name {
			continue
		}
		for _, o := range sum.Outputs {
			for _, oe := range o.Elems {
				if o.Kind == OutResult && oe.E.Kind == Param && oe.E.Param == p {
					result = append(result, text(oe.mark))
				}
			}
		}
		for _, k := range sum.Sinks {
			if k.Elem.Param == p {
				sink = append(sink, text(k.mark))
			}
		}
		return result, sink
	}
	t.Fatalf("no summary of %s", name)
	return nil, nil
}

func TestFlowMarksOfSummaries(t *testing.T) {
	on, _ := markRun(t, markModule, markRules(), true)
	off, _ := markRun(t, markModule, markRules(), false)
	for _, c := range []struct {
		fn    string
		param int32
		sink  bool
		want  string // of every element
	}{
		{"plain", 0, false, "none"},
		{"guessed", 1, false, "guessed"},
		{"widenedByCallee", 0, false, "widened"},
		{"widenedThenGuessed", 1, false, "widened_then_guessed"},
		{"guessedThenWidened", 1, false, "guessed,widened"},
		{"guessedWidenedGuessed", 1, false, "widened_then_guessed"},
		{"guessesWhatWasWidened", 1, false, "widened_then_guessed"},
		{"guessesAfterCallee", 1, false, "widened_then_guessed"},
		{"either", 1, false, "none"},
		{"modeled", 1, false, "guessed"},
		{"many", 0, false, "widened"},
		{"twoCells", 2, false, "guessed"},
		{"sinkPlain", 0, true, "none"},
		{"sinkGuessed", 1, true, "guessed"},
		{"sinkWidened", 0, true, "widened"},
		{"sinkWidenedThenGuessed", 1, true, "widened_then_guessed"},
		{"callsSinkGuessed", 1, true, "widened_then_guessed"},
	} {
		for _, run := range []struct {
			e    *Engine
			want string
		}{{on, c.want}, {off, "none"}} {
			got, sink := summaryMarks(t, run.e, c.fn, c.param)
			if c.sink {
				got = sink
			}
			if len(got) == 0 {
				t.Errorf("%s: no element of parameter %d", c.fn, c.param)
			}
			for _, m := range got {
				if m != run.want {
					t.Errorf("%s (marks carried: %t): %v, want all %q", c.fn, run.e == on, got, run.want)
					break
				}
			}
		}
	}
}

// What a run finds and notes does not change when it carries marks, also where a value reaches one cell or one sink both
// by a marked way and by an unmarked one.
func TestFlowMarksChangeNoFindingAndNoNote(t *testing.T) {
	src := markModule + `
func input() string { return "" }

func run(x G, b bool) {
	v := input()
	t := &Top{a: &L1{b: &L2{c: &L3{d: &L4{v: v}}}}}
	sink(x.G(t.a.b.c.d.v))
	next(x, v)
	for i := 0; i < 2; i++ {
		t.a.b.c.d.v = x.G(t.a.b.c.d.v)
		sink(t.a.b.c.d.v)
	}
	sink(either(x, v, b))
	sinkWidenedThenGuessed(x, v)
	callsSinkGuessed(x, v)
}

func next(x G, v string) {
	t := deep(v)
	sink(x.G(t.a.b.c.d.v))
	sink(x.G(v))
	t.a.b.c.d.v = v
	sink(x.G(read(t)))
}
`
	report := func(res *Result) string {
		b, err := json.MarshalIndent(struct {
			F []*Finding
			U []*Uncertainty
		}{res.Findings, res.Uncertainties}, "", " ")
		if err != nil {
			t.Fatal(err)
		}
		return string(b)
	}
	_, off := markRun(t, src, markRules(), false)
	e, on := markRun(t, src, markRules(), true)
	if a, b := report(off), report(on); a != b {
		t.Errorf("without marks:\n%s\nwith:\n%s", a, b)
	}
	if len(off.Findings) == 0 || !strings.Contains(report(off), KindAccessPathTruncated) {
		t.Fatalf("the module gives no finding with a cut to compare: %s", report(off))
	}
	marked := 0
	for _, sum := range e.summaries {
		for _, k := range sum.Sinks {
			if k.mark != 0 {
				marked++
			}
		}
	}
	if marked == 0 {
		t.Error("no way to a sink has a mark: the run compares nothing")
	}
}

// No mark stays higher than what all ways have in common. A mark that gets lower adds no element: copies are gone over
// again, and a call that reads it is applied again (its result, the ways to a sink in it or at it, a model, a closure
// that is applied where it is made). The marks of what no lower one reaches stay.
func TestFlowMarkIsLoweredByAPassOfItsOwn(t *testing.T) {
	for _, c := range []struct {
		name, body, ret string
		sink            bool // the marks to look at are those of the ways to a sink, not of the result
	}{
		{name: "copies", ret: "a"},
		{name: "callee result", body: "r = plain(a)", ret: "r"},
		{name: "sink in a callee", body: "sinkPlain(a)", ret: "r", sink: true},
		{name: "direct sink", body: "sink(a)", ret: "r", sink: true},
		{name: "model", body: "r = strconv.Quote(a)", ret: "r"},
		{name: "closure", body: "keep = func() { sink(a) }", ret: "r", sink: true},
	} {
		t.Run(c.name, func(t *testing.T) {
			src := markModule + `
var sum byte

var keep func()

func input() string { return "" }

// the value without a mark reaches a by way of b, one pass after b got it from c
func around(x G, s string, n int, other string) string {
	sink(x.G(other))
	marked := x.G(read(deep(s)))
	a, b, c := marked, marked, marked
	r := ""
	_ = r
	for i := 0; i < n; i++ {
		sum = s[i]
		` + c.body + `
		a = b
		b = c
		c = s
	}
	return ` + c.ret + `
}
`
			on, onRes := markRun(t, src, markRules(), true)
			_, offRes := markRun(t, src, markRules(), false)
			got, sinks := summaryMarks(t, on, "around", 1)
			if c.sink {
				got = sinks
			}
			if len(got) == 0 || slices.ContainsFunc(got, func(m string) bool { return m != "none" }) {
				t.Errorf("around: %v, want no mark", got)
			}
			if _, apart := summaryMarks(t, on, "around", 3); len(apart) == 0 || slices.ContainsFunc(apart, func(m string) bool { return m != "guessed" }) {
				t.Errorf("around, the parameter that nothing lowers: %v, want guessed", apart)
			}
			chars := func(res *Result) (n int) {
				for _, c := range res.NumericStops {
					n += c.Char
				}
				return n
			}
			if chars(offRes) == 0 {
				t.Fatal("the module stops nothing at a character read: nothing to count")
			}
			if a, b := chars(offRes), chars(onRes); a != b {
				t.Errorf("char reads: %d without marks, %d with", a, b)
			}
		})
	}
}

// A function that is left before its fixed point may not have handed a lower mark on, so it gives none: after the pass
// limit (more copies in a row than there are passes), and after any budget.
func TestFlowMarkOfAFunctionLeftBeforeItsFixedPoint(t *testing.T) {
	const n = 60
	var body strings.Builder
	for i := range n {
		fmt.Fprintf(&body, "\tv%d := marked\n", i)
	}
	body.WriteString("\tfor i := 0; i < len(s); i++ {\n")
	for i := range n - 1 {
		fmt.Fprintf(&body, "\t\tv%d = v%d\n", i, i+1)
	}
	fmt.Fprintf(&body, "\t\tv%d = s\n\t}\n\treturn v0\n}\n", n-1)
	l := loadModule(t, markModule+"\nfunc chain(x G, s string) string {\n\tmarked := x.G(read(deep(s)))\n"+body.String())
	rules := markRules()
	st := l.sites(rules)
	full := DefaultOptions().Budget
	// the small budgets cut the function at one place after another; the full one runs out of passes
	for _, budget := range []int{100, 150, 200, 300, 500, 1000, 2000, full} {
		opts := DefaultOptions()
		opts.Budget = budget
		opts.DependencySinks = &DependencySinks{Sites: &sites.Result{}, Limit: DefaultDependencySinkLimit}
		e := l.engine(st, rules, opts)
		e.Run()
		got, _ := summaryMarks(t, e, "chain", 1)
		if budget == full && len(got) == 0 {
			t.Fatal("chain gives nothing: nothing to look at")
		}
		if slices.ContainsFunc(got, func(m string) bool { return m != "none" }) {
			t.Errorf("budget %d: %v, want no mark", budget, got)
		}
	}
}

// Every note that says a value was widened counts as one.
func TestSaysWidened(t *testing.T) {
	for _, c := range []struct {
		kind, detail string
		want         bool
	}{
		{KindAccessPathTruncated, "", true},
		{KindDepthLimit, outWidenedDetail, true},
		{KindDepthLimit, cellWidenedDetail, true},
		{KindDepthLimit, "guard_limit: …", false},
		{KindUnmodeledLibraryCall, "", false},
	} {
		if got := saysWidened(&Uncertainty{Kind: c.kind, Detail: c.detail}); got != c.want {
			t.Errorf("%s %q: %t, want %t", c.kind, c.detail, got, c.want)
		}
	}
}

// A finding has the mark that every visit that found it gives, and none where a visit may have marked too high.
func TestFindingMarkAcrossVisits(t *testing.T) {
	const d = markWidenedThenGuessed
	k := findingKey{"source", "sink"}
	visit := func(m flowMark, stale bool) *state {
		return &state{staleMarks: stale, findings: map[findingKey]*rawFinding{k: {mark: m, labels: map[string]bool{}}}}
	}
	none := func(stale bool) *state { return &state{staleMarks: stale} }
	for _, c := range []struct {
		name      string
		now, prev *state
		want      flowMark
	}{
		{"both marked", visit(d, false), visit(d, false), d},
		{"the earlier one is not", visit(d, false), visit(0, false), 0},
		{"the later one is not", visit(0, false), visit(d, false), 0},
		{"only the earlier one found it", none(false), visit(d, false), d},
		{"only the earlier one, too high", none(false), visit(d, true), 0},
		{"the earlier one is too high", visit(d, false), visit(d, true), 0},
		{"the later one is too high", visit(d, true), visit(d, false), 0},
	} {
		keepEarlier(c.now, c.prev)
		if got := c.now.findings[k].markIn(c.now.staleMarks); got != c.want {
			t.Errorf("%s: mark %q, want %q", c.name, got, c.want)
		}
	}
}
