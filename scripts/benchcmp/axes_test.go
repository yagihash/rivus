package main

import (
	"bytes"
	"os"
	"strings"
	"testing"
)

func axisRow(axis, variant, typ string, flow bool, class Class) AxisRow {
	id := typ + "--ctrl"
	if flow {
		id = typ + "--flow"
	}
	return AxisRow{Row: Row{Lang: "go", Truth: Truth{Fixture: axis + "--" + variant, ID: id, Flow: flow, Type: typ}, Class: class}, Axis: axis, Variant: variant, Pair: axis + "--" + variant + "--" + typ}
}

// A pair is told apart only when its flow is reported and its control is not.
func TestAxesPairsAndCounts(t *testing.T) {
	rows := []AxisRow{
		axisRow("ctx", "local", "int", true, Match), axisRow("ctx", "local", "int", false, ControlOK),
		axisRow("ctx", "local", "string", true, MatchCaveat), axisRow("ctx", "local", "string", false, ControlOK),
		axisRow("branch", "local", "int", true, Match), axisRow("branch", "local", "int", false, FalsePositive),
		axisRow("branch", "local", "string", true, SilentMiss), axisRow("branch", "local", "string", false, ControlOK),
		axisRow("index", "map", "int", true, Match), axisRow("index", "map", "int", false, UncertainFalsePositive),
		axisRow("index", "map", "string", true, UncertainMiss), axisRow("index", "map", "string", false, ControlOK),
	}
	j, err := countAxes([]axesResult{{Lang: "go", Rows: rows}})
	if err != nil {
		t.Fatal(err)
	}
	for axis, want := range map[string][2]int{"ctx": {2, 2}, "branch": {2, 0}, "index": {2, 0}} {
		c := j.Axes["go"][axis]
		if c.Pairs != want[0] || c.Distinguished != want[1] {
			t.Errorf("%s: pairs %d, distinguished %d; want %v", axis, c.Pairs, c.Distinguished, want)
		}
	}
	if c := j.Fixtures["go"]["branch--local"]; c.Classes["false_positive"] != 1 || c.Classes["silent_miss"] != 1 {
		t.Errorf("branch--local: %v", c.Classes)
	}
	var w bytes.Buffer
	if err := WriteAxesSummary(&w, j); err != nil {
		t.Fatal(err)
	}
	// the columns are in the order of the weight of a failure: silent_miss, false_positive, uncertain_miss, uncertain_false_positive, match_caveat, match, control_ok
	for _, want := range []string{"| branch | 2 | 0 | 1 | 1 | 0 | 0 | 0 | 1 | 1 |", "| ctx | 2 | 2 | 0 | 0 | 0 | 0 | 1 | 1 | 2 |", "| total | 6 | 2 | 1 | 1 | 1 | 1 | 1 | 3 | 4 |"} {
		if !strings.Contains(w.String(), want) {
			t.Errorf("summary lacks %q:\n%s", want, w.String())
		}
	}
	// the counts are the form that the ratchet reads
	var b bytes.Buffer
	if err := WriteAxesJSON(&b, j); err != nil {
		t.Fatal(err)
	}
	now, err := ReadAxesCounts(&b, false)
	if err != nil {
		t.Fatal(err)
	}
	if got := now.File["go"]["ctx--local"].Flow; got == nil || got.ControlOK != 2 || got.Match != 1 || got.MatchCaveat != 1 {
		t.Errorf("ctx--local: %+v", got)
	}
	if bad := checkProgRatchet(axesSet, now.File, now, []string{"go"}); len(bad) != 0 {
		t.Errorf("the same counts: %v", bad)
	}
}

func TestAxesPairWithoutControlIsAnError(t *testing.T) {
	if _, err := countAxes([]axesResult{{Lang: "go", Rows: []AxisRow{axisRow("ctx", "local", "int", true, Match)}}}); err == nil {
		t.Fatal("a pair without a control must be an error")
	}
}

