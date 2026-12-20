package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/yagihash/rivus/internal/graphdb"
	"github.com/yagihash/rivus/internal/report"
	"github.com/yagihash/rivus/internal/taint"
)

func asJSON(t *testing.T, v any) string {
	t.Helper()
	b, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

// sameAsReport compares what the file gives back with the report of the run it was written from.
func sameAsReport(t *testing.T, rep *report.Report, got *graphdb.Findings) {
	t.Helper()
	if len(got.Findings) != len(rep.Findings) {
		t.Fatalf("the file has %d findings, the report %d", len(got.Findings), len(rep.Findings))
	}
	for i, f := range rep.Findings {
		g := got.Findings[i]
		if g.ID != f.ID || g.Source.ID != f.Source.ID || g.Sink.ID != f.Sink.ID {
			t.Errorf("finding %d: %s %s %s in the file, %s %s %s in the report", i, g.ID, g.Source.ID, g.Sink.ID, f.ID, f.Source.ID, f.Sink.ID)
		}
		if w, h := asJSON(t, f), asJSON(t, g); w != h {
			t.Errorf("finding %s differs:\nreport: %s\nfile:   %s", f.ID, w, h)
		}
	}
	if len(got.Uncertainties) != len(rep.Uncertainties) {
		t.Fatalf("the file has %d uncertainties of its own, the report %d", len(got.Uncertainties), len(rep.Uncertainties))
	}
	for i, u := range rep.Uncertainties {
		if w, h := asJSON(t, u), asJSON(t, got.Uncertainties[i]); w != h {
			t.Errorf("uncertainty %d differs:\nreport: %s\nfile:   %s", i, w, h)
		}
	}
	inc, reasons := rep.IncompleteState()
	if got.Run.Incomplete != inc || !slices.Equal(got.Run.IncompleteReasons, reasons) {
		t.Errorf("incomplete: %v %v in the file, %v %v in the report", got.Run.Incomplete, got.Run.IncompleteReasons, inc, reasons)
	}
	if asJSON(t, got.Run.Target) != asJSON(t, rep.Target) {
		t.Errorf("target: %s in the file, %s in the report", asJSON(t, got.Run.Target), asJSON(t, rep.Target))
	}
	if asJSON(t, got.Run.Stats) != asJSON(t, rep.Stats) {
		t.Errorf("stats differ:\nreport: %s\nfile:   %s", asJSON(t, rep.Stats), asJSON(t, got.Run.Stats))
	}
}

// sameAnswers asks the questions that a report allows (each end of each finding by its site and by its symbol, and a site that has no
// finding) of the report's JSON, saved as a file, and of the graph file of the same run, and compares the answers whole.
func sameAnswers(t *testing.T, dir string, rep *report.Report, reportJSON []byte, db string) {
	t.Helper()
	js := filepath.Join(t.TempDir(), "r.json")
	if err := os.WriteFile(js, reportJSON, 0o600); err != nil {
		t.Fatal(err)
	}
	questions := map[string]bool{}
	for _, f := range rep.Findings {
		for _, s := range []taint.SiteRef{f.Source, f.Sink} {
			questions["-site\x00"+s.ID] = true
		}
		questions["-sink\x00"+f.Sink.Symbol] = true
		questions["-source\x00"+f.Source.Symbol] = true
	}
	with := map[string]bool{}
	for _, f := range rep.Findings {
		with[f.Source.ID], with[f.Sink.ID] = true, true
	}
	alone := 0
	for _, s := range rep.Sites {
		if !with[s.ID] && alone < 3 {
			questions["-site\x00"+s.ID] = true
			alone++
		}
	}
	questions["-sink\x00no.such/symbol.X"] = true
	for q := range questions {
		flag, value, _ := strings.Cut(q, "\x00")
		want := runIn(t, binary, dir, nil, "query", "-index", js, flag, value)
		// the sentences that name the flag or the file
		got := runIn(t, binary, dir, nil, "query", "-db", db, flag, value)
		for _, r := range [][2]string{
			{"(without -db)", "(without -index)"},
			{"the db holds no site of this symbol: a db answers", "the index holds no site of this symbol: an index answers"},
			{"write the db again (rivus index -flow -db)", "index again"},
		} {
			got = bytes.Replace(got, []byte(r[0]), []byte(r[1]), 1)
		}
		want, got = fixClocks(want), fixClocks(got)
		if !bytes.Equal(want, got) {
			w, g := strings.Split(string(want), "\n"), strings.Split(string(got), "\n")
			if len(w) != len(g) {
				t.Errorf("query %s %s: the file answers with %d lines, the JSON with %d\njson: %s\nfile: %s", flag, value, len(g), len(w), want, got)
				continue
			}
			for i := range w {
				if w[i] != g[i] {
					t.Errorf("query %s %s: the file answers differently from the JSON at line %d\njson: %s\nfile: %s", flag, value, i+1, w[i], g[i])
					break
				}
			}
		}
	}
	if len(questions) < 3 {
		t.Errorf("only %d questions were asked: the test compares little", len(questions))
	}
}
