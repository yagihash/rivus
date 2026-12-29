package main

import (
	"fmt"
	"path/filepath"
	"slices"
	"testing"
)

// The fixed cases of the rows of go-validator-v9.yaml for RegisterTranslation, over both import paths, and for the functions
// of the subpackages whose rows say that they carry nothing (the translations, NotBlank). The library is a stub whose bodies
// do nothing, so what is found comes from the rows.

const validatorV9Module = "gopkg.in/go-playground/validator.v9"

// validatorV9Program is one program of the handlers of the cases, which import l as validator: the body of a case is that of
// its handler.
func validatorV9Program(l validatorLib) casesProgram {
	return casesProgram{
		write: func(t *testing.T, main string) string {
			t.Helper()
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
				"app/main.go":                             main,
			})
			return filepath.Join(root, "app")
		},
		file: func(_ *testing.T, n int, c packCase) string {
			return fmt.Sprintf("package main\n\nimport (\n\t\"errors\"\n\t\"net/http\"\n\t\"os/exec\"\n\n\tvalidator \""+l.module+"\"\n%[2]s)\n\n"+
				"var (\n\t_ = errors.New\n\t_ = exec.Command\n)\n\nfunc h%[1]d(w http.ResponseWriter, r *http.Request) {\n%[3]s\n}\n\n"+
				"func init() { http.HandleFunc(\"/%[1]d\", h%[1]d); _ = http.ListenAndServe(\":0\", nil) }\n", n, c.imports, c.body)
		},
		analyze: analyzeWithValidatorStub,
	}
}

func TestValidatorV9PackRegisterTranslation(t *testing.T) {
	t.Parallel()
	for _, l := range validatorLibs {
		if l.name != "go/validator-v9" {
			continue
		}
		cases := []struct {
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
		}
		programs := make([]packCase, len(cases))
		for i, c := range cases {
			programs[i] = packCase{name: c.name, body: c.handler}
		}
		results := analyzeProgramCases(t, validatorV9Program(l), programs, nil)[0]
		for i, c := range cases {
			if got := len(results[i].findings); got != c.findings {
				t.Errorf("%s: %s: %d findings, want %d", l.module, c.name, got, c.findings)
			}
			if notes := libraryNotes(results[i].uncertainties, l.module); c.note != "" && !slices.Contains(notes, c.note) {
				t.Errorf("%s: %s: notes %v, want %s", l.module, c.name, notes, c.note)
			}
			// in the whole program: no case may have one
			if notes := libraryNotes(results[i].rep.Uncertainties, l.module); slices.Contains(notes, "assumed_call") {
				t.Errorf("%s: %s: notes %v, want no assumed_call: the row says which function is run", l.module, c.name, notes)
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
	got := analyzeProgramCases(t, validatorV9Program(l), []packCase{{name: "each function", imports: imports, body: `err := en.RegisterDefaultTranslations(validator.New(), r.FormValue("a"))
	exec.Command(err.Error()).Run()
	if nv.NotBlank(r.FormValue("b")) {
		return
	}`}}, nil)[0][0]
	if notes := libraryNotes(got.rep.Uncertainties, l.module); len(got.rep.Findings) != 0 || slices.Contains(notes, "unmodeled_library_call") {
		t.Errorf("%d findings, notes %v, want no finding and no unmodeled_library_call: each function has a row", len(got.rep.Findings), notes)
	}
}
