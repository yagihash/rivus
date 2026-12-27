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

const implRowsModel = `model: test/implrows
language: go
library: {module: example.com/ir}
labels:
  used_as: [{name: test/sink.command, means: a sink of command}]
entries:
- function: example.com/ir.source
  value_from: [{at: result, label: http.request}]
- function: example.com/ir.sink
  used_as: [{at: arg1, label: test/sink.command}]
- function: example.com/ir.sinkOne
  used_as: [{at: arg0, label: test/sink.command}]
- function: example.com/ir.sinkTwo
  used_as: [{at: arg0, label: test/sink.command}, {at: arg1, label: test/sink.command}]
- function: (example.com/ir.ReadImpl).read
  value_from: [{at: result, label: http.request}]
  moves: none
- function: (example.com/ir.SinkImpl).drop
  used_as: [{at: arg0, label: test/sink.command}]
  moves: none
- function: (*example.com/ir.FlowImpl).flow
  moves: [{from: arg0, to: result}]
- function: (example.com/ir.PureImpl).pure
  moves: none
- function: (*example.com/ir.BoxImpl).put
  moves: [{from: arg0, to: recv}]
- function: (*example.com/ir.PartImpl).hold
  moves: [{from: arg0, to: recv.value}]
- function: (*example.com/ir.PartImpl).held
  moves: [{from: recv.value, to: result}]
- function: (example.com/ir.MixedRow).mixed
  moves: none
- function: (example.com/ir.OtherRow).other
  moves: [{from: arg0, to: result}]
- function: (example.com/ir.HalfRow).half
  moves: none
- function: (example.com/ir.RunImpl).run
  calls: [{function_at: arg1, with: [arg0]}]
- function: (example.com/ir.ValImpl).val
  moves: [{from: arg0, to: result}]
- function: (example.com/ir/gen.Impl).Gen
  moves: [{from: arg0, to: result}]
- function: (example.com/ir/gen.Quiet).Quiet
  calls: [{function_at: arg1, with: []}]
- function: (example.com/ir.CleanImpl).clean
  moves: [{from: args, to: result}]
  adds_check: [{label: checked.for_every_rule, at: result}]
`

const implRowsPairs = `rules:
- rule: command
  pairs: [{pair: input, value_from: [{label: '*'}], used_as: [{label: test/sink.command}]}]
`

// implRowsBodies is what every variant leaves out: the package gen and the type that has no row. What a variant lists
// in replaced_by_rows follows it.
const implRowsBodies = `bodies:
  default: replaced_by_rows
  packages: [example.com/ir/gen]
  reason: r
  replaced_by_rows:
  - {type: example.com/ir.HalfBare}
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
func implRowsFindings(t *testing.T, dir string, rules []string) ([]string, report.Report) {
	t.Helper()
	out := runIn(t, binary, dir, nil, slices.Concat([]string{"analyze", "-no-project-rules"}, rules, []string{"./..."})...)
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
	for name, listed := range map[string]string{
		"rows": `  - {function: (*example.com/ir.FlowImpl).flow}
  - {function: (example.com/ir.PureImpl).pure}
  - {function: (*example.com/ir.BoxImpl).put}
  - {function: (*example.com/ir.PartImpl).hold}
  - {function: (*example.com/ir.PartImpl).held}
  - {function: (example.com/ir.MixedRow).mixed}
  - {function: (example.com/ir.OtherRow).other}
  - {function: (example.com/ir.HalfRow).half}
  - {function: (example.com/ir.SinkImpl).drop}
  - {function: (example.com/ir.RunImpl).run}
  - {function: (example.com/ir.ReadImpl).read}
  - {function: (example.com/ir.ValImpl).val}
  - {function: (example.com/ir/gen.Impl).Gen}
  - {function: (example.com/ir/gen.Quiet).Quiet}
`,
		"types": `  - {type: example.com/ir.FlowImpl}
  - {type: example.com/ir.PureImpl}
  - {type: example.com/ir.PartImpl}
  - {type: example.com/ir.MixedRow}
  - {type: example.com/ir.OtherRow}
  - {type: example.com/ir.HalfRow}
  - {type: example.com/ir.SinkImpl}
  - {type: example.com/ir.RunImpl}
  - {type: example.com/ir.ReadImpl}
  - {type: example.com/ir.CleanImpl}
  - {type: example.com/ir.ValImpl}
