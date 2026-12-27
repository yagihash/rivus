package main

import (
	"encoding/json"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"

	"github.com/yagihash/rivus/internal/graphcheck"
	"github.com/yagihash/rivus/internal/report"
)

const typeBodiesGo = `package main

import (
	"net/http"
	"os/exec"

	"example.com/tb/gen"
	"example.com/tb/gen/sub"
)

type Client struct{ v string }

func (c *Client) Do(r *http.Request) {
	func() { exec.Command(r.FormValue("client_closure")).Run() }()
	exec.Command(r.FormValue("client_do")).Run()
}

func (c Client) Val(r *http.Request) { exec.Command(r.FormValue("client_val")).Run() }

func (c *Client) Keep(r *http.Request) {
	func() { exec.Command(r.FormValue("kept_closure")).Run() }()
	exec.Command(r.FormValue("kept")).Run()
}

func (c *Client) Sink(r *http.Request, s string) {}

// Emb has the methods of Client by embedding it: they are the methods of Client.
type Emb struct{ *Client }

type Box[T any] struct{}

func (Box[T]) Get(r *http.Request) { exec.Command(r.FormValue("box")).Run() }

type ClientX struct{}

func (ClientX) Do(r *http.Request) { exec.Command(r.FormValue("clientx")).Run() }

func handle(w http.ResponseWriter, r *http.Request) {
	c := &Client{}
	c.Do(r)
	c.Val(r)
	c.Keep(r)
	c.Sink(r, r.FormValue("row"))
	Emb{c}.Do(r)
	f := c.Val
	f(r)
	Box[int]{}.Get(r)
	ClientX{}.Do(r)
	gen.Do(r)
	sub.Do(r)
}

func main() { http.HandleFunc("/", handle) }
`

const typeBodiesGen = `package %s

import (
	"net/http"
	"os/exec"
)

func Do(r *http.Request) { exec.Command(r.FormValue("%s")).Run() }
`

const typeBodiesModel = `model: test/typebodies
language: go
labels:
  used_as: [{name: test/sink.command, means: a sink of command}]
entries:
- function: (*example.com/tb.Client).Keep
  moves: [{from: recv, to: result}]
- function: (*example.com/tb.Client).Sink
  used_as: [{at: arg1, label: test/sink.command}]
`

const typeBodiesRules = `rules:
- rule: command
  pairs: [{pair: input, value_from: [{label: '*'}], used_as: [{label: test/sink.command}]}]
`

// typeBodiesKept keeps the body of Keep, whose row has moves; what a test replaces follows it, under bodies.
const typeBodiesKept = `bodies:
  reason: r
  read_anyway: [{function: (*example.com/tb.Client).Keep}]
`

// typeBodiesGenTree replaces the packages under gen, and goes before typeBodiesKept.
const typeBodiesGenTree = "library: {module: example.com/tb}\n"

func typeBodiesProject(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	write(t, filepath.Join(dir, "go.mod"), "module example.com/tb\n\ngo 1.21\n")
	write(t, filepath.Join(dir, "main.go"), typeBodiesGo)
	write(t, filepath.Join(dir, "gen", "gen.go"), strings.NewReplacer("%s", "gen").Replace(typeBodiesGen))
	sub := strings.Replace(typeBodiesGen, "%s", "sub", 1)
	write(t, filepath.Join(dir, "gen", "sub", "sub.go"), strings.Replace(sub, "%s", "sub", 1))
	return dir
}

func typeBodies(t *testing.T, dir, model string, patterns ...string) (report.Report, []string, string) {
	t.Helper()
	if len(patterns) == 0 {
		patterns = []string{"./..."}
	}
	cmd := exec.Command(binary, slices.Concat([]string{"analyze"}, modelAndRules(t, model, typeBodiesRules), patterns)...)
	cmd.Dir = dir
	var errs strings.Builder
	cmd.Stderr = &errs
	stdout, err := cmd.Output()
	if err = notFailedIf(err, false); err != nil {
		t.Fatalf("%v\n%s", err, errs.String())
	}
	stderr := errs.String()
	var rep report.Report
	if err := json.Unmarshal(stdout, &rep); err != nil {
		t.Fatalf("%v\n%s", err, stdout)
	}
	var sinks []string
	for _, f := range rep.Findings {
		s := f.Sink.Snippet
		if _, v, ok := strings.Cut(s, `FormValue("`); ok {
			s, _, _ = strings.Cut(v, `"`)
		}
		sinks = append(sinks, s)
	}
	slices.Sort(sinks)
	return rep, slices.Compact(sinks), stderr
}

