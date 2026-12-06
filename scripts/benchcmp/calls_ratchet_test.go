package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func cbl(silent, implNo, edge, implEdge int) CallsBaseline {
	return CallsBaseline{SilentMiss: silent, ImplicitNoEdge: implNo, Edge: edge, ImplicitEdge: implEdge}
}

func TestCheckCallsRatchet(t *testing.T) {
	base := CallsRatchetFile{"go": cbl(5, 2, 100, 7), "dart": cbl(9, 1, 50, 3)}
	metrics := []struct {
		name       string
		worse, bet func(CallsBaseline) CallsBaseline
	}{
		{"silent_miss", func(b CallsBaseline) CallsBaseline { b.SilentMiss++; return b }, func(b CallsBaseline) CallsBaseline { b.SilentMiss--; return b }},
		{"implicit_no_edge", func(b CallsBaseline) CallsBaseline { b.ImplicitNoEdge++; return b }, func(b CallsBaseline) CallsBaseline { b.ImplicitNoEdge--; return b }},
		{"edge", func(b CallsBaseline) CallsBaseline { b.Edge--; return b }, func(b CallsBaseline) CallsBaseline { b.Edge++; return b }},
		{"implicit_edge", func(b CallsBaseline) CallsBaseline { b.ImplicitEdge--; return b }, func(b CallsBaseline) CallsBaseline { b.ImplicitEdge++; return b }},
	}
	for _, lang := range []string{"go", "dart"} {
		for _, m := range metrics {
			mk := func(f func(CallsBaseline) CallsBaseline) CallsRatchetFile {
				now := CallsRatchetFile{"go": base["go"], "dart": base["dart"]}
				now[lang] = f(now[lang])
				return now
			}
			if got := CheckCallsRatchet(base, mk(func(b CallsBaseline) CallsBaseline { return b })); len(got) != 0 {
				t.Errorf("%s %s same: %v", lang, m.name, got)
			}
			got := strings.Join(CheckCallsRatchet(base, mk(m.worse)), "\n")
			if !strings.Contains(got, "worse") || !strings.Contains(got, lang+": "+m.name) || strings.Contains(got, "better") {
				t.Errorf("%s %s worse: %q", lang, m.name, got)
			}
			got = strings.Join(CheckCallsRatchet(base, mk(m.bet)), "\n")
			if !strings.Contains(got, "better") || !strings.Contains(got, lang+": "+m.name) || !strings.Contains(got, "calls-ratchet") {
				t.Errorf("%s %s better: %q", lang, m.name, got)
			}
			// the same metric, against the base
			got = strings.Join(CheckCallsBaselineAgainstBase(base, mk(m.worse)), "\n")
			if !strings.Contains(got, lang+": "+m.name) || !strings.Contains(got, "(worse)") {
				t.Errorf("%s %s against base, worse: %q", lang, m.name, got)
			}
			if got := CheckCallsBaselineAgainstBase(base, mk(m.bet)); len(got) != 0 {
				t.Errorf("%s %s against base, better must pass: %v", lang, m.name, got)
			}
		}
	}
	if got := CheckCallsRatchet(base, CallsRatchetFile{"go": base["go"]}); len(got) == 0 || !strings.Contains(got[0], "dart: it is in the baseline, but it was not measured") {
		t.Errorf("a language that was not measured: %v", got)
	}
	if got := CheckCallsRatchet(CallsRatchetFile{"go": base["go"]}, base); len(got) == 0 || !strings.Contains(got[0], "dart: measured, but it is not in the baseline") {
		t.Errorf("a language that is not in the baseline: %v", got)
	}
	if got := CheckCallsBaselineAgainstBase(base, CallsRatchetFile{"go": base["go"]}); len(got) != 1 || !strings.Contains(got[0], "dart: it is in the baseline of the base") {
		t.Errorf("a language that is gone: %v", got)
	}
	if got := CheckCallsBaselineAgainstBase(base, CallsRatchetFile{"go": base["go"], "dart": base["dart"], "rust": cbl(1, 1, 1, 1)}); len(got) != 0 {
		t.Errorf("a new language is not judged: %v", got)
	}
}

const callsJSON = `{
  "go":   {"lines": 130, "edge": 100, "uncertain": 9, "silent_miss": 5, "implicit_edge": 7, "implicit_no_edge": 2, "extra": 40, "extra_unprobed": 1},
  "dart": {"lines": 70, "edge": 50, "uncertain": 7, "silent_miss": 9, "implicit_edge": 3, "implicit_no_edge": 1, "extra": 0, "extra_unprobed": 0}
}`

