package stdcallsret

import (
	"bytes"
	"errors"
	"fmt"

	"example.com/cases/lib"
)

// What a method that the standard library calls returns goes into the result of the library function (the B direction of
// stdcalls: a String() that returns a source, and fmt.Sprintf's result reaches a sink).

type strSrc struct{}

func (strSrc) String() string {
	return lib.Source() // @source(ret_string)
}

func Sprintf() {
	lib.Sink(fmt.Sprintf("%v", strSrc{})) // @sink(ret_string)
}

type errSrc struct{}

func (errSrc) Error() string {
	return lib.Source() // @source(ret_error)
}

func Println() {
	lib.Sink(fmt.Sprintln(errSrc{})) // @sink(ret_error)
}

type errSrc2 struct{}

func (errSrc2) Error() string {
	return lib.Source() // @source(ret_errorf)
}

func Errorf() {
	err := fmt.Errorf("%v", errSrc2{})
	lib.Sink(err.Error()) // @sink(ret_errorf)
}

type strSrc2 struct{}

func (strSrc2) String() string {
	return lib.Source() // @source(ret_fprintf)
}

func Fprintf() {
	var b bytes.Buffer
	fmt.Fprintf(&b, "%v", strSrc2{})
	lib.Sink(b.String()) // @sink(ret_fprintf)
}

type wrapped struct{}

func (wrapped) Error() string { return "" }
func (wrapped) Unwrap() error {
	return errors.New(lib.Source()) // @source(ret_unwrap)
}

func Unwrap() {
	lib.Sink(errors.Unwrap(wrapped{}).Error()) // @sink(ret_unwrap)
}

// A method that returns a clean string does not make the result tainted.
type clean struct{}

func (clean) String() string { return "clean" }

func Clean() {
	lib.Sink(fmt.Sprintf("%v", clean{}))
}

// A method that returns a clean string reaches no sink through errors.Unwrap and fmt.Fprintf either.
type cleanWrapped struct{}

func (cleanWrapped) Error() string { return "" }
func (cleanWrapped) Unwrap() error { return errors.New("clean") }

func CleanUnwrap() {
	lib.Sink(errors.Unwrap(cleanWrapped{}).Error())
}

func CleanFprintf() {
	var b bytes.Buffer
	fmt.Fprintf(&b, "%v", clean{})
	lib.Sink(b.String())
}

// The method returns a field of the receiver that holds the source: the flow reaches the sink through the method (the flat carry of the
// call gives the same pair, so this case does not tell the two apart; UnwrapOtherField does).
type holder struct{ inner error }

func (holder) Error() string   { return "" }
func (h holder) Unwrap() error { return h.inner }

func UnwrapField() {
	h := holder{inner: errors.New(lib.Source())} // @source(ret_unwrap_field)
	lib.Sink(errors.Unwrap(h).Error())           // @sink(ret_unwrap_field)
}

// The method returns a field that is not tainted: the flat carry of the call would have put the tainted field into the result.
type holder2 struct {
	inner error
	msg   string
}

func (holder2) Error() string   { return "" }
func (h holder2) Unwrap() error { return h.inner }

func UnwrapOtherField() {
	h := holder2{inner: errors.New(""), msg: lib.Source()}
	lib.Sink(errors.Unwrap(h).Error())
}

// The Unwrap method of the type has no body that is read (lib is not loaded): errors.Unwrap does what an unmodelled call
// does, and the source in the operand reaches the result.
func UnwrapUnread() {
	w := lib.Wrapped{Err: errors.New(lib.Source())} // @source(ret_unwrap_unread)
	lib.Sink(errors.Unwrap(w).Error())              // @sink(ret_unwrap_unread)
}
