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

// Handlers that write the message and the values to a page, each through a function that is solved once: however a value
// is taken from the errors, the values stay beside the message in the function's summary.
func TestPackValidatorMessageAndValueInAPage(t *testing.T) {
	t.Parallel()
	const body = `type signup struct{ Email string }

var validate = validator.New()

func asserted(err error) string {
	return err.Error() + fmt.Sprint(err.(validator.ValidationErrors)[0].Value())
}

func as(err error) string {
	var ves validator.ValidationErrors
	errors.As(err, &ves)
	return err.Error() + fmt.Sprint(ves[0].Value())
}

func one(err error) string {
	fe := err.(validator.FieldError)
	return err.Error() + fmt.Sprint(fe.Value())
}

func h1(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html")
	fmt.Fprint(w, asserted(validate.Struct(signup{Email: r.FormValue("email")})))
}

func h2(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html")
	fmt.Fprint(w, as(validate.Struct(signup{Email: r.FormValue("email")})))
}

func h3(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html")
	for _, fe := range validate.Struct(signup{Email: r.FormValue("email")}).(validator.ValidationErrors) {
		fmt.Fprint(w, one(fe))
	}
}

func main() {
	http.HandleFunc("/1", h1)
	http.HandleFunc("/2", h2)
	http.HandleFunc("/3", h3)
}
`
	if got := analyzeValidator(t, validatorLibs[0], body); got.findings != 3 {
		t.Errorf("%d findings, want 3 (packs %v)", got.findings, got.packs)
	}
}
