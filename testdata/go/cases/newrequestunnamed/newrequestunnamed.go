// Package newrequestunnamed: a program that names no field that the rows of http.NewRequest write but those it reads here:
// the rows that rivus ships still write each argument to its own field, and a user's row does not.
package newrequestunnamed

import (
	"net/http"

	"example.com/cases/lib"
)

func urlProto() {
	v := lib.Source()                      // @source(url)
	q, _ := http.NewRequest("GET", v, nil) // @sink(url)
	lib.Sink(q.Proto)                      // @sink(none)
	lib.Sink(q.Method)                     // @sink(none)
}
