package taint

import (
	"fmt"
	"maps"
	"os"
	"runtime"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"testing"

	"github.com/yagihash/rivus/internal/sg"
	"github.com/yagihash/rivus/internal/testutil"
)

// An element that a summary loses (absorbWhole, dropRepeatedParts, widen) must add nothing: what a caller reads with it
// must be read with the elements that stay. The check reads both with expandParam itself, against cells that hold a source at
// every path, so that no rule of what an element reads is written here a second time.

// absorbAnswer is one source that a caller finds with an element of a summary.
type absorbAnswer struct {
	origin    string // the cell that holds the source
	caps      string // the steps that hold a captured value on the way down: the source stays below them (summary apply)
	typed     bool   // the source keeps its type: a field rule of its own drops it (wholesource.go)
	char      bool
	enclosing bool // read from a cell above the path that was read
}

// coversButType reports whether y says all that x says, leaving the type aside.
func (y absorbAnswer) coversButType(x absorbAnswer) bool {
	return y.origin == x.origin && y.caps == x.caps && (y.char || !x.char)
}

// says reports whether y says all that x says: nothing less, and no type that x has not.
func (y absorbAnswer) says(x absorbAnswer) bool { return y.coversButType(x) && (!y.typed || x.typed) }

// absorbSource is the part of an answer that only an answer with the same one can say.
type absorbSource struct{ origin, caps string }

// absorbForms are which of the four forms of typed and char there are among the answers of one source, a bit each.
type absorbForms uint8

func (f *absorbForms) add(y absorbAnswer) {
	n := 0
	if y.typed {
		n = 2
	}
	if y.char {
		n++
	}
	*f |= 1 << n
}

// say reports whether an answer of one of the forms, of the source of x, says x.
func (f absorbForms) say(x absorbAnswer) bool {
	for n := range 4 {
		if f&(1<<n) != 0 && (absorbAnswer{origin: x.origin, caps: x.caps, typed: n&2 != 0, char: n&1 != 0}).says(x) {
			return true
		}
	}
	return false
}

// absorbException is a difference that is known and accepted.
type absorbException struct {
	name, reason string
	// is reports whether the loss is this exception; kept are the answers that stay.
	is func(l absorbLoss, kept []absorbAnswer) bool
}

var absorbExceptions = []absorbException{{
	name: "type forgotten below a field",
	reason: "a part without #w forgets the type of a source when it reads below a field of the cell that holds it; " +
		"a whole without the mark still takes such a part (readingToo)",
	is: func(l absorbLoss, kept []absorbAnswer) bool {
		return !l.removed.whole && l.missing.enclosing && !l.missing.typed && slices.ContainsFunc(kept, func(y absorbAnswer) bool {
			return y.coversButType(l.missing)
		})
	},
}}

// absorbCaller is a caller with a source in each cell of one parameter.
type absorbCaller struct {
	s     *state
	argv  []*sg.Value
	cache map[Elem][]absorbAnswer
}

func newAbsorbCaller(t *testing.T, cells []string) *absorbCaller {
	t.Helper()
	arg := &sg.Value{Kind: sg.KParam}
	eng := &Engine{opts: DefaultOptions(), rules: testutil.Rules(t), namedFields: map[string]map[string]bool{"T": {"named": true}}}
	eng.opts.K, eng.opts.KGiven = 16, true // no path is cut: the cells are told apart to their ends
	s := eng.newState(&sg.Func{ID: "p.caller"})
	m := map[string]Set{}
	for _, p := range cells {
		e := RealElem("l", "cell "+p)
		e.path = intern("T")
		m[p] = Set{e: nil}
	}
	s.cells[own(arg)] = m
	return &absorbCaller{s: s, argv: []*sg.Value{arg}, cache: map[Elem][]absorbAnswer{}}
}

