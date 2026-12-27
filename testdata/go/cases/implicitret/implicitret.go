package implicitret

import (
	"bytes"
	"fmt"

	"example.com/cases/lib"
)

// Every function of fmt that hands back or writes what the String method of its operand returns, beside the ones of the
// case stdcallsret.

type sprint struct{}

func (sprint) String() string {
	return lib.Source() // @source(sprint)
}

func Sprint() {
	lib.Sink(fmt.Sprint(sprint{})) // @sink(sprint)
}

type appendOne struct{}

func (appendOne) String() string {
	return lib.Source() // @source(append)
}

func Append() {
	lib.Sink(string(fmt.Append(nil, appendOne{}))) // @sink(append)
}

type appendLn struct{}

func (appendLn) String() string {
	return lib.Source() // @source(appendln)
}

func Appendln() {
	lib.Sink(string(fmt.Appendln(nil, appendLn{}))) // @sink(appendln)
}

type appendF struct{}

func (appendF) String() string {
	return lib.Source() // @source(appendf)
}

func Appendf() {
	lib.Sink(string(fmt.Appendf(nil, "%v", appendF{}))) // @sink(appendf)
}

type fprint struct{}

func (fprint) String() string {
	return lib.Source() // @source(fprint)
}

func Fprint() {
	var b bytes.Buffer
	fmt.Fprint(&b, fprint{})
	lib.Sink(b.String()) // @sink(fprint)
}

type fprintln struct{}

func (fprintln) String() string {
	return lib.Source() // @source(fprintln)
}

func Fprintln() {
	var b bytes.Buffer
	fmt.Fprintln(&b, fprintln{})
	lib.Sink(b.String()) // @sink(fprintln)
}
