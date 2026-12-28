// Package clientdounnamed: a program that names no field of http.Request: the row of (*http.Client).Do that rivus ships
// still reads the URL and the method alone, not the whole request.
package clientdounnamed

import (
	"net/http"
	"strings"

	"example.com/cases/lib"
)

func url() {
	v := lib.Source() // @source(url)
	q, _ := http.NewRequest("GET", "http://x/"+v, nil)
	_, err := http.DefaultClient.Do(q)
	lib.Sink(err.Error()) // @sink(url)
}

func body() {
	v := lib.Source() // @source(body)
	q, _ := http.NewRequest("POST", "http://x/", strings.NewReader(v))
	_, err := http.DefaultClient.Do(q)
	lib.Sink(err.Error()) // @sink(none)
}
