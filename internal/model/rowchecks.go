package model

// The checks of one kind of row, for a reader of rows outside this package (internal/modelfile): what goes together is
// decided here, for every form that a row is written in. Each answers a *Refusal, whose sentence is the reader's.

// ValidateFlows checks the flows of one function.
func ValidateFlows(flows []Flow, what string) error { return validateFlows(flows, what) }

// ValidateCalls checks the calls of a function whose flows are flows. No call may name the operand whose method it is
// (`on`): that check needs the symbol of the function.
func ValidateCalls(flows []Flow, calls []CallRow, what string) error {
	p := Propagator{Flows: flows, Calls: calls}
	return p.validateCalls(what)
}
