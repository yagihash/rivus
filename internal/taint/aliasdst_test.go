package taint

import (
	"slices"
	"testing"

	"github.com/yagihash/rivus/internal/testutil"
)

// A write by a model row, by the body of a called function, or to an element of a map, through a pointer or a map that is held in a field has the
// pointer_alias note, as a write to a struct field has, and so has a write to a place made from such a pointer (the address of a
// field or an element, a pointer read from it); the same write without the field has none.
func TestPointerAliasNoteOnWrites(t *testing.T) {
	prog := loadIR(t, testutil.Testdata(), "./cases/ptraliasmodel/...")
	rules := testutil.Rules(t)
	rules.Expand(prog.gossa, 0)
	res := prog.engine(prog.sites(rules), rules, DefaultOptions()).Run()

	const pkg = "example.com/cases/cases/ptraliasmodel."
	for fn, want := range map[string]bool{
		"Content": true, "Replaced": true, "Builder": true, "MapRow": true, "Fill": true, "MapValue": true, "MapKey": true,
		"Vararg": true, "KeptShape": true, "As": true,
		"ConstructorReplaced": true, "ConstructorMapReplaced": true,
		"ConstructorPutReplaced": true, "ConstructorPutBuffer": true, "ConstructorPutMap": true,
		"Interface": true, "Any": true, "AnyElement": true, "Spread": true, "Held": true,
		"PutReplaced": true, "PutReal": true, "PutNested": true, "PutBuffer": true, "PutMap": true, "PutInterface": true,
		"PlainPut": false, "LocalPut": false, "PlainPutRows": false, "KeptField": true,
		"DeepField": true, "DeepMethod": true, "DeepArg": true, "DeepAddr": true, "DeepBuffer": true, "DeepBuilder": true,
		"DeepArray": true, "DeepArrayCopy": true, "DeepMap": true, "DeepSlice": true, "DeepPointer": true, "DeepFieldAddr": true,
		"DeepScan":  true,
		"PlainDeep": false, "PlainLocal": false,
		"PlainContent": false, "PlainPointer": false, "PlainMap": false, "PlainRows": false, "PlainAs": false, "PlainInterface": false,
	} {
		n := 0
		for _, f := range res.Findings {
			if f.Sink.Func != pkg+fn {
				continue
			}
			n++
			noted := slices.ContainsFunc(f.Uncertainties, func(u *Uncertainty) bool { return u.Kind == KindPointerAlias })
			if noted != want {
				t.Errorf("%s: pointer_alias %v, want %v", fn, noted, want)
			}
		}
		if n == 0 {
			t.Errorf("%s: no finding", fn)
		}
	}
	// the note of a called body only tells: the summary of a caller keeps the fields apart as it does without it
	for _, f := range res.Findings {
		if f.Sink.Func == pkg+"KeptFields" {
			t.Errorf("KeptFields: a finding on the field that got no data")
		}
	}
}
