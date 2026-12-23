package main

import (
	"encoding/json"
	"os/exec"
	"path/filepath"
	"reflect"
	"runtime"
	"slices"
	"strings"
	"testing"

	"github.com/yagihash/rivus/internal/graphcheck"
	"github.com/yagihash/rivus/internal/report"
)

const rowBodiesGo = `package main

import (
	"net/http"
	"os/exec"
	"strings"
)

type Box struct{ v string }

// returns the value as it is
func ident(s string) string { return s }

// only puts the value in a field
func (b *Box) Set(s string) { b.v = strings.TrimSpace(s) }

// calls the function it is given
func each(s string, f func(string) string) string { return f(s) }

// has a sink of its own, with a source of its own
func inside(r *http.Request) { exec.Command(r.FormValue("inside")).Run(); helper() }

// only the function above calls this one
func helper() {}

type Runner interface{ Do(*http.Request) }

type impl struct{}

func (impl) Do(r *http.Request) { exec.Command(r.FormValue("impl")).Run() }

func generic[T any](r *http.Request, v T) T {
	func() { exec.Command(r.FormValue("generic")).Run() }()
	return v
}

func marked(r *http.Request) { exec.Command(r.FormValue("marked")).Run() }

func handle(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query().Get("q")
	exec.Command(ident(q)).Run()
	var b Box
	b.Set(q)
	exec.Command(b.v).Run()
	exec.Command(each(q, func(x string) string { exec.Command("given", x).Run(); return x })).Run()
	inside(r)
	var rn Runner = impl{}
	rn.Do(r)
	_ = generic(r, 1)
	marked(r)
	g := func(s string) string { exec.Command("closure", s).Run(); return s }
	exec.Command(g(q)).Run()
}

func main() { http.HandleFunc("/", handle) }
`

// marked has only rows that are places of rules: its body stays.
const rowBodiesRows = `
propagators:
  - {symbol: example.com/rb.ident, flows: [{from: arg0, to: result}]}
  - {symbol: "(*example.com/rb.Box).Set", flows: [{from: arg0, to: recv}]}
  - {symbol: example.com/rb.each, calls: [{fn: arg1, with: [arg0]}], flows: [{from: arg0, to: result}]}
  - {symbol: example.com/rb.inside, pure: true}
  - {symbol: "(example.com/rb.Runner).Do", match: implementations, pure: true}
  - {symbol: example.com/rb.generic, flows: [{from: arg1, to: result}]}
  - {symbol: "example.com/rb.handle$2", pure: true}
  - {symbol: example.com/rb.absent, pure: true}
sinks:
  - {symbol: example.com/rb.marked, args: [0], category: command}
sanitizers:
  - {symbol: example.com/rb.marked, drops: [user_input]}
`

type rowBodiesReport struct {
	Findings []struct {
		ID   string `json:"id"`
		Sink struct {
			Snippet string `json:"snippet"`
		} `json:"sink"`
	} `json:"findings"`
	Summary struct {
		Replaced *struct {
			Functions int `json:"functions"`
			Reached   int `json:"reached_only_from_replaced"`
			Unmatched []struct {
				Symbol string `json:"symbol"`
			} `json:"unmatched_rows"`
		} `json:"replaced_bodies"`
	} `json:"summary"`
}

func (r rowBodiesReport) sinks() []string {
	var out []string
	for _, f := range r.Findings {
		out = append(out, f.Sink.Snippet)
	}
	slices.Sort(out)
	return out
}

func rowBodies(t *testing.T, dir, rules string, args ...string) rowBodiesReport {
	t.Helper()
	p := filepath.Join(t.TempDir(), "r.yaml")
	write(t, p, rules)
	out := runIn(t, binary, dir, nil, append(append([]string{"analyze", "-rules", p}, args...), "./...")...)
	var r rowBodiesReport
	if err := json.Unmarshal(out, &r); err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	return r
}

