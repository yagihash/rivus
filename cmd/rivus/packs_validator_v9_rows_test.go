package main

import (
	"bytes"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// The fixed cases of the rows of go-validator-v9.yaml for RegisterTranslation, over both import paths, and for the functions
// of the subpackages whose rows say that they carry nothing (the translations, NotBlank). The library is a stub whose bodies
// do nothing, so what is found comes from the rows.

const validatorV9Module = "gopkg.in/go-playground/validator.v9"

type validatorV9Run struct {
	findings int
	// the kinds of the uncertainties that name the library
	notes []string
}

// analyzeValidatorV9 runs handler in a request handler of a program that imports l as validator, and imports.
func analyzeValidatorV9(t *testing.T, l validatorLib, imports, handler string) validatorV9Run {
	t.Helper()
	app := "package main\n\nimport (\n\t\"errors\"\n\t\"net/http\"\n\t\"os/exec\"\n\n\tvalidator \"" + l.module + "\"\n" + imports + ")\n\nvar (\n\t_ = errors.New\n\t_ = exec.Command\n)\n\nfunc h(w http.ResponseWriter, r *http.Request) {\n" + handler + "\n}\n\nfunc main() { http.HandleFunc(\"/\", h); _ = http.ListenAndServe(\":0\", nil) }\n"
	root := t.TempDir()
	writeTree(t, root, map[string]string{
		"lib/go.mod": "module " + l.module + "\n\ngo 1.21\n",
		"lib/validator.go": `package validator

type Translator interface{}

type Validate struct{}

func New() *Validate { return &Validate{} }

func (v *Validate) RegisterTranslation(tag string, trans Translator, register func(Translator) error, translate func(Translator) string) error {
	return nil
}
`,
		"lib/non-standard/validators/notblank.go": "package validators\n\nfunc NotBlank(v interface{}) bool { return false }\n",
		"lib/translations/en/en.go":               "package en\n\nimport \"" + l.module + "\"\n\nfunc RegisterDefaultTranslations(v *validator.Validate, t validator.Translator) error { return nil }\n",
		"app/go.mod":                              "module example.com/app\n\ngo 1.26\n\nrequire " + l.module + " " + l.version + "\n\nreplace " + l.module + " => ../lib\n",
		"app/main.go":                             app,
	})
	cmd := exec.Command(binary, "analyze", "-C", filepath.Join(root, "app"), "-dep-dir", "../lib")
	cmd.Env = append(os.Environ(), "GOPROXY=off", "GOTOOLCHAIN=local")
	var stdout, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	if err := cmd.Run(); err != nil {
		if ee, ok := err.(*exec.ExitError); !ok || ee.ExitCode() != 1 { // 1: findings
			t.Fatalf("%v\n%s", err, stderr.String())
		}
	}
	var res struct {
		Findings      []json.RawMessage `json:"findings"`
		Uncertainties []struct {
			Kind   string `json:"kind"`
			Symbol string `json:"symbol"`
			Detail string `json:"detail"`
		} `json:"uncertainties"`
	}
	if err := json.Unmarshal(stdout.Bytes(), &res); err != nil {
		t.Fatalf("%v\n%s\n%s", err, stdout.String(), stderr.String())
	}
	out := validatorV9Run{findings: len(res.Findings)}
	for _, u := range res.Uncertainties {
		if strings.Contains(u.Symbol+u.Detail, l.module) {
			out.notes = append(out.notes, u.Kind)
		}
	}
	return out
}

func TestValidatorV9PackRegisterTranslation(t *testing.T) {
	t.Parallel()
	for _, l := range validatorLibs {
		if l.name != "go/validator-v9" {
			continue
		}
		for _, c := range []struct {
			name, handler string
			findings      int
			note          string
		}{
			{"the register function is run with the translator", `var t validator.Translator = r.FormValue("a")
	_ = validator.New().RegisterTranslation("x", t, func(t validator.Translator) error {
		return exec.Command(t.(string)).Run()
	}, nil)`, 1, ""},
			{"its error is returned", `c := r.FormValue("a")
	err := validator.New().RegisterTranslation("x", nil, func(validator.Translator) error { return errors.New(c) }, nil)
	exec.Command(err.Error()).Run()`, 1, ""},
			{"the translation function is noted", `c := r.FormValue("a")
	_ = validator.New().RegisterTranslation("x", nil, func(validator.Translator) error { return nil }, func(validator.Translator) string {
		exec.Command(c).Run()
		return ""
	})`, 1, "func_value_into_dependency"},
		} {
			got := analyzeValidatorV9(t, l, "", c.handler)
			if got.findings != c.findings {
				t.Errorf("%s: %s: %d findings, want %d", l.module, c.name, got.findings, c.findings)
			}
			if c.note != "" && !slices.Contains(got.notes, c.note) {
				t.Errorf("%s: %s: notes %v, want %s", l.module, c.name, got.notes, c.note)
			}
			if slices.Contains(got.notes, "assumed_call") {
				t.Errorf("%s: %s: notes %v, want no assumed_call: the row says which function is run", l.module, c.name, got.notes)
			}
		}
	}
}

func TestValidatorV9PackSubpackagesCarryNothing(t *testing.T) {
	t.Parallel()
	l := validatorLib{"go/validator-v9", validatorV9Module, "v9.31.0"}
	imports := "\tnv \"" + validatorV9Module + "/non-standard/validators\"\n\t\"" + validatorV9Module + "/translations/en\"\n"
	// The error goes to a command, so that a row that carried the translator would be a finding. NotBlank returns a bool,
	// which shows nothing at a sink: of its row only the note is checked.
	got := analyzeValidatorV9(t, l, imports, `err := en.RegisterDefaultTranslations(validator.New(), r.FormValue("a"))
	exec.Command(err.Error()).Run()
	if nv.NotBlank(r.FormValue("b")) {
		return
	}`)
	if got.findings != 0 || slices.Contains(got.notes, "unmodeled_library_call") {
		t.Errorf("%d findings, notes %v, want no finding and no unmodeled_library_call: each function has a row", got.findings, got.notes)
	}
}
