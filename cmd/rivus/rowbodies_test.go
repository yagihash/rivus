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

// The body of marked stays: rowBodiesReplaced does not name it.
const rowBodiesModel = `model: test/rowbodies
language: go
labels:
  used_as: [{name: test/sink.command, means: a sink of command}]
entries:
- function: example.com/rb.ident
  moves: [{from: arg0, to: result}]
- function: (*example.com/rb.Box).Set
  moves: [{from: arg0, to: recv}]
- function: example.com/rb.each
  calls: [{function_at: arg1, with: [arg0]}]
  moves: [{from: arg0, to: result}]
- function: example.com/rb.inside
  moves: [{from: arg0, to: result}]
- function: (example.com/rb.Runner).Do
  match: implementations
  moves: none
- function: example.com/rb.generic
  moves: [{from: arg1, to: result}]
- function: example.com/rb.handle$2
  moves: none
- function: example.com/rb.absent
  moves: none
- function: example.com/rb.marked
  used_as: [{at: arg0, label: test/sink.command}]
  moves: [{from: args, to: result}]
  adds_check: [{label: checked.for_every_rule, at: result}]
`

const rowBodiesRules = `rules:
- rule: command
  pairs: [{pair: input, value_from: [{label: '*'}], used_as: [{label: test/sink.command}]}]
`

// rowBodiesReplaced makes the rows of rowBodiesModel that say what a function does stand for its body.
const rowBodiesReplaced = `bodies:
  reason: the rows stand for the bodies
  replaced_by_rows:
  - {function: example.com/rb.ident}
  - {function: (*example.com/rb.Box).Set}
  - {function: example.com/rb.each}
  - {function: example.com/rb.inside}
  - {function: (example.com/rb.Runner).Do}
  - {function: example.com/rb.generic}
  - {function: example.com/rb.handle$2}
  - {function: example.com/rb.absent}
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

func rowBodies(t *testing.T, dir, model string, args ...string) rowBodiesReport {
	t.Helper()
	out := runIn(t, binary, dir, nil, slices.Concat([]string{"analyze"}, modelAndRules(t, model, rowBodiesRules), args, []string{"./..."})...)
	var r rowBodiesReport
	if err := json.Unmarshal(out, &r); err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	return r
}

// A row that a model file names in replaced_by_rows stands for the body of the function of the project: the sinks in it
// are gone, the call is the row. Rows that are not named there keep the body.
func TestRowsStandForTheBodiesOfTheProject(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	write(t, filepath.Join(dir, "go.mod"), "module example.com/rb\n\ngo 1.21\n")
	write(t, filepath.Join(dir, "main.go"), rowBodiesGo)
	plain := rowBodies(t, dir, rowBodiesModel)
	replaced := rowBodies(t, dir, rowBodiesModel+rowBodiesReplaced)
	if plain.Summary.Replaced != nil {
		t.Errorf("replaced_bodies without bodies: %+v", plain.Summary.Replaced)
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
		t.Errorf("sinks: %q\nwant %q\nwithout bodies %q", got, want, plain.sinks())
	}
	var unmatched []string
	for _, u := range sum.Unmatched {
		unmatched = append(unmatched, u.Symbol)
	}
	if !slices.Equal(unmatched, []string{"example.com/rb.absent"}) || sum.Functions == 0 || sum.Reached != 1 {
		t.Errorf("replaced_bodies: %+v", sum)
	}
	declared := rowBodies(t, dir, rowBodiesModel+rowBodiesReplaced, "-read-declared-bodies")
	if !slices.Equal(declared.sinks(), plain.sinks()) || declared.Summary.Replaced != nil {
		t.Errorf("-read-declared-bodies: %q, %+v", declared.sinks(), declared.Summary.Replaced)
	}
	kept := rowBodies(t, dir, rowBodiesModel+strings.Replace(rowBodiesReplaced, "  - {function: example.com/rb.inside}\n", "", 1))
	if !slices.ContainsFunc(kept.sinks(), func(s string) bool { return strings.Contains(s, `r.FormValue("inside")`) }) {
		t.Errorf("a row that is not named: %q", kept.sinks())
	}
}

// A row that stands for a body and meets no function is warned of. The name is chosen by a model file, which may be one
// of the analysed directory: a model file with control characters in it is refused, a rule file of the old format is
// taken, and both the refusal and the warning show them as text.
func TestWarningOfAnUnmetRowAndControlCharactersInItsName(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	write(t, filepath.Join(dir, "go.mod"), "module example.com/rb\n\ngo 1.21\n")
	write(t, filepath.Join(dir, "main.go"), "package main\n\nfunc main() {}\n")
	run := func(function string) (string, error) {
		write(t, filepath.Join(dir, "p.yaml"), `model: test/rowbodies