// A row of a file with replaces_bodies that says what a function does stands for the body of the function of the project:
// the sinks in it are gone, the call is the row. Rows that are only places of rules do not, and reads_body keeps the body.
func TestRowsStandForTheBodiesOfTheProject(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	write(t, filepath.Join(dir, "go.mod"), "module example.com/rb\n\ngo 1.21\n")
	write(t, filepath.Join(dir, "main.go"), rowBodiesGo)
	plain := rowBodies(t, dir, "ruleset: t@1\n"+rowBodiesRows)
	replaced := rowBodies(t, dir, "ruleset: t@1\nreplaces_bodies: true\n"+rowBodiesRows)
	if plain.Summary.Replaced != nil {
		t.Errorf("replaced_bodies without replaces_bodies: %+v", plain.Summary.Replaced)
	}
	sum := replaced.Summary.Replaced
	if sum == nil {
		t.Fatal("no replaced_bodies")
	}
	// gone: the sinks in inside, in the implementation of Runner, in the closure of the instance of generic, in the closure
	// that has a row, and at the call of that closure (its row is pure). Left: the sinks of the closure that each calls and
	// of marked, and those of handle that the other rows lead to
	want := slices.DeleteFunc(plain.sinks(), func(s string) bool {
		for _, gone := range []string{`r.FormValue("inside")`, `r.FormValue("impl")`, `r.FormValue("generic")`, `exec.Command("closure"`, `exec.Command(g(q))`} {
			if strings.Contains(s, gone) {
				return true
			}
		}
		return false
	})
	if got := replaced.sinks(); !reflect.DeepEqual(got, want) || len(plain.sinks())-len(got) != 6 {
		t.Errorf("sinks: %q\nwant %q\nwithout replaces_bodies %q", got, want, plain.sinks())
	}
	var unmatched []string
	for _, u := range sum.Unmatched {
		unmatched = append(unmatched, u.Symbol)
	}
	if !slices.Equal(unmatched, []string{"example.com/rb.absent"}) || sum.Functions == 0 || sum.Reached != 1 {
		t.Errorf("replaced_bodies: %+v", sum)
	}
	declared := rowBodies(t, dir, "ruleset: t@1\nreplaces_bodies: true\n"+rowBodiesRows, "-read-declared-bodies")
	if !slices.Equal(declared.sinks(), plain.sinks()) || declared.Summary.Replaced != nil {
		t.Errorf("-read-declared-bodies: %q, %+v", declared.sinks(), declared.Summary.Replaced)
	}
	kept := rowBodies(t, dir, "ruleset: t@1\nreplaces_bodies: true\n"+strings.Replace(rowBodiesRows, "rb.inside, pure: true", "rb.inside, pure: true, reads_body: true", 1))
	if !slices.ContainsFunc(kept.sinks(), func(s string) bool { return strings.Contains(s, `r.FormValue("inside")`) }) {
		t.Errorf("reads_body: %q", kept.sinks())
	}
}

// The warning of a row that meets nothing shows the control characters of its symbol, which a rule file of the analysed
// directory chooses, as text.
func TestWarningOfAnUnmetRowEscapesControlCharacters(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	write(t, filepath.Join(dir, "go.mod"), "module example.com/rb\n\ngo 1.21\n")
	write(t, filepath.Join(dir, "main.go"), "package main\n\nfunc main() {}\n")
	write(t, filepath.Join(dir, ".rivus", "rules", "p.yaml"), `ruleset: t@1
replaces_bodies: true
propagators:
  - {symbol: "example.com/rb.\e[31mabsent\u202e", pure: true}
`)
	cmd := exec.Command(binary, "analyze", "./...")
	cmd.Dir = dir
	var stderr strings.Builder
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		t.Fatalf("%v\n%s", err, stderr.String())
	}
	got := stderr.String()
	if strings.ContainsAny(got, "\x1b\u202e") || !strings.Contains(got, `the row of example.com/rb.\x1b[31mabsent\u202e stands for a body`) {
		t.Errorf("stderr: %q", got)
	}
}

// The same for Dart: the rows of testdata/dart/cases/rowbodies, against the run that reads every body. The sinks in inside,
// in Impl.run, in the closure of generic and in the closure that has a row are gone, and so is the sink that the value of
// that closure reaches (its row is pure). keptBody (reads_body), marked (a place of a rule only) and the closure that each
// calls are as they were.
func TestRowsStandForTheBodiesOfADartProject(t *testing.T) {
	t.Parallel()
	fx := dartFixture(t, "rowbodies")
	replaced := fx.analyze(t, nil)
	plain := fx.analyze(t, []string{"-read-declared-bodies"})
	lines := func(rep report.Report) []string {
		var out []string
		for _, f := range rep.Findings {
			out = append(out, f.Sink.Func[strings.LastIndex(f.Sink.Func, "#")+1:]+"|"+strings.TrimSpace(f.Sink.Snippet))
		}
		slices.Sort(out)
		return out
	}
	gone := []string{"inside|sink(source());", "Impl.run|sink(source());", "generic$1|sink(source());", "caller$2|sink(source());", "caller|sink(closure(source()));"}
	want := slices.DeleteFunc(lines(plain), func(s string) bool { return slices.Contains(gone, s) })
	if got := lines(replaced); !slices.Equal(got, want) || len(lines(plain))-len(got) != len(gone) {
		t.Errorf("findings: %q\nwant %q\nwithout replaces_bodies %q", got, want, lines(plain))
	}
	sum := replaced.Summary.ReplacedBodies
	if sum == nil || sum.Functions == 0 || len(sum.UnmatchedRows) != 1 || sum.UnmatchedRows[0].Symbol != "package:rowbodies/lib.dart#absent" {
		t.Errorf("replaced_bodies: %+v", sum)
	}
	// keptBody and marked keep their bodies; the closure of caller that has a row is counted with its sink
	leftWant := []string{
		"package:rowbodies/lib.dart#Impl.run true 1",
		"package:rowbodies/lib.dart#caller$2 true 1",
		"package:rowbodies/lib.dart#generic$1 false 1",
		"package:rowbodies/lib.dart#inside true 1",
		"package:rowbodies/lib.dart#Box.set true 0",
		"package:rowbodies/lib.dart#Box.value= true 0",
		"package:rowbodies/lib.dart#each true 0",
		"package:rowbodies/lib.dart#generic true 0",
		"package:rowbodies/lib.dart#ident true 0",
	}
	if sum != nil && (!slices.Equal(leftOut(sum.All), leftWant) || sum.Project != 9 || sum.WithModel != 8 || sum.WithoutModel != 1 || sum.Sinks != 4) {
		t.Errorf("left out: %q, %+v", leftOut(sum.All), sum)
	}
	if plain.Summary.ReplacedBodies != nil {
		t.Errorf("-read-declared-bodies: %+v", plain.Summary.ReplacedBodies)
	}
	if res := driftDart(t, "rowbodies"); len(res.Violations) != 0 || res.Calls == 0 {
		t.Errorf("index and analyze drift: %+v, %d calls", res.Violations, res.Calls)
	}
}

