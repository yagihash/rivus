// Command dartscalegen writes a small Dart package in the heavy shapes, one knob for each cause. They are the
// Dart side of the shapes widemodel, wrapchain and stackedwide of internal/testutil/goscalegen (the same knobs, the same flags; read
// the comment of heavyshapes.go there):
//
//	widemodel    a model object of many fields, nested, handed to a function that many places call, returned and passed on as it is;
//	             the value is in a few fields only. -wfields, -wdepth, -wcallers, -wchain, -wcopy, -wvalued
//	wrapchain    wrappers that take "the next step" as a function value and call it, laid over one another, and handlers behind them;
//	             the request is the source and some handlers send it to a sink. -wstages, -whandlers
//	stackedwide  the two together: the request is the wide object and each handler passes it to one shared function. -wstages, -wfields, -wdepth, -shandlers, -wchain, -wcopy, -wvalued
//
// The package is complete: lib/*.dart, pubspec.yaml, .dart_tool/package_config.json (`dart pub get` is not run; there is no dependency)
// and rules.yaml. The same flags write the same bytes. The source and the sink are sourceString and sinkString of lib/bench.dart, the
// functions the scale watch times its graph queries on (run_string of lib/run.dart calls every shape that is on).
package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// Params is the size of the shapes.
type Params struct {
	WFields, WDepth, WCallers, WStages, WHandlers, SHandlers int
	WChain, WCopy, WValued                                   int
	Shapes                                                   map[string]bool
}

// Default is the small size of the fixed cases (testdata/scale-heavy).
func Default() Params {
	return Params{WFields: 8, WDepth: 3, WCallers: 10, WStages: 4, WHandlers: 10, SHandlers: 10, WChain: 3, WCopy: 2, WValued: 2, Shapes: map[string]bool{}}
}

// shapes is the list of the shapes with the file they write and the function of run.dart they are called by.
var shapes = []struct {
	name, file, entry string
	gen               func(p Params, b *strings.Builder)
}{
	{"widemodel", "wm.dart", "runWideModel", genWideModel},
	{"wrapchain", "wc.dart", "runWrapChain", genWrapChain},
	{"stackedwide", "sw.dart", "runStackedWide", genStackedWide},
}

const rulesYAML = `ruleset: rivus/scalecmp-dart@1

sources:
  - symbol: "package:scalegen/bench.dart#sourceString"
    labels: [bench]

sinks:
  - symbol: "package:scalegen/bench.dart#sinkString"
    args: [1]
    category: bench
`

const benchDart = "// The source and the sink the rules name; the value is argument 1 of the sink.\nString sourceString(int k) => 'x$k';\n\nvoid sinkString(int j, String v) {}\n"

func wideTypes(b *strings.Builder, fields, depth int) {
	for d := 0; d < depth; d++ {
		fmt.Fprintf(b, "class W%d {\n", d)
		for i := 0; i < fields; i++ {
			fmt.Fprintf(b, "  String f%d = '';\n", i)
		}
		if d+1 < depth {
			fmt.Fprintf(b, "  W%d? n;\n", d+1)
		}
		b.WriteString("}\n\n")
	}
}

// wideBuild: one variable for each level (the code stays linear); the source is put into the first `valued` fields of the first and of the last level.
func wideBuild(b *strings.Builder, depth, valued int) {
	for d := 0; d < depth; d++ {
		fmt.Fprintf(b, "  final w%d = W%d();\n", d, d)
		if d > 0 {
			fmt.Fprintf(b, "  w%d.n = w%d;\n", d-1, d)
		}
	}
	for k, d := range []int{0, depth - 1} {
		for i := 0; i < valued; i++ {
			fmt.Fprintf(b, "  w%d.f%d = sourceString(%d);\n", d, i, k)
		}
	}
}

// wideChain writes pass and the chain step0..step<chain-1> that ends in it, and returns the name the callers call. The first `copyN`
// steps read the fields of what they get one by one and hand on a new object; the others hand it on as it is.
func wideChain(b *strings.Builder, fields, chain, copyN int) string {
	b.WriteString("// pass gives the object back as it got it.\nW0 pass(W0 m) => m;\n\n")
	for i := 0; i < chain; i++ {
		next := "pass"
		if i+1 < chain {
			next = fmt.Sprintf("step%d", i+1)
		}
		if i < copyN {
			fmt.Fprintf(b, "W0 step%d(W0 m) {\n  final c = W0();\n", i)
			for f := 0; f < fields; f++ {
				fmt.Fprintf(b, "  c.f%d = m.f%d;\n", f, f)
			}
			fmt.Fprintf(b, "  c.n = m.n;\n  return %s(c);\n}\n\n", next)
		} else {
			fmt.Fprintf(b, "W0 step%d(W0 m) => %s(m);\n\n", i, next)
		}
	}
	if chain == 0 {
		return "pass"
	}
	return "step0"
}

