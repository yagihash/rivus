package main

import (
	"os"
	"path/filepath"
	"testing"
)

// fakeRivus writes a `rivus` that prints out whatever it is asked to, and records the -rules file it was given.
func fakeRivus(t *testing.T, out string) string {
	t.Helper()
	dir := t.TempDir()
	script := filepath.Join(dir, "rivus")
	body := "#!/bin/sh\ncat <<'EOF'\n" + out + "\nEOF\n"
	if err := os.WriteFile(script, []byte(body), 0o755); err != nil {
		t.Fatal(err)
	}
	return script
}

func TestXssRowsSelectsStringFlowRows(t *testing.T) {
	// rivus finds a flow at line 30 only
	rivus := fakeRivus(t, `{"findings":[{"source":{"position":{"file":"a.go","line":30,"column":1}},"sink":{"position":{"file":"a.go","line":31,"column":1}}}],"summary":{},"stats":{}}`)
	at := func(line int) Pos { return Pos{File: "a.go", Line: line, Col: 1} }
	truths := []Truth{
		{ID: "int-flow", Type: "int", Flow: true, Source: at(10), Sink: at(11)},
		{ID: "str-flow", Type: "string", Flow: true, Source: at(20), Sink: at(21)},
		{ID: "str-neutral-hit", Type: "string", Flow: true, Neutralised: []string{"xss"}, Source: at(30), Sink: at(31)},
		{ID: "str-noflow", Type: "string", Flow: false, Source: at(40), Sink: at(41)},
		{ID: "str-neutral-quiet", Type: "string", Flow: true, Neutralised: []string{"xss"}, Source: at(50), Sink: at(51)},
	}
	rows := make([]StdRow, len(truths))
	for i, tr := range truths {
		rows[i] = StdRow{Row: Row{Truth: tr}}
	}
	rules := "sinks:\n - category: bench\n   labels: [bench]\n"
	l := Lang{Name: "go"}
	if err := xssRows(l, rivus, "", "k", t.TempDir(), rules, []string{"-rules", "x"}, truths, nil, rows); err != nil {
		t.Fatal(err)
	}
	if rows[0].Xss != nil || rows[3].Xss != nil {
		t.Errorf("a row that is not a string flow was looked at: %+v %+v", rows[0].Xss, rows[3].Xss)
	}
	want := map[int]struct {
		neutralised bool
		class       Class
	}{
		1: {false, SilentMiss},
		2: {true, FalsePositive},
		4: {true, ControlOK},
	}
	for i, w := range want {
		x := rows[i].Xss
		if x == nil {
			t.Fatalf("%s: no Xss", truths[i].ID)
		}
		if x.Neutralised != w.neutralised || x.Class != w.class {
			t.Errorf("%s: got neutralised=%v class=%s, want %v %s", truths[i].ID, x.Neutralised, x.Class, w.neutralised, w.class)
		}
	}
	for i := range rows {
		if rows[i].Class != (Row{}).Class {
			t.Errorf("%s: the class of the first pass was touched", truths[i].ID)
		}
	}
}
