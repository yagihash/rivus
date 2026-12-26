package main

import "testing"

// The message of a ValidationErrors does not print the values that failed, and FieldError.Value reads them: a function that
// returns both keeps the values in its summary, when it is solved twice (it calls itself) as when the caller does the same.
func TestPackValidatorMessageAndValue(t *testing.T) {
	t.Parallel()
	const head = `var again bool

type signup struct{ Email string }

`
	const run = `func handle(r *http.Request) {
	err := validator.New().Struct(signup{Email: r.FormValue("email")})
`
	const tail = `}

func main() {
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) { handle(r) })
}
`
	for name, body := range map[string]string{
		"helper": head + `func text(err error) string {
	if again {
		return text(err)
	}
	return err.Error() + fmt.Sprint(err.(validator.ValidationErrors)[0].Value())
}

` + run + "\t_ = exec.Command(text(err)).Run()\n" + tail,
		"inline": head + run + "\t_ = exec.Command(err.Error() + fmt.Sprint(err.(validator.ValidationErrors)[0].Value())).Run()\n" + tail,
	} {
		if got := analyzeValidator(t, validatorLibs[0], body); got.findings != 1 {
			t.Errorf("%s: %d findings, want 1 (packs %v)", name, got.findings, got.packs)
		}
	}
}
