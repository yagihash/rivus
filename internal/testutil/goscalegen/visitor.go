package main

import "fmt"

// The shape of a recursive group that passes a function value to a helper and calls it: valuecalls' paramWith of
// #1489 (a closure that calls t.origins and a closure that calls t.elemsOf, handed to one helper that calls what it is
// given, while origins, param, cell and elemsOf call each other). The size parameter is the number of members of each
// of the four kinds, so the group has 4N functions, 2N of them (Param and Elems) hand a closure of their own to one helper (With).
func init() {
	scaleShapes = append(scaleShapes, scaleShape{"visitor", "vis", (*gen).shapeVisitor, func(p *Params) *int { return &p.Walkers }, "walkers", "members of each kind in the group that passes closures to one helper (visitor)"})
	namedShapes = append(namedShapes, "visitor")
}

func (g *gen) shapeVisitor() {
	f := g.file("vis/vis.go")
	f.imports["lib"] = true
	n := g.p.Walkers
	f.body.WriteString(`// Fn is what the group walks: the callers of a function, its parameters and the places it reads from.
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

`)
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
	f.body.WriteString("// Run gives the source to the head of the group and sends what it collected to a sink.\nfunc Run() {\n\tx := lib.Source() // @source(vis_real)\n\tt := &Trace{n: &Net{callers: map[string][]*Fn{}, closed: true}}\n\tt.Org0(&Fn{Name: x, F0: x}, 0)\n\tlib.Sink(t.out[0]) // @sink(vis_real)\n}\n")
}
