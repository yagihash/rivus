package valuecalls

import (
	"testing"

	"github.com/yagihash/rivus/internal/ir"
)

func TestWithoutTypeArgs(t *testing.T) {
	for _, c := range []struct {
		in, want string
		had      bool
	}{
		{"pkg.F$1", "pkg.F$1", false},
		{"pkg.F[int]$1", "pkg.F$1", true},
		{"pkg.F[map[string][]int, T]$1", "pkg.F$1", true},
		{"(*pkg.T[int]).M$2", "(*pkg.T).M$2", true},
	} {
		got, had := withoutTypeArgs(c.in)
		if got != c.want || had != c.had {
			t.Errorf("withoutTypeArgs(%q) = %q, %v; want %q, %v", c.in, got, had, c.want, c.had)
		}
	}
}

// The body of a generic literal and its instance are one function: only the instance is counted (and reported) as found.
func TestDropFoundGenericBodies(t *testing.T) {
	pos := ir.Pos{File: "a.go", Line: 3, Col: 2}
	lit := func(id string) *ir.Func { return &ir.Func{ID: ir.FuncID(id), File: "a.go", Pos: pos} }
	r := &resolver{src: ir.MemSource(&ir.Program{Funcs: []*ir.Func{lit("pkg.F$1"), lit("pkg.F[int]$1"), lit("pkg.G")}})}
	found := map[ir.FuncID]*found{"pkg.F$1": {}, "pkg.F[int]$1": {}, "pkg.G": {}}
	r.dropFoundGenericBodies(found)
	if len(found) != 2 || found["pkg.F$1"] != nil {
		t.Fatalf("found = %v: want the instance and pkg.G only", found)
	}
}
