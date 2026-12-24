package main

import (
	"os"
	"regexp"
	"strings"
	"testing"

	"github.com/yagihash/rivus/internal/report"
)

// A write to an io.Writer that is made of a response in the function is an xss sink; where the writer is made elsewhere
// and may be a response, a note says so instead; a writer that is not a response has neither. A response whose
// Content-Type is not HTML has no finding either, and when the writer may also be a value made elsewhere the finding
// stays with a note (testdata/go/cases/xsswriter).
func TestGoXSSWriter(t *testing.T) {
	t.Parallel()
	src, err := os.ReadFile("../../testdata/go/cases/xsswriter/app.go")
	if err != nil {
		t.Fatal(err)
	}
	// F: a finding; N: a note and no finding; Q: neither; M: a finding with a note about the Content-Type
	want := map[string]string{}
	for _, m := range regexp.MustCompile(`(?m)^func (?:\([^)]*\) )?(\w+[FNQM])\(`).FindAllStringSubmatch(string(src), -1) {
		want[m[1]] = m[1][len(m[1])-1:]
	}
	want["write"] = "N"
	if len(want) != 28 {
		t.Fatalf("read %d functions of the fixture", len(want))
	}
	var rep report.Report
	rivusJSON(t, &rep, "analyze", "./cases/xsswriter")
	found, noted := map[string]bool{}, map[string]bool{}
	name := func(fn string) string {
		fn = fn[strings.LastIndex(fn, ".")+1:]
		fn, _, _ = strings.Cut(fn, "$") // a closure belongs to the function that makes it
		return fn
	}
	unread := map[string]bool{}
	for _, f := range rep.Findings {
		if f.Category == "xss" {
			found[name(f.Sink.Func)] = true
			for _, u := range f.Uncertainties {
				if strings.Contains(u.Detail, "made elsewhere: the Content-Type") {
					unread[name(f.Sink.Func)] = true
				}
			}
		}
	}
	for _, u := range rep.Uncertainties {
		if u.Kind == "dynamic_dispatch" && strings.Contains(u.Detail, "was not taken as a sink") {
			noted[name(u.Func)] = true
		}
	}
	for fn, w := range want {
		if found[fn] != (w == "F" || w == "M") || noted[fn] != (w == "N") || unread[fn] != (w == "M") {
			t.Errorf("%s: finding %v, note %v, unread note %v; want %s", fn, found[fn], noted[fn], unread[fn], w)
		}
	}
}

// "rivus sites" lists a call that only gives a note among the sinks, and marks it.
func TestGoXSSWriterSites(t *testing.T) {
	t.Parallel()
	var out sitesOutput
	rivusJSON(t, &out, "sites", "-role", "sink", "./cases/xsswriter")
	noteOnly := map[string]bool{}
	for _, s := range out.Sites {
		if s.Category == "xss" {
			noteOnly[s.Func[strings.LastIndex(s.Func, ".")+1:]] = s.NoteOnly
		}
	}
	for fn, want := range map[string]bool{"write": true, "variableF": false, "mergeF": false} {
		if got, ok := noteOnly[fn]; !ok || got != want {
			t.Errorf("%s: listed %v, note_only %v; want %v", fn, ok, got, want)
		}
	}
}
