package main

import (
	"encoding/json"
	"fmt"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// The limits of internal/limits that drop a flow and say so, each on a small program: the handler whose name ends in Under is
// at the limit and has its flow, the one that ends in Over is one past it, has none, and has the note.

type limitReport struct {
	Findings []struct {
		Sink struct {
			Func string `json:"func"`
		} `json:"sink"`
	} `json:"findings"`
	Uncertainties []struct {
		Kind   string `json:"kind"`
		Func   string `json:"func"`
		Detail string `json:"detail"`
	} `json:"uncertainties"`
}

// limitAnalyze runs analyze on the module of one main.go; an analysis that is not complete is as good as a complete one here.
func limitAnalyze(t *testing.T, src string, args ...string) limitReport {
	t.Helper()
	dir := t.TempDir()
	write(t, filepath.Join(dir, "go.mod"), "module example.com/app\n\ngo 1.22\n")
	write(t, filepath.Join(dir, "main.go"), src)
	return limitRun(t, dir, args...)
}

func limitRun(t *testing.T, dir string, args ...string) limitReport {
	t.Helper()
	cmd := exec.Command(binary, append(append([]string{"analyze"}, args...), "./...")...)
	cmd.Stdin = noInput()
	cmd.Dir = dir
	out, err := cmd.Output()
	if err = notFailed(err); err != nil {
		t.Fatalf("analyze: %v", err)
	}
	var r limitReport
	if err := json.Unmarshal(out, &r); err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	return r
}

// found says whether a finding's sink is in the function named (or in a function literal of it).
func (r limitReport) found(name string) bool {
	for _, f := range r.Findings {
		fn := f.Sink.Func[strings.LastIndex(f.Sink.Func, ".")+1:]
		if fn == name || strings.HasPrefix(fn, name+"$") {
			return true
		}
	}
	return false
}

// noted says whether there is a note of the kind, about the function named when one is, whose text has the words.
func (r limitReport) noted(kind, name, words string) bool {
	for _, u := range r.Uncertainties {
		if u.Kind == kind && (name == "" || strings.HasSuffix(u.Func, "."+name)) && strings.Contains(u.Detail, words) {
			return true
		}
	}
	return false
}

const limitHeader = `package main

import (
	"net/http"
	"os"
	"os/exec"
	"strings"
)

var _ = os.Getenv
var _ = strings.Map
var _ http.Handler
var _ = exec.Command
`

// maxCallbacks: a call of a function that a model's row calls is followed for up to four functions that the value may be.
func TestLimitNoteCallbacks(t *testing.T) {
	t.Parallel()
	for _, n := range []int{4, 5} {
		var b strings.Builder
		b.WriteString(limitHeader)
		for i := 1; i <= n; i++ {
			fmt.Fprintf(&b, "func g%d(c rune) rune { exec.Command(string(c)).Run(); return c }\n", i)
		}
		b.WriteString("func h(w http.ResponseWriter, r *http.Request) {\n\tf := g1\n\tswitch os.Getenv(\"N\") {\n")
		for i := 2; i <= n; i++ {
			fmt.Fprintf(&b, "\tcase \"%d\":\n\t\tf = g%d\n", i, i)
		}
		b.WriteString("\t}\n\tstrings.Map(f, r.FormValue(\"x\"))\n}\nfunc main() { http.HandleFunc(\"/\", h) }\n")
		r := limitAnalyze(t, b.String())
		if n <= 4 {
			if !r.found("g1") {
				t.Errorf("%d functions: no flow", n)
			}
			continue
		}
		if r.found("g1") {
			t.Errorf("%d functions: the limit did not drop the flow", n)
		}
		if !r.noted("assumed_call", "h", "the function given to strings.Map is not known here") {
			t.Errorf("%d functions: no note: %+v", n, r.Uncertainties)
		}
	}
}

// The walk that tells which function a value is (sg.exactClosures) stops at a depth of eight.
func TestLimitNoteClosureChain(t *testing.T) {
	t.Parallel()
	for _, n := range []int{7, 9} {
		var b strings.Builder
		b.WriteString(limitHeader)
		b.WriteString("func g(c rune) rune { exec.Command(string(c)).Run(); return c }\nfunc id(c rune) rune { return c }\n")
		b.WriteString("func h(w http.ResponseWriter, r *http.Request) {\n\tf := g\n")
		for i := range n {
			fmt.Fprintf(&b, "\tif os.Getenv(\"A%d\") != \"\" {\n\t\tf = id\n\t}\n", i)
		}
		b.WriteString("\tstrings.Map(f, r.FormValue(\"x\"))\n}\nfunc main() { http.HandleFunc(\"/\", h) }\n")
		r := limitAnalyze(t, b.String())
		if n <= 7 {
			if !r.found("g") {
				t.Errorf("a chain of %d: no flow", n)
			}
			continue
		}
		if r.found("g") {
			t.Errorf("a chain of %d: the limit did not drop the flow", n)
		}
		if !r.noted("assumed_call", "h", "the function given to strings.Map is not known here") {
			t.Errorf("a chain of %d: no note: %+v", n, r.Uncertainties)
		}
	}
}

// The local analysis of a function goes round its blocks up to fifty times: a value that a loop hands on one variable
// a round, against the order of the variables, does not arrive past that.
func TestLimitNoteLocalRounds(t *testing.T) {
	t.Parallel()
	for _, n := range []int{10, 70} {
		var b strings.Builder
		b.WriteString(limitHeader)
		b.WriteString("func h(w http.ResponseWriter, r *http.Request) {\n")
		for i := n; i >= 0; i-- {
			fmt.Fprintf(&b, "\ta%d := \"\"\n", i)
		}
		b.WriteString("\tfor i := 0; i < 100; i++ {\n")
		for i := n; i > 0; i-- {
			fmt.Fprintf(&b, "\t\ta%d = a%d\n", i, i-1)
		}
		fmt.Fprintf(&b, "\t\ta0 = r.FormValue(\"x\")\n\t}\n\texec.Command(a%d).Run()\n}\nfunc main() { http.HandleFunc(\"/\", h) }\n", n)
		r := limitAnalyze(t, b.String())
		if n <= 10 {
			if !r.found("h") {
				t.Errorf("%d variables: no flow", n)
			}
			continue
		}
		if r.found("h") {
			t.Errorf("%d variables: the limit did not drop the flow", n)
		}
		if !r.noted("recursion_approximation", "", "did not reach a fixed point") {
			t.Errorf("%d variables: no note: %+v", n, r.Uncertainties)
		}
	}
}

// Options.MaxPasses: the summaries are made again, pass after pass, while one changes.
func TestLimitNotePasses(t *testing.T) {
	t.Parallel()
	src := limitHeader + `var a, b, c string

func in(w http.ResponseWriter, r *http.Request)  { a = r.FormValue("x") }
func ab(w http.ResponseWriter, r *http.Request)  { b = a }
func bc(w http.ResponseWriter, r *http.Request)  { c = b }
func out(w http.ResponseWriter, r *http.Request) { exec.Command(c).Run() }

func main() {
	http.HandleFunc("/out", out)
	http.HandleFunc("/bc", bc)
	http.HandleFunc("/ab", ab)
	http.HandleFunc("/in", in)
}
`
	if r := limitAnalyze(t, src); !r.found("out") {
		t.Errorf("the default passes: no flow")
	}
	r := limitAnalyze(t, src, "-max-passes", "1")
	if r.found("out") {
		t.Errorf("one pass: the limit did not drop the flow")
	}
	if !r.noted("recursion_approximation", "", "did not stabilise within the pass limit") {
		t.Errorf("one pass: no note: %+v", r.Uncertainties)
	}
}

// maxCallerDepth (internal/sites): the function that a callback_param source names is looked for up to three calls up.
func TestLimitNoteCallbackParamCallers(t *testing.T) {
	t.Parallel()
	for _, n := range []int{3, 4} {
		var b strings.Builder
		b.WriteString(limitHeader)
		b.WriteString("func Route(f func(string)) {}\nfunc l0(f func(string)) { Route(f) }\n")
		for i := 1; i < n; i++ {
			fmt.Fprintf(&b, "func l%d(f func(string)) { l%d(f) }\n", i, i-1)
		}
		fmt.Fprintf(&b, "func main() {\n\tl%d(func(s string) { exec.Command(s).Run() })\n}\n", n-1)
		r := limitCallbackParam(t, b.String())
		if n <= 3 {
			if !r.found("main") {
				t.Errorf("%d calls up: no flow", n)
			}
			continue
		}
		if r.found("main") {
			t.Errorf("%d calls up: the limit did not drop the flow", n)
		}
		if !r.noted("unresolved_callee", "l0", "more than three calls up") {
			t.Errorf("%d calls up: no note: %+v", n, r.Uncertainties)
		}
	}
}

// functionOf (internal/sites) follows a function value through up to eight copies and conversions.
func TestLimitNoteCallbackParamCopies(t *testing.T) {
	t.Parallel()
	for _, n := range []int{8, 10} {
		chain := "func(s string) { exec.Command(s).Run() }"
		for i := range n {
			chain = fmt.Sprintf("%s(%s)", []string{"B", "A"}[i%2], chain)
		}
		r := limitCallbackParam(t, limitHeader+"type A func(string)\ntype B func(string)\nfunc Route(f A) {}\nfunc main() {\n\tRoute("+chain+")\n}\n")
		if n <= 8 {
			if !r.found("main") {
				t.Errorf("%d conversions: no flow", n)
			}
			continue
		}
		if r.found("main") {
			t.Errorf("%d conversions: the limit did not drop the flow", n)
		}
		if !r.noted("unresolved_callee", "main", "a long chain of copies") {
			t.Errorf("%d conversions: no note: %+v", n, r.Uncertainties)
		}
	}
}

func limitCallbackParam(t *testing.T, src string) limitReport {
	t.Helper()
	rules := filepath.Join(t.TempDir(), "cb.yaml")
	write(t, rules, "sources:\n  - kind: callback_param\n    symbol: example.com/app.Route\n    operand: 0\n    from: 0\n    labels: [user_input]\n")
	return limitAnalyze(t, src, "-rules", rules)
}

// maxImplMethods: a package whose body is replaced, given a value of a type of the project as an interface, is taken to
// call each method of the type, for up to eight methods.
func TestLimitNoteImplementationMethods(t *testing.T) {
	t.Parallel()
	for _, n := range []int{8, 9} {
		root := t.TempDir()
		lib, app := filepath.Join(root, "lib"), filepath.Join(root, "app")
		write(t, filepath.Join(lib, "go.mod"), "module example.com/lib\n\ngo 1.22\n")
		write(t, filepath.Join(lib, "lib.go"), "package lib\n\nfunc Use(v any, s string) {}\n")
		write(t, filepath.Join(app, "go.mod"), "module example.com/app\n\ngo 1.22\n\nrequire example.com/lib v0.0.0\n\nreplace example.com/lib => ../lib\n")
		var b strings.Builder
		b.WriteString("package main\n\nimport (\n\t\"net/http\"\n\t\"os/exec\"\n\n\t\"example.com/lib\"\n)\n\ntype T struct{}\n\nfunc (*T) M1(s string) { exec.Command(s).Run() }\n")
		for i := 2; i <= n; i++ {
			fmt.Fprintf(&b, "func (*T) M%d(s string) {}\n", i)
		}
		b.WriteString("func h(w http.ResponseWriter, r *http.Request) { lib.Use(&T{}, r.FormValue(\"x\")) }\nfunc main() { http.HandleFunc(\"/\", h) }\n")
		write(t, filepath.Join(app, "main.go"), b.String())
		rules := filepath.Join(root, "replaced.yaml")
		write(t, rules, "ruleset: t@1\nbody_replaced_packages:\n  - package: example.com/lib\n    reason: the body is the model\n")
		r := limitRun(t, app, "-rules", rules)
		if n <= 8 {
			if !r.found("M1") {
				t.Errorf("%d methods: no flow", n)
			}
			continue
		}
		if r.found("M1") {
			t.Errorf("%d methods: the limit did not drop the flow", n)
		}
		if !r.noted("unresolved_callee", "h", "the methods that it may call on it are not followed") {
			t.Errorf("%d methods: no note: %+v", n, r.Uncertainties)
		}
	}
}
