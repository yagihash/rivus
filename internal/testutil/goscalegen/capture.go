package main

import (
	"fmt"
	"strings"
)

// captureLevels is the length of the chain of functions over the one that installs the closures: each level applies the
// summary of the one below it, with all of its outputs.
const captureLevels = 8

// shapeCapture: N closures, each capturing three values of its own function's parameters, are stored into the fields of an
// object that the callers give, and that function is under a chain of wrappers. The summaries then hold, for every field,
// the closure, what it captured (the steps /cap:) and the plain write of a field beside it.
func (g *gen) shapeCapture() {
	f := g.file("capt/capt.go")
	f.imports["lib"] = true
	n := g.p.Captures
	f.body.WriteString("// S holds the closures.\ntype S struct {\n")
	for i := 0; i < n; i++ {
		fmt.Fprintf(&f.body, "\tH%d func()\n\tV%d string\n", i, i)
	}
	f.body.WriteString("}\n\n")
	for i := 0; i < n; i++ {
		fmt.Fprintf(&f.body, "func Reg%d(s *S, a, b, c string) {\n\ts.H%d = func() { lib.Sink(a + b + c) } // @sink(cp_real)\n\ts.V%d = a\n}\n\n", i, i, i)
	}
	var reg, call strings.Builder
	for i := 0; i < n; i++ {
		fmt.Fprintf(&reg, "\tReg%d(s, a, b, c)\n", i)
		fmt.Fprintf(&call, "\ts.H%d()\n", i)
	}
	fmt.Fprintf(&f.body, "func W0(s *S, a, b, c string) {\n%s}\n\n", reg.String())
	for i := 1; i <= captureLevels; i++ {
		fmt.Fprintf(&f.body, "func W%d(s *S, a, b, c string) { W%d(s, a, b, c) }\n\n", i, i-1)
	}
	fmt.Fprintf(&f.body, "// Run gives the source to every closure and calls each one.\nfunc Run() {\n\ts := &S{}\n\tW%d(s, lib.Source(), \"b\", \"c\") // @source(cp_real)\n%s}\n", captureLevels, call.String())
}
