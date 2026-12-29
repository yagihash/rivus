package accept

import "testing"

// A seed of the order that did not reach the load would let every test of the order pass without changing anything.
func TestLoadOrderReachesTheLoad(t *testing.T) {
	t.Parallel()
	if got := (Options{LoadOrder: "a"}).load().LoadOrder; got != "a" {
		t.Errorf("LoadOrder of the load = %q, want %q", got, "a")
	}
}
