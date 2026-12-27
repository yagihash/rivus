package model

import (
	"slices"
	"testing"
)

// The Dart extractor is asked about every signature of a Dart symbol, those of the SDK too, and a row it reports is dropped
// alone: another row of the same symbol stays.
func TestDartRowSignaturesAndDropReported(t *testing.T) {
	const parse, run = "dart:core#int.parse", "package:a/a.dart#run"
	rs := &RuleSet{
		Sanitizers: []Sanitizer{{Symbol: parse, Signature: "a"}, {Symbol: run}},
		Propagators: []Propagator{{Symbol: run, Signature: "b"}, {Symbol: run, Signature: "c"}, {Symbol: run, Signature: "b"},
			{Symbol: "example.com/a.Run", Signature: "func()"}, {Symbol: "a::run", Signature: "d"}},
	}
	want := []RowSignature{{parse, "a"}, {run, "b"}, {run, "c"}}
	if got := DartRowSignatures([]*RuleSet{rs, rs}); !slices.Equal(got, want) {
		t.Errorf("signatures %v, want %v", got, want)
	}
	r := &Rules{Propagators: map[string][]Propagator{run: {{Symbol: run, Signature: "b"}, {Symbol: run, Signature: "c"}}}}
	for range 2 {
		r.DropReported(map[RowSignature]bool{{run, "b"}: true})
		if got := r.Propagators[run]; len(got) != 1 || got[0].Signature != "c" {
			t.Errorf("rows %+v, want the one of c", got)
		}
	}
}
