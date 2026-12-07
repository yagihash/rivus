package stdcalls

import (
	"errors"
	"fmt"
	"sort"

	"example.com/cases/lib"
)

// A function of the standard library calls code of the program on what it is given. The table of those functions
// (internal/frontend/goir/stdcalls.go for fmt, errors and sort.Sort; the rows of calls of go-callbacks.yaml for the
// ones that call a function value) is read by the call graph and by the analysis. One case for each kind of the table.

// stdFmt: fmt calls String on its operand.
type shown struct{ v string }

func (s shown) String() string {
	lib.Sink(s.v) // @sink(std_fmt)
	return "shown"
}

func Fmt() {
	src := lib.Source() // @source(std_fmt)
	fmt.Println(shown{src})
}

// stdChain: errors.Is calls Is on the error of the chain.
type chained struct{ v string }

func (c chained) Error() string { return "chained" }
func (c chained) Is(target error) bool {
	lib.Sink(c.v) // @sink(std_chain)
	return false
}

func Chain() {
	src := lib.Source() // @source(std_chain)
	_ = errors.Is(chained{src}, errors.New("x"))
}

// stdMethods: sort.Sort calls Less on its operand.
type ordered struct{ v []string }

func (o ordered) Len() int      { return len(o.v) }
func (o ordered) Swap(i, j int) { o.v[i], o.v[j] = o.v[j], o.v[i] }
func (o ordered) Less(i, j int) bool {
	lib.Sink(o.v[i]) // @sink(std_methods)
	return false
}

func Methods() {
	src := lib.Source() // @source(std_methods)
	sort.Sort(ordered{[]string{src, "b"}})
}

// stdFuncs: sort.Slice calls the function it is given (a row of calls of the model).
func Funcs() {
	src := lib.Source() // @source(std_funcs)
	x := []string{src, "b"}
	sort.Slice(x, func(i, j int) bool {
		lib.Sink(x[i]) // @sink(std_funcs)
		return false
	})
}

// ImplicitUnknown: the type of the operand is not known (an `any` parameter), so fmt may call any method of it. The call
// says so (dynamic_dispatch), and what it prints still goes to its result: the flow is not cut at the call.
func printed(v any) string {
	return fmt.Sprint(v) // @unknown_operand
}

func Unknown() {
	src := lib.Source() // @source(std_unknown)
	out := printed(src)
	lib.Sink(out) // @sink(std_unknown)
}
