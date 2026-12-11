package main

// heavyLimits lifts the clock that a loaded machine can trip: -func-timeout (a clock for each function) makes a
// run incomplete (exit 4) by the load, not by the input, and the result then depends on the machine. The flags go
// before the arguments of the test, so a test that sets -func-timeout itself keeps its own.
func heavyLimits(args ...string) []string {
	return append([]string{"-func-timeout", "30m"}, args...)
}
