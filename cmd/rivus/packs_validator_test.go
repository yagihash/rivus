package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/yagihash/rivus/internal/report"
)

// The fixed cases of the validator packs (internal/packs/models/go-validator.yaml for v10, go-validator-v9.yaml for v9, over two
// import paths). The library is a stub module that a replace points to, so nothing is fetched. Its Struct has a body that reaches a
// sink: with the pack, the body is replaced by the rows, so the value given to Struct does not reach that sink; read with the
// body (-rules-exclude), it is a finding. With the pack the error holds the value given as what FieldError.Value reads, and
// its text does not print it. A function that the program registers is given the value under validation: with the pack its
// parameter is a source, without it nothing calls the function.

type validatorLib struct {
	name    string // the pack, as summary.packs names it
	module  string // the import path the program writes
	version string
}

var validatorLibs = []validatorLib{
	{"go/validator", "github.com/go-playground/validator/v10", "v10.30.6"},
	{"go/validator-v9", "gopkg.in/go-playground/validator.v9", "v9.31.0"},
	{"go/validator-v9", "github.com/go-playground/validator", "v9.31.0+incompatible"},
}

func validatorFiles(l validatorLib, appBody string) map[string]string {
	pkg := "validator"
	return map[string]string{
		"lib/go.mod": "module " + l.module + "\n\ngo 1.21\n",
		"lib/validator.go": `package ` + pkg + `

import (
	"fmt"
	"os/exec"
	"reflect"
)

type FieldLevel interface{ Field() reflect.Value }

type Func func(fl FieldLevel) bool

type Validate struct{}

func New() *Validate { return &Validate{} }

func (v *Validate) RegisterValidation(tag string, fn Func) error { return nil }

func (v *Validate) Struct(s interface{}) error {
	return exec.Command(fmt.Sprint(s)).Run()
}

type FieldError interface {
	Value() interface{}
	Field() string
}

type ValidationErrors []FieldError

func (ValidationErrors) Error() string { return "" }
`,
		"app/go.mod":  "module example.com/app\n\ngo 1.26\n\nrequire " + l.module + " " + l.version + "\n\nreplace " + l.module + " => ../lib\n",
		"app/main.go": "package main\n\nimport (\n\t\"errors\"\n\t\"fmt\"\n\t\"net/http\"\n\t\"os/exec\"\n\n\t\"" + l.module + "\"\n)\n\nvar (\n\t_ = errors.New\n\t_ = fmt.Sprint\n\t_ = exec.Command\n)\n\n" + appBody,
	}
}

type validatorRun struct {
	findings int
	packs    []string
}

func analyzeValidator(t *testing.T, l validatorLib, appBody string, args ...string) validatorRun {
	t.Helper()
	root := t.TempDir()
	writeTree(t, root, validatorFiles(l, appBody))
	// With the pack the stub is the dependency it stands for. A run that leaves the pack out reads it as the project's own
	// code, which a directory that a replace points to is: the sink in its Struct is then a finding.
	base := []string{"analyze", "-C", filepath.Join(root, "app")}
	if len(args) == 0 {
		base = append(base, "-dep-dir", "../lib")
	}
	cmd := exec.Command(binary, append(base, args...)...)
	cmd.Env = append(os.Environ(), "GOPROXY=off", "GOTOOLCHAIN=local")
	var stdout, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	if err := cmd.Run(); err != nil {
		if ee, ok := err.(*exec.ExitError); !ok || ee.ExitCode() != 1 { // 1: findings
			t.Fatalf("%v\n%s", err, stderr.String())
		}
	}
	var res struct {
		Findings []json.RawMessage `json:"findings"`
		Summary  struct {
			Packs *struct {
				Loaded []struct {
					Pack string `json:"pack"`
					How  string `json:"how"`
				} `json:"loaded"`
			} `json:"packs"`
		} `json:"summary"`
	}
	if err := json.Unmarshal(stdout.Bytes(), &res); err != nil {
		t.Fatalf("%v\n%s\n%s", err, stdout.String(), stderr.String())
	}
	out := validatorRun{findings: len(res.Findings)}
	if res.Summary.Packs != nil {
		for _, p := range res.Summary.Packs.Loaded {
			out.packs = append(out.packs, p.Pack+":"+p.How)
		}
	}
	return out
}

func TestValidatorPackBodyIsReplaced(t *testing.T) {
	t.Parallel()
	for _, l := range validatorLibs {
		t.Run(l.module, func(t *testing.T) {
			t.Parallel()
			app := `func h(w http.ResponseWriter, r *http.Request) {
	v := validator.New()
	_ = v.Struct(r.FormValue("name"))
}

var _ = exec.Command

func main() { http.HandleFunc("/", h); _ = http.ListenAndServe(":0", nil) }
`
			withPack := analyzeValidator(t, l, app)
			if got := strings.Join(withPack.packs, ","); got != l.name+":auto" {
				t.Fatalf("loaded %q, want %s:auto", got, l.name)
			}
			if withPack.findings != 0 {
				t.Errorf("with the pack: %d findings, want 0 (the body of Struct is not read, and nothing reads the error)", withPack.findings)
			}
			without := analyzeValidator(t, l, app, "-rules-exclude", "builtin:"+l.name)
			if without.findings == 0 {
				t.Errorf("without the pack: no finding, want the one of the body of Struct")
			}
		})
	}
}