// "rivus index" leaves out what "rivus analyze" leaves out: none of the invariants between the two graphs is broken.
func TestIndexAndAnalyzeDoNotDriftWithRowsForBodies(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	write(t, filepath.Join(dir, "go.mod"), "module example.com/rb\n\ngo 1.21\n")
	write(t, filepath.Join(dir, "main.go"), rowBodiesGo)
	rules := filepath.Join(t.TempDir(), "r.yaml")
	write(t, rules, "ruleset: t@1\nreplaces_bodies: true\n"+rowBodiesRows)
	res, err := graphcheck.Run(binary, dir, []string{"-lang", "go", "-rules", rules}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Violations) != 0 || len(res.Notes) != 0 || res.Calls == 0 {
		t.Errorf("violations %+v, notes %q, %d calls", res.Violations, res.Notes, res.Calls)
	}
}

// Rows stand for the bodies of a Rust crate as they do for the other languages.
func TestRowsStandForTheBodiesOfARustProject(t *testing.T) {
	t.Parallel()
	bin := rustBinary(t)
	dir := t.TempDir()
	write(t, filepath.Join(dir, "Cargo.toml"), "[package]\nname = \"rb\"\nversion = \"0.1.0\"\nedition = \"2021\"\n")
	write(t, filepath.Join(dir, "Cargo.lock"), "version = 4\n\n[[package]]\nname = \"rb\"\nversion = \"0.1.0\"\n")
	write(t, filepath.Join(dir, "src", "main.rs"), `struct S;

fn source() -> String {
    String::new()
}

fn sink(_s: String) {}

impl S {
    fn inside(&self) {
        sink(source());
    }
}

struct W<T>(T);

impl<T> W<T> {
    fn inside(&self) {
        sink(source());
    }
}

fn ident(s: String) -> String {
    s
}

fn main() {
    S.inside();
    W(1).inside();
    sink(ident(source()));
}
`)
	rows := "sources:\n  - {kind: call_result, symbol: \"rb::source\", labels: [user_input]}\nsinks:\n  - {symbol: \"rb::sink\", args: [0], category: command}\npropagators:\n  - {symbol: \"rb::S::inside\", pure: true}\n  - {symbol: \"rb::W::inside\", pure: true}\n  - {symbol: \"rb::ident\", flows: [{from: arg0, to: result}]}\n"
	sinks := func(rules string) ([]string, *report.ReplacedBodies) {
		p := filepath.Join(t.TempDir(), "r.yaml")
		write(t, p, rules)
		args := []string{"analyze", "-lang", "rust", "-rules", p, "-no-project-rules", "-yes", "-rust-extractor", bin}
		if runtime.GOOS != "darwin" {
			args = append(args, "-unsafe-host-exec")
		}
		var rep report.Report
		out := runIn(t, binary, dir, nil, args...)
		if err := json.Unmarshal(out, &rep); err != nil {
			t.Fatalf("%v\n%s", err, out)
		}
		var lines []string
		for _, f := range rep.Findings {
			lines = append(lines, f.Sink.Func)
		}
		slices.Sort(lines)
		return lines, rep.Summary.ReplacedBodies
	}
	plain, _ := sinks("ruleset: t@1\n" + rows)
	replaced, sum := sinks("ruleset: t@1\nreplaces_bodies: true\n" + rows)
	if want := []string{"rb::S::inside", "rb::W::<T>::inside", "rb::main"}; !slices.Equal(plain, want) {
		t.Errorf("without replaces_bodies: %q, want %q", plain, want)
	}
	if want := []string{"rb::main"}; !slices.Equal(replaced, want) {
		t.Errorf("with replaces_bodies: %q, want %q", replaced, want)
	}
	if sum == nil || sum.Functions != 3 || len(sum.UnmatchedRows) != 0 {
		t.Fatalf("replaced_bodies: %+v", sum)
	}
	leftWant := []string{"rb::S::inside true 1", "rb::W::<T>::inside true 1", "rb::ident true 0"}
	if !slices.Equal(leftOut(sum.All), leftWant) || sum.WithModel != 3 || sum.WithoutModel != 0 || sum.Sinks != 2 {
		t.Errorf("left out: %q, %+v", leftOut(sum.All), sum)
	}
}
