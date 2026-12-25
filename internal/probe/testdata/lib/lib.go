// Package lib has one function for each thing that a probe can say.
package lib

import (
	"os/exec"
	"strconv"
	"strings"
)

// Upper does what its row says.
func Upper(s string) string { return strings.ToUpper(s) }

// Join returns both arguments; its row says only the first.
func Join(a, b string) string { return a + b }

// First returns one argument; its row says both.
func First(a, b string) string { return a }

// Wrap passes its argument to a function that has no body.
func Wrap(s string) string { return external(s) }

// Asm is declared here and written elsewhere.
func Asm(s string) string

func external(s string) string

// Apply calls a function that it is given.
func Apply(f func(string) string, s string) string { return f(s) }

// Encoder has an implementation in this package.
type Encoder interface{ Encode(string) string }

type plain struct{}

func (plain) Encode(s string) string { return s }

// Encode calls through an interface that the package implements.
func Encode(s string) string {
	var e Encoder = plain{}
	return e.Encode(s)
}

// Store has no implementation here.
type Store interface{ Put(string) }

// Save calls through an interface that nothing implements.
func Save(st Store, s string) { st.Put(s) }

// Last is what Remember writes.
var Last string

// Remember keeps its argument in a package variable.
func Remember(s string) { Last = s }

// Run starts a program, as its row says.
func Run(name string) error { return exec.Command(name).Run() }

// Safe is said by its row to start a program, and does not.
func Safe(name string) int { return len(name) }

// hook is set by the initializer of the package.
var hook = func(s string) string { return s }

// Hooked calls what the package variable holds.
func Hooked(s string) string { return hook(s) }

// Renumber parses its argument and writes the number out again.
func Renumber(s string) string {
	n, _ := strconv.Atoi(s)
	return strconv.Itoa(n)
}

// RenumberPure does the same; its row says that nothing flows.
func RenumberPure(s string) string { return Renumber(s) }

// RenumberKept does the same through a helper, and also keeps the argument in the receiver.
func (b *Box) RenumberKept(s string) string {
	b.v = s
	return Renumber(s)
}

// Number writes a number that it is given.
func Number(n int) string { return strconv.Itoa(n) }

// Box is a type with methods.
type Box struct{ v string }

// Set writes the receiver.
func (b *Box) Set(s string) { b.v = s }

// Get reads it.
func (b *Box) Get() string { return b.v }

// Exported has no row and is not reached by any other function.
func Exported(s string) string { return s }
