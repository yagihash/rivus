package taint

import (
	"strings"
	"testing"
)

// A function that says more aliases than maxAliasOuts keeps the shortest, those of the same length in the order of lessAliasOut,
// and the repeats count once.
func TestBoundAliasesKeepsTheShortest(t *testing.T) {
	var in []AliasOut
	for i := 0; i < maxAliasOuts; i++ {
		in = append(in, AliasOut{Kind: aliasCap, Path: "/f/" + string(rune('a'+i))})
	}
	// these sort last, and are the shortest
	in = append(in, AliasOut{Kind: aliasRetGlobal}, AliasOut{Kind: aliasRetGlobal, TPath: "/g"}, in[0])
	got, deep, many := boundAliases(in, aliasDepth(3))
	if !many || deep {
		t.Fatalf("many = %v, deep = %v", many, deep)
	}
	if len(got) != maxAliasOuts {
		t.Fatalf("len = %d, want %d", len(got), maxAliasOuts)
	}
	if got[len(got)-1].Kind != aliasRetGlobal || got[len(got)-2].Kind != aliasRetGlobal || got[len(got)-3].Path != "/f/"+string(rune('a'+maxAliasOuts-3)) {
		t.Errorf("want the two short ones, and the long ones without the last two: %v", got)
	}
	short, deep, many := boundAliases([]AliasOut{{Kind: aliasRetGlobal}, {Kind: aliasCap, Path: "x"}, {Kind: aliasCap, Path: "x"}}, 1)
	if deep || many || len(short) != 2 || short[1].Kind != aliasRetGlobal {
		t.Errorf("under the bound nothing is cut and the repeat goes: %v", short)
	}
}

// An alias with a path over the bound, on either side, is left out whole.
func TestBoundAliasesDropsTheDeepOnes(t *testing.T) {
	at, over := strings.Repeat("/s", aliasDepth(3)), strings.Repeat("/s", aliasDepth(3)+1)
	got, deep, many := boundAliases([]AliasOut{{Kind: OutParam, Path: at}, {Kind: OutParam, Path: over}, {Kind: OutResult, TPath: over}}, aliasDepth(3))
	if !deep || many || len(got) != 1 || got[0].Path != at {
		t.Errorf("deep = %v, many = %v, kept %v", deep, many, got)
	}
	if aliasDepth(1) != minAliasSteps || aliasDepth(3) != 12 || aliasDepth(5) != 20 {
		t.Errorf("aliasDepth: %d %d %d", aliasDepth(1), aliasDepth(3), aliasDepth(5))
	}
}
