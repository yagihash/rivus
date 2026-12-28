package taint

import (
	"strings"
	"testing"

	"github.com/yagihash/rivus/internal/model"
	"github.com/yagihash/rivus/internal/model/builtin"
	"github.com/yagihash/rivus/internal/packs"
)

// A row of Dart that rivus ships that gives a callback a cell of an operand (`recv[]`, `argN[]`) gives the whole operand with it,
// or the operand is a map: what a function held by a list or a set captured is otherwise lost without a note.
func TestDartCellRowsAreDecided(t *testing.T) {
	type cell struct {
		sym string
		sel model.Selector
	}
	keys := model.Selector{Kind: model.SelRecv, Cell: "[k]"}
	values := model.Selector{Kind: model.SelRecv, Cell: "[]"}
	maps := map[cell]bool{
		{"dart:core#Map.forEach", keys}:       true,
		{"dart:core#Map.forEach", values}:     true,
		{"dart:core#Map.map", keys}:           true,
		{"dart:core#Map.map", values}:         true,
		{"dart:core#Map.removeWhere", keys}:   true,
		{"dart:core#Map.removeWhere", values}: true,
		{"dart:core#Map.update", values}:      true,
		{"dart:core#Function.apply", model.Selector{Kind: model.SelArg, Index: 2, Cell: "[]"}}: true,
	}
	sets, err := builtin.Load()
	if err != nil {
		t.Fatal(err)
	}
	packed, err := packs.AllSets()
	if err != nil {
		t.Fatal(err)
	}
	sets = append(sets, packed...)
	rows, excepted := 0, map[cell]bool{}
	for _, rs := range sets {
		if !strings.HasPrefix(rs.Name, "rivus/dart/") {
			continue
		}
		for _, p := range rs.Propagators {
			for _, c := range p.Calls {
				for _, with := range c.With {
					sel, err := model.ParseSource(with)
					if err != nil || sel.Cell == "" {
						continue // "" fills no parameter
					}
					rows++
					isMap := maps[cell{p.Symbol, sel}]
					if isMap {
						excepted[cell{p.Symbol, sel}] = true
					}
					if gives := givesWholeOperand(p.Symbol, sel); gives == isMap {
						t.Errorf("%s %s: the whole operand given %v, a map %v: name the symbol in givesWholeOperand or the cell here", p.Symbol, with, gives, isMap)
					}
				}
			}
		}
	}
	if rows < 30 {
		t.Fatalf("only %d cells read from the built-in rows", rows)
	}
	if len(excepted) != len(maps) {
		t.Errorf("maps named here without a row: rows seen %v", excepted)
	}
}
