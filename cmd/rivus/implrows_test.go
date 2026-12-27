package main

import (
	"encoding/json"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"

	"github.com/yagihash/rivus/internal/graphcheck"
	"github.com/yagihash/rivus/internal/report"
)

// Every case calls a method through an interface and hands what comes back to sink under the name of the case.
const implRowsGo = `package main

import (
	"example.com/ir/gen"
)

func source() string { return "" }
func sink(tag, s string) {}
func raw(s string) {}
func sinkOne(s string) {}
func sinkTwo(a, b string) {}
func keep(s string) {}

type Flower interface{ flow(s string) string }
type FlowImpl struct{}

func (*FlowImpl) flow(s string) string { return s }

type Purer interface{ pure(s string) string }
type PureImpl struct{}

func (PureImpl) pure(s string) string { return s }

type Box interface {
	put(s string)
	get() string
}
type BoxImpl struct{ v string }

func (b *BoxImpl) put(s string) { b.v = s }
func (b *BoxImpl) get() string  { return b.v }

type Part interface {
	hold(s string)
	held() string
}
type PartImpl struct{ v string }

func (b *PartImpl) hold(s string) {}
func (b *PartImpl) held() string  { return "" }

type Mixed interface{ mixed(s string) string }
type MixedRow struct{}

func (MixedRow) mixed(s string) string { return "" }

type MixedRead struct{}

func (MixedRead) mixed(s string) string { return s }

type Other interface{ other(s string) string }
type OtherRow struct{}

func (OtherRow) other(s string) string { return "" }

type OtherRead struct{}

func (OtherRead) other(s string) string { return "" }

type Half interface{ half(s string) string }
type HalfRow struct{}

func (HalfRow) half(s string) string { return "" }

type HalfBare struct{}

func (HalfBare) half(s string) string { return "" }

type Sinker interface{ drop(s string) }
type SinkImpl struct{}

func (SinkImpl) drop(s string) {}

type Runner interface{ run(s string, f func(string)) }
type RunImpl struct{}

func (RunImpl) run(s string, f func(string)) {}

type Reader interface{ read() string }
type ReadImpl struct{}

func (ReadImpl) read() string { return "" }

type Cleaner interface{ clean(s string) string }
type CleanImpl struct{}

func (CleanImpl) clean(s string) string { return s }

type Valuer interface{ val(s string) string }
type ValImpl struct{}

func (ValImpl) val(s string) string { return s }

func flows(c Flower)  { sink("flows", c.flow(source())) }
func pure(c Purer)    { sink("pure", c.pure(source())) }
func put(c Box)       { c.put(source()); sink("put", c.get()) }
func part(c Part)     { c.hold(source()); sink("part", c.held()) }
func mixed(c Mixed)   { sink("mixed", c.mixed(source())) }
func other(c Other)   { sink("other", c.other(source())) }
func half(c Half)     { sink("half", c.half(source())) }
func drop(c Sinker)   { c.drop(source()) }
func run(c Runner)    { c.run(source(), func(x string) { sink("calls", x) }) }
func read(c Reader)   { sink("source", c.read()) }
func clean(c Cleaner) { sink("sanitizer", c.clean(source())) }
func value(c Flower) {
	f := c.flow
	sink("method value", f(source()))
}
func runNamed(c Runner) { c.run(source(), sinkOne) }
func wrapper(c Valuer) { sink("wrapper", c.val(source())) }

func main() {
	flows(&FlowImpl{})
	pure(PureImpl{})
	put(&BoxImpl{})
	part(&PartImpl{})
	mixed(MixedRow{})
	mixed(MixedRead{})
	other(OtherRow{})
	other(OtherRead{})
	half(HalfRow{})
	half(HalfBare{})
	drop(SinkImpl{})
	run(RunImpl{})
	read(ReadImpl{})
	clean(CleanImpl{})
	value(&FlowImpl{})
	wrapper(&ValImpl{})
	runNamed(RunImpl{})
	gen.Use(gen.Impl{})
}
`

const implRowsGen = `package gen

func source() string { return "" }
func sink(s string)  {}

type Gen interface{ Gen(s string) string }
type Impl struct{}

func (Impl) Gen(s string) string { return s }

type Quieter interface{ Quiet(s string, f func(string, string)) }
type Quiet struct{}

func (Quiet) Quiet(s string, f func(string, string)) {}

func Use(c Gen) {}
`

