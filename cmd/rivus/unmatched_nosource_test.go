package main

import (
	"encoding/json"
	"fmt"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"

	"github.com/yagihash/rivus/internal/report"
)

// A `value_from: none` of a function that takes no source away is listed in summary.unmatched_rules with no_source and
// said on stderr. A source of what the call gives or of an argument, from a shipped row or one of the user's, is taken
// away and nothing is said, also where a flag leaves the shipped one out; a source at the receiver is not. Each function
// below is one shape.
func TestUnmatchedNoSource(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	writeTree(t, dir, map[string]string{
		// a stub of chi: its URLParam is a function that a row of a pack makes a source
		"go.mod": "module example.com/p\n\ngo 1.27\n\nrequire github.com/go-chi/chi/v5 v5.5.0\n\nreplace github.com/go-chi/chi/v5 => ./chi\n" +
			"\nrequire github.com/go-playground/validator/v10 v10.22.0\n\nreplace github.com/go-playground/validator/v10 => ./validator\n",
		"chi/go.mod": "module github.com/go-chi/chi/v5\n\ngo 1.21\n",
		"chi/chi.go": chiStub,
		// and of validator: a row of a pack makes what RegisterValidation gives its function a source
		"validator/go.mod": "module github.com/go-playground/validator/v10\n\ngo 1.21\n",
		"validator/validator.go": `package validator

type Validate struct{}

func (*Validate) RegisterValidation(tag string, fn func(string) bool) error { return nil }
`,
		"lib/lib.go": `package lib

type Req struct{ q string }

func (r *Req) A() string { return r.q }

type Getter interface{ Get() string }

type Impl struct{}

func (Impl) Get() string { return "" }

func Sink(s string) {}
`,
		"main.go": `package main

import (
	"net/http"
	"strings"

	"example.com/p/lib"
	"github.com/go-chi/chi/v5"
	"github.com/go-playground/validator/v10"
)

func receiver(r *lib.Req) { lib.Sink(r.A()) }

func userArg(r *lib.Req) {}

func shippedArg(r *http.Request) {
	lib.Sink(r.FormValue("a"))
	lib.Sink(r.UserAgent())
}

func plain(s string) string { return s }

func param(r *http.Request) { lib.Sink(chi.URLParam(r, "id")) }

func main() {
	receiver(nil)
	userArg(nil)
	shippedArg(nil)
	param(nil)
	new(validator.Validate).RegisterValidation("x", func(s string) bool { return true })
	lib.Sink(plain(strings.ToUpper(strings.ToLower("x"))))
	lib.Sink(lib.Impl{}.Get())
}
`,
		"own.yaml": `model: test/own
language: go
entries:
- type: "*example.com/p/lib.Req"
  value_from: [{label: http.request, as: parameter}]
- function: example.com/p/lib.Sink
  used_as: [{label: sql.statement, at: arg0}]
- function: (example.com/p/lib.Getter).Get
  match: implementations
  value_from: [{label: http.request, at: result}]
- function: (example.com/p/lib.Impl).Get
  value_from: none
- function: (*example.com/p/lib.Req).A
  value_from: none
- function: example.com/p.userArg
  value_from: none
- function: example.com/p.shippedArg
  value_from: none
- function: example.com/p.plain
  value_from: none
- function: example.com/p.gone
  value_from: none
- function: (*net/http.Request).FormValue
  value_from: none
- function: (*net/http.Request).UserAgent
  value_from: none
- function: (*github.com/go-playground/validator/v10.Validate).RegisterValidation
  value_from: none
- function: github.com/go-chi/chi/v5.URLParam
  value_from: none
- function: strings.ToUpper
  value_from: none
- extend: strings.ToLower
  add: {value_from: none}
`,
	})
	want := []string{
		"own.yaml source (*example.com/p/lib.Req).A no_source",
		"own.yaml source (*net/http.Request).FormValue no_source",
		"own.yaml source (*net/http.Request).UserAgent no_source",
		"own.yaml source example.com/p.gone",
		"own.yaml source example.com/p.plain no_source",
		"own.yaml source strings.ToLower no_source",
		"own.yaml source strings.ToUpper no_source",
	}
	for _, flags := range [][]string{nil, {"-no-builtin-rules"}, {"-no-builtin-sources-sinks"}} {
		t.Run(strings.Join(flags, " "), func(t *testing.T) {
			t.Parallel()
			got, stderr := atRules(t, dir, append(slices.Clone(flags), "-rules", "own.yaml", ".")...)
			if !slices.Equal(got, want) {
				t.Errorf("unmatched_rules =\n%s\nwant\n%s\nstderr:\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"), stderr)
			}
			checkNoSourceLine(t, stderr, 6)
		})
	}
}