func TestBodyReplacedTypesAndPackagesOfTheProject(t *testing.T) {
	t.Parallel()
	dir := typeBodiesProject(t)
	decls := typeBodiesGenTree + typeBodiesModel + typeBodiesKept + `  default: replaced_by_rows
  packages: [example.com/tb/gen/...]
  replaced_by_rows:
  - {type: example.com/tb.Client}
  - {type: example.com/tb.Box}
  - {type: example.com/tb.Absent}
`
	_, all, _ := typeBodies(t, dir, typeBodiesModel+typeBodiesKept)

	rep, got, stderr := typeBodies(t, dir, decls)
	// left: the method that read_anyway names (and its closure), the other type, the sink row of the replaced type
	want := []string{"clientx", "kept", "kept_closure", "row"}
	if !slices.Equal(got, want) {
		t.Errorf("with the declarations: %q, want %q (all: %q)", got, want, all)
	}
	sum := rep.Summary
	if len(sum.BodyReplacedTypes) != 2 || sum.BodyReplacedTypes[0].Type != "example.com/tb.Box" || sum.BodyReplacedTypes[1].Functions < 3 || !sum.BodyReplacedTypes[1].OwnCode {
		t.Errorf("types: %+v", sum.BodyReplacedTypes)
	}
	if len(sum.BodyReplacedPackages) != 1 || sum.BodyReplacedPackages[0].Functions < 2 || !sum.BodyReplacedPackages[0].OwnCode {
		t.Errorf("packages: %+v", sum.BodyReplacedPackages)
	}
	if len(sum.BodyReplacedUnmatched) != 1 || sum.BodyReplacedUnmatched[0].Type != "example.com/tb.Absent" || !strings.Contains(stderr, "bodies.replaced_by_rows type example.com/tb.Absent names no function") {
		t.Errorf("unmatched: %+v, stderr %q", sum.BodyReplacedUnmatched, stderr)
	}
	var unmodeled []string
	for _, u := range rep.Uncertainties {
		if u.Kind == "unmodeled_library_call" && strings.Contains(u.Detail, "is not read") {
			unmodeled = append(unmodeled, u.Detail)
		}
	}
	for _, want := range []string{"the body of the type example.com/tb.Client is not read", "the body of the package example.com/tb/gen is not read"} {
		if !slices.ContainsFunc(unmodeled, func(d string) bool { return strings.Contains(d, want) }) {
			t.Errorf("no unmodeled_library_call %q: %q", want, unmodeled)
		}
	}

	res, err := graphcheck.Run(binary, dir, append([]string{"-lang", "go"}, modelAndRules(t, decls, typeBodiesRules)...), nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Violations) != 0 || len(res.Notes) != 0 || res.Calls == 0 {
		t.Errorf("violations %+v, notes %q, %d calls", res.Violations, res.Notes, res.Calls)
	}
}

// A package of the project outside the patterns that a declaration names is left out by the loader: the summary says so
// and the declaration is not reported as one that named nothing.
func TestBodyReplacedPackageOutsideThePatternsIsListed(t *testing.T) {
	t.Parallel()
	dir := typeBodiesProject(t)
	rep, got, stderr := typeBodies(t, dir, typeBodiesGenTree+`model: test/typebodies
language: go
labels:
  used_as: [{name: test/sink.command, means: a sink of command}]
entries: []
bodies:
  default: replaced_by_rows
  packages: [example.com/tb/gen]
  reason: r
`, ".")
	if slices.Contains(got, "gen") {
		t.Errorf("the body was read: %q", got)
	}
	sum := rep.Summary
	if len(sum.BodyReplacedPackages) != 1 || sum.BodyReplacedPackages[0].FunctionsDeclared == 0 || len(sum.BodyReplacedUnmatched) != 0 {
		t.Errorf("packages %+v, unmatched %+v", sum.BodyReplacedPackages, sum.BodyReplacedUnmatched)
	}
	if strings.Contains(stderr, "names no function") {
		t.Errorf("stderr %q", stderr)
	}
}