// read is what the caller finds with the element e of a parameter. Which parameter it is and the sanitizer operations do
// not matter: what takes a part has those of the part.
func (c *absorbCaller) read(e Elem) []absorbAnswer {
	e = e.withChecks(0)
	e.Param = 0
	if a, ok := c.cache[e]; ok {
		return a
	}
	var out []absorbAnswer
	for _, x := range c.s.expandParam(e, c.argv, true) {
		var caps []string
		for _, seg := range strings.Split(x.Rel, "/") {
			if strings.HasPrefix(seg, "cap:") {
				caps = append(caps, seg)
			}
		}
		out = append(out, absorbAnswer{
			origin: x.E.Origin(), caps: strings.Join(caps, "/"), typed: x.E.path != 0, char: x.E.char, enclosing: x.Enclosing,
		})
	}
	c.cache[e] = out
	return out
}

// absorbLoss is a removal after which the caller no longer finds something.
type absorbLoss struct {
	by      string
	list    []OutElem
	removed Elem
	missing absorbAnswer
}

func (l absorbLoss) String() string {
	var in []string
	for _, oe := range l.list {
		keep := ""
		if oe.KeepShape {
			keep = " keep-shape"
		}
		in = append(in, oe.E.String()+keep)
	}
	return fmt.Sprintf("%s of {%s} drops %s, and the caller loses: source in %q, caps %q, typed %v, char %v",
		l.by, strings.Join(in, ", "), l.removed, l.missing.origin, l.missing.caps, l.missing.typed, l.missing.char)
}

type absorbCheck struct {
	caller  *absorbCaller
	removed int
	excused map[string]int
	losses  map[string]absorbLoss // one of each kind: the smallest
	count   map[string]int
	// used again for each removal: the made elements have half a million of them, and what each allocated would be most
	// of the time of the check
	stays map[Elem]bool
	kept  []absorbAnswer
	forms map[absorbSource]absorbForms // of kept
}

func newAbsorbCheck(t *testing.T, cells []string) *absorbCheck {
	return &absorbCheck{
		caller: newAbsorbCaller(t, cells), excused: map[string]int{}, losses: map[string]absorbLoss{}, count: map[string]int{},
		stays: map[Elem]bool{}, forms: map[absorbSource]absorbForms{},
	}
}

func (c *absorbCheck) list(list []OutElem) {
	c.one("absorbWhole", list, absorbWhole(list))
	c.one("dropRepeatedParts", list, dropRepeatedParts(list))
	c.widened(list)
}

// widenPad are parts of another parameter, enough for widen to merge: they take nothing from the list beside them, as
// what stands for a part is of its parameter.
var widenPad = func() []OutElem {
	var out []OutElem
	for i := range maxOutElems + 1 {
		out = append(out, OutElem{E: ParamElem(1, "/pad"+itoa(i))})
	}
	return out
}()

func (c *absorbCheck) widened(list []OutElem) {
	padded := append(slices.Clip(list), widenPad...)
	got, _, _ := widen(padded, false, false, 0)
	c.one("widen", padded, got)
}

func (c *absorbCheck) one(by string, list, got []OutElem) {
	if len(got) == len(list) {
		return
	}
	clear(c.stays)
	for _, oe := range got {
		c.stays[oe.E] = true
	}
	read, of := false, int32(0)
	for _, oe := range list {
		if c.stays[oe.E] {
			continue
		}
		c.removed++
		if !read || oe.E.Param != of {
			// what stays of one parameter is read once for all that is removed of it in a row
			read, of = true, oe.E.Param
			c.readKept(got, of)
		}
		kept := c.kept
		for _, x := range c.caller.read(oe.E) {
			if c.forms[absorbSource{x.origin, x.caps}].say(x) {
				continue
			}
			l := absorbLoss{by, list, oe.E, x}
			if i := slices.IndexFunc(absorbExceptions, func(e absorbException) bool { return e.is(l, kept) }); i >= 0 {
				c.excused[absorbExceptions[i].name]++
				continue
			}
			c.lose(l, kept)
		}
	}
}

// readKept reads what the elements that stay of one parameter find.
func (c *absorbCheck) readKept(got []OutElem, param int32) {
	c.kept = c.kept[:0]
	clear(c.forms)
	for _, k := range got {
		if k.E.Kind == Param && k.E.Param == param {
			c.kept = append(c.kept, c.caller.read(k.E)...)
		}
	}
	for _, y := range c.kept {
		key := absorbSource{y.origin, y.caps}
		f := c.forms[key]
		f.add(y)
		c.forms[key] = f
	}
}