func chainExpr(stages int) string {
	expr := "h"
	for s := stages - 1; s >= 0; s-- {
		expr = fmt.Sprintf("wrap%d(%s)", s, expr)
	}
	return expr
}

func genWideModel(p Params, b *strings.Builder) {
	b.WriteString("import 'bench.dart';\n\n")
	wideTypes(b, p.WFields, p.WDepth)
	entry := wideChain(b, p.WFields, p.WChain, p.WCopy)
	fmt.Fprintf(b, "// next passes the object on. Every caller below calls next.\nW0 next(W0 m) => %s(m);\n\n", entry)
	for i := 0; i < p.WCallers; i++ {
		fmt.Fprintf(b, "void use%d(W0 m) {\n  final r = next(m);\n  sinkString(0, r.f0);\n  sinkString(1, r.f%d);\n}\n\n", i, p.WValued)
	}
	b.WriteString("// runWideModel builds the object (the source is in a few fields only) and hands it to every caller.\nvoid runWideModel() {\n")
	wideBuild(b, p.WDepth, p.WValued)
	for i := 0; i < p.WCallers; i++ {
		fmt.Fprintf(b, "  use%d(w0);\n", i)
	}
	b.WriteString("}\n")
}

func genWrapChain(p Params, b *strings.Builder) {
	b.WriteString("import 'bench.dart';\n\nclass Req {\n  String q;\n  Req(this.q);\n}\n\ntypedef Handler = String Function(Req);\n\n")
	for s := 0; s < p.WStages; s++ {
		fmt.Fprintf(b, "// wrap%d calls the next step, which it is given as a function value.\nHandler wrap%d(Handler next) => (Req r) => next(r);\n\n", s, s)
	}
	fmt.Fprintf(b, "Handler chain(Handler h) => %s;\n\n", chainExpr(p.WStages))
	for j := 0; j < p.WHandlers; j++ {
		if j%2 == 0 {
			fmt.Fprintf(b, "String h%d(Req r) {\n  sinkString(0, r.q);\n  return r.q;\n}\n\n", j)
		} else {
			fmt.Fprintf(b, "String h%d(Req r) => 'h%d';\n\n", j, j)
		}
	}
	b.WriteString("// runWrapChain gives the request, which is the source, to every handler behind the wrappers.\nvoid runWrapChain() {\n  final r = Req(sourceString(0));\n")
	for j := 0; j < p.WHandlers; j++ {
		fmt.Fprintf(b, "  chain(h%d)(r);\n", j)
	}
	b.WriteString("}\n")
}

func genStackedWide(p Params, b *strings.Builder) {
	b.WriteString("import 'bench.dart';\n\n")
	wideTypes(b, p.WFields, p.WDepth)
	b.WriteString("typedef Handler = W0 Function(W0);\n\n")
	for s := 0; s < p.WStages; s++ {
		fmt.Fprintf(b, "Handler wrap%d(Handler next) => (W0 r) => next(r);\n\n", s)
	}
	fmt.Fprintf(b, "Handler chain(Handler h) => %s;\n\n", chainExpr(p.WStages))
	entry := wideChain(b, p.WFields, p.WChain, p.WCopy)
	for j := 0; j < p.SHandlers; j++ {
		field := fmt.Sprintf("f%d", p.WValued)
		if j%2 == 0 {
			field = "f0"
		}
		fmt.Fprintf(b, "W0 h%d(W0 r) {\n  final v = %s(r);\n  sinkString(%d, v.%s);\n  return v;\n}\n\n", j, entry, j, field)
	}
	b.WriteString("// runStackedWide builds the request (the source is in a few fields only) and gives it to every handler behind the wrappers.\nvoid runStackedWide() {\n")
	wideBuild(b, p.WDepth, p.WValued)
	for j := 0; j < p.SHandlers; j++ {
		fmt.Fprintf(b, "  chain(h%d)(w0);\n", j)
	}
	b.WriteString("}\n")
}