const implRowsGenUse = `
func generated(c gen.Gen) { sink("package", c.Gen(source())) }
func quietNamed(c gen.Quieter) { c.Quiet(source(), sinkTwo) }
func quietClosure(c gen.Quieter) {
	c.Quiet(source(), func(a, b string) { sinkTwo(a, b) })
}
`

const implRowsRules = `
sources:
  - {kind: call_result, symbol: example.com/ir.source, labels: [user_input]}
  - {kind: call_result, symbol: "(example.com/ir.ReadImpl).read", labels: [user_input]}
sinks:
  - {symbol: example.com/ir.sink, args: [1], category: command}
  - {symbol: example.com/ir.sinkOne, args: [0], category: command}
  - {symbol: example.com/ir.sinkTwo, args: [0, 1], category: command}
  - {symbol: "(example.com/ir.SinkImpl).drop", args: [0], category: command}
propagators:
  - {symbol: "(*example.com/ir.FlowImpl).flow", flows: [{from: arg0, to: result}]}
  - {symbol: "(example.com/ir.PureImpl).pure", pure: true}
  - {symbol: "(*example.com/ir.BoxImpl).put", flows: [{from: arg0, to: recv}]}
  - {symbol: "(*example.com/ir.PartImpl).hold", flows: [{from: arg0, to: recv.v}]}
  - {symbol: "(*example.com/ir.PartImpl).held", flows: [{from: recv.v, to: result}]}
  - {symbol: "(example.com/ir.MixedRow).mixed", pure: true}
  - {symbol: "(example.com/ir.OtherRow).other", flows: [{from: arg0, to: result}]}
  - {symbol: "(example.com/ir.HalfRow).half", pure: true}
  - {symbol: "(example.com/ir.SinkImpl).drop", pure: true}
  - {symbol: "(example.com/ir.RunImpl).run", calls: [{fn: arg1, with: [arg0]}]}
  - {symbol: "(example.com/ir.ReadImpl).read", pure: true}
  - {symbol: "(example.com/ir.ValImpl).val", flows: [{from: arg0, to: result}]}
  - {symbol: "(example.com/ir/gen.Impl).Gen", flows: [{from: arg0, to: result}]}
  - {symbol: "(example.com/ir/gen.Quiet).Quiet", calls: [{fn: arg1, with: []}]}
sanitizers:
  - {symbol: "(example.com/ir.CleanImpl).clean", drops: [user_input]}
body_replaced_types:
  - {type: example.com/ir.HalfBare, own_code: true, reason: r}
`

func implRowsDir(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	write(t, filepath.Join(dir, "go.mod"), "module example.com/ir\n\ngo 1.21\n")
	write(t, filepath.Join(dir, "main.go"), strings.Replace(implRowsGo, "gen.Use(gen.Impl{})", "generated(gen.Impl{})\n\tquietNamed(gen.Quiet{})\n\tquietClosure(gen.Quiet{})", 1)+implRowsGenUse)
	write(t, filepath.Join(dir, "gen", "gen.go"), implRowsGen)
	return dir
}

// implRowsFindings are the tags of the findings, and the report.
func implRowsFindings(t *testing.T, dir, rules string) ([]string, report.Report) {
	t.Helper()
	p := filepath.Join(t.TempDir(), "r.yaml")
	write(t, p, rules)
	out := runIn(t, binary, dir, nil, "analyze", "-rules", p, "-no-project-rules", "./...")
	var rep report.Report
	if err := json.Unmarshal(out, &rep); err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	var tags []string
	for _, f := range rep.Findings {
		tag := strings.TrimSpace(f.Sink.Snippet)
		if _, after, ok := strings.Cut(tag, `sink("`); ok {
			tag, _, _ = strings.Cut(after, `"`)
		}
		tags = append(tags, tag)
		// the only guess is at the call where an implementation has neither a body nor a row
		for _, u := range f.Uncertainties {
			if u.Kind == "unmodeled_library_call" && tag != "half" {
				t.Errorf("%s: guessed: %+v", tag, u)
			}
		}
	}
	slices.Sort(tags)
	return tags, rep
}