language: go
entries:
- function: "`+function+`"
  moves: none
bodies:
  reason: the row stands for the body
  replaced_by_rows: [{function: "`+function+`"}]
`)
		cmd := exec.Command(binary, "analyze", "-rules", "p.yaml", "./...")
		cmd.Dir = dir
		var stderr strings.Builder
		cmd.Stderr = &stderr
		err := cmd.Run()
		return stderr.String(), err
	}
	if got, err := run("example.com/rb.absent"); err != nil || !strings.Contains(got, "the row of example.com/rb.absent stands for a body") {
		t.Errorf("an unmet row: %v, stderr %q", err, got)
	}
	got, err := run(`example.com/rb.\e[31mabsent\u202e`)
	if err == nil {
		t.Fatalf("the file was taken: %s", got)
	}
	if strings.ContainsAny(got, "\x1b\u202e") || !strings.Contains(got, `example.com/rb.\x1b[31mabsent\u202e`) {
		t.Errorf("stderr: %q", got)
	}
	// the old format takes such a name, and the files of the analysed directory are loaded by default: the warning escapes it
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
	if got := stderr.String(); strings.ContainsAny(got, "\x1b\u202e") || !strings.Contains(got, `the row of example.com/rb.\x1b[31mabsent\u202e stands for a body`) {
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
	res, err := graphcheck.Run(binary, dir, append([]string{"-lang", "go"}, modelAndRules(t, rowBodiesModel+rowBodiesReplaced, rowBodiesRules)...), nil)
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
	const rows = `model: test/rowbodies
language: rust
labels:
  used_as: [{name: test/sink.command, means: a sink of command}]
entries:
- function: rb::source
  value_from: [{at: result, label: http.request}]
- function: rb::sink
  used_as: [{at: arg0, label: test/sink.command}]
- function: rb::S::inside
  moves: none
- function: rb::W::inside
  moves: none
- function: rb::ident
  moves: [{from: arg0, to: result}]
`
	const replacing = `bodies:
  reason: the rows stand for the bodies
  replaced_by_rows: [{function: "rb::S::inside"}, {function: "rb::W::inside"}, {function: "rb::ident"}]
`
	sinks := func(model string) ([]string, *report.ReplacedBodies) {
		args := append([]string{"analyze", "-lang", "rust", "-no-project-rules", "-yes", "-rust-extractor", bin}, modelAndRules(t, model, rowBodiesRules)...)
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
	plain, _ := sinks(rows)
	replaced, sum := sinks(rows + replacing)
	if want := []string{"rb::S::inside", "rb::W::<T>::inside", "rb::main"}; !slices.Equal(plain, want) {
		t.Errorf("without bodies: %q, want %q", plain, want)
	}
	if want := []string{"rb::main"}; !slices.Equal(replaced, want) {
		t.Errorf("with bodies: %q, want %q", replaced, want)
	}
	if sum == nil || sum.Functions != 3 || len(sum.UnmatchedRows) != 0 {
		t.Fatalf("replaced_bodies: %+v", sum)
	}
	leftWant := []string{"rb::S::inside true 1", "rb::W::<T>::inside true 1", "rb::ident true 0"}
	if !slices.Equal(leftOut(sum.All), leftWant) || sum.WithModel != 3 || sum.WithoutModel != 0 || sum.Sinks != 2 {
		t.Errorf("left out: %q, %+v", leftOut(sum.All), sum)
	}
}
