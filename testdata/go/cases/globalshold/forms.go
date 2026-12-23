package globalshold

import (
	"bufio"
	"fmt"
	"io"
	"os"

	"example.com/cases/lib"
)

// VarThenRead writes to os.Stderr through an interface variable and reads the variable: nothing of what was written is in it.
func VarThenRead() {
	var w io.Writer = os.Stderr
	x := lib.Source()
	fmt.Fprintln(w, x)
	lib.Sink(fmt.Sprint(w)) // @sink(none)
}

// AliasThenRead writes through a variable that holds os.Stderr: the write is to what os.Stderr points to.
func AliasThenRead() {
	x := lib.Source()
	w := os.Stderr
	fmt.Fprintln(w, x)
	lib.Sink(fmt.Sprint(w))         // @sink(none)
	lib.Sink(fmt.Sprint(os.Stderr)) // @sink(none)
}

func writeTo(w io.Writer, x string) { fmt.Fprintln(w, x) }

// ParamThenRead writes in a function it hands os.Stderr to.
func ParamThenRead() {
	x := lib.Source()
	writeTo(os.Stderr, x)
	lib.Sink(fmt.Sprint(os.Stderr)) // @sink(none)
}

// ReplacedOwnFile puts its own file in the place of os.Stderr, writes through os.Stderr and reads the file itself. That
// the two are one file is not followed (the assignment of a package variable makes no alias).
func ReplacedOwnFile(f *os.File) {
	x := lib.Source()
	os.Stderr = f
	fmt.Fprintln(os.Stderr, x)
	lib.Sink(fmt.Sprint(f)) // @sink(none)
}

// ReplacedThenReadThroughVariable reads what its own file holds through os.Stderr.
func ReplacedThenReadThroughVariable(f *os.File) {
	fmt.Fprintln(f, lib.Source()) // @source(via)
	os.Stderr = f
	line, _ := bufio.NewReader(os.Stderr).ReadString('\n')
	lib.Sink(line) // @sink(via)
}

// ReplacedWriteThenReadThroughVariable writes through os.Stderr after the replacement and reads through it.
func ReplacedWriteThenReadThroughVariable(f *os.File) {
	os.Stderr = f
	fmt.Fprintln(os.Stderr, lib.Source()) // @source(both)
	line, _ := bufio.NewReader(os.Stderr).ReadString('\n')
	lib.Sink(line) // @sink(both)
}
