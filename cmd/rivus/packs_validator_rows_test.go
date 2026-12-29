package main

import (
	"fmt"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// The fixed cases of the rows of go-validator.yaml for the errors of ValidateMap, for RegisterTranslation, and for the
// functions whose rows say that they carry nothing (the options of New, the translations, NotBlank). The library is a stub
// whose bodies do nothing, so what is found comes from the rows.

const validatorRowsModule = "github.com/go-playground/validator/v10"

func validatorRowsFiles(app string) map[string]string {
	return map[string]string{
		"lib/go.mod": "module " + validatorRowsModule + "\n\ngo 1.21\n",
		"lib/validator.go": `package validator

import "context"

type Translator interface{}

type FieldError interface{ Value() interface{} }

type ValidationErrors []FieldError

func (ValidationErrors) Error() string { return "" }

type Option func(*Validate)

type Validate struct{}

func New(options ...Option) *Validate { return &Validate{} }

func WithRequiredStructEnabled() Option { return nil }

func WithPrivateFieldValidation() Option { return nil }

func WithTagNameFuncBlankOmit() Option { return nil }

func (v *Validate) ValidateMap(data, rules map[string]interface{}) map[string]interface{} { return nil }

func (v Validate) ValidateMapCtx(ctx context.Context, data, rules map[string]interface{}) map[string]interface{} {
	return nil
}

func (v *Validate) RegisterTranslation(tag string, trans Translator, register func(Translator) error, translate func(Translator) string) error {
	return nil
}
`,
		"lib/non-standard/validators/notblank.go": "package validators\n\nfunc NotBlank(v interface{}) bool { return false }\n",
		"lib/translations/en/en.go":               "package en\n\nimport \"" + validatorRowsModule + "\"\n\nfunc RegisterDefaultTranslations(v *validator.Validate, t validator.Translator) error { return nil }\n",
		"app/go.mod":                              "module example.com/app\n\ngo 1.26\n\nrequire " + validatorRowsModule + " v10.30.6\n\nreplace " + validatorRowsModule + " => ../lib\n",
		"app/main.go":                             app,
	}
}

// validatorRowsProgram is one program of the handlers of the cases: the body of a case is that of its handler.
var validatorRowsProgram = casesProgram{
	write: func(t *testing.T, main string) string {
		t.Helper()
		root := t.TempDir()
		writeTree(t, root, validatorRowsFiles(main))
		return filepath.Join(root, "app")
	},
	file: func(_ *testing.T, n int, c packCase) string {
		return fmt.Sprintf("package main\n\nimport (\n\t\"context\"\n\t\"errors\"\n\t\"net/http\"\n\t\"os/exec\"\n\n\t\""+validatorRowsModule+"\"\n%[2]s)\n\n"+
			"var (\n\t_ = context.Background\n\t_ = errors.New\n\t_ = exec.Command\n)\n\nfunc h%[1]d(w http.ResponseWriter, r *http.Request) {\n%[3]s\n}\n\n"+
			"func init() { http.HandleFunc(\"/%[1]d\", h%[1]d); _ = http.ListenAndServe(\":0\", nil) }\n", n, c.imports, c.body)
	},
	analyze: analyzeWithValidatorStub,
}

func TestValidatorPackValidateMapErrorsHoldTheData(t *testing.T) {
	t.Parallel()
	const value = `exec.Command(es[0].Value().(string)).Run()`
	cases := []struct {
		name, handler string
		findings      int
	}{
		{"a value of data", `m := validator.New().ValidateMap(map[string]interface{}{"k": r.FormValue("a")}, map[string]interface{}{"k": "email"})
	es := m["k"].(validator.ValidationErrors)
	` + value, 1},
		{"the Ctx form", `m := validator.New().ValidateMapCtx(context.Background(), map[string]interface{}{"k": r.FormValue("a")}, map[string]interface{}{"k": "email"})
	es := m["k"].(validator.ValidationErrors)
	` + value, 1},
		{"a value of a nested map", `m := validator.New().ValidateMap(map[string]interface{}{"o": map[string]interface{}{"k": r.FormValue("a")}}, map[string]interface{}{})
	es := m["o"].(map[string]interface{})["k"].(validator.ValidationErrors)
	` + value, 1},
		{"the rules only", `m := validator.New().ValidateMap(map[string]interface{}{"k": "x"}, map[string]interface{}{"k": r.FormValue("a")})
	es := m["k"].(validator.ValidationErrors)
	` + value, 0},
		// Known false findings: the text of the errors holds names, not the value, but the element is carried whole.
		{"known false finding: the map printed", `m := validator.New().ValidateMap(map[string]interface{}{"k": r.FormValue("a")}, map[string]interface{}{"k": "email"})
	fmt.Fprint(w, m)`, 1},
		{"known false finding: the text of an error of the map printed", `m := validator.New().ValidateMap(map[string]interface{}{"k": r.FormValue("a")}, map[string]interface{}{"k": "email"})
	fmt.Fprint(w, m["k"].(error).Error())`, 1},
	}
	programs := make([]packCase, len(cases))
	for i, c := range cases {
		programs[i] = packCase{name: c.name, body: c.handler}
		if strings.Contains(c.handler, "fmt.") {
			programs[i].imports = "\t\"fmt\"\n"
		}
	}
	results := analyzeProgramCases(t, validatorRowsProgram, programs, nil)[0]
	for i, c := range cases {
		if got := len(results[i].findings); got != c.findings {
			t.Errorf("%s: %d findings, want %d", c.name, got, c.findings)
		}
		if notes := libraryNotes(results[i].uncertainties, validatorRowsModule); c.findings > 0 && !slices.Contains(notes, "model_approximation") {
			t.Errorf("%s: notes %v, want model_approximation", c.name, notes)
		}
	}
}

func TestValidatorPackRegisterTranslation(t *testing.T) {
	t.Parallel()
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
	results := analyzeProgramCases(t, validatorRowsProgram, programs, nil)[0]
	for i, c := range cases {
		if got := len(results[i].findings); got != c.findings {
			t.Errorf("%s: %d findings, want %d", c.name, got, c.findings)
		}
		if notes := libraryNotes(results[i].uncertainties, validatorRowsModule); c.note != "" && !slices.Contains(notes, c.note) {
			t.Errorf("%s: notes %v, want %s", c.name, notes, c.note)
		}
		// in the whole program: no case may have one
		if notes := libraryNotes(results[i].rep.Uncertainties, validatorRowsModule); slices.Contains(notes, "assumed_call") {
			t.Errorf("%s: notes %v, want no assumed_call: the row says which function is run", c.name, notes)
		}
	}
}

func TestValidatorPackFunctionsThatCarryNothing(t *testing.T) {
	t.Parallel()
	imports := "\tnv \"" + validatorRowsModule + "/non-standard/validators\"\n\t\"" + validatorRowsModule + "/translations/en\"\n"
	got := analyzeProgramCases(t, validatorRowsProgram, []packCase{{name: "each function", imports: imports, body: `v := validator.New(validator.WithRequiredStructEnabled(), validator.WithPrivateFieldValidation(), validator.WithTagNameFuncBlankOmit())
	_ = en.RegisterDefaultTranslations(v, r.FormValue("a"))
	if nv.NotBlank(r.FormValue("b")) {
		return
	}`}}, nil)[0][0]
	// The options are functions given to New, which its row does not call: that note stays for the library's own.
	if notes := libraryNotes(got.rep.Uncertainties, validatorRowsModule); len(got.rep.Findings) != 0 || slices.Contains(notes, "unmodeled_library_call") {
		t.Errorf("%d findings, notes %v, want no finding and no unmodeled_library_call: each function has a row", len(got.rep.Findings), notes)
	}
}