// The same for Dart (testdata/dart/cases/typebodies): the methods, constructors and closures of the class are gone, the
// one with a bodies.read_anyway entry and the other class are read.
func TestBodyReplacedTypesOfADartProject(t *testing.T) {
	t.Parallel()
	fx := dartFixture(t, "typebodies")
	rep := fx.analyze(t, nil)
	var got []string
	for _, f := range rep.Findings {
		got = append(got, f.Sink.Func[strings.LastIndex(f.Sink.Func, "#")+1:])
	}
	slices.Sort(got)
	if want := []string{"Client.kept", "Other.run", "caller"}; !slices.Equal(got, want) {
		t.Errorf("sinks in %q, want %q", got, want)
	}
	sum := rep.Summary
	if len(sum.BodyReplacedTypes) != 1 || sum.BodyReplacedTypes[0].Functions < 4 || len(sum.BodyReplacedUnmatched) != 1 {
		t.Errorf("summary: %+v, unmatched %+v", sum.BodyReplacedTypes, sum.BodyReplacedUnmatched)
	}
	// the constructors, the methods and the closure of Client, but not kept, which has a bodies.read_anyway entry
	want := []string{"make false 1", "named false 1", "new false 1", "run$1 false 1", "run false 0"}
	var left []string
	if sum.ReplacedBodies != nil {
		for _, f := range leftOut(sum.ReplacedBodies.All) {
			left = append(left, strings.TrimPrefix(f, "package:typebodies/lib.dart#Client."))
		}
	}
	if !slices.Equal(left, want) || sum.ReplacedBodies.Sinks != 4 {
		t.Errorf("left out %q, want %q: %+v", left, want, sum.ReplacedBodies)
	}
	if res := driftDart(t, "typebodies"); len(res.Violations) != 0 || res.Calls == 0 {
		t.Errorf("index and analyze drift: %+v, %d calls", res.Violations, res.Calls)
	}
}

// Rust: the methods of the type and of its trait impls are gone with their closures; a type whose name starts with the
// declared one is read.
func TestBodyReplacedTypesOfARustProject(t *testing.T) {
	t.Parallel()
	bin := rustBinary(t)
	dir := t.TempDir()
	write(t, filepath.Join(dir, "Cargo.toml"), "[package]\nname = \"tb\"\nversion = \"0.1.0\"\nedition = \"2021\"\n")
	write(t, filepath.Join(dir, "Cargo.lock"), "version = 4\n\n[[package]]\nname = \"tb\"\nversion = \"0.1.0\"\n")
	write(t, filepath.Join(dir, "src", "main.rs"), `trait Run { fn run(&self); }

struct Client;
struct ClientX;

fn sink(_s: String) {}

fn source() -> String { String::new() }

impl Client {
    fn inherent(&self) {
        let f = || sink(source());
        f()
    }
}

impl Run for Client {
    fn run(&self) { sink(source()) }
}

impl Run for ClientX {
    fn run(&self) { sink(source()) }
}

fn main() {
    Client.inherent();
    Client.run();
    ClientX.run();
}
`)
	rules := modelAndRules(t, `model: test/typebodies
language: rust
labels:
  used_as: [{name: test/sink.command, means: a sink of command}]
entries:
- function: tb::source
  value_from: [{at: result, label: http.request}]
- function: tb::sink
  used_as: [{at: arg0, label: test/sink.command}]
bodies:
  reason: r
  replaced_by_rows: [{type: "tb::Client"}]
`, typeBodiesRules)
	args := append([]string{"analyze", "-lang", "rust", "-no-project-rules", "-yes", "-rust-extractor", bin}, rules...)
	if runtime.GOOS != "darwin" {
		args = append(args, "-unsafe-host-exec")
	}
	out := runIn(t, binary, dir, nil, args...)
	var rep report.Report
	if err := json.Unmarshal(out, &rep); err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	if len(rep.Findings) != 1 || !strings.Contains(rep.Findings[0].Sink.Func, "ClientX") {
		t.Errorf("findings: %+v", rep.Findings)
	}
	if len(rep.Summary.BodyReplacedTypes) != 1 || rep.Summary.BodyReplacedTypes[0].Functions < 3 {
		t.Errorf("summary: %+v", rep.Summary.BodyReplacedTypes)
	}
}
