package main

import (
	"flag"
	"slices"
	"strings"
	"testing"

	"github.com/yagihash/rivus/internal/model/builtin"

	"github.com/yagihash/rivus/internal/report"
	"github.com/yagihash/rivus/internal/taint"
)

const unmodeledPack = `model: rivus/go/tele-replace
language: go
library: {module: example.com/tele}
bodies:
  default: replaced_by_rows
  packages: [example.com/tele/...]
  reason: the rows stand for tele
checked: [{package: example.com/tele, versions: ">=1.0.0 <2.0.0", checked_with: v1.2.0, how: compared_with_bodies, "on": "2026-01-01"}]
entries:
  - function: "example.com/tele.Tag"
    moves: [{from: arg0, to: result}]
  - function: "example.com/tele.Fixed"
    moves: [{from: arg0, to: result}]
  - function: "example.com/tele.Run"
    moves: [{from: arg0, to: result}]
  - function: "(*example.com/tele.Client).Send"
    moves: [{from: arg0, to: result}]
  - function: "(*example.com/tele.Box).Get"
    moves: [{from: arg0, to: result}]
`

// writeUnmodeledProject vendors a package whose functions keep no taint: a finding through one says that it was
// assumed to pass what it is given, and its body was not read.
func writeUnmodeledProject(t *testing.T, call string) string {
	t.Helper()
	root := writeTeleProject(t, "v1.2.0")
	writeTree(t, root, map[string]string{
		"vendor/example.com/tele/tele.go": `package tele

type Client struct{}

func Tag(s string) string { return "" }

func Fixed(s string) string { return "" }

func Bare(s string) string { return "" }

func Run(s string) string { return "" }

func (c *Client) Send(s string) string { return "" }

func Asm(s string) string

type Box[T any] struct{ v T }

func (b *Box[T]) Get(s string) string { return "" }

func (b *Box[T]) Put(s string) string { return "" }
`,
		// The assembly file lets the package declare a function without a body.
		"vendor/example.com/tele/asm.s": "",
		"main.go": `package main

import (
	"net/http"
	"os/exec"

	"example.com/tele"
)

var (
	_ tele.Client
	_ = exec.Command
)

func main() {
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query().Get("q")
		_ = q
		` + call + `
	})
}
`,
	})
	return root
}

// analyzeReading is analyzeAt with the functions that no row stands for read, which no flag does.
func analyzeReading(t *testing.T, dir string, read bool, flags ...string) *report.Report {
	t.Helper()
	fs := flag.NewFlagSet("analyze", flag.ContinueOnError)
	o := withRun(analyzeOpts{})
	o.register(fs)
	o.readUnmodeled = read
	if err := fs.Parse(append([]string{"-C", dir}, flags...)); err != nil {
		t.Fatal(err)
	}
	rep, err := o.analyze([]string{"./..."})
	if err != nil {
		t.Fatal(err)
	}
	return rep
}

// bodiesLeftOut is the number of functions whose bodies the declarations left out.
func bodiesLeftOut(rep *report.Report) int {
	n := 0
	for _, p := range rep.Summary.BodyReplacedPackages {
		n += p.Functions
	}
	return n
}

