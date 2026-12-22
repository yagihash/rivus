package taint

import (
	"slices"
	"testing"
)

// Only the copies that add nothing after an earlier one are dropped: whatever changes what is added, where to, or how
// often, is kept, and so is the order.
func TestDropRepeated(t *testing.T) {
	cellA := &found{Cell: Loc{Path: "/a"}}
	cellB := &found{Cell: Loc{Path: "/b"}}
	element := &found{Cell: Loc{Path: "/[0]"}}
	real := Elem{Kind: Real, origin: 1}
	whole := Elem{Kind: Param}
	part := Elem{Kind: Param}.WithPath("/f")
	in := []expanded{
		{E: real, Rel: "/x", From: cellA},
		{E: real, Rel: "/x", From: cellB},                  // the same from another cell
		{E: real, Rel: "/y", From: cellA},                  // another place
		{E: real, Rel: "/x", From: cellA, Enclosing: true}, // the cell holds the whole
		{E: real, Rel: "/x"},                               // not read from a cell
		{E: real, Rel: "/x", From: element},                // read from an element of a container
		{E: real, Rel: "/x", From: cellA, Unguarded: true},
		{E: real, Rel: "/x", From: cellA, Unguarded: true},
		{E: whole, From: cellA},
		{E: whole, From: cellB}, // the same from another cell
		{E: part, From: cellA},
		{E: part, From: cellB}, // a part of a parameter may be widened in between
	}
	want := []expanded{in[0], in[2], in[3], in[4], in[5], in[6], in[7], in[8], in[10], in[11]}
	before := slices.Clone(in)
	if got := dropRepeated(in); !slices.Equal(got, want) {
		t.Errorf("dropRepeated = %v, want %v", got, want)
	}
	if !slices.Equal(in, before) {
		t.Error("dropRepeated changed its argument, which the memo of expandKeep holds")
	}
}
