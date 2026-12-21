package taint

import (
	"strings"
	"testing"
)

// A value stored in atomic.Pointer or sync.Pool comes out of the same box.
func TestAtomicBoxFlows(t *testing.T) { checkCase(t, "atomicbox") }

// atomic.Value has no model row, so what it holds is not carried; every call of it is an unmodeled_library_call, not a silent miss.
func TestAtomicValueIsNoted(t *testing.T) {
	res, _ := runCase(t, "atomicbox")
	noted := map[string]bool{}
	for _, u := range res.Uncertainties {
		if u.Kind == KindUnmodeledLibraryCall && strings.Contains(u.Symbol, "sync/atomic.Value") {
			noted[u.Func[strings.LastIndex(u.Func, ".")+1:]] = true
		}
	}
	for _, fn := range []string{"ValueStore", "ValueSwap", "ValueCAS"} {
		if !noted[fn] {
			t.Errorf("no unmodeled_library_call for the atomic.Value call in %s (got %v)", fn, noted)
		}
	}
}