func checkNoSourceLine(t *testing.T, stderr string, n int) {
	t.Helper()
	line := fmt.Sprintf("%d row(s) of your model or rule files say `value_from: none` of a function and took no source away", n)
	if !strings.Contains(stderr, line) || !strings.Contains(stderr, "value of the receiver or of an argument") {
		t.Errorf("stderr does not say %q:\n%s", line, stderr)
	}
}

// noSourceRuleFile is a file for the fixtures named nosource, and the functions of it that have to be listed: the method
// of a type that is a source and a function with no source, not the one whose argument is one.
func noSourceRuleFile(lang, prefix, sep string) (string, []string) {
	typ := prefix + "Req"
	rows := fmt.Sprintf("model: test/own\nlanguage: %s\nentries:\n- type: %q\n  value_from: [{label: http.request, as: parameter}]\n", lang, typ)
	for _, f := range []string{typ + sep + "value", prefix + "argument", prefix + "plain"} {
		rows += fmt.Sprintf("- function: %q\n  value_from: none\n", f)
	}
	return rows, []string{prefix + "plain", typ + sep + "value"}
}

func checkNoSource(t *testing.T, rep report.Report, want []string) {
	t.Helper()
	var got []string
	for _, u := range rep.Summary.UnmatchedRules {
		if !u.NoSource {
			t.Errorf("listed for another reason: %+v", u)
		}
		got = append(got, u.Symbol)
	}
	slices.Sort(got)
	slices.Sort(want)
	if !slices.Equal(got, want) {
		t.Errorf("no_source rows = %q, want %q", got, want)
	}
}

func TestUnmatchedNoSourceDart(t *testing.T) {
	t.Parallel()
	fx := dartFixture(t, "nosource")
	rows, want := noSourceRuleFile("dart", "package:nosource/t.dart#", ".")
	// a bundled row makes it a source
	rows += "- function: dart:io#Stdin.readLineSync\n  value_from: none\n"
	file := filepath.Join(t.TempDir(), "own.yaml")
	write(t, file, rows)
	for _, flags := range [][]string{nil, {"-no-builtin-sources-sinks"}} {
		checkNoSource(t, fx.analyze(t, flags, "-rules", file), slices.Clone(want))
	}
}

func TestUnmatchedNoSourceRust(t *testing.T) {
	t.Parallel()
	bin := rustBinary(t)
	proj := filepath.Join(t.TempDir(), "nosource")
	copyTree(t, "../../testdata/rust/cases/nosource", proj)
	rows, want := noSourceRuleFile("rust", "nosource::", "::")
	write(t, filepath.Join(proj, "own.yaml"), rows)
	args := []string{"analyze", "-lang", "rust", "-C", proj, "-rules", filepath.Join(proj, "own.yaml"), "-no-project-rules", "-yes", "-rust-extractor", bin}
	if runtime.GOOS != "darwin" {
		args = append(args, "-unsafe-host-exec")
	}
	var rep report.Report
	if err := json.Unmarshal(runIn(t, binary, proj, []string{"RIVUS_RUST_EXTRACTOR=" + bin}, args...), &rep); err != nil {
		t.Fatal(err)
	}
	checkNoSource(t, rep, want)
}
