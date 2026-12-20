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

// cbls is cbl with the static counts.
func cbls(silent, implNo, edge, implEdge, staticEdge, staticSilent int) CallsBaseline {
	b := cbl(silent, implNo, edge, implEdge)
	b.StaticEdge, b.StaticSilentMiss, b.guard = staticEdge, staticSilent, guardStatic
	return b
}

// cble is cbls with extra.
func cble(silent, implNo, edge, implEdge, staticEdge, staticSilent, extra int) CallsBaseline {
	b := cbls(silent, implNo, edge, implEdge, staticEdge, staticSilent)
	b.Extra, b.guard = extra, guardExtra
	return b
}

// cblc is cble with extra_context.
func cblc(b CallsBaseline, extraContext int) CallsBaseline {
	b.ExtraContext, b.guard = extraContext, guardExtraContext
	return b
}

// extra_context is judged as extra is, apart from it: the extra edges of the structure layer can not rise while those of the context edges fall (and the
// other way round) without a failure that names the one that moved. A baseline without it does not guard it, and a change must not drop it.
func TestCheckCallsRatchetExtraContext(t *testing.T) {
	base := CallsRatchetFile{"dart": cblc(cble(9, 1, 50, 3, 20, 4, 30), 20)}
	moved := func(extra, ctx int) CallsRatchetFile {
		b := base["dart"]
		b.Extra, b.ExtraContext = extra, ctx
		return CallsRatchetFile{"dart": b}
	}
	if got := CheckCallsRatchet(base, moved(30, 20)); len(got) != 0 {
		t.Errorf("the same: %v", got)
	}
	// 10 extra edges of the structure layer become 11, and one of the context edges goes: extra is the same, but the structure layer is worse
	got := strings.Join(CheckCallsRatchet(base, moved(30, 19)), "\n")
	if !strings.Contains(got, "dart: extra_structure 10 -> 11 (worse)") || !strings.Contains(got, "dart: extra_context") || strings.Contains(got, "dart: extra ") {
		t.Errorf("structure one more, context one less: %q", got)
	}
	// the other way round: a context edge more, a structure edge less
	got = strings.Join(CheckCallsRatchet(base, moved(30, 21)), "\n")
	if !strings.Contains(got, "dart: extra_context") || !strings.Contains(got, "worse") || !strings.Contains(got, "extra_structure 10 -> 9 (better)") {
		t.Errorf("context one more, structure one less: %q", got)
	}
	got = strings.Join(CheckCallsRatchet(base, moved(31, 21)), "\n")
	if !strings.Contains(got, "dart: extra_context") || !strings.Contains(got, "worse") || !strings.Contains(got, "dart: extra ") {
		t.Errorf("both more: %q", got)
	}
	// a baseline from before extra_context does not guard it
	old := CallsRatchetFile{"dart": cble(9, 1, 50, 3, 20, 4, 30)}
	if got := CheckCallsRatchet(old, moved(30, 99)); len(got) != 0 {
		t.Errorf("a baseline without extra_context guards it: %v", got)
	}
	// a change must not drop the field the base has
	if got := CheckCallsBaselineAgainstBase(base, old); len(got) != 1 || !strings.Contains(got[0], "extra_context is in the baseline of the base") {
		t.Errorf("the field dropped: %v", got)
	}
	// the file round trip keeps it, and extra_context needs extra
	var buf bytes.Buffer
	if err := WriteCallsBaseline(&buf, base); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(buf.String(), `"extra_context": 20`) {
		t.Errorf("written: %s", buf.String())
	}
	if again, err := ReadCallsBaseline(&buf); err != nil || again["dart"] != base["dart"] {
		t.Errorf("read again: %v %v", again, err)
	}
	if _, err := ReadCallsBaseline(strings.NewReader(`{"dart":{"silent_miss":0,"implicit_no_edge":0,"edge":1,"implicit_edge":0,"extra_context":1}}`)); err == nil {
		t.Error("extra_context without extra must fail")
	}
}