// checkSinksListed checks that `rivus sites` lists a sink where analyze reports one.
func checkSinksListed(t *testing.T, name string, rep report.Report, listed []byte) {
	t.Helper()
	var out sitesOutput
	if err := json.Unmarshal(listed, &out); err != nil {
		t.Fatalf("%v\n%s", err, listed)
	}
	sinks := map[string]bool{}
	for _, s := range out.Sites {
		if s.Role == "sink" {
			sinks[s.Func+"\n"+s.Snippet] = true
		}
	}
	for _, f := range rep.Findings {
		if !sinks[f.Sink.Func+"\n"+f.Sink.Snippet] {
			t.Errorf("%s: sites lists no sink at %s: %s", name, f.Sink.Func, f.Sink.Snippet)
		}
	}
}

// A row of an implementation whose body was left out stands for it in a call through an interface too, whichever way the
// body was left out. An implementation that keeps its body is read, and the findings of the two are joined.
func TestRowsOfImplementationsApplyToCallsThroughInterfaces(t *testing.T) {
	t.Parallel()
	dir := implRowsDir(t)
	want := []string{
		"calls", "flows",
		"func drop(c Sinker)   { c.drop(source()) }", // the sink of the row of the implementation, at the call
		"func runNamed(c Runner) { c.run(source(), sinkOne) }",
		"half", "method value", "mixed", "other", "package", "part", "put", "source", "wrapper",
	}
	for name, rules := range map[string]string{
		"replaces_bodies": "ruleset: t@1\nreplaces_bodies: true\n" + implRowsRules,
		"declarations": "ruleset: t@1\n" + implRowsRules + `  - {type: example.com/ir.FlowImpl, own_code: true, reason: r}
  - {type: example.com/ir.PureImpl, own_code: true, reason: r}
  - {type: example.com/ir.PartImpl, own_code: true, reason: r}
  - {type: example.com/ir.MixedRow, own_code: true, reason: r}
  - {type: example.com/ir.OtherRow, own_code: true, reason: r}
  - {type: example.com/ir.HalfRow, own_code: true, reason: r}
  - {type: example.com/ir.SinkImpl, own_code: true, reason: r}
  - {type: example.com/ir.RunImpl, own_code: true, reason: r}
  - {type: example.com/ir.ReadImpl, own_code: true, reason: r}
  - {type: example.com/ir.CleanImpl, own_code: true, reason: r}
  - {type: example.com/ir.ValImpl, own_code: true, reason: r}
body_replaced_packages:
  - {package: example.com/ir/gen, own_code: true, reason: r}
`,
	} {
		if name == "replaces_bodies" {
			rules += "body_replaced_packages:\n  - {package: example.com/ir/gen, own_code: true, reason: r}\n"
		}
		want := want
		if name == "replaces_bodies" {
			// a row that is only a place of a rule leaves the body in: it is read, and it returns its argument
			want = slices.Sorted(slices.Values(append(slices.Clone(want), "sanitizer")))
		}
		got, rep := implRowsFindings(t, dir, rules)
		checkSinksListed(t, name, rep, runIn(t, binary, dir, nil, "sites", "-rules", writeTemp(t, rules), "-no-project-rules", "./..."))
		if !slices.Equal(got, want) {
			t.Errorf("%s: findings %q, want %q", name, got, want)
		}
		var guessed []string
		for _, u := range rep.Uncertainties {
			if u.Kind == "unmodeled_library_call" && u.Symbol != "" { // the init of a package left out has no name
				guessed = append(guessed, u.Symbol+": "+u.Detail)
			}
		}
		if len(guessed) != 1 || !strings.Contains(guessed[0], "(example.com/ir.HalfBare).half") || strings.Contains(guessed[0], "HalfRow") {
			t.Errorf("%s: guesses %q", name, guessed)
		}
		res, err := graphcheck.Run(binary, dir, []string{"-lang", "go", "-rules", writeTemp(t, rules), "-no-project-rules"}, nil)
		if err != nil {
			t.Fatal(err)
		}
		if len(res.Violations) != 0 || len(res.Notes) != 0 || res.Calls == 0 {
			t.Errorf("%s: violations %+v, notes %q, %d calls", name, res.Violations, res.Notes, res.Calls)
		}
	}
}

func writeTemp(t *testing.T, rules string) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), "r.yaml")
	write(t, p, rules)
	return p
}