func TestValidatorPackRegisteredFunctionIsASource(t *testing.T) {
	t.Parallel()
	for _, l := range validatorLibs {
		t.Run(l.module, func(t *testing.T) {
			t.Parallel()
			app := `func main() {
	v := validator.New()
	_ = v.RegisterValidation("run", func(fl validator.FieldLevel) bool {
		return exec.Command(fl.Field().String()).Run() == nil
	})
	_ = http.ListenAndServe(":0", nil)
}
`
			if got := analyzeValidator(t, l, app); got.findings == 0 {
				t.Errorf("with the pack: no finding, want the value under validation to reach the command")
			}
			if got := analyzeValidator(t, l, app, "-rules-exclude", "builtin:"+l.name); got.findings != 0 {
				t.Errorf("without the pack: %d findings, want 0 (nothing calls the function)", got.findings)
			}
		})
	}
}

// validatorProgram is one program of the handlers of the cases, over the stub of l: the body of a case uses err, the error of
// Struct.
func validatorProgram(l validatorLib) casesProgram {
	return casesProgram{
		write: func(t *testing.T, main string) string {
			t.Helper()
			root := t.TempDir()
			files := validatorFiles(l, "")
			files["app/main.go"] = main
			// report is what the case that prints by a helper calls
			files["app/report.go"] = "package main\n\nimport (\n\t\"fmt\"\n\t\"net/http\"\n)\n\nfunc report(w http.ResponseWriter, err error) { fmt.Fprintf(w, \"%v\", err) }\n"
			writeTree(t, root, files)
			return filepath.Join(root, "app")
		},
		file: func(_ *testing.T, n int, c packCase) string {
			return fmt.Sprintf(`package main

import (
	"errors"
	"fmt"
	"net/http"
	"os/exec"

	"%[2]s"
)

var (
	_ = errors.New
	_ = fmt.Sprint
	_ = exec.Command
)

func h%[1]d(w http.ResponseWriter, r *http.Request) {
	err := validator.New().Struct(r.FormValue("name"))
	%[3]s
}

func init() { http.HandleFunc("/%[1]d", h%[1]d); _ = http.ListenAndServe(":0", nil) }
`, n, l.module, c.body)
		},
		analyze: analyzeWithValidatorStub,
	}
}

// analyzeWithValidatorStub analyses dir with the stub of the library read as a dependency, as in analyzeValidator.
func analyzeWithValidatorStub(t *testing.T, dir string, flags ...string) *report.Report {
	t.Helper()
	return analyzeBinary(t, dir, append([]string{"-dep-dir", "../lib"}, flags...)...)
}

func TestValidatorPackErrorHoldsTheValue(t *testing.T) {
	t.Parallel()
	for _, l := range validatorLibs {
		t.Run(l.module, func(t *testing.T) {
			t.Parallel()
			cases := []struct {
				name, use string
				findings  int
			}{
				{"Value after a type assertion", `exec.Command(err.(validator.ValidationErrors)[0].Value().(string)).Run()`, 1},
				{"Value in a range", `if es, ok := err.(validator.ValidationErrors); ok {
		for _, e := range es {
			exec.Command(e.Value().(string)).Run()
		}
	}`, 1},
				{"the name of the field", `exec.Command(err.(validator.ValidationErrors)[0].Field()).Run()`, 0},
				{"the text of the error", `exec.Command(err.Error()).Run()`, 0},
				{"the text of the errors", `exec.Command(err.(validator.ValidationErrors).Error()).Run()`, 0},
				{"the error printed to the response", `fmt.Fprintf(w, "bad: %v", err)`, 0},
				{"the error printed to the response on a line", `fmt.Fprintln(w, err)`, 0},
				{"the error printed to the response by a helper", `report(w, err)`, 0},
				{"the wrapped error printed to the response", `wrapped := fmt.Errorf("bad: %w", err)
	fmt.Fprint(w, wrapped)`, 0},
				{"the value printed to the response", `fmt.Fprint(w, err.(validator.ValidationErrors)[0].Value())`, 1},
				{"Value after AsType of the wrapped error", `wrapped := fmt.Errorf("bad: %w", err)
	if es, ok := errors.AsType[validator.ValidationErrors](wrapped); ok {
		exec.Command(es[0].Value().(string)).Run()
	}`, 1},
			}
			programs := make([]packCase, len(cases))
			for i, c := range cases {
				programs[i] = packCase{name: c.name, body: c.use}
			}
			results := analyzeProgramCases(t, validatorProgram(l), programs, nil)[0]
			for i, c := range cases {
				if got := len(results[i].findings); got != c.findings {
					t.Errorf("%s: %d findings, want %d", c.name, got, c.findings)
				}
			}
		})
	}
}
