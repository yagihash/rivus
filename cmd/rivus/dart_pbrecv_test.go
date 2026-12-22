package main

import (
	"strings"
	"testing"
)

// `recv[argN]` holds apart the parts of a receiver that a constant argument picks (testdata/dart/cases/pbrecv: a protobuf
// message, whose accessors name a field by its index): a function that ends in Y has the finding, one that ends in N has none.
func TestDartReceiverPartByArgument(t *testing.T) {
	t.Parallel()
	fx := dartFixture(t, "pbrecv")
	src := fx.read(t, "cases.dart")
	var names []string
	for _, line := range strings.Split(src, "\n") {
		if rest, ok := strings.CutPrefix(line, "void "); ok && !strings.HasPrefix(rest, "_") {
			names = append(names, rest[:strings.IndexByte(rest, '(')])
		}
	}
	if len(names) == 0 {
		t.Fatal("no case")
	}
	for _, flags := range [][]string{nil, {"-numeric-taint"}} {
		seen := sinkFuncs(fx.analyze(t, flags))
		// a sink in a callee belongs to the callee: the case is the one that calls it
		seen["readByCalleeY"] = seen["_showName"]
		seen["readByCalleeOtherFieldN"] = seen["_showEmail"]
		for _, n := range names {
			if want := strings.HasSuffix(n, "Y"); seen[n] != want {
				t.Errorf("%v: %s: finding = %v, want %v", flags, n, seen[n], want)
			}
		}
	}
}
