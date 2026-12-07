package ir

import "testing"

// A function of the table that does not recover the panic of the method it calls throws it to its caller; fmt does not
// (StdCallRecoversPanic). The Go extractor draws no exception edge yet, so the table is pinned here, not its flow.
func TestStdCallRecoversPanic(t *testing.T) {
	for sym, want := range map[string]bool{"fmt.Println": true, "fmt.Errorf": true, "sort.Sort": false, "sort.Stable": false, "errors.Is": false, "errors.As": false} {
		if got := StdCallRecoversPanic(sym); got != want {
			t.Errorf("StdCallRecoversPanic(%s) = %v, want %v", sym, got, want)
		}
	}
}
