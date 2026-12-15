package main

import (
	"bytes"
	"strings"
	"testing"
)

func codegenRow(fixture, typ string, flow bool, class Class) CodegenRow {
	id := typ + "--ctrl"
	if flow {
		id = typ + "--flow"
	}
	shape, mech, _ := strings.Cut(fixture, "--")
	return CodegenRow{Row: Row{Lang: "go", Truth: Truth{Fixture: fixture, ID: id, Flow: flow, Type: typ}, Class: class}, Shape: shape, Mechanism: mech, Pair: fixture + "--" + typ, Gen: "fixture_gen.go:7:1"}
}

// The pairs that rivus tells apart are counted per shape and per fixture, the calls are counted per fixture, and what the JSON holds is what the ratchet reads.
func TestCodegenCountsAndRatchet(t *testing.T) {
	rows := []CodegenRow{
		codegenRow("accessor--generate-func", "int", true, Match), codegenRow("accessor--generate-func", "int", false, ControlOK),
		codegenRow("table--generate-func", "int", true, MatchCaveat), codegenRow("table--generate-func", "int", false, UncertainFalsePositive),
		codegenRow("decode--generate-func", "int", true, UncertainMiss), codegenRow("decode--generate-func", "int", false, ControlOK),
	}
	calls := []CodegenCallRow{
		{CallRow: CallRow{Lang: "go", Class: CallEdgeFound}, Fixture: "accessor--generate-func"},
		{CallRow: CallRow{Lang: "go", Class: CallEdgeFound}, Fixture: "accessor--generate-func"},
		{CallRow: CallRow{Lang: "go", Class: CallSilentMiss}, Fixture: "decode--generate-func"},
	}
	j, err := countCodegen([]codegenResult{{Lang: "go", Rows: rows, Calls: calls}})
	if err != nil {
		t.Fatal(err)
	}
	for shape, want := range map[string][2]int{"accessor": {1, 1}, "table": {1, 0}, "decode": {1, 0}} {
		c := j.Shapes["go"][shape]
		if c.Pairs != want[0] || c.Distinguished != want[1] {
			t.Errorf("%s: pairs %d, distinguished %d; want %v", shape, c.Pairs, c.Distinguished, want)
		}
	}
	if c := j.Calls["go"].Programs["accessor--generate-func"]; c.Lines != 2 || c.Edge != 2 {
		t.Errorf("calls of accessor--generate-func: %+v", c)
	}
	var w bytes.Buffer
	if err := WriteCodegenJSON(&w, j); err != nil {
		t.Fatal(err)
	}
	now, err := ReadCodegenCounts(&w, false)
	if err != nil {
		t.Fatal(err)
	}
	if got := now.File["go"]["accessor--generate-func"]; got.Flow == nil || got.Flow.Match != 1 || got.Flow.ControlOK != 1 || got.Calls == nil || got.Calls.Edge != 2 {
		t.Errorf("accessor--generate-func: %+v", got)
	}
	if bad := checkProgRatchet(codegenSet, now.File, now, []string{"go"}); len(bad) != 0 {
		t.Errorf("the same counts: %v", bad)
	}
	// a flow that is lost (a worse match) fails, and the failing line names the fixture
	worse := now
	worse.File = ProgramsRatchetFile{"go": map[string]ProgBaseline{}}
	for k, v := range now.File["go"] {
		worse.File["go"][k] = v
	}
	f := *now.File["go"]["accessor--generate-func"].Flow
	f.Match, f.SilentMiss = 0, 1
	b := now.File["go"]["accessor--generate-func"]
	b.Flow = &f
	worse.File["go"]["accessor--generate-func"] = b
	if bad := checkProgRatchet(codegenSet, now.File, worse, []string{"go"}); len(bad) == 0 || !strings.Contains(strings.Join(bad, "\n"), "go/accessor--generate-func flow") {
		t.Errorf("a worse match: %v", bad)
	}
}

func TestCodegenPairWithoutControlIsAnError(t *testing.T) {
	if _, err := countCodegen([]codegenResult{{Lang: "go", Rows: []CodegenRow{codegenRow("accessor--generate-func", "int", true, Match)}}}); err == nil {
		t.Fatal("a pair without a control must be an error")
	}
}

func TestReadCodegenTags(t *testing.T) {
	good := `{"fixture":"encode--generate-func","gen":"fixture_gen.go:7:1","key":"alpha","mechanism":"generate-func","pair":"encode--generate-func--int--alpha","shape":"encode"}` + "\n"
	tags, err := readCodegenTags([]byte(good))
	if err != nil || len(tags) != 1 || tags[0].Key != "alpha" || tags[0].Gen != "fixture_gen.go:7:1" {
		t.Fatalf("%v %v", tags, err)
	}
	if _, err := readCodegenTags([]byte(`{"fixture":"x"}` + "\n")); err == nil {
		t.Fatal("a row without shape, mechanism and pair is not a row of codegen/")
	}
}

func TestReadCodegenCountsNeedsCalls(t *testing.T) {
	j := `{"rivus_flags":["-numeric-taint"],"languages":["go"],"no_truth":[],"flow":{"go":{"programs":{},"total":{"rows":1,"classes":{}}}},"calls":null}`
	if _, err := ReadCodegenCounts(strings.NewReader(j), false); err == nil || !strings.Contains(err.Error(), "codegen.json") {
		t.Fatalf("a codegen.json without calls: %v", err)
	}
}