func TestReadUnmodeled(t *testing.T) {
	const run = "exec.Command(tele.%s(q)).Run()"
	call := func(name string) string { return strings.Replace(run, "%s", name, 1) }
	const send = "var c tele.Client\n\t\texec.Command(c.Send(q)).Run()"
	const get = "var b tele.Box[string]\n\t\texec.Command(b.Get(q)).Run()"
	const put = "var b tele.Box[string]\n\t\texec.Command(b.Put(q)).Run()"
	for _, c := range []struct {
		name string
		call string
		// row is a function and the signature that a row of the user's file writes for it. The keys of anyway and types have
		// no spelling in a rule file, so the test sets them on the pack.
		row    [2]string
		anyway []string
		types  []string
		// findings and left are what the option gives; offFindings is what there is without it.
		findings, left, offFindings int
		// note names the function that the option still assumes, with a note.
		note string
	}{
		{name: "function with a row", call: call("Tag"), findings: 1, left: 1, offFindings: 1},
		{name: "function with no row", call: call("Bare"), findings: 0, offFindings: 1},
		{name: "row with the signature of the version", call: call("Bare"),
			row: [2]string{"example.com/tele.Bare", "func(string) string"}, findings: 1, left: 1, offFindings: 1},
		{name: "row with another signature", call: call("Bare"),
			row: [2]string{"example.com/tele.Bare", "func([]byte) string"}, findings: 0, offFindings: 1},
		{name: "function read anyway", call: call("Run"), anyway: []string{"example.com/tele.Run"}, findings: 1, offFindings: 1},
		{name: "method with a row", call: send, findings: 1, left: 1, offFindings: 1},
		{name: "type read anyway", call: send, types: []string{"example.com/tele.Client"}, findings: 1, offFindings: 1},
		{name: "function with no body", call: call("Asm"), findings: 1, offFindings: 1, note: "example.com/tele.Asm"},
		{name: "generic method with the signature of the version", call: put,
			row: [2]string{"(*example.com/tele.Box).Put", "func(string) string"}, findings: 1, left: 1, offFindings: 1},
		{name: "generic method with another signature", call: put,
			row: [2]string{"(*example.com/tele.Box).Put", "func([]byte) string"}, findings: 0, offFindings: 1},
		{name: "generic method read anyway, without type parameters", call: get,
			anyway: []string{"(*example.com/tele.Box).Get"}, findings: 1, offFindings: 1},
		{name: "generic method read anyway, with type parameters", call: get,
			anyway: []string{"(*example.com/tele.Box[T]).Get"}, findings: 1, offFindings: 1},
	} {
		t.Run(c.name, func(t *testing.T) {
			shipPacks(t, unmodeledPack)
			all, err := loadShippedPacks(builtin.All)
			if err != nil {
				t.Fatal(err)
			}
			rs, err := all[0].RuleSet()
			if err != nil {
				t.Fatal(err)
			}
			rs.ReadAnyway, rs.ReadAnywayTypes = c.anyway, c.types
			dir := writeUnmodeledProject(t, c.call)
			var flags []string
			if c.row[0] != "" {
				writeTree(t, dir, map[string]string{"row.yaml": "model: t/row\nlanguage: go\nentries:\n  - function: \"" + c.row[0] +
					"\"\n    signature: \"" + c.row[1] + "\"\n    moves: [{from: arg0, to: result}]\n"})
				flags = []string{"-rules", dir + "/row.yaml"}
			}
			rep := analyzeReading(t, dir, true, flags...)
			if got, left := len(rep.Findings), bodiesLeftOut(rep); got != c.findings || left != c.left {
				t.Errorf("with the option: %d findings and %d bodies left out, want %d and %d", got, left, c.findings, c.left)
			}
			noted := func(u *taint.Uncertainty) bool { return u.Kind == "unmodeled_library_call" && u.Symbol == c.note }
			if c.note != "" && !slices.ContainsFunc(rep.Uncertainties, noted) {
				t.Errorf("no note says that %s is assumed: %+v", c.note, rep.Uncertainties)
			}
			if got := len(analyzeReading(t, dir, false, flags...).Findings); got != c.offFindings {
				t.Errorf("without the option: %d findings, want %d", got, c.offFindings)
			}
		})
	}
}

// What the user declared is left out with the option too.
func TestReadUnmodeledKeepsUserDeclarations(t *testing.T) {
	shipPacks(t, unmodeledPack)
	dir := writeUnmodeledProject(t, "exec.Command(tele.Bare(q)).Run()")
	writeTree(t, dir, map[string]string{"reads.yaml": "model: t/reads\nlanguage: go\nlibrary: {module: example.com/tele}\nbodies: {default: replaced_by_rows, packages: [example.com/tele], reason: mine}\nentries: []\n"})
	fs := flag.NewFlagSet("analyze", flag.ContinueOnError)
	o := withRun(analyzeOpts{})
	o.register(fs)
	o.readUnmodeled = true
	if err := fs.Parse([]string{"-C", dir, "-rules", dir + "/reads.yaml"}); err != nil {
		t.Fatal(err)
	}
	rep, err := o.analyze([]string{"./..."})
	if err != nil {
		t.Fatal(err)
	}
	if n := len(rep.Findings); n != 1 {
		t.Errorf("findings = %d, want 1: the package the user declared is not read", n)
	}
}
