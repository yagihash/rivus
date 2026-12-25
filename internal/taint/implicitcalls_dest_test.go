package taint

import (
	"testing"

	"github.com/yagihash/rivus/internal/libfacts"
	"github.com/yagihash/rivus/internal/model"
	"github.com/yagihash/rivus/internal/model/builtin"
)

// The destinations of libfacts.Functions are written by hand beside the `flows` of the same functions in the built-in model. Where the model
// has flows for a function, one of them must go to the same place (result and result0 are the same selector).
func TestImplicitRetDestAgreesWithModel(t *testing.T) {
	sets, err := builtin.Load()
	if err != nil {
		t.Fatal(err)
	}
	flows := map[string][]string{}
	for _, rs := range sets {
		for _, p := range rs.Propagators {
			for _, f := range p.Flows {
				flows[p.Symbol] = append(flows[p.Symbol], f.To)
			}
		}
	}
	for sym, fact := range libfacts.Functions {
		want, err := model.ParseDest(fact.To)
		if err != nil {
			t.Errorf("%s: %v", sym, err)
			continue
		}
		tos := flows[sym]
		if len(tos) == 0 {
			continue // no flows in the model: nothing to disagree with
		}
		ok := false
		for _, to := range tos {
			if got, err := model.ParseDest(to); err == nil && got == want {
				ok = true
			}
		}
		if !ok {
			t.Errorf("%s: libfacts says %q, the flows of the model go to %v", sym, fact.To, tos)
		}
	}
}
