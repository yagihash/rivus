package main

import (
	"fmt"
	"strings"
)

// The shape of a recursive group that passes a function value to a helper and calls it: valuecalls' paramWith of
// #1489 (a closure that calls t.origins and a closure that calls t.elemsOf, handed to one helper that calls what it is
// given, while origins, param, cell and elemsOf call each other). The size parameter is the number of members of each
// of the four kinds, so the group has 4N functions, 2N of them (Param and Elems) hand a closure of their own to one helper (With).
// It is registered in scaleShapes (scalewatch.go), the one place that lists the shapes.
func (g *gen) shapeVisitor() { g.visitorGroup("vis", g.p.Walkers, false) }

// shapeVisitorSrc is the visitor with what 00817 found to swell the summaries of the real group: the group reads its
// functions through the interface Src, and one implementation (diskSrc) writes the value it hands out into a package
// variable that nothing reads (sinkG: the shape of internal/abi.escapeSink, which weak.Make writes). An analysis that
// does not see that nobody reads the variable gathers the closures' copies in that one cell and does not settle.
func (g *gen) shapeVisitorSrc() { g.visitorGroup("vsrc", g.p.VisSrcs, true) }

func (g *gen) visitorGroup(pkg string, n int, withSrc bool) {
	f := g.file(pkg + "/" + pkg + ".go")
	f.imports["lib"] = true
	if withSrc {
		f.imports["fmt"] = true
		f.body.WriteString(srcShape)
	}
	body := `// Fn is what the group walks: the callers of a function, its parameters and the places it reads from.
type Fn struct {
	Name    string
	F0, F1, F2, F3, F4, F5, F6, F7 string
	Callers []*Fn
	Blocks  []*Fn
	Extra   *Fn
}

type Net struct {
	callers map[string][]*Fn
	closed  bool
}

// Trace is the state of one walk.
type Trace struct {
	n     *Net
	//SRCFIELD
	basis string
	named []string
	fail  string
	cur   int
	out   []string
	home  *Fn
	O0, O1, O2, O3, O4, O5, O6, O7 []string
}

// With calls what it is given for each caller of f: the one helper that every closure of the group goes to.
func (t *Trace) With(f *Fn, idx, depth int, follow func(c *Fn, depth int)) {
	if !t.n.closed {
		t.fail = "open"
		return
	}
	//SRCUSE
	t.named = append(t.named, f.Name, f.F0, f.F1, f.F2, f.F3)
	if depth == 0 && f == t.home {
		old := t.cur
		t.cur = idx
		defer func() { t.cur = old }()
	}
	for _, c := range t.n.callers[f.Name] {
		follow(c, depth+1)
		if t.fail != "" {
			return
		}
	}
}

`
	srcField, srcUse := "", ""
	if withSrc {
		srcField, srcUse = "\tsrc Src\n", "\tt.named = append(t.named, Must(t.src, f).F0)\n"
	}
	body = strings.NewReplacer("\t//SRCFIELD\n", srcField, "\t//SRCUSE\n", srcUse).Replace(body)
	f.body.WriteString(body)
	for i := 0; i < n; i++ {
		next, far := (i+1)%n, (i+3)%n
		fmt.Fprintf(&f.body, `func (t *Trace) Org%[1]d(f *Fn, d int) {
	if f == nil || d > 8 || t.fail != "" {
		return
	}
	t.out = append(t.out, f.Name)
	t.O0, t.O1, t.O2, t.O3 = append(t.O0, f.F0), append(t.O1, f.F1), append(t.O2, f.F2), append(t.O3, f.F3)
	t.O4, t.O5, t.O6, t.O7 = append(t.O4, f.F4), append(t.O5, f.F5), append(t.O6, f.F6), append(t.O7, f.F7)
	t.Param%[1]d(f, %[1]d, d)
	t.Cell%[1]d(f, d)
	t.Org%[2]d(f.Extra, d+1)
}

func (t *Trace) Param%[1]d(f *Fn, idx, d int) {
	t.With(f, idx, d, func(c *Fn, k int) { t.Org%[1]d(c, k) })
}

func (t *Trace) Elems%[1]d(f *Fn, d int) {
	t.With(f, 0, d, func(c *Fn, k int) { t.Elems%[2]d(c, k) })
	t.Org%[3]d(f.Extra, d+1)
}

func (t *Trace) Cell%[1]d(f *Fn, d int) {
	if len(f.Blocks) > 0 {
		t.Elems%[1]d(f.Blocks[0], d+1)
		t.Org%[3]d(f.Blocks[0], d+1)
	}
}

`, i, next, far)
	}
	setup := ""
	if withSrc {
		setup = "\tvar s Src = &memSrc{m: map[string]*Fn{}}\n\tif len(x) > 3 {\n\t\ts = &diskSrc{forms: map[string]*Fn{}}\n\t}\n\tt.src = s\n"
	}
	fmt.Fprintf(&f.body, "// Run gives the source to the head of the group and sends what it collected to a sink.\nfunc Run() {\n\tx := lib.Source() // @source(vis_real)\n\tt := &Trace{n: &Net{callers: map[string][]*Fn{}, closed: true}}\n%s\tt.Org0(&Fn{Name: x, F0: x}, 0)\n\tlib.Sink(t.out[0]) // @sink(vis_real)\n}\n", setup)
}

// srcShape is the part of shapeVisitorSrc that is not the group: the interface, its two implementations, and the write.
const srcShape = `// Src gives the function of a name.
type Src interface {
	Get(from *Fn) (*Fn, error)
}

type memSrc struct{ m map[string]*Fn }

func (s *memSrc) Get(from *Fn) (*Fn, error) {
	f, ok := s.m[from.Name]
	if !ok {
		return nil, fmt.Errorf("no %s", from.Name)
	}
	return f, nil
}

type diskSrc struct {
	forms map[string]*Fn
	lru   []*Fn
}

// sinkG is written and never read.
var sinkG *Fn

func (s *diskSrc) Get(from *Fn) (*Fn, error) {
	f := from
	s.forms[from.Name] = f
	s.lru = append(s.lru, f)
	sinkG = f
	return f, nil
}

type ReadError struct {
	Ref string
	Err error
}

func (e *ReadError) Error() string { return e.Ref + ": " + e.Err.Error() }

// Must is Get that panics on an error.
func Must(src Src, from *Fn) *Fn {
	f, err := src.Get(from)
	if err != nil {
		panic(&ReadError{from.Name, err})
	}
	return f
}

`