// The same for Dart, on testdata/dart/cases/implrows.
func TestRowsOfImplementationsApplyToCallsThroughDartAbstractClasses(t *testing.T) {
	t.Parallel()
	rep := dartFixture(t, "implrows").analyze(t, nil)
	var got []string
	for _, f := range rep.Findings {
		_, fn, _ := strings.Cut(f.Sink.Func, "#")
		got = append(got, fn)
	}
	slices.Sort(got)
	want := []string{"drop", "flows", "half", "mixed", "put", "read", "run$1", "runNamed", "tearOff"}
	if !slices.Equal(got, want) {
		t.Errorf("findings %q, want %q", got, want)
	}
	var guessed []string
	for _, u := range rep.Uncertainties {
		// the implicit constructors of the classes are not read either
		if u.Kind == "unmodeled_library_call" && !strings.HasSuffix(u.Symbol, ".new") {
			guessed = append(guessed, u.Detail)
		}
	}
	if len(guessed) != 1 || !strings.Contains(guessed[0], "#HalfBare.half") || strings.Contains(guessed[0], "HalfRow") {
		t.Errorf("guesses %q", guessed)
	}
	fix := dartFixture(t, "implrows")
	listed := runIn(t, binary, fix.dir, nil, "sites", "-ir", fix.ir, "-rules", filepath.Join(fix.dir, "rules.yaml"), "-rules", filepath.Join(fix.dir, "rules.rules.yaml"))
	checkSinksListed(t, "dart", rep, listed)
	if res := driftDart(t, "implrows"); len(res.Violations) != 0 || res.Calls == 0 {
		t.Errorf("index and analyze drift: %+v, %d calls", res.Violations, res.Calls)
	}
}

// The same for the methods of Rust traits: through dyn and a type parameter, held as a value, and called on the type.
func TestRowsOfImplementationsApplyToCallsOfRustTraitMethods(t *testing.T) {
	t.Parallel()
	bin := rustBinary(t)
	dir := t.TempDir()
	write(t, filepath.Join(dir, "Cargo.toml"), "[package]\nname = \"rt\"\nversion = \"0.1.0\"\nedition = \"2021\"\n")
	write(t, filepath.Join(dir, "Cargo.lock"), "version = 4\n\n[[package]]\nname = \"rt\"\nversion = \"0.1.0\"\n")
	write(t, filepath.Join(dir, "src", "main.rs"), `fn source() -> String {
    String::new()
}
fn sink_flow(_s: String) {}
fn sink_pure(_s: String) {}
fn sink_gen(_s: String) {}
fn sink_one(_s: String) {}
fn sink_val(_s: String) {}
fn sink_direct(_s: String) {}
fn sink_quiet(_s: String) {}
fn sink_run(_s: String) {}

trait T {
    fn flow(&self, s: String) -> String;
}
struct A;
impl T for A {
    fn flow(&self, s: String) -> String {
        s
    }
}
trait P {
    fn pure(&self, s: String) -> String;
}
struct B;
impl P for B {
    fn pure(&self, s: String) -> String {
        s
    }
}
struct B2;
impl P for B2 {
    fn pure(&self, s: String) -> String {
        let _ = s;
        String::new()
    }
}
trait One {
    fn one(&self, s: String) -> String;
}
struct O;
impl One for O {
    fn one(&self, s: String) -> String {
        s
    }
}

trait R {
    fn quiet(&self, s: String, f: fn(String));
    fn run(&self, s: String, f: fn(String));
}
struct C;
impl R for C {
    fn quiet(&self, _s: String, _f: fn(String)) {}
    fn run(&self, _s: String, _f: fn(String)) {}
}
fn quiet_named() {
    C.quiet(source(), sink_quiet);
}
fn run_named() {
    C.run(source(), sink_run);
}

fn dynamic(t: &dyn T) {
    sink_flow(t.flow(source()));
}
fn pure_dyn(p: &dyn P) {
    sink_pure(p.pure(source()));
}
fn generic<X: P>(p: X) {
    sink_gen(p.pure(source()));
}
fn one(o: &dyn One) {
    sink_one(o.one(source()));
}
fn value(t: &A) {
    let f = <A as T>::flow;
    sink_val(f(t, source()));
}

fn direct() {
    sink_direct(B.pure(source()));
}

fn main() {
    dynamic(&A);
    pure_dyn(&B);
    pure_dyn(&B2);
    generic(B);
    one(&O);
    value(&A);
    direct();
    quiet_named();
    run_named();
}
`)
	p := filepath.Join(t.TempDir(), "r.yaml")
	write(t, p, `ruleset: t@1
replaces_bodies: true
sources:
  - {kind: call_result, symbol: "rt::source", labels: [user_input]}
sinks:
  - {symbol: "rt::sink_flow", args: [0], category: command}
  - {symbol: "rt::sink_pure", args: [0], category: command}
  - {symbol: "rt::sink_gen", args: [0], category: command}
  - {symbol: "rt::sink_one", args: [0], category: command}
  - {symbol: "rt::sink_val", args: [0], category: command}
  - {symbol: "rt::sink_direct", args: [0], category: command}
  - {symbol: "rt::sink_quiet", args: [0], category: command}
  - {symbol: "rt::sink_run", args: [0], category: command}
propagators:
  - {symbol: "<rt::A as rt::T>::flow", flows: [{from: arg0, to: result}]}
  - {symbol: "<rt::B as rt::P>::pure", pure: true}
  - {symbol: "<rt::B2 as rt::P>::pure", pure: true}
  - {symbol: "<rt::O as rt::One>::one", pure: true}
  - {symbol: "<rt::C as rt::R>::quiet", calls: [{fn: arg2, with: []}]}
  - {symbol: "<rt::C as rt::R>::run", calls: [{fn: arg2, with: [arg1]}]}
`)
	args := []string{"analyze", "-lang", "rust", "-rules", p, "-no-project-rules", "-yes", "-rust-extractor", bin}
	if runtime.GOOS != "darwin" {
		args = append(args, "-unsafe-host-exec")
	}
	var rep report.Report
	out := runIn(t, binary, dir, nil, args...)
	if err := json.Unmarshal(out, &rep); err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	var got []string
	for _, f := range rep.Findings {
		got = append(got, f.Sink.Func)
	}
	slices.Sort(got)
	got = slices.Compact(got)
	// Every row but that of A::flow says that nothing comes back. The call of the function value writes the receiver as
	// an argument, so arg0 of the row is the receiver there, as in any call in that form, and nothing comes back either.
	// the sink of a function given by name is at the call that is given it
	if want := []string{"rt::dynamic", "rt::run_named"}; !slices.Equal(got, want) {
		t.Errorf("findings %q, want %q", got, want)
	}
	for _, u := range rep.Uncertainties {
		if u.Kind == "unmodeled_library_call" {
			t.Errorf("guessed: %+v", u)
		}
	}
}

