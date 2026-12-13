// Package errors_unwrap is a cell of the zoo.
//
// @cell(F/conv/errors-unwrap)
// @shape: errors.Unwrap returns the error that a wrapping error holds (the callee has no body in the analysis: a model for it), and its message is the sink
package errors_unwrap

import (
	"errors"
	"fmt"

	"zoo/mark"
)

func init() {
	mark.Case("F/conv/errors-unwrap/vuln", vuln)
	mark.Case("F/conv/errors-unwrap/fixed", fixed)
	mark.Case("F/conv/errors-unwrap/decoy", decoy)
}

func vuln() { // @vuln
	w := fmt.Errorf("wrap: %w", errors.New(mark.Src("conv-errors-unwrap-vuln"))) // @source(conv-errors-unwrap-vuln)
	mark.SinkCmd(errors.Unwrap(w).Error())                                       // @sink(conv-errors-unwrap-vuln)
}

func fixed() { // @fixed
	w := fmt.Errorf("wrap: %w", errors.New(mark.CleanCmd(mark.Src("conv-errors-unwrap-fixed"))))
	mark.SinkCmd(errors.Unwrap(w).Error()) // @sink(none)
}

func decoy() { // @decoy
	a := errors.New(mark.Src("conv-errors-unwrap-decoy")) // @source(conv-errors-unwrap-decoy)
	w := fmt.Errorf("wrap: %w", errors.New("constant"))
	mark.SinkCmd(errors.Unwrap(w).Error()) // @sink(none) @nosink(conv-errors-unwrap-decoy)
	mark.SinkSQL(a.Error())                // @sink(conv-errors-unwrap-decoy)
}