// lose keeps the smallest example of each kind of loss: by what drops and what the caller no longer has of the source.
func (c *absorbCheck) lose(l absorbLoss, kept []absorbAnswer) {
	what := "source"
	for _, y := range kept {
		switch {
		case y.origin != l.missing.origin || y.caps != l.missing.caps:
			continue
		case l.missing.char && !y.char:
			what = "char mark"
		case what == "source":
			what = "forgotten type"
		}
	}
	k := fmt.Sprintf("%s: %s lost", l.by, what)
	c.count[k]++
	c.keepSmallest(k, l)
}

func (c *absorbCheck) keepSmallest(k string, l absorbLoss) {
	if old, ok := c.losses[k]; !ok || len(l.String()) < len(old.String()) || len(l.String()) == len(old.String()) && l.String() < old.String() {
		c.losses[k] = l
	}
}

// merge adds what another check of the same cells found.
func (c *absorbCheck) merge(o *absorbCheck) {
	c.removed += o.removed
	for k, n := range o.excused {
		c.excused[k] += n
	}
	for k, n := range o.count {
		c.count[k] += n
	}
	for k, l := range o.losses {
		c.keepSmallest(k, l)
	}
}

func (c *absorbCheck) report(t *testing.T) {
	t.Helper()
	t.Logf("%d removals checked, excused: %v", c.removed, c.excused)
	for _, k := range slices.Sorted(func(yield func(string) bool) {
		for k := range c.losses {
			if !yield(k) {
				return
			}
		}
	}) {
		t.Errorf("%s (%d), e.g. %s", k, c.count[k], c.losses[k])
	}
}

// absorbMarks are all the elements of the parameter at a path: each combination of the marks that change what is read.
func absorbMarks(path string) []Elem {
	var out []Elem
	for m := range 8 {
		e := ParamElem(0, path)
		e.whole, e.bare, e.char = m&1 != 0, m&2 != 0, m&4 != 0
		out = append(out, e)
	}
	return out
}

// absorbPaths are the paths of up to n of the steps.
func absorbPaths(steps []string, n int) []string {
	out, last := []string{""}, []string{""}
	for range n {
		var next []string
		for _, p := range last {
			for _, s := range steps {
				next = append(next, p+s)
			}
		}
		out, last = append(out, next...), next
	}
	return out
}

func TestRemovedElementsAreReadByWhatStaysMade(t *testing.T) {
	t.Parallel()
	steps := []string{"/a", "/[]", "/#value", "/*", "/cap:h:0", "/cap:g:0"}
	paths := absorbPaths(steps, 3)
	c := newAbsorbCheck(t, paths)
	byFields := map[string][]string{} // by fieldSteps, what dropRepeatedParts counts the steps of a part by
	for _, p := range paths {
		k := strings.Join(fieldSteps(p), "/")
		byFields[k] = append(byFields[k], p)
	}
	// absorbWhole: an element and one at a path below it. Which of the two may take the other is for absorbWhole to say.
	for _, p := range paths {
		for i := 0; i < len(p); {
			w := p[:i]
			_, i = segAt(p, i)
			for _, we := range absorbMarks(w) {
				for _, pe := range absorbMarks(p) {
					for keep := range 4 {
						list := []OutElem{{E: we, KeepShape: keep&1 != 0}, {E: pe, KeepShape: keep&2 != 0}}
						c.one("absorbWhole", list, absorbWhole(list))
						if keep == 0 {
							c.widened(list)
						}
					}
				}
			}
		}
	}
	// dropRepeatedParts: a whole, a shorter part and a longer one. All keep the shape: it takes none that does not, and
	// KeepShape does not change what an element reads.
	for _, p := range paths {
		fields := fieldSteps(p)
		if len(fields) < 2 {
			continue
		}
		var shorter []string
		for n := 1; n < len(fields); n++ {
			shorter = append(shorter, byFields[strings.Join(fields[:n], "/")]...)
		}
		for _, w := range byFields[""] {
			for _, q := range shorter {
				for _, we := range absorbMarks(w) {
					for _, qe := range absorbMarks(q) {
						for _, pe := range absorbMarks(p) {
							list := []OutElem{{E: we, KeepShape: true}, {E: qe, KeepShape: true}, {E: pe, KeepShape: true}}
							c.one("dropRepeatedParts", list, dropRepeatedParts(list))
						}
					}
				}
			}
		}
	}
	for _, e := range absorbExceptions {
		if c.excused[e.name] == 0 {
			t.Errorf("exception %q excuses nothing any more (%s): remove it", e.name, e.reason)
		}
	}
	if c.removed == 0 {
		t.Fatal("nothing was removed: the check compared nothing")
	}
	c.report(t)
}

