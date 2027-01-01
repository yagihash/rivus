package taint

import "testing"

// A value that joins the arms of a branch is not read from an arm that the constant of the caller rules out
// (testdata/go/cases/deadphi): the other side, a value known only at run time and the back edge of a loop are kept.
func TestAJoinDoesNotReadTheArmThatAConstantRulesOut(t *testing.T) {
	checkCase(t, "deadphi")
}
