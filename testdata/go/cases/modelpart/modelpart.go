// Package modelpart: a model that writes a named part of a value (`to: arg0.value`, `to: result.value`, `to: result[].value`)
// holds the data in that part only; a model that reads the part (`from: recv.value`) sees it, one that reads another part does not.
package modelpart

import (
	"errors"
	"fmt"
	"strings"

	"example.com/cases/lib"
)

func ThroughArgument() {
	var e lib.PartErr
	lib.SetPart(&e, lib.Source()) // @source(arg)
	lib.Sink(e.PtrValue())        // @sink(arg)
}

func ThroughArgumentOtherPart() {
	var e lib.PartErr
	lib.SetPart(&e, lib.Source())
	lib.Sink(e.Text()) // @sink(none)
}

func ThroughResult() {
	e := lib.MakePart(lib.Source()) // @source(result)
	lib.Sink(e.Value())             // @sink(result)
}

func ThroughResultOtherPart() {
	e := lib.MakePart(lib.Source())
	lib.Sink(e.Text()) // @sink(none)
}

func ThroughResultCells() {
	es := lib.MakeParts(lib.Source()) // @source(cells)
	for _, e := range es {
		lib.Sink(e.Value()) // @sink(cells)
	}
}

func ThroughResultCellsOtherPart() {
	es := lib.MakeParts(lib.Source())
	for _, e := range es {
		lib.Sink(e.Text()) // @sink(none)
	}
}

// Control: what is written is not tainted.
func Clean() {
	e := lib.MakePart("a")
	lib.Sink(e.Value()) // @sink(none)
}

// The result is an interface: the part is found through a type assertion to the slice, and through errors.As.

func ThroughAssertion() {
	err := lib.Check(lib.Source()) // @source(assert)
	es := err.(lib.PartErrs)
	lib.Sink(es[0].Value()) // @sink(assert)
}

func ThroughAssertionOk() {
	err := lib.Check(lib.Source()) // @source(assertok)
	if es, ok := err.(lib.PartErrs); ok {
		for _, e := range es {
			lib.Sink(e.Value()) // @sink(assertok)
		}
	}
}

func ThroughSwitch() {
	switch es := lib.Check(lib.Source()).(type) { // @source(switch)
	case lib.PartErrs:
		lib.Sink(es[0].Value()) // @sink(switch)
	}
}

func ThroughAs() {
	err := lib.Check(lib.Source()) // @source(as)
	var es lib.PartErrs
	if errors.As(err, &es) {
		lib.Sink(es[0].Value()) // @sink(as)
	}
}

func check(v string) error { return lib.Check(v) }

func ThroughHelper() {
	es := check(lib.Source()).(lib.PartErrs) // @source(helper)
	lib.Sink(es[0].Value())                  // @sink(helper)
}

func ThroughAssertionOtherPart() {
	es := lib.Check(lib.Source()).(lib.PartErrs)
	lib.Sink(es[0].Text()) // @sink(none)
}

// The text of the error does not print the part.
func ErrorText() {
	err := lib.Check(lib.Source())
	lib.Sink(err.Error()) // @sink(none)
}

func PrintV() {
	err := lib.Check(lib.Source())
	lib.Sink(fmt.Sprintf("bad: %v", err)) // @sink(none)
}

func Wrap() {
	err := fmt.Errorf("bad: %w", lib.Check(lib.Source()))
	lib.Sink(err.Error()) // @sink(none)
}

func WrapHelper() {
	err := wrap(lib.Check(lib.Source()))
	lib.Sink(err.Error()) // @sink(none)
}

func wrap(err error) error { return fmt.Errorf("bad: %w", err) }

func WrapAs() {
	err := fmt.Errorf("bad: %w", lib.Check(lib.Source())) // @source(wrapas)
	var es lib.PartErrs
	if errors.As(err, &es) {
		lib.Sink(es[0].Value()) // @sink(wrapas)
	}
}

func WrapHelperAs() {
	err := wrap(lib.Check(lib.Source())) // @source(wraphas)
	var es lib.PartErrs
	if errors.As(err, &es) {
		lib.Sink(es[0].Value()) // @sink(wraphas)
	}
}

func WrapAsType() {
	err := fmt.Errorf("bad: %w", lib.Check(lib.Source())) // @source(astype)
	if es, ok := errors.AsType[lib.PartErrs](err); ok {
		lib.Sink(es[0].Value()) // @sink(astype)
	}
}

func TextTainted() {
	err := errors.New(lib.Source())            // @source(text)
	lib.Sink(fmt.Sprintf("bad: %v", err))      // @sink(text)
	lib.Sink(fmt.Errorf("x: %w", err).Error()) // @sink(text)
}

// A writer gets the text of an error too.
func PrintWriter(w *strings.Builder) {
	fmt.Fprintf(w, "bad: %v", lib.Check(lib.Source()))
	lib.Sink(w.String()) // @sink(none)
}

func format(err error) string { return fmt.Sprint("bad: ", err) }

func PrintHelper() {
	lib.Sink(format(lib.Check(lib.Source()))) // @sink(none)
}

func WrapTwiceAs() {
	err := wrap(wrap(lib.Check(lib.Source()))) // @source(twice)
	var es lib.PartErrs
	if errors.As(err, &es) {
		lib.Sink(es[0].Value()) // @sink(twice)
	}
}

// An operand that is not an error is read as before, beside one that is.
func PrintMixed() {
	err := lib.Check("a")
	part := lib.MakePart(lib.Source())         // @source(mixed)
	lib.Sink(fmt.Sprintf("%v: %v", part, err)) // @sink(mixed)
}

// The helper is given the wrapped error and looks for the type itself.

func valueAs(err error) string {
	var es lib.PartErrs
	if errors.As(err, &es) {
		return es[0].Value()
	}
	return ""
}

func valueAsType(err error) string {
	if es, ok := errors.AsType[lib.PartErrs](err); ok {
		return es[0].Value()
	}
	return ""
}

func AsInHelper() {
	err := fmt.Errorf("bad: %w", lib.Check(lib.Source())) // @source(asin)
	lib.Sink(valueAs(err))                                // @sink(asin)
}

func AsTypeInHelper() {
	err := fmt.Errorf("bad: %w", lib.Check(lib.Source())) // @source(astypein)
	lib.Sink(valueAsType(err))                            // @sink(astypein)
}

type twoFields struct{ Msg, Other string }

func (e *twoFields) Error() string { return e.Msg }

// errors.AsType keeps the fields of the error apart.
func AsTypeOtherField() {
	var err error = &twoFields{Msg: lib.Source()}
	if e, ok := errors.AsType[*twoFields](err); ok {
		lib.Sink(e.Other) // @sink(none)
	}
}

func AsTypeField() {
	var err error = &twoFields{Msg: lib.Source()} // @source(field)
	if e, ok := errors.AsType[*twoFields](err); ok {
		lib.Sink(e.Msg) // @sink(field)
	}
}

// A helper is given the pointer in an interface and reads what it refers to.
func msgOf(err error) string {
	if e, ok := errors.AsType[*twoFields](err); ok {
		return e.Msg
	}
	return ""
}

func otherOf(err error) string {
	if e, ok := errors.AsType[*twoFields](err); ok {
		return e.Other
	}
	return ""
}

func AsTypePointerInHelper() {
	err := &twoFields{Msg: lib.Source()} // @source(ptr)
	lib.Sink(msgOf(err))                 // @sink(ptr)
}

func AsTypePointerInHelperOtherField() {
	lib.Sink(otherOf(&twoFields{Msg: lib.Source()})) // @sink(none)
}
