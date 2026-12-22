package main

import (
	"strings"
	"testing"
)

// The protobuf pack follows a value through a generated message, with a field held apart from the others by the index its
// accessors give (testdata/dart/cases/pbrecv): a function that ends in Y has the finding, one that ends in N has none. It
// is the same whether the body of package:protobuf is read or not.
func TestDartProtobufPack(t *testing.T) {
	t.Parallel()
	for _, extractorFlags := range [][]string{nil, {"--own-packages-only"}} {
		fx := dartFixture(t, "pbrecv", extractorFlags...)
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
					t.Errorf("%v %v: %s: finding = %v, want %v", extractorFlags, flags, n, seen[n], want)
				}
			}
		}
	}
}
