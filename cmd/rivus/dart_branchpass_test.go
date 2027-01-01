package main

import "testing"

// A constant that decides a branch is followed through the functions that only pass it on (testdata/dart/cases/branchpass).
func TestDartBranchConstantThatIsPassedOn(t *testing.T) {
	t.Parallel()
	runDartFieldBranch(t, "branchpass", 14)
}