// Generate returns the files (path -> content) of the package of the parameters.
func Generate(p Params) (map[string]string, error) {
	for name, v := range map[string]int{"wfields": p.WFields, "wdepth": p.WDepth, "wcallers": p.WCallers, "wstages": p.WStages, "whandlers": p.WHandlers, "shandlers": p.SHandlers, "wvalued": p.WValued} {
		if v < 1 {
			return nil, fmt.Errorf("-%s must be at least 1", name)
		}
	}
	if p.WFields < 2 {
		return nil, fmt.Errorf("-wfields must be at least 2")
	}
	if p.WValued >= p.WFields {
		return nil, fmt.Errorf("-wvalued must be less than -wfields")
	}
	if p.WChain < 0 || p.WCopy < 0 || p.WCopy > p.WChain {
		return nil, fmt.Errorf("-wcopy must be between 0 and -wchain")
	}
	out := map[string]string{
		"pubspec.yaml": "name: scalegen\nenvironment:\n  sdk: ^3.0.0\n",
		"rules.yaml":   rulesYAML,
		filepath.Join(".dart_tool", "package_config.json"): `{"configVersion": 2, "packages": [{"name": "scalegen", "rootUri": "../", "packageUri": "lib/", "languageVersion": "3.0"}]}` + "\n",
		filepath.Join("lib", "bench.dart"):                 benchDart,
	}
	var imports, calls []string
	for _, s := range shapes {
		if !p.Shapes[s.name] {
			continue
		}
		var b strings.Builder
		s.gen(p, &b)
		out[filepath.Join("lib", s.file)] = b.String()
		prefix := strings.TrimSuffix(s.file, ".dart")
		imports = append(imports, fmt.Sprintf("import '%s' as %s;\n", s.file, prefix))
		calls = append(calls, fmt.Sprintf("  %s.%s();\n", prefix, s.entry))
	}
	if len(calls) == 0 {
		return nil, fmt.Errorf("no shape is on")
	}
	out[filepath.Join("lib", "run.dart")] = strings.Join(imports, "") + "\n// run_string calls every shape that is on.\nvoid run_string() {\n" + strings.Join(calls, "") + "}\n"
	return out, nil
}

func write(dir string, files map[string]string) error {
	var names []string
	for n := range files {
		names = append(names, n)
	}
	sort.Strings(names)
	for _, n := range names {
		p := filepath.Join(dir, n)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			return err
		}
		if err := os.WriteFile(p, []byte(files[n]), 0o644); err != nil {
			return err
		}
	}
	return nil
}

func main() {
	p := Default()
	out := flag.String("out", "", "directory to write")
	on := flag.String("shapes", "", "the shapes to switch on, comma separated: widemodel,wrapchain,stackedwide")
	flag.IntVar(&p.WFields, "wfields", p.WFields, "fields of each type of the wide model object (widemodel, stackedwide)")
	flag.IntVar(&p.WDepth, "wdepth", p.WDepth, "levels of nesting of the wide model object (widemodel, stackedwide)")
	flag.IntVar(&p.WCallers, "wcallers", p.WCallers, "callers of the function that passes the wide object on (widemodel)")
	flag.IntVar(&p.WStages, "wstages", p.WStages, "wrappers laid over one another (wrapchain, stackedwide)")
	flag.IntVar(&p.WHandlers, "whandlers", p.WHandlers, "handlers behind the wrappers (wrapchain)")
	flag.IntVar(&p.SHandlers, "shandlers", p.SHandlers, "handlers behind the wrappers of the wide request (stackedwide)")
	flag.IntVar(&p.WChain, "wchain", p.WChain, "functions in the chain that passes the wide object on, 0 for none (widemodel, stackedwide)")
	flag.IntVar(&p.WCopy, "wcopy", p.WCopy, "the first functions of that chain that rebuild the object field by field (widemodel, stackedwide)")
	flag.IntVar(&p.WValued, "wvalued", p.WValued, "fields of the first and the last level that hold the source (widemodel, stackedwide)")
	flag.Parse()
	if *out == "" {
		fmt.Fprintln(os.Stderr, "dartscalegen: -out is required")
		os.Exit(2)
	}
	for _, name := range strings.Split(*on, ",") {
		name = strings.TrimSpace(name)
		known := false
		for _, s := range shapes {
			known = known || s.name == name
		}
		if !known {
			fmt.Fprintf(os.Stderr, "dartscalegen: unknown shape %q\n", name)
			os.Exit(2)
		}
		p.Shapes[name] = true
	}
	files, err := Generate(p)
	if err != nil {
		fmt.Fprintln(os.Stderr, "dartscalegen:", err)
		os.Exit(2)
	}
	if err := write(*out, files); err != nil {
		fmt.Fprintln(os.Stderr, "dartscalegen:", err)
		os.Exit(1)
	}
}
