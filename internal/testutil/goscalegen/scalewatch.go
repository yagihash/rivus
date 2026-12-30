package main

import (
	"flag"
	"fmt"
	"os"
)

// The shapes of the scale watch. The watch analyses one shape at the sizes N, 2N and 4N and looks at how
// much the work grows when the size doubles. Every shape here has ONE size parameter, and the code it writes
// grows in step with it (twice the size, about twice the lines), except "quadratic", which is made to grow by
// the square. The shapes are named shapes: "all" does not turn them on, so the input of the other tiers stays
// the same. Each has an entry function Run that main calls.
//
// What the watch measures, and the shape (and the size flag) of each:
//
//	big SCC (mutually recursive group)  scc        -ring      (an existing shape)
//	long chain of calls                 callchain  -calls
//	many closures to one helper         closures   -closures
//	interface with many implementations dyn        -impls     (an existing shape)
//	deeply nested struct                deepstruct -depth
//	closures that call one another      visitor    -walkers
//	the same, reading through an interface that writes a global  visitorsrc  -srcwalkers
//	a variable stored into many holders sentinel   -sentinels
//	closures that capture, stored       capture    -captures
//	input made to grow by the square    quadratic  -quad      (to check that the gate fires)
type scaleShape struct {
	name string
	pkg  string // the package whose Run main calls
	gen  func(g *gen)
	size func(p *Params) *int // the size parameter
	flag string
	help string
}

var scaleShapes = []scaleShape{
	{"sentinel", "sent", (*gen).shapeSentinel, func(p *Params) *int { return &p.Sentinels }, "sentinels", "functions that store the object of a pointer variable of the package into a holder through a setter (sentinel)"},
	{"closures", "clos", (*gen).shapeClosures, func(p *Params) *int { return &p.Closures }, "closures", "closures passed to one helper (closures)"},
	{"deepstruct", "deep", (*gen).shapeDeepStruct, func(p *Params) *int { return &p.Depth }, "depth", "levels of the nested struct (deepstruct)"},
	{"callchain", "cchain", (*gen).shapeCallChain, func(p *Params) *int { return &p.Calls }, "calls", "functions in the chain of calls (callchain)"},
	{"quadratic", "quad", (*gen).shapeQuadratic, func(p *Params) *int { return &p.Quad }, "quad", "callers, each calling all N leaves: N*N call edges (quadratic)"},
	{"visitor", "vis", (*gen).shapeVisitor, func(p *Params) *int { return &p.Walkers }, "walkers", "members of each kind in the group that passes closures to one helper (visitor)"},
	{"visitorsrc", "vsrc", (*gen).shapeVisitorSrc, func(p *Params) *int { return &p.VisSrcs }, "srcwalkers", "members of each kind in the visitor group that reads through an interface whose implementation writes a global (visitorsrc)"},
	{"capture", "capt", (*gen).shapeCapture, func(p *Params) *int { return &p.Captures }, "captures", "closures that capture values, stored into the fields of an object under a chain of wrappers (capture)"},
}

func init() {
	for _, s := range scaleShapes {
		namedShapes = append(namedShapes, s.name)
	}
}

func scaleShapeByName(name string) (scaleShape, bool) {
	for _, s := range scaleShapes {
		if s.name == name {
			return s, true
		}
	}
	return scaleShape{}, false
}

// defaultScaleSizes sets the sizes of the shapes of the watch (a size for a quick run).
func defaultScaleSizes(p *Params) {
	p.Closures, p.Depth, p.Calls, p.Quad, p.Walkers, p.VisSrcs, p.Sentinels, p.Captures = 50, 20, 100, 20, 16, 8, 16, 40
}

func registerScaleFlags(p *Params) {
	for _, s := range scaleShapes {
		sz := s.size(p)
		flag.IntVar(sz, s.flag, *sz, s.help)
	}
}

// checkScaleSizes reports a shape that is on and has a size under 1.
func checkScaleSizes(p *Params) {
	for _, s := range scaleShapes {
		if p.Shapes[s.name] && *s.size(p) < 1 {
			fmt.Fprintf(os.Stderr, "gen: -%s at least 1\n", s.flag)
			os.Exit(2)
		}
	}
}

// shapeSentinel: the object that a pointer variable of the package points to (Shared) is stored into holders through a
// setter (b.set(Shared)), by N functions that call one another. An alias between a holder and that object would join every
// holder to every other through the variable, and the summaries would be many times as large.
func (g *gen) shapeSentinel() {
	f := g.file("sent/sent.go")
	f.imports["lib"] = true
	f.body.WriteString("type O struct {\n\tVal, A, B string\n\tNext      *O\n}\n\ntype Holder struct {\n\to    *O\n\tm    map[int]*O\n\tname string\n}\n\nvar Shared = &O{}\n\n")
	f.body.WriteString("func (h *Holder) set(o *O)          { h.o = o }\nfunc (h *Holder) mark(i int, o *O) { h.m[i] = o }\n\n")
	n := g.p.Sentinels
	for i := 0; i < n; i++ {
		next := "lib.Sink(x) // @sink(sn_real)"
		if i > 0 {
			next = fmt.Sprintf("F%d(h, x+h.name, o.Next)", i-1)
		}
		fmt.Fprintf(&f.body, "func F%d(h *Holder, x string, o *O) {\n\tif x == \"\" {\n\t\th.set(Shared)\n\t} else {\n\t\th.set(o)\n\t}\n\th.o.Val = x\n\th.name = h.o.A\n\th.mark(%d, Shared)\n\th.o.Next = o\n\t%s\n}\n\n", i, i, next)
	}
	fmt.Fprintf(&f.body, "// Run gives the source to the head of the chain.\nfunc Run() {\n\tF%d(&Holder{m: map[int]*O{}}, lib.Source(), &O{}) // @source(sn_real)\n}\n", n-1)
}

