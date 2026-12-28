// Package lib holds the source and the sinks of testdata/go-only-when.
package lib

import (
	"io"
	"net/http"
)

func Src() string { return "" }

// Data is given the Content-Type as a constant argument.
func Data(contentType, body string) {}

// Respond is given the headers as a map.
func Respond(headers map[string]string, body string) {}

// Emit writes to a response that the headers were set on.
func Emit(w http.ResponseWriter, body string) {}

// Out writes to a response that it may be given as an io.Writer.
func Out(w io.Writer, body string) {}

// Raw is Out with no condition on the header.
func Raw(w io.Writer, body string) {}

// Pick has the fact on both sides of one use, with different values.
func Pick(w io.Writer, body string) {}