// absorbNotLoaded are the fixed cases that are a module of their own or do not load on purpose.
var absorbNotLoaded = []string{"allunread", "dupmain", "grpcnogen", "illtyped"}

// withWholes checks a list as it is and with a whole of the parameter in each combination of marks beside it.
func (c *absorbCheck) withWholes(list []OutElem) {
	c.list(list)
	wholes := map[Elem]bool{}
	for _, oe := range list {
		for _, w := range absorbMarks(capScope(oe.E.Path())) {
			w.Param, w.mods = oe.E.Param, oe.E.mods
			wholes[w] = true
		}
	}
	for w := range wholes {
		for _, keep := range []bool{false, true} {
			with := []OutElem{{E: w, KeepShape: keep}}
			for _, oe := range list {
				if oe.E != w {
					with = append(with, oe)
				}
			}
			c.list(with)
		}
	}
}

// The same for the elements of the summaries that the fixed cases end with, each output as it is and with a whole of the
// parameter in each combination of marks beside it: the parts that analysed code makes.
func TestRemovedElementsAreReadByWhatStaysFromCases(t *testing.T) {
	t.Parallel()
	entries, err := os.ReadDir(testutil.Testdata() + "/cases")
	if err != nil {
		t.Fatal(err)
	}
	var patterns []string
	for _, e := range entries {
		if e.IsDir() && !slices.Contains(absorbNotLoaded, e.Name()) {
			patterns = append(patterns, "./cases/"+e.Name()+"/...")
		}
	}
	prog := loadIR(t, testutil.Testdata(), patterns...)
	rules := testutil.Rules(t)
	rules.Expand(prog.gossa, 0)
	opts := DefaultOptions()
	opts.CharTaint = true
	eng := prog.engine(prog.sites(rules), rules, opts)
	eng.Run()

	var lists [][]OutElem
	cells := map[string]bool{"": true}
	seen := map[string]bool{}
	for _, sum := range eng.summaries {
		for _, o := range sum.Outputs {
			var list []OutElem
			for _, oe := range o.Elems {
				if oe.E.Kind == Param && !isFuncElem(oe.E) {
					list = append(list, oe)
				}
			}
			slices.SortFunc(list, func(a, b OutElem) int { return strings.Compare(a.E.String(), b.E.String()) })
			key := fmt.Sprint(list)
			if len(list) == 0 || seen[key] {
				continue
			}
			seen[key] = true
			lists = append(lists, list)
			for _, oe := range list {
				p := oe.E.Path()
				for i := 0; i < len(p); {
					_, end := segAt(p, i)
					cells[p[:end]] = true
					i = end
				}
				for _, below := range []string{"/a", "/#value", "/cap:h:0"} {
					cells[p+below] = true
				}
			}
		}
	}
	paths := slices.Collect(maps.Keys(cells))
	// The lists are shared out among checks that run at the same time. Each has a caller of its own: what expandParam keeps
	// in a state is written by one goroutine.
	checks := make([]*absorbCheck, min(runtime.GOMAXPROCS(0), 4))
	for i := range checks {
		checks[i] = newAbsorbCheck(t, paths)
	}
	var next atomic.Int64
	var wg sync.WaitGroup
	for _, c := range checks {
		wg.Go(func() {
			for i := next.Add(1) - 1; int(i) < len(lists); i = next.Add(1) - 1 {
				c.withWholes(lists[i])
			}
		})
	}
	wg.Wait()
	c := checks[0]
	for _, o := range checks[1:] {
		c.merge(o)
	}
	t.Logf("%d outputs", len(lists))
	if c.removed == 0 {
		t.Fatal("nothing was removed: the check compared nothing")
	}
	c.report(t)
}
