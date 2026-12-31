package thrownmoves

import (
	"regexp"
	"regexp/syntax"
	"strings"

	"example.com/cases/lib"
)

// A model says that a function puts what it is given in the value it panics with (`to: throw`, `to: throw.Expr`,
// moves.yaml): a recover() receives it as it receives the panic of a body that is read.

func whole(a string) {
	defer func() {
		lib.SinkAny(recover()) // @sink(whole)
	}()
	regexp.MustCompile(a)
}

func Whole() {
	whole(lib.Source()) // @source(whole)
}

func compile(a string) {
	regexp.MustCompile(a)
}

func fromCallee(a string) {
	defer func() {
		lib.SinkAny(recover()) // @sink(callee)
	}()
	compile(a)
}

func FromCallee() {
	fromCallee(lib.Source()) // @source(callee)
}

func field(a string) {
	defer func() {
		e := recover().(*syntax.Error)
		lib.Sink(e.Expr) // @sink(field)
		lib.Sink(string(e.Code))
	}()
	regexp.MustCompilePOSIX(a)
}

func Field() {
	field(lib.Source()) // @source(field)
}

func valueField(a string) {
	defer func() {
		e := recover().(syntax.Error)
		lib.Sink(e.Expr) // @sink(value)
		lib.Sink(string(e.Code))
	}()
	regexp.MustCompilePOSIX(a)
}

func ValueField() {
	valueField(lib.Source()) // @source(value)
}

// the whole of what was thrown holds every field of it
func wholeOfField(a string) {
	defer func() {
		lib.SinkAny(recover()) // @sink(wholeof)
	}()
	regexp.MustCompilePOSIX(a)
}

func WholeOfField() {
	wholeOfField(lib.Source()) // @source(wholeof)
}

// its body is read and does not panic with s: the row says that it does
func check(s string) {
	if s == "" {
		panic("empty")
	}
}

func own(a string) {
	defer func() {
		lib.SinkAny(recover()) // @sink(own)
	}()
	check(a)
}

func Own() {
	own(lib.Source()) // @source(own)
}

// the panic of another goroutine is not the caller's
func otherGoroutine(a string) {
	defer func() {
		lib.SinkAny(recover())
	}()
	go regexp.MustCompile(a)
}

func OtherGoroutine() {
	otherGoroutine(lib.Source())
}

// the input stops at the number that strings.Index returns: noted
func Number() {
	lib.SinkAny(strings.Index(lib.Source(), "a"))
}

// the input is written to the builder: the count it returns is not where it stops
func Written() {
	var b strings.Builder
	n, _ := b.WriteString(lib.Source())
	lib.SinkAny(n)
}

// no recover: nothing reads the value
func NoRecover() {
	regexp.MustCompile(lib.Source())
}
