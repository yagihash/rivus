package main

import (
	"fmt"
	"net/http"

	"github.com/go-playground/validator/v10"
)

type signup struct {
	Email string `json:"email" validate:"required,email"`
	Name  string `json:"name" validate:"required,min=2"`
}

var validate = validator.New()

func handler(w http.ResponseWriter, r *http.Request) {
	s := signup{Email: r.FormValue("email"), Name: r.FormValue("name")}
	if err := validate.Struct(s); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	fmt.Fprintf(w, "hello %s", s.Name)
}

func main() {
	http.HandleFunc("/signup", handler)
	_ = http.ListenAndServe(":8080", nil)
}