func TestCheckCallsRatchet(t *testing.T) {
	base := CallsRatchetFile{"go": cble(5, 2, 100, 7, 0, 0, 3), "dart": cble(9, 1, 50, 3, 20, 4, 4)}
	metrics := []struct {
		name       string
		worse, bet func(CallsBaseline) CallsBaseline
	}{
		{"silent_miss", func(b CallsBaseline) CallsBaseline { b.SilentMiss++; return b }, func(b CallsBaseline) CallsBaseline { b.SilentMiss--; return b }},
		{"implicit_no_edge", func(b CallsBaseline) CallsBaseline { b.ImplicitNoEdge++; return b }, func(b CallsBaseline) CallsBaseline { b.ImplicitNoEdge--; return b }},
		{"edge", func(b CallsBaseline) CallsBaseline { b.Edge--; return b }, func(b CallsBaseline) CallsBaseline { b.Edge++; return b }},
		{"implicit_edge", func(b CallsBaseline) CallsBaseline { b.ImplicitEdge--; return b }, func(b CallsBaseline) CallsBaseline { b.ImplicitEdge++; return b }},
		{"static_silent_miss", func(b CallsBaseline) CallsBaseline { b.StaticSilentMiss++; return b }, func(b CallsBaseline) CallsBaseline { b.StaticSilentMiss--; return b }},
		{"static_edge", func(b CallsBaseline) CallsBaseline { b.StaticEdge--; return b }, func(b CallsBaseline) CallsBaseline { b.StaticEdge++; return b }},
		{"extra", func(b CallsBaseline) CallsBaseline { b.Extra++; return b }, func(b CallsBaseline) CallsBaseline { b.Extra--; return b }},
	}
	for _, lang := range []string{"go", "dart"} {
		for _, m := range metrics {
			if lang == "go" && strings.HasPrefix(m.name, "static_") {
				continue // the better direction of a zero is not testable (it goes below 0)
			}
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
  "go":   {"lines": 130, "edge": 100, "uncertain": 9, "silent_miss": 5, "static_edge": 0, "static_silent_miss": 0, "implicit_edge": 7, "implicit_no_edge": 2, "extra": 40, "extra_unprobed": 1},
  "dart": {"lines": 70, "edge": 50, "uncertain": 7, "silent_miss": 9, "static_edge": 20, "static_uncertain": 2, "static_silent_miss": 4, "implicit_edge": 3, "implicit_no_edge": 1, "extra": 0, "extra_unprobed": 0}
}`

func TestReadCallCounts(t *testing.T) {
	now, lines, err := ReadCallCounts(strings.NewReader(callsJSON))
	if err != nil {
		t.Fatal(err)
	}
	if now["go"] != cblc(cble(5, 2, 100, 7, 0, 0, 40), 0) || now["dart"] != cblc(cble(9, 1, 50, 3, 20, 4, 0), 0) || lines["go"] != 130 || lines["dart"] != 70 {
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
	// extra going up fails; extra_unprobed is read only
	moved := write("moved.json", strings.Replace(callsJSON, `"extra": 40`, `"extra": 41`, 1))
	if code, out := run("-counts", moved, "-baseline", bp); code != 1 || !strings.Contains(out, "go: extra 40 -> 41 (worse)") {
		t.Errorf("extra going up must fail: %d %s", code, out)
	}
	unprobed := write("unprobed.json", strings.Replace(callsJSON, `"extra_unprobed": 1`, `"extra_unprobed": 9`, 1))
	if code, out := run("-counts", unprobed, "-baseline", bp); code != 0 {
		t.Errorf("extra_unprobed is read only: %d %s", code, out)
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

// A baseline from before the static counts does not guard them, and a change that adds them is not worse than its base.
func TestCallsBaselineStaticAdded(t *testing.T) {
	old, err := ReadCallsBaseline(strings.NewReader(`{"dart":{"silent_miss":0,"implicit_no_edge":0,"edge":3,"implicit_edge":1}}`))
	if err != nil {
		t.Fatal(err)
	}
	added := CallsRatchetFile{"dart": cbls(0, 0, 3, 1, 5, 0)}
	if got := CheckCallsBaselineAgainstBase(old, added); len(got) != 0 {
		t.Errorf("adding the static counts must pass against the base: %v", got)
	}
	if got := CheckCallsRatchet(old, added); len(got) != 0 {
		t.Errorf("an old baseline does not guard the static counts: %v", got)
	}
	// once they are in the baseline, a change cannot loosen or drop them
	if got := CheckCallsBaselineAgainstBase(added, old); len(got) == 0 || !strings.Contains(strings.Join(got, "\n"), "static_edge 5 -> 0 (worse)") {
		t.Errorf("dropping the static counts must fail: %v", got)
	}
	worse := CallsRatchetFile{"dart": cbls(0, 0, 3, 1, 5, 1)}
	if got := strings.Join(CheckCallsRatchet(added, worse), "\n"); !strings.Contains(got, "dart: static_silent_miss 0 -> 1 (worse)") {
		t.Errorf("static_silent_miss going up must fail: %q", got)
	}
	if _, err := ReadCallsBaseline(strings.NewReader(`{"dart":{"static_edge":1}}`)); err == nil {
		t.Errorf("one static count alone must fail")
	}
	if _, err := ReadCallsBaseline(strings.NewReader(`{"dart":{"bogus":1}}`)); err == nil {
		t.Errorf("an unknown key must fail")
	}
}

// A language whose static counts are 0 must not lose the two fields in a change: 0 -> 0 would pass, and the static counts would not be guarded any more.
func TestCallsBaselineStaticDropped(t *testing.T) {
	base := CallsRatchetFile{"go": cbls(0, 0, 172, 89, 0, 0)}
	got := strings.Join(CheckCallsBaselineAgainstBase(base, CallsRatchetFile{"go": cbl(0, 0, 172, 89)}), "\n")
	if !strings.Contains(got, "go: static_edge and static_silent_miss are in the baseline of the base") {
		t.Errorf("dropped static fields passed: %q", got)
	}
	if got := CheckCallsBaselineAgainstBase(base, base); len(got) != 0 {
		t.Errorf("same baseline failed: %v", got)
	}
	// a base that has no static counts does not guard them
	if got := CheckCallsBaselineAgainstBase(CallsRatchetFile{"go": cbl(0, 0, 172, 89)}, base); len(got) != 0 {
		t.Errorf("adding the static fields failed: %v", got)
	}
}

// A language without the static counts is written without them, and one with them is written with them (also when they are 0).
func TestWriteCallsBaselineStatic(t *testing.T) {
	var buf bytes.Buffer
	if err := WriteCallsBaseline(&buf, CallsRatchetFile{"old": cbl(1, 2, 3, 4), "go": cbls(0, 0, 1, 2, 0, 0)}); err != nil {
		t.Fatal(err)
	}
	out := buf.String()
	if strings.Count(out, "static_edge") != 1 || strings.Count(out, "static_silent_miss") != 1 {
		t.Errorf("static fields written for a language without them:\n%s", out)
	}
	r, err := ReadCallsBaseline(strings.NewReader(out))
	if err != nil || r["old"].hasStatic() || !r["go"].hasStatic() {
		t.Errorf("round trip: %v %+v", err, r)
	}
}

// extra is guarded: more fails, the same passes, fewer asks for the update. A baseline without it does not guard it, and once it is in the baseline
// a change cannot drop it. It is written only for a language that has it, and extra_unprobed is never guarded.
func TestCallsBaselineExtra(t *testing.T) {
	base := CallsRatchetFile{"go": cble(0, 0, 172, 89, 0, 0, 3)}
	now := func(extra int) CallsRatchetFile { return CallsRatchetFile{"go": cble(0, 0, 172, 89, 0, 0, extra)} }
	if got := CheckCallsRatchet(base, now(3)); len(got) != 0 {
		t.Errorf("same extra failed: %v", got)
	}
	if got := strings.Join(CheckCallsRatchet(base, now(4)), "\n"); !strings.Contains(got, "go: extra 3 -> 4 (worse)") {
		t.Errorf("more extra must fail: %q", got)
	}
	if got := strings.Join(CheckCallsRatchet(base, now(2)), "\n"); !strings.Contains(got, "go: extra 3 -> 2 (better)") || !strings.Contains(got, "-update") {
		t.Errorf("fewer extra must ask for the update: %q", got)
	}
	if got := strings.Join(CheckCallsBaselineAgainstBase(base, now(4)), "\n"); !strings.Contains(got, "go: extra 3 -> 4 (worse)") {
		t.Errorf("a baseline with more extra than its base must fail: %q", got)
	}
	if got := CheckCallsBaselineAgainstBase(base, now(2)); len(got) != 0 {
		t.Errorf("a baseline with fewer extra must pass: %v", got)
	}
	// an old baseline does not guard it; a change that adds it passes against that base, and cannot drop it afterwards
	old := CallsRatchetFile{"go": cbls(0, 0, 172, 89, 0, 0)}
	if got := CheckCallsRatchet(old, now(99)); len(got) != 0 {
		t.Errorf("an old baseline guarded extra: %v", got)
	}
	if got := CheckCallsBaselineAgainstBase(old, now(99)); len(got) != 0 {
		t.Errorf("adding extra failed against the base: %v", got)
	}
	if got := strings.Join(CheckCallsBaselineAgainstBase(now(0), old), "\n"); !strings.Contains(got, "extra is in the baseline of the base") {
		t.Errorf("dropping extra (0) passed: %q", got)
	}
	// calls.json: extra is read, extra_unprobed is not guarded
	counts, _, err := ReadCallCounts(strings.NewReader(`{"go":{"lines":5,"edge":1,"extra":7,"extra_unprobed":9}}`))
	if err != nil || !counts["go"].hasExtra() || counts["go"].Extra != 7 {
		t.Fatalf("ReadCallCounts: %v %+v", err, counts)
	}
	var buf bytes.Buffer
	if err := WriteCallsBaseline(&buf, CallsRatchetFile{"go": cble(0, 0, 1, 0, 0, 0, 0), "old": cbls(0, 0, 1, 0, 0, 0)}); err != nil {
		t.Fatal(err)
	}
	out := buf.String()
	if strings.Count(out, `"extra"`) != 1 || strings.Contains(out, "unprobed") {
		t.Errorf("extra written wrongly:\n%s", out)
	}
	r, err := ReadCallsBaseline(strings.NewReader(out))
	if err != nil || !r["go"].hasExtra() || r["old"].hasExtra() {
		t.Errorf("round trip: %v %+v", err, r)
	}
	if _, err := ReadCallsBaseline(strings.NewReader(`{"go":{"extra":1}}`)); err == nil {
		t.Errorf("extra without the static counts must fail")
	}
}

// A baseline without the static counts still guards the extra counts that follow them in counts().
// A baseline's levels build on each other: the metrics of a level are those of the one before it and its own, so extra is never guarded without the
// static counts (the metrics are compared by position).
func TestCallsCountsByGuardLevel(t *testing.T) {
	full := cblc(cble(0, 0, 3, 1, 2, 1, 4), 1)
	for _, c := range []struct {
		guard callsGuard
		want  []string
	}{
		{guardNone, []string{"silent_miss", "implicit_no_edge", "edge", "implicit_edge"}},
		{guardStatic, []string{"silent_miss", "implicit_no_edge", "edge", "implicit_edge", "static_silent_miss", "static_edge"}},
		{guardExtra, []string{"silent_miss", "implicit_no_edge", "edge", "implicit_edge", "static_silent_miss", "static_edge", "extra"}},
		{guardExtraContext, []string{"silent_miss", "implicit_no_edge", "edge", "implicit_edge", "static_silent_miss", "static_edge", "extra", "extra_context", "extra_structure"}},
	} {
		b := full
		b.guard = c.guard
		var got []string
		for _, m := range (CallsRatchetFile{"go": b}).counts()["go"] {
			got = append(got, m.name)
		}
		if strings.Join(got, ",") != strings.Join(c.want, ",") {
			t.Errorf("guard %d: metrics %v, want %v", c.guard, got, c.want)
		}
	}
}
