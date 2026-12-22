package varargs

import (
	"fmt"

	"example.com/cases/lib"
)

// A model can name one place of a variadic argument (vararg0, vararg1, ...) or all of them (varargs).

type user struct{ Name string }

var db = &lib.ORM{}

// The first variadic argument of First is the condition: it is a sink.
func Condition() {
	var u user
	cond := lib.Source() // @source(varargs_cond)
	db.First(&u, cond)   // @sink(varargs_cond)
}

// Here the value is bound to the placeholder of the condition: the second variadic argument is not a sink.
func Bound() {
	var u user
	db.First(&u, "name = ?", lib.Source())
}

func NoCondition() {
	var u user
	u.Name = lib.Source()
	db.First(&u)
}

// through a wrapper
func find(cond string) {
	var u user
	db.First(&u, cond) // @sink(varargs_wrapped)
}

func Wrapped() {
	find(lib.Source()) // @source(varargs_wrapped)
}

// The places of a slice that was made elsewhere cannot be told apart: all of it is taken.
func spread(conds []any) {
	var u user
	db.First(&u, conds...) // @sink(varargs_spread)
}

func Spread() {
	spread([]any{"name = ?", lib.Source()}) // @source(varargs_spread)
}

// A slice that is written out at the call and only spread there is told apart.
func SpreadLocal() {
	var u user
	conds := []any{"name = ?", lib.Source()}
	db.First(&u, conds...)
}

func SecondOnly() {
	lib.Sink(lib.PickSecond(lib.Source(), "b"))
	second := lib.Source()                // @source(varargs_second)
	lib.Sink(lib.PickSecond("a", second)) // @sink(varargs_second)
}

func All() {
	last := lib.Source()                  // @source(varargs_all)
	lib.Sink(lib.JoinAll("a", "b", last)) // @sink(varargs_all)
}

func IntoSecond() {
	var a, b string
	lib.FillSecond(lib.Source(), &a, &b) // @source(varargs_into)
	lib.Sink(a)
	lib.Sink(b) // @sink(varargs_into)
}

// fmt.Sscanf writes what it reads from the string to what each of its variadic arguments points to.
func Scan() {
	var a, b, other string
	_, _ = fmt.Sscanf(lib.Source(), "%s %s", &a, &b) // @source(varargs_scan)
	lib.Sink(a)                                      // @sink(varargs_scan)
	lib.Sink(b)                                      // @sink(varargs_scan)
	lib.Sink(other)
}

// The error of fmt.Sscanf can quote the string it read.
func ScanError() {
	var n int
	_, err := fmt.Sscanf(lib.Source(), "%d", &n) // @source(varargs_scan_error)
	lib.Sink(err.Error())                        // @sink(varargs_scan_error)
}

// A slice that is used twice is not told apart: what is stored in it is still written.
func ScanSpreadTwice() {
	var a string
	p := []any{&a}
	_, _ = fmt.Sscanf(lib.Source(), "%s", p...) // @source(varargs_scan_spread)
	_ = append([]any(nil), p...)
	lib.Sink(a) // @sink(varargs_scan_spread)
}

// A URL whose host is fixed does not take the sink away when a variadic argument is a sink too.
func FixedHostAndVariadic() {
	name := lib.Source()                          // @source(varargs_host)
	lib.GetAll("https://example.com/"+name, name) // @sink(varargs_host)
}
