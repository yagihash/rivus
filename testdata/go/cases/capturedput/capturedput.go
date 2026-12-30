package capturedput

import (
	"io"
	"os"
	"strings"

	"example.com/cases/lib"
)

// A closure that puts a captured pointer into what it is passed: the callers are not told what is held there, so a write
// made through it is lost. The store is noted. Each shape has a closure of its own.

type obj struct{ a string }

type holder struct {
	o     *obj
	list  []*obj
	byKey map[string]*obj
	box   box
	w     writer
	n     int
	names []string
	x     any
	body  []byte
	ids   []int64
}

type box struct{ o *obj }

type writer interface{ WriteString(string) (int, error) }

func (h *holder) put(v string) { h.o.a = v }

type option func(*holder)

func with(o *obj) option { return func(h *holder) { h.o = o } } // noted

func build(opts ...option) *holder {
	h := &holder{}
	for _, f := range opts {
		f(h)
	}
	return h
}

func options() {
	o := &obj{}
	build(with(o)).put(lib.Source())
	lib.Sink(o.a) // not reached: noted
}

func withField(b *box) option { return func(h *holder) { h.o = b.o } } // noted

func withElem(o *obj) option { return func(h *holder) { h.byKey["k"] = o } } // noted

func withAppended(o *obj) option { return func(h *holder) { h.list = append(h.list, o) } } // noted

func withStruct(b box) option { return func(h *holder) { h.box = b } } // noted

func withInterface(w writer) option { return func(h *holder) { h.w = w } } // noted

func withBuilder(b *strings.Builder) option { return func(h *holder) { h.w = b } } // noted

func withAsserted(x any) option { return func(h *holder) { h.o = x.(*obj) } } // noted

func withTarget(o *obj) func(**obj) { return func(p **obj) { *p = o } } // noted

type readWriter interface {
	writer
	Read([]byte) (int, error)
}

func withWider(w readWriter) option { return func(h *holder) { h.w = w } } // noted

func withDefault(other io.StringWriter) option { // noted
	return func(h *holder) {
		x := other
		if x == nil {
			x = os.Stdout
		}
		h.w = x
	}
}

func withSpread(os []*obj) option { return func(h *holder) { h.list = append(h.list, os...) } } // noted

func withBoxed(b box) option { return func(h *holder) { h.x = b } } // noted

func withEither(b box, c bool) option { // noted
	return func(h *holder) {
		x := b
		if c {
			x = box{}
		}
		h.box = x
	}
}

// copies of strings are put there
func withNames(names []string, s string) option {
	return func(h *holder) {
		h.names = append(h.names, names...)
		h.x = s
	}
}

// the bytes and the numbers are copied, though the program has no value of their types
func withBody(b []byte) option { return func(h *holder) { h.body = append([]byte(nil), b...) } }

func withIDs(ids []int64) option { return func(h *holder) { h.ids = append(h.ids, ids...) } }

// nothing that may be written through is put there
func withSize(n int, name string) option {
	return func(h *holder) {
		h.n = n
		h.names = append(h.names, name)
	}
}

// what the closure makes itself is not captured
func withNew(n int) option {
	return func(h *holder) {
		h.n = n
		h.o = &obj{}
	}
}

// the pointer is what the closure is given, not what it captured
func withGiven(n int) func(*holder, *obj) {
	return func(h *holder, o *obj) {
		h.n = n
		h.o = o
	}
}

// put into what the closure captured, not into what it is passed
func withOwn(h *holder, o *obj) func() { return func() { h.o = o } }

// a function that captures nothing: the callers are told what it stored
func plain(h *holder, o *obj) { h.o = o }

func setter() {
	o := &obj{}
	h := &holder{}
	plain(h, o)
	h.put(lib.Source()) // @source(given)
	lib.Sink(o.a)       // @sink(given)
}
