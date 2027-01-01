package main

import "testing"

// A caller whose argument is not null has no flow of the value the function takes where it is given none
// (testdata/dart/cases/nilpass): also through functions that only pass the argument on.
func TestDartAnArgumentThatIsNotNull(t *testing.T) {
	t.Parallel()
	runDartFieldBranch(t, "nilpass", 23)
}