// The same for implementations of a dependency whose package body_replaced_packages names, without own_code.
func TestRowsOfImplementationsApplyToCallsThatReachADependency(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	for name, text := range map[string]string{
		"go.mod": `module example.com/app

go 1.26

require example.com/dep v0.0.0

replace example.com/dep => ./dep
`,
		"dep/go.mod": `module example.com/dep

go 1.26
`,
		"dep/dep.go": `package dep

type Impl struct{}

func (Impl) Flow(s string) string { return s }

type Pure struct{}

func (Pure) Pure(s string) string { return s }
`,
		"main.go": `package main

import "example.com/dep"

type Flower interface{ Flow(string) string }
type Purer interface{ Pure(string) string }

func source() string { return "" }
func sink(string, string) {}

//go:noinline
func flows(f Flower) { sink("flows", f.Flow(source())) }
func pure(p Purer)   { sink("pure", p.Pure(source())) }

func main() {
	flows(dep.Impl{})
	pure(dep.Pure{})
}
`,
	} {
		write(t, filepath.Join(dir, name), text)
	}
	var rep report.Report
	out := runIn(t, binary, dir, nil, "analyze", "-rules", writeTemp(t, `ruleset: t@1
sources:
  - {kind: call_result, symbol: example.com/app.source, labels: [user_input]}
sinks:
  - {symbol: example.com/app.sink, args: [1], category: command}
propagators:
  - {symbol: "(example.com/dep.Impl).Flow", flows: [{from: arg0, to: result}]}
  - {symbol: "(example.com/dep.Pure).Pure", pure: true}
body_replaced_packages:
  - {package: example.com/dep, reason: "test"}
`), "-no-project-rules")
	if err := json.Unmarshal(out, &rep); err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	var got []string
	for _, f := range rep.Findings {
		got = append(got, f.Sink.Func)
	}
	if want := []string{"example.com/app.flows"}; !slices.Equal(got, want) {
		t.Errorf("findings %q, want %q", got, want)
	}
	for _, u := range rep.Uncertainties {
		if u.Kind == "unmodeled_library_call" && u.Symbol != "" {
			t.Errorf("guessed: %+v", u)
		}
	}
}
