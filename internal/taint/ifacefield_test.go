package taint

import (
	"slices"
	"testing"
)

// A model that writes to a writer held in a struct field, or through a pointer in a field of the type any, writes what it
// points to. A write inside a method into a writer field of its receiver reaches the caller's variable too, and is noted at
// that write, and only there: not every caller knows what the field holds.
func TestWriteThroughAnInterfaceHeldInAField(t *testing.T) {
	checkCase(t, "ifacefield")
	res, _ := runCase(t, "ifacefield")
	var noted []string
	for _, u := range res.Uncertainties {
		if u.Kind == KindUnsupported && u.Detail == writerFieldDetail {
			noted = append(noted, u.Func)
		}
	}
	slices.Sort(noted)
	want := []string{"(*example.com/cases/cases/ifacefield.page).put", "(*example.com/cases/cases/ifacefield.rw).put"}
	if !slices.Equal(noted, want) {
		t.Errorf("noted in %q, want %q", noted, want)
	}
}
