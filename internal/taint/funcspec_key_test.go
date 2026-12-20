package taint

import (
	"testing"

	"github.com/yagihash/rivus/internal/sg"
)

// The analyses of one function with the same function values given are kept in one table, and the users that run together make
// them in any order: an analysis made at a deeper level passes the values on to fewer functions (maxSpecDepth), so it must not
// stand for the same key as the one a shallower user is owed.
func TestSpecKeyTellsTheDepthApart(t *testing.T) {
	fn := &sg.Func{ID: "package:p/a.dart#f"}
	seeds := []funcSeed{{param: 0, path: "", id: "package:p/a.dart#g"}}
	if specKey(fn, seeds, nil, nil, 0) == specKey(fn, seeds, nil, nil, 1) {
		t.Fatal("the same key for two depths")
	}
	first, again := specKey(fn, seeds, nil, nil, 1), specKey(fn, seeds, nil, nil, 1)
	if first != again {
		t.Fatal("the key is not stable")
	}
}