// shapeClosures: N closures go to one helper (Each), which calls what it is given. Every call site
// has a closure of its own; the helper is one function, so all N closures are the candidates of its call.
// The closures with an even number give the value back, the odd ones drop it.
func (g *gen) shapeClosures() {
	f := g.file("clos/clos.go")
	f.imports["lib"] = true
	f.body.WriteString("// Each calls the function it is given: the one call of the helper has every closure for a candidate.\nfunc Each(s string, f func(string) string) string { return f(s) }\n\n")
	n := g.p.Closures
	for i := 0; i < n; i++ {
		body := fmt.Sprintf("return v + \"k%d\"", i)
		if i%2 == 1 {
			body = fmt.Sprintf("return \"c%d\"", i)
		}
		fmt.Fprintf(&f.body, "func Cl%d(x string) string {\n\treturn Each(x, func(v string) string { %s })\n}\n\n", i, body)
	}
	f.body.WriteString("// Run gives the source to every closure and sends each result to a sink.\nfunc Run() {\n\tx := lib.Source() // @source(cl_real)\n")
	for i := 0; i < n; i++ {
		ans := "cl_real"
		if i%2 == 1 {
			ans = "none"
		}
		fmt.Fprintf(&f.body, "\tlib.Sink(Cl%d(x)) // @sink(%s)\n", i, ans)
	}
	f.body.WriteString("}\n")
}

// shapeDeepStruct: a struct nested N levels (one type per level, a pointer to the next), and a source written
// to the field at the deepest level through an access path of length N. The same path is read back. A
// sibling field at the same depth is not written: its sink is quiet.
func (g *gen) shapeDeepStruct() {
	f := g.file("deep/deep.go")
	f.imports["lib"] = true
	n := g.p.Depth
	for i := 0; i < n; i++ {
		if i+1 < n {
			fmt.Fprintf(&f.body, "type D%d struct {\n\tV, W string\n\tN    *D%d\n}\n\n", i, i+1)
		} else {
			fmt.Fprintf(&f.body, "type D%d struct{ V, W string }\n\n", i)
		}
	}
	path := ""
	for i := 0; i+1 < n; i++ {
		path += ".N"
	}
	f.body.WriteString("// Run builds the levels (one variable each: the code stays linear) and writes and reads the deepest field by its path.\nfunc Run() {\n")
	for i := 0; i < n; i++ {
		fmt.Fprintf(&f.body, "\td%d := &D%d{}\n", i, i)
		if i > 0 {
			fmt.Fprintf(&f.body, "\td%d.N = d%d\n", i-1, i)
		}
	}
	fmt.Fprintf(&f.body, "\td0%s.V = lib.Source() // @source(ds_real)\n\tlib.Sink(d0%s.V)       // @sink(ds_real)\n\tlib.Sink(d0%s.W)       // @sink(none)\n}\n", path, path, path)
}

// shapeCallChain: N functions, each calls the next with the value it has (and a field of the struct), the last
// one sends it to a sink. The summaries of a chain are the ones that may grow by the square.
func (g *gen) shapeCallChain() {
	f := g.file("cchain/cchain.go")
	f.imports["model"], f.imports["lib"] = true, true
	n := g.p.Calls
	for i := n - 1; i >= 0; i-- { // the last first: against the order of analysis
		if i == n-1 {
			fmt.Fprintf(&f.body, "func C%d(r *model.Rec, s string) string {\n\tlib.Sink(s + r.F%d) // @sink(cc_real)\n\treturn s\n}\n\n", i, i%4)
			continue
		}
		fmt.Fprintf(&f.body, "func C%d(r *model.Rec, s string) string {\n\tv := s + r.F%d\n\treturn C%d(r, v)\n}\n\n", i, i%4, i+1)
	}
	f.body.WriteString("// Run gives the source to the head of the chain.\nfunc Run() {\n\tx := lib.Source() // @source(cc_real)\n\tC0(&model.Rec{}, x)\n}\n")
}

// shapeQuadratic is an input made to grow by the square, so that the gate of the watch can be checked to
// fire: N callers each call all N leaves, so the call edges of the input are N*N (twice the size, four
// times the edges). It is not a shape of any real project; a run that does not see it grow by the square is
// a gate that measures nothing.
func (g *gen) shapeQuadratic() {
	f := g.file("quad/quad.go")
	f.imports["lib"] = true
	n := g.p.Quad
	for j := 0; j < n; j++ {
		fmt.Fprintf(&f.body, "func B%d(s string) string { return s + \"b%d\" }\n\n", j, j)
	}
	for i := 0; i < n; i++ {
		fmt.Fprintf(&f.body, "func A%d(s string) string {\n\tv := s\n", i)
		for j := 0; j < n; j++ {
			fmt.Fprintf(&f.body, "\tv += B%d(s)\n", j)
		}
		f.body.WriteString("\treturn v\n}\n\n")
	}
	f.body.WriteString("// Run gives the source to every caller.\nfunc Run() {\n\tx := lib.Source() // @source(qd_real)\n")
	for i := 0; i < n; i++ {
		fmt.Fprintf(&f.body, "\tlib.Sink(A%d(x)) // @sink(qd_real)\n", i)
	}
	f.body.WriteString("}\n")
}
