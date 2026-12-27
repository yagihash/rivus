package taint

import "testing"

// Interned by a package variable, so before any init() of the package runs.
var internedByVar = intern("intern_test: by a package variable")

func TestInternKeepsNumbersOfPackageVariables(t *testing.T) {
	const late = "intern_test: after the package was initialized"
	lateID := intern(late)
	for _, c := range []struct {
		id   strID
		want string
	}{
		{internedByVar, "intern_test: by a package variable"},
		{funcLabelID, funcLabel},
		{lateID, late},
	} {
		if c.id == 0 {
			t.Errorf("%q has the number of the empty string", c.want)
		}
		if got := c.id.str(); got != c.want {
			t.Errorf("number %d is %q, want %q", c.id, got, c.want)
		}
	}
	if lateID == internedByVar || lateID == funcLabelID {
		t.Errorf("%q shares its number %d with an earlier string", late, lateID)
	}
}