func TestReadCallCounts(t *testing.T) {
	now, lines, err := ReadCallCounts(strings.NewReader(callsJSON))
	if err != nil {
		t.Fatal(err)
	}
	if now["go"] != cbl(5, 2, 100, 7) || now["dart"] != cbl(9, 1, 50, 3) || lines["go"] != 130 || lines["dart"] != 70 {
		t.Errorf("got %v %v", now, lines)
	}
	for _, in := range []string{``, `{}`, `{"go":{"lines":0,"edge":0}}`, `{"go":`} {
		if _, _, err := ReadCallCounts(strings.NewReader(in)); err == nil {
			t.Errorf("%q must fail", in)
		}
	}
}

func TestCallsRatchetMain(t *testing.T) {
	dir := t.TempDir()
	write := func(name, content string) string {
		p := filepath.Join(dir, name)
		if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
		return p
	}
	run := func(args ...string) (int, string) {
		var out, errb bytes.Buffer
		code := callsRatchetMain(args, &out, &errb)
		return code, out.String() + errb.String()
	}
	counts := write("calls.json", callsJSON)
	bp := filepath.Join(dir, "calls-baseline.json")
	if code, out := run("-counts", counts, "-baseline", bp, "-update"); code != 0 {
		t.Fatalf("update: %d %s", code, out)
	}
	// the same bytes from the same input
	first, _ := os.ReadFile(bp)
	run("-counts", counts, "-baseline", bp, "-update")
	if again, _ := os.ReadFile(bp); !bytes.Equal(first, again) {
		t.Errorf("the baseline is not written the same twice")
	}
	code, out := run("-counts", counts, "-baseline", bp)
	if code != 0 || !strings.Contains(out, "go: 130 lines") || !strings.Contains(out, "dart: 70 lines") {
		t.Errorf("same: %d %s", code, out)
	}
	// a worse count fails, and says why
	worse := write("worse.json", strings.Replace(callsJSON, `"silent_miss": 5`, `"silent_miss": 6`, 1))
	if code, out := run("-counts", worse, "-baseline", bp); code != 1 || !strings.Contains(out, "go: silent_miss 5 -> 6 (worse)") {
		t.Errorf("worse: %d %s", code, out)
	}
	// a better count fails until the baseline is rewritten
	better := write("better.json", strings.Replace(callsJSON, `"edge": 100`, `"edge": 101`, 1))
	if code, out := run("-counts", better, "-baseline", bp); code != 1 || !strings.Contains(out, "go: edge 100 -> 101 (better)") {
		t.Errorf("better: %d %s", code, out)
	}
	// a read-only count moving is not judged
	moved := write("moved.json", strings.Replace(callsJSON, `"extra": 40`, `"extra": 41`, 1))
	if code, out := run("-counts", moved, "-baseline", bp); code != 0 {
		t.Errorf("extra is read only: %d %s", code, out)
	}
	// a missing baseline fails (it is not created without -update)
	if code, _ := run("-counts", counts, "-baseline", filepath.Join(dir, "none.json")); code != 1 {
		t.Errorf("a missing baseline must fail, got %d", code)
	}
	// an empty measurement fails
	if code, _ := run("-counts", write("empty.json", `{"go":{"lines":0}}`), "-baseline", bp); code != 1 {
		t.Errorf("a language with no line must fail")
	}
	// the baseline against the base
	worseBase := write("worse-baseline.json", strings.Replace(string(first), `"silent_miss": 5`, `"silent_miss": 6`, 1))
	if code, out := run("-base", bp, "-baseline", worseBase); code != 1 || !strings.Contains(out, "go: silent_miss 5 -> 6 (worse)") {
		t.Errorf("worse baseline: %d %s", code, out)
	}
	if code, out := run("-base", bp, "-baseline", worseBase, "-warn"); code != 0 || !strings.Contains(out, "WARN") || !strings.Contains(out, "silent_miss 5 -> 6") {
		t.Errorf("warn: %d %s", code, out)
	}
	if code, _ := run("-warn", "-counts", counts); code != 2 {
		t.Errorf("-warn without -base is a usage error")
	}
	if code, out := run("-base", worseBase, "-baseline", bp); code != 0 {
		t.Errorf("better baseline: %d %s", code, out)
	}
	if code, _ := run("-base", filepath.Join(dir, "none.json"), "-baseline", bp); code != 1 {
		t.Errorf("a missing base must fail")
	}
	if code, _ := run("-base", bp, "-counts", counts); code != 2 {
		t.Errorf("-base with -counts is a usage error")
	}
}
