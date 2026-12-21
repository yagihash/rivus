package main

import (
	"flag"
	"fmt"
	"strings"
)

// The heavy shapes, made small and with a knob for each cause:
//
//	widemodel    a model object of many fields, nested, handed to a function that many places call, returned and
//	             passed on as it is. The value is in a few fields only.
//	             -wfields (fields of each type), -wdepth (levels of nesting), -wcallers (the callers of the shared function),
//	             -wchain (functions in the chain the object goes through before it is given back), -wcopy (the first of them that
//	             rebuild the object by reading each field), -wvalued (fields that hold the source)
//	wrapchain    wrappers that take "the next step" as a function value and call it, laid over one another, and
//	             handlers behind them; the request is the source, and some handlers send it to a sink.
//	             -wstages (the wrappers), -whandlers (the handlers)
//	stackedwide  the two together: the request that goes through the wrappers is the wide model object, and each handler
//	             passes it as it is to one function that all the handlers call.
//	             -wstages, -wfields, -wdepth, -shandlers (the handlers), -wchain, -wcopy, -wvalued
//
// The knobs that are not named by the shape's own flag are the "fixed" of the scale watch.
// heavyScaleShapes are added to scaleShapes (scalewatch.go).
var heavyScaleShapes = []scaleShape{
	{"widemodel", "wm", (*gen).shapeWideModel, func(p *Params) *int { return &p.WCallers }, "wcallers", "callers of the function that returns the wide model object as it got it (widemodel)"},
	{"wrapchain", "wc", (*gen).shapeWrapChain, func(p *Params) *int { return &p.WHandlers }, "whandlers", "handlers behind the wrappers (wrapchain)"},
	{"stackedwide", "sw", (*gen).shapeStackedWide, func(p *Params) *int { return &p.SHandlers }, "shandlers", "handlers that pass the wide request on to one shared function (stackedwide)"},
}

// defaultHeavySizes: the small sizes of the three shapes, and the knobs they share.
func defaultHeavySizes(p *Params) {
	p.WFields, p.WDepth, p.WCallers, p.WStages, p.WHandlers, p.SHandlers = 8, 3, 10, 4, 10, 10
	p.WChain, p.WCopy, p.WValued = 3, 2, 2
}

func registerHeavyFlags(p *Params) {
	flag.IntVar(&p.WFields, "wfields", p.WFields, "fields of each type of the wide model object (widemodel, stackedwide)")
	flag.IntVar(&p.WDepth, "wdepth", p.WDepth, "levels of nesting of the wide model object (widemodel, stackedwide)")
	flag.IntVar(&p.WStages, "wstages", p.WStages, "wrappers laid over one another (wrapchain, stackedwide)")
	flag.IntVar(&p.WChain, "wchain", p.WChain, "functions in the chain that passes the wide object on, 0 for none (widemodel, stackedwide)")
	flag.IntVar(&p.WCopy, "wcopy", p.WCopy, "the first functions of that chain that rebuild the object field by field (widemodel, stackedwide)")
	flag.IntVar(&p.WValued, "wvalued", p.WValued, "fields of the first and the last level that hold the source (widemodel, stackedwide)")
}

// heavySizeError names the knob that is too small for a shape that is on ("" when none is): the generated code reads F<wvalued>, so
// the wide object needs more fields than -wvalued (and at least two), and a level and a stage are the least that the shapes have.
func heavySizeError(p *Params) string {
	wide := p.Shapes["widemodel"] || p.Shapes["stackedwide"]
	switch {
	case wide && p.WFields < 2:
		return "-wfields at least 2"
	case wide && p.WDepth < 1:
		return "-wdepth at least 1"
	case wide && p.WValued < 1:
		return "-wvalued at least 1"
	case wide && p.WValued >= p.WFields:
		return "-wvalued less than -wfields"
	case wide && p.WChain < 0:
		return "-wchain at least 0"
	case wide && (p.WCopy < 0 || p.WCopy > p.WChain):
		return "-wcopy between 0 and -wchain"
	case (p.Shapes["wrapchain"] || p.Shapes["stackedwide"]) && p.WStages < 1:
		return "-wstages at least 1"
	}
	return ""
}

// wideTypes writes the types of the wide object: W0 has `fields` string fields and a pointer to W1, and so on for `depth` types.
func wideTypes(b *strings.Builder, fields, depth int) {
	for d := 0; d < depth; d++ {
		fmt.Fprintf(b, "type W%d struct {\n", d)
		for i := 0; i < fields; i++ {
			fmt.Fprintf(b, "\tF%d string\n", i)
		}
		if d+1 < depth {
			fmt.Fprintf(b, "\tN *W%d\n", d+1)
		}
		b.WriteString("}\n\n")
	}
}

// wideBuild writes the statements that build the levels in one variable each (the code stays linear) and put the source into the
// first `valued` fields of the first level and of the last one; the other fields stay empty. Only F0 of the first level is marked.
func wideBuild(b *strings.Builder, depth, valued int, id string) {
	for d := 0; d < depth; d++ {
		fmt.Fprintf(b, "\tw%d := &W%d{}\n", d, d)
		if d > 0 {
			fmt.Fprintf(b, "\tw%d.N = w%d\n", d-1, d)
		}
	}
	for _, d := range []int{0, depth - 1} {
		for i := 0; i < valued; i++ {
			fmt.Fprintf(b, "\tw%d.F%d = lib.Source()", d, i)
			if d == 0 && i == 0 {
				fmt.Fprintf(b, " // @source(%s)", id)
			}
			b.WriteString("\n")
		}
	}
}