`,
	} {
		want := want
		if name == "rows" {
			// a row that is only a place of a rule leaves the body in: it is read, and it returns its argument
			want = slices.Sorted(slices.Values(append(slices.Clone(want), "sanitizer")))
		}
		rules := modelAndRules(t, implRowsModel+implRowsBodies+listed, implRowsPairs)
		got, rep := implRowsFindings(t, dir, rules)
		checkSinksListed(t, name, rep, runIn(t, binary, dir, nil, slices.Concat([]string{"sites", "-no-project-rules"}, rules, []string{"./..."})...))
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
		res, err := graphcheck.Run(binary, dir, append([]string{"-lang", "go", "-no-project-rules"}, rules...), nil)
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
	rules := modelAndRules(t, `model: test/implrows
language: rust
labels:
  used_as: [{name: test/sink.command, means: a sink of command}]
entries:
- function: rt::source
  value_from: [{at: result, label: http.request}]
- function: rt::sink_flow
  used_as: [{at: arg0, label: test/sink.command}]
- function: rt::sink_pure
  used_as: [{at: arg0, label: test/sink.command}]
- function: rt::sink_gen
  used_as: [{at: arg0, label: test/sink.command}]
- function: rt::sink_one
  used_as: [{at: arg0, label: test/sink.command}]
- function: rt::sink_val
  used_as: [{at: arg0, label: test/sink.command}]
- function: rt::sink_direct
  used_as: [{at: arg0, label: test/sink.command}]
- function: rt::sink_quiet
  used_as: [{at: arg0, label: test/sink.command}]
- function: rt::sink_run
  used_as: [{at: arg0, label: test/sink.command}]
- function: "<rt::A as rt::T>::flow"
  moves: [{from: arg1, to: result}]
- function: "<rt::B as rt::P>::pure"
  moves: none
- function: "<rt::B2 as rt::P>::pure"
  moves: none
- function: "<rt::O as rt::One>::one"
  moves: none
- function: "<rt::C as rt::R>::quiet"
  calls: [{function_at: arg2, with: []}]
- function: "<rt::C as rt::R>::run"
  calls: [{function_at: arg2, with: [arg1]}]
bodies:
  reason: the rows stand for the bodies
  replaced_by_rows:
  - {function: "<rt::A as rt::T>::flow"}
  - {function: "<rt::B as rt::P>::pure"}
  - {function: "<rt::B2 as rt::P>::pure"}
  - {function: "<rt::O as rt::One>::one"}
  - {function: "<rt::C as rt::R>::quiet"}
  - {function: "<rt::C as rt::R>::run"}
`, implRowsPairs)
	args := append([]string{"analyze", "-lang", "rust", "-no-project-rules", "-yes", "-rust-extractor", bin}, rules...)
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
	// Every row but that of A::flow says that nothing comes back. arg0 of a row of a method is the receiver in every
	// form of the call, so its flow from arg1 reaches the sink through dyn and through the function value.
	// the sink of a function given by name is at the call that is given it
	if want := []string{"rt::dynamic", "rt::run_named", "rt::value"}; !slices.Equal(got, want) {
		t.Errorf("findings %q, want %q", got, want)
	}
	for _, u := range rep.Uncertainties {
		if u.Kind == "unmodeled_library_call" {
			t.Errorf("guessed: %+v", u)
		}
	}
}

// The same for implementations of a dependency whose package a model file replaces.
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
	rules := modelAndRules(t, `model: test/implrows
language: go
library: {module: example.com/dep}
bodies:
  default: replaced_by_rows
  packages: [example.com/dep]
  reason: test
labels:
  used_as: [{name: test/sink.command, means: a sink of command}]
entries:
- function: example.com/app.source
  value_from: [{at: result, label: http.request}]
- function: example.com/app.sink
  used_as: [{at: arg1, label: test/sink.command}]
- function: (example.com/dep.Impl).Flow
  moves: [{from: arg0, to: result}]
- function: (example.com/dep.Pure).Pure
  moves: none
`, implRowsPairs)
	out := runIn(t, binary, dir, nil, append(append([]string{"analyze", "-no-project-rules"}, rules...), "./...")...)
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
