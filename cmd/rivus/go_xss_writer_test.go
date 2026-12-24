package main

import (
	"os"
	"regexp"
	"strings"
	"testing"

	"github.com/yagihash/rivus/internal/report"
)

// A write to an io.Writer that is made of a response in the function, or that a caller gives a response to, is an xss
// sink; where nothing shows whether it is a response, a note says so instead; a writer that is not a response has neither
// (testdata/go/cases/xsswriter).
func TestGoXSSWriter(t *testing.T) {
	t.Parallel()
	src, err := os.ReadFile("../../testdata/go/cases/xsswriter/app.go")
	if err != nil {
		t.Fatal(err)
	}
	// F: a finding; N: a note and no finding; Q: neither
	want := map[string]string{}
	for _, m := range regexp.MustCompile(`(?m)^func (?:\([^)]*\) )?(\w+[FNQ])\(`).FindAllStringSubmatch(string(src), -1) {
		want[m[1]] = m[1][len(m[1])-1:]
	}
	// the helpers whose name does not say what is expected of them
	for fn, w := range map[string]string{"write": "F", "inner": "F", "toFile": "Q", "toJSON": "Q", "fromField": "N",
		"mergedFirst": "F", "mergedSecond": "F", "mergedNone": "Q", "bothFirst": "F", "bothSecond": "F", "bothNone": "Q"} {
		want[fn] = w
	}
	if len(want) != 37 {
		t.Fatalf("read %d functions of the fixture", len(want))
	}
	var rep report.Report
	rivusJSON(t, &rep, "analyze", "./cases/xsswriter")
	found, noted := map[string]bool{}, map[string]bool{}
	name := func(fn string) string { return fn[strings.LastIndex(fn, ".")+1:] }
	for _, f := range rep.Findings {
		if f.Category == "xss" {
			found[name(f.Sink.Func)] = true
		}
	}
	// the value of a caller that gives no response is in no finding
	for _, f := range rep.Findings {
		froms := []string{f.Source.Func}
		for _, o := range f.OtherSources {
			froms = append(froms, o.Func)
		}
		for _, from := range froms {
			if f.Category == "xss" && name(from) == "neitherQ" {
				t.Errorf("a finding in %s has a source in neitherQ", f.Sink.Func)
			}
		}
	}
	for _, u := range rep.Uncertainties {
		if u.Kind == "dynamic_dispatch" && strings.Contains(u.Detail, "was not taken as a sink") {
			noted[name(u.Func)] = true
		}
	}
	for fn, w := range want {
		if found[fn] != (w == "F") || noted[fn] != (w == "N") {
			t.Errorf("%s: finding %v, note %v; want %s", fn, found[fn], noted[fn], w)
		}
	}
}
