package main

import (
	"encoding/json"
	"fmt"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// The limits of internal/limits that drop a flow and say so, each on a small program made in two sizes: the smaller is within
// the limit and has its flow or no note, the larger is past it and has the note.

type limitReport struct {
	Findings []struct {
		Source struct {
			Func string `json:"func"`
		} `json:"source"`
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
	write(t, rules, `entries:
    - callbacks:
        - function_at: arg0
          value_from:
            - at: args
              label: http.request
      function: example.com/app.Route
language: go
model: migrated/limitnotes-262
`)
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
		write(t, rules, `model: test/replaced
language: go
library: {module: example.com/lib}
bodies:
  default: replaced_by_rows
  packages: [example.com/lib]
  reason: the body is the model
entries: []
`)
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

// A function value converted from one function type to another is followed back through eight conversions (sg.FuncRef).
func TestLimitNoteConversionChain(t *testing.T) {
	t.Parallel()
	for _, n := range []int{6, 7} {
		var b strings.Builder
		b.WriteString("package main\n\nimport (\n\t\"net/http\"\n\t\"os/exec\"\n\t\"slices\"\n)\n\n")
		for i := 0; i <= n; i++ {
			fmt.Fprintf(&b, "type F%d func(string) bool\n", i)
		}
		b.WriteString("func h(w http.ResponseWriter, r *http.Request) {\n\tvar f0 F0 = func(s string) bool { exec.Command(s).Run(); return false }\n")
		for i := 1; i <= n; i++ {
			fmt.Fprintf(&b, "\tf%d := F%d(f%d)\n", i, i, i-1)
		}
		fmt.Fprintf(&b, "\tslices.ContainsFunc([]string{r.FormValue(\"x\")}, f%d)\n}\nfunc main() { http.HandleFunc(\"/\", h) }\n", n)
		r := limitAnalyze(t, b.String())
		if n <= 6 {
			if !r.found("h") {
				t.Errorf("%d conversions: no flow", n)
			}
			continue
		}
		if r.found("h") {
			t.Errorf("%d conversions: the limit did not drop the flow", n)
		}
		if !r.noted("unresolved_callee", "h", "the function given to slices.ContainsFunc is not known here") {
			t.Errorf("%d conversions: no note: %+v", n, r.Uncertainties)
		}
	}
}

// A function held in an interface is followed back through eight conversions (sg.Unboxed). No flow goes through it here,
// so only the note tells the two sizes apart.
func TestLimitNoteUnboxedChain(t *testing.T) {
	t.Parallel()
	for _, n := range []int{6, 7} {
		var b strings.Builder
		b.WriteString("package main\n\nimport (\n\t\"net/http\"\n\t\"os\"\n\t\"runtime\"\n)\n\ntype E interface{}\n\n")
		b.WriteString("func h(w http.ResponseWriter, r *http.Request) {\n\tvar i0 any = os.Remove\n")
		for i := 1; i <= n; i++ {
			typ := "any"
			if i%2 == 1 {
				typ = "E"
			}
			fmt.Fprintf(&b, "\tvar i%d %s = i%d\n", i, typ, i-1)
		}
		fmt.Fprintf(&b, "\truntime.SetFinalizer(r.FormValue(\"x\"), i%d)\n}\nfunc main() { http.HandleFunc(\"/\", h) }\n", n)
		r := limitAnalyze(t, b.String())
		noted := r.noted("unresolved_callee", "h", "the function given to runtime.SetFinalizer is not known here")
		if noted != (n > 6) {
			t.Errorf("%d conversions: noted %t: %+v", n, noted, r.Uncertainties)
		}
	}
}

// The types that a printed value of an interface type may hold are followed back to a depth of six (goir.dynTypes). Each
// variable that hands the value to a narrower interface takes three of it.
func TestLimitNoteDynTypes(t *testing.T) {
	t.Parallel()
	for _, n := range []int{0, 1} {
		var b strings.Builder
		b.WriteString("package main\n\nimport (\n\t\"fmt\"\n\t\"net/http\"\n\t\"os/exec\"\n)\n\n")
		b.WriteString("type I0 interface {\n\tM()\n\tString() string\n}\ntype I1 interface{ String() string }\ntype T struct{ s string }\n")
		b.WriteString("func (T) M() {}\nfunc (t T) String() string { exec.Command(t.s).Run(); return t.s }\n")
		b.WriteString("func h(w http.ResponseWriter, r *http.Request) {\n\tvar i0 I0 = T{r.FormValue(\"x\")}\n")
		for i := 1; i <= n; i++ {
			fmt.Fprintf(&b, "\tvar i%d I%d = i%d\n", i, i, i-1)
		}
		fmt.Fprintf(&b, "\tfmt.Println(i%d)\n}\nfunc main() { http.HandleFunc(\"/\", h) }\n", n)
		r := limitAnalyze(t, b.String())
		if n == 0 {
			if !r.found("String") {
				t.Errorf("no variable in between: no flow")
			}
			continue
		}
		if r.found("String") {
			t.Errorf("a narrower variable: the limit did not drop the flow")
		}
		if !r.noted("dynamic_dispatch", "h", "fmt.Println calls methods of its operand that rivus cannot tell") {
			t.Errorf("a narrower variable: no note: %+v", r.Uncertainties)
		}
	}
}
