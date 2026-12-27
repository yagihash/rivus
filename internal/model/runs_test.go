package model

import (
	"testing"
)

// A runs row names a library function that runs its receiver; the row is not a propagator, so the function has no model
// in the sense of HasModel.
func TestRunsReceiverRows(t *testing.T) {
	rs := built(t, "test.yaml", RuleSet{Name: "t@1", Runs: []RunsRow{{Symbol: "dart:core#Iterable.toList", Runs: RunsReceiver}}})
	r := Merge(rs)
	if !r.RunsReceiver("dart:core#Iterable.toList") || r.RunsReceiver("dart:core#Iterable.map") {
		t.Errorf("RunsRecv = %v", r.RunsRecv)
	}
	if r.HasModel("dart:core#Iterable.toList") {
		t.Error("a runs row made a model of the function")
	}
	var none *Rules
	if none.RunsReceiver("dart:core#Iterable.toList") {
		t.Error("no rules run a receiver")
	}
}

// The rows of the Rust kinds are given in the order of the set; no rules have none.
func TestRunsRustRowsAreIndexed(t *testing.T) {
	rs := built(t, "test.yaml", RuleSet{Name: "t@1", Runs: []RunsRow{
		{Symbol: "std::mem::drop", Runs: RunsTypeImpl, Trait: "std::ops::Drop", Method: "drop"},
		{Symbol: "std::ops::FromResidual", Runs: RunsConvertsError, Methods: []string{"from_residual"}, Trait: "std::convert::From", Method: "from"},
		{Symbol: "std::iter::Iterator", Runs: RunsHeldClosures, Methods: []string{"count"}},
		{Symbol: "std::iter::Iterator", Runs: RunsGivenClosures, Methods: []string{"fold"}},
	}})
	if rows := Merge(rs).RunsRustRows(); len(rows) != 4 || rows[0].Symbol != "std::mem::drop" || rows[3].Runs != RunsGivenClosures {
		t.Errorf("rows = %+v", rows)
	}
	var none *Rules
	if len(none.RunsRustRows()) != 0 {
		t.Error("no rules have rows")
	}
}
