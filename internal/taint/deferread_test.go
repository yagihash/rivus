package taint

import "testing"

// A deferred call runs when the function returns: it reads what is written after its statement too.
func TestDeferredCallReadsLaterWrites(t *testing.T) { checkCase(t, "deferread") }
