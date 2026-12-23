package taint

import (
	"testing"

	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/model"
	"github.com/yagihash/rivus/internal/sg"
)

func valuesCall(sym string, argType ir.TypeID) *sg.Instr {
	return &sg.Instr{
		Op:     ir.OpCall,
		Callee: &ir.Callee{Kind: ir.CalleeStatic, Symbol: sym},
		Args:   []*sg.Value{{Kind: sg.KParam, Type: argType}},
		Dsts:   []*sg.Value{{Type: "t"}},
	}
}

// Which call hands out the cell of the values is read from the model (a flow with alias from `arg0[]`), by no symbol: any symbol
// the model names, and no other, gets the cell "[]", and a call of another symbol keeps the whole map (get_mut with a key that
// is not a constant).
func TestMapAliasCellFollowsTheModel(t *testing.T) {
	s := &state{eng: &Engine{aliasValueCells: map[string]bool{"lib::Table::vals": true}}}
	if got := s.mapAliasCell(valuesCall("lib::Table::vals", "std::collections::HashMap")); got != "[]" {
		t.Errorf("a symbol the model gives the values cell: got %q, want \"[]\"", got)
	}
	if got := s.mapAliasCell(valuesCall("std::collections::HashMap::values", "std::collections::HashMap")); got != "" {
		t.Errorf("HashMap::values with no such model: got %q, want the whole map", got)
	}
}

// A call that hands out the values cell of an argument that is not a map is no alias of the whole map: the values cell is the map's,
// so a Vec argument says nothing about the keys that a write through values_mut or get_mut reaches.
func TestValuesAliasOfANonMapIsNoMapAlias(t *testing.T) {
	s := &state{
		eng: &Engine{aliasValueCells: map[string]bool{"lib::Table::vals": true}, aliasArgs: map[string]model.Selector{"lib::Table::vals": {Kind: model.SelArg}}},
		fn:  &sg.Func{Blocks: []*sg.Block{{Instrs: []*sg.Instr{valuesCall("lib::Table::vals", "std::vec::Vec")}}}},
	}
	if w := s.aliasedMapCells(); len(w.allKeys) != 0 || len(w.unknownKey) != 0 {
		t.Errorf("a non-map argument is counted as a map alias: %+v", w)
	}
}