// A control is one of the ids its set of pairs has, named after the flow row of the pair: a row with a wrong pair tag or another id is not a control.
func TestPairsRefuseOtherControlIDs(t *testing.T) {
	flow := axisRow("origin", "copy", "int", true, Match)
	ctrl := func(id string) AxisRow {
		r := axisRow("origin", "copy", "int", false, ControlOK)
		r.ID = id
		return r
	}
	for _, id := range []string{"string--ctrl", "string--ctrl2", "int--ctrl3", "int--flow2", "ctrl"} {
		if _, err := countAxes([]axesResult{{Lang: "go", Rows: []AxisRow{flow, ctrl("int--ctrl"), ctrl(id)}}}); err == nil {
			t.Errorf("axes: %s: no error", id)
		}
	}
	for id, ok := range map[string]bool{"int--ctrl": true, "int--ctrl2": false, "string--ctrl": false} {
		rows := []CodegenRow{codegenRow("accessor--generate-func", "int", true, Match), codegenRow("accessor--generate-func", "int", false, ControlOK)}
		rows[1].ID = id
		if _, err := countCodegen([]codegenResult{{Lang: "go", Rows: rows}}); (err == nil) != ok {
			t.Errorf("codegen: %s: %v", id, err)
		}
	}
	// a pair of codegen for one key of a fixture has the key in its ids
	for id, ok := range map[string]bool{"int--alpha--ctrl": true, "int--beta--ctrl": false, "int--ctrl": false, "int--alpha--ctrl2": false} {
		rows := []CodegenRow{codegenRow("decode--derive", "int", true, Match), codegenRow("decode--derive", "int", false, ControlOK)}
		rows[0].ID, rows[1].ID = "int--alpha--flow", id
		if _, err := countCodegen([]codegenResult{{Lang: "go", Rows: rows}}); (err == nil) != ok {
			t.Errorf("codegen, keyed: %s: %v", id, err)
		}
	}
}

// A second control is part of its pair: the pair is one pair, told apart only when neither control is reported.
func TestAxesPairWithSecondControl(t *testing.T) {
	second := func(typ string, class Class) AxisRow {
		r := axisRow("origin", "copy", typ, false, class)
		r.ID = typ + "--ctrl2"
		return r
	}
	rows := []AxisRow{
		axisRow("origin", "copy", "int", true, Match), axisRow("origin", "copy", "int", false, ControlOK), second("int", ControlOK),
		axisRow("origin", "copy", "string", true, Match), axisRow("origin", "copy", "string", false, ControlOK), second("string", FalsePositive),
	}
	for _, order := range [][]AxisRow{rows, {rows[2], rows[1], rows[0], rows[5], rows[4], rows[3]}} {
		j, err := countAxes([]axesResult{{Lang: "go", Rows: order}})
		if err != nil {
			t.Fatal(err)
		}
		if c := j.Axes["go"]["origin"]; c.Pairs != 2 || c.Distinguished != 1 || c.Classes["control_ok"] != 3 || c.Classes["false_positive"] != 1 {
			t.Errorf("origin: %+v", c)
		}
	}
	for name, bad := range map[string][]AxisRow{
		"two rows of one control": {rows[0], rows[2], rows[2]},
		"two flow rows":           {rows[0], rows[0], rows[1]},
	} {
		if _, err := countAxes([]axesResult{{Lang: "go", Rows: bad}}); err == nil {
			t.Errorf("%s: no error", name)
		}
	}
}

func TestReadAxisTags(t *testing.T) {
	good := `{"axis":"ctx","fixture":"ctx--local","pair":"ctx--local--int","variant":"local"}` + "\n"
	if tags, err := readAxisTags([]byte(good)); err != nil || len(tags) != 1 || tags[0].Pair != "ctx--local--int" {
		t.Fatalf("%v %v", tags, err)
	}
	if _, err := readAxisTags([]byte(`{"fixture":"ctx--local"}` + "\n")); err == nil {
		t.Fatal("a row without axis, variant and pair is not a row of axes/")
	}
}

// The ratchet of the axes names its own command and refuses the side of the default flags, which it does not have.
func TestAxesRatchetMain(t *testing.T) {
	dir := t.TempDir()
	counts := dir + "/axes.json"
	j, err := countAxes([]axesResult{{Lang: "go", Rows: []AxisRow{axisRow("ctx", "local", "int", true, Match), axisRow("ctx", "local", "int", false, ControlOK)}}})
	if err != nil {
		t.Fatal(err)
	}
	var b bytes.Buffer
	if err := WriteAxesJSON(&b, j); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(counts, b.Bytes(), 0o644); err != nil {
		t.Fatal(err)
	}
	baseline := dir + "/baseline"
	var out, errb bytes.Buffer
	if code := axesRatchetMain([]string{"-counts", counts, "-baseline", baseline, "-update"}, &out, &errb); code != 0 {
		t.Fatalf("update: %d %s", code, errb.String())
	}
	out.Reset()
	if code := axesRatchetMain([]string{"-counts", counts, "-baseline", baseline, "-langs", "go"}, &out, &errb); code != 0 || !strings.Contains(out.String(), "axes-ratchet: ok") || !strings.Contains(out.String(), "go: 1 fixtures, 2 flow rows") {
		t.Fatalf("check: %d %q %s", code, out.String(), errb.String())
	}
	if code := axesRatchetMain([]string{"-counts", counts, "-baseline", baseline, "-default-flags"}, &out, &errb); code != 2 {
		t.Fatalf("-default-flags: %d", code)
	}
}
