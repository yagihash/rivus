// Package ptraliasmodel: writes that a model row makes, and writes to the elements of a map, through a pointer (or a
// map) that is held in a struct field. The same writes without the field are beside them.
package ptraliasmodel

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"strings"
	"sync/atomic"

	"example.com/cases/lib"
)

type holder struct {
	b    *bytes.Buffer
	sb   *strings.Builder
	q    url.Values
	m    map[string]string
	keys map[string]bool
	v    *string
	at   *atomic.Pointer[string]
	err  **scanErr
}

// Content is a row that writes the content of the writer (`recv.content`).
func Content() {
	var b bytes.Buffer
	h := &holder{b: &b}
	h.b.WriteString(lib.Source())
	lib.Sink(b.String())
}

// Replaced writes to another buffer than b: the flow is not real, and only the note says that it may not be.
func Replaced() {
	var b bytes.Buffer
	h := &holder{b: &b}
	h.b = &bytes.Buffer{}
	h.b.WriteString(lib.Source())
	lib.Sink(b.String())
}

// Builder is the same with a strings.Builder.
func Builder() {
	var b strings.Builder
	h := &holder{sb: &b}
	h.sb.WriteString(lib.Source())
	lib.Sink(b.String())
}

// MapRow is a row that writes a cell of a map.
func MapRow() {
	q := url.Values{}
	h := &holder{q: q}
	h.q.Set("k", lib.Source())
	lib.Sink(q.Get("k"))
}

// Fill is a row that writes what its argument points to.
func Fill() {
	var v string
	h := &holder{v: &v}
	_ = json.Unmarshal([]byte(lib.Source()), h.v)
	lib.Sink(v)
}

// Vararg is a row that writes what its variadic arguments point to.
func Vararg() {
	var v string
	h := &holder{v: &v}
	_, _ = fmt.Sscanf(lib.Source(), "%s", h.v)
	lib.Sink(v)
}

type scanErr struct{ s string }

func (e *scanErr) Error() string { return e.s }

// As is a row that moves an error into its target as it is (`keep_shape` when it has the target's type).
func As() {
	var target *scanErr
	h := &holder{err: &target}
	var err error = &scanErr{lib.Source()}
	errors.As(err, h.err)
	lib.Sink(target.s)
}

// KeptShape is a row that moves its argument into the receiver with the shape it has.
func KeptShape() {
	var at atomic.Pointer[string]
	h := &holder{at: &at}
	s := lib.Source()
	h.at.Swap(&s)
	lib.Sink(*at.Load())
}

// MapValue writes an element of a map.
func MapValue() {
	m := map[string]string{}
	h := &holder{m: m}
	h.m["k"] = lib.Source()
	lib.Sink(m["k"])
}

// MapKey writes a key of a map.
func MapKey() {
	m := map[string]bool{}
	h := &holder{keys: m}
	h.keys[lib.Source()] = true
	for k := range m {
		lib.Sink(k)
	}
}

// PlainContent has no pointer in a field.
func PlainContent() {
	var b bytes.Buffer
	b.WriteString(lib.Source())
	lib.Sink(b.String())
}

// PlainPointer writes through a pointer that is not held anywhere.
func PlainPointer() {
	b := &bytes.Buffer{}
	b.WriteString(lib.Source())
	lib.Sink(b.String())
}

// PlainMap writes to a map that is not held anywhere.
func PlainMap() {
	m := map[string]string{}
	m["k"] = lib.Source()
	lib.Sink(m["k"])
	q := url.Values{}
	q.Set("k", lib.Source())
	lib.Sink(q.Get("k"))
}

// PlainRows are the rows above with no pointer in a field.
func PlainRows() {
	var v string
	_, _ = fmt.Sscanf(lib.Source(), "%s", &v)
	lib.Sink(v)
	var at atomic.Pointer[string]
	s := lib.Source()
	at.Swap(&s)
	lib.Sink(*at.Load())
}

// PlainAs is As with no pointer in a field.
func PlainAs() {
	var target *scanErr
	var err error = &scanErr{lib.Source()}
	errors.As(err, &target)
	lib.Sink(target.s)
}