// wideChain writes Pass and the chain Step0..Step<chain-1> that ends in it, and returns the name the callers call. The first `copyN`
// steps read the fields of what they get one by one and hand on a new object; the others hand it on as it is.
func wideChain(b *strings.Builder, fields, chain, copyN int) string {
	b.WriteString("// Pass gives the object back as it got it.\nfunc Pass(m *W0) *W0 { return m }\n\n")
	for i := 0; i < chain; i++ {
		next := "Pass"
		if i+1 < chain {
			next = fmt.Sprintf("Step%d", i+1)
		}
		arg := "m"
		if i < copyN {
			var fs strings.Builder
			for f := 0; f < fields; f++ {
				fmt.Fprintf(&fs, "F%d: m.F%d, ", f, f)
			}
			arg = fmt.Sprintf("&W0{%sN: m.N}", fs.String())
		}
		fmt.Fprintf(b, "func Step%d(m *W0) *W0 { return %s(%s) }\n\n", i, next, arg)
	}
	if chain == 0 {
		return "Pass"
	}
	return "Step0"
}

func (g *gen) shapeWideModel() {
	f := g.file("wm/wm.go")
	f.imports["lib"] = true
	p := g.p
	wideTypes(&f.body, p.WFields, p.WDepth)
	entry := wideChain(&f.body, p.WFields, p.WChain, p.WCopy)
	fmt.Fprintf(&f.body, "// Next passes the object on. Every caller below calls Next.\nfunc Next(m *W0) *W0 { return %s(m) }\n\n", entry)
	for i := 0; i < p.WCallers; i++ {
		fmt.Fprintf(&f.body, "func Use%d(m *W0) {\n\tr := Next(m)\n\tlib.Sink(r.F0) // @sink(wm_real)\n\tlib.Sink(r.F%d) // @sink(none)\n}\n\n", i, p.WValued)
	}
	f.body.WriteString("// Run builds the object (the source is in a few fields only) and hands it to every caller.\nfunc Run() {\n")
	wideBuild(&f.body, p.WDepth, p.WValued, "wm_real")
	for i := 0; i < p.WCallers; i++ {
		fmt.Fprintf(&f.body, "\tUse%d(w0)\n", i)
	}
	f.body.WriteString("}\n")
}

func (g *gen) shapeWrapChain() {
	f := g.file("wc/wc.go")
	f.imports["lib"] = true
	p := g.p
	f.body.WriteString("type Req struct{ Q string }\n\ntype Handler func(*Req) string\n\n")
	for s := 0; s < p.WStages; s++ {
		fmt.Fprintf(&f.body, "// Wrap%d calls the next step, which it is given as a function value.\nfunc Wrap%d(next Handler) Handler {\n\treturn func(r *Req) string { return next(r) }\n}\n\n", s, s)
	}
	f.body.WriteString("// Chain lays every wrapper over the handler.\nfunc Chain(h Handler) Handler {\n")
	expr := "h"
	for s := p.WStages - 1; s >= 0; s-- {
		expr = fmt.Sprintf("Wrap%d(%s)", s, expr)
	}
	fmt.Fprintf(&f.body, "\treturn %s\n}\n\n", expr)
	for j := 0; j < p.WHandlers; j++ {
		if j%2 == 0 {
			fmt.Fprintf(&f.body, "func H%d(r *Req) string {\n\tlib.Sink(r.Q) // @sink(wc_real)\n\treturn r.Q\n}\n\n", j)
		} else {
			fmt.Fprintf(&f.body, "func H%d(r *Req) string {\n\treturn \"h%d\"\n}\n\n", j, j)
		}
	}
	f.body.WriteString("// Run gives the request, which is the source, to every handler behind the wrappers.\nfunc Run() {\n\tr := &Req{Q: lib.Source()} // @source(wc_real)\n")
	for j := 0; j < p.WHandlers; j++ {
		fmt.Fprintf(&f.body, "\tChain(H%d)(r)\n", j)
	}
	f.body.WriteString("}\n")
}

func (g *gen) shapeStackedWide() {
	f := g.file("sw/sw.go")
	f.imports["lib"] = true
	p := g.p
	wideTypes(&f.body, p.WFields, p.WDepth)
	f.body.WriteString("type Handler func(*W0) *W0\n\n")
	for s := 0; s < p.WStages; s++ {
		fmt.Fprintf(&f.body, "func Wrap%d(next Handler) Handler {\n\treturn func(r *W0) *W0 { return next(r) }\n}\n\n", s)
	}
	f.body.WriteString("func Chain(h Handler) Handler {\n")
	expr := "h"
	for s := p.WStages - 1; s >= 0; s-- {
		expr = fmt.Sprintf("Wrap%d(%s)", s, expr)
	}
	fmt.Fprintf(&f.body, "\treturn %s\n}\n\n", expr)
	entry := wideChain(&f.body, p.WFields, p.WChain, p.WCopy)
	for j := 0; j < p.SHandlers; j++ {
		fmt.Fprintf(&f.body, "func H%d(r *W0) *W0 {\n\tv := %s(r)\n", j, entry)
		if j%2 == 0 {
			f.body.WriteString("\tlib.Sink(v.F0) // @sink(sw_real)\n")
		} else {
			fmt.Fprintf(&f.body, "\tlib.Sink(v.F%d) // @sink(none)\n", p.WValued)
		}
		f.body.WriteString("\treturn v\n}\n\n")
	}
	f.body.WriteString("// Run builds the request (the source is in a few fields only) and gives it to every handler behind the wrappers.\nfunc Run() {\n")
	wideBuild(&f.body, p.WDepth, p.WValued, "sw_real")
	for j := 0; j < p.SHandlers; j++ {
		fmt.Fprintf(&f.body, "\tChain(H%d)(w0)\n", j)
	}
	f.body.WriteString("}\n")
}
