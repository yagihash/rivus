package taint

import "testing"

// A function that says more aliases than maxAliasOuts keeps the first of them in the order of lessAliasOut, and the repeats count
// once: the entries cut are the last ones, the aliasRetGlobal entries among them.
func TestBoundAliasesCutsTheLastEntries(t *testing.T) {
	var in []AliasOut
	for i := 0; i < maxAliasOuts+8; i++ {
		in = append(in, AliasOut{Kind: aliasCap, Path: string(rune('a' + i)), Param: 0})
	}
	in = append(in, in[0], AliasOut{Kind: aliasRetGlobal})
	got, cut := boundAliases(in)
	if !cut {
		t.Fatal("a list over the bound is not said to be cut")
	}
	if len(got) != maxAliasOuts {
		t.Fatalf("len = %d, want %d", len(got), maxAliasOuts)
	}
	for _, a := range got {
		if a.Kind == aliasRetGlobal {
			t.Errorf("the aliasRetGlobal entry sorts last and is cut once the list is over the bound: %v", got)
		}
	}
	if got[0].Path != "a" {
		t.Errorf("first = %q, want the first in the sort order", got[0].Path)
	}
	short, cut := boundAliases([]AliasOut{{Kind: aliasRetGlobal}, {Kind: aliasCap, Path: "x"}, {Kind: aliasCap, Path: "x"}})
	if cut || len(short) != 2 || short[1].Kind != aliasRetGlobal {
		t.Errorf("under the bound nothing is cut and the repeat goes: %v", short)
	}
}
