package model

// The checks of one kind of row, for a reader of rows outside this package (internal/modelfile): what goes together is
// decided here, for every form that a row is written in. ValidateFlows and ValidateCalls answer a *Refusal, whose sentence
// is the reader's; an error of the others begins with what, then the place in the row.

// ValidateFlows checks the flows of one function.
func ValidateFlows(flows []Flow, what string) error { return validateFlows(flows, what) }

// ValidateCalls checks the calls of a function whose flows are flows. No call may name the operand whose method it is
// (`on`): that check needs the symbol of the function.
func ValidateCalls(flows []Flow, calls []CallRow, what string) error {
	p := Propagator{Flows: flows, Calls: calls}
	return p.validateCalls(what)
}

// ValidateRuns checks a runs row.
func ValidateRuns(c RunsRow, what string) error { return validateRuns(c, what) }

// ValidateRole checks a role row.
func ValidateRole(c RoleRow, what string) error { return validateRole(c, what) }
