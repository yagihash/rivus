package main

import (
	"os"
	"regexp"
	"strings"
	"testing"

	"github.com/yagihash/rivus/internal/report"
)

// What a reader or a buffer holds, written into a response by io.Copy, io.CopyN, io.CopyBuffer or WriteTo, is at an xss
// sink, under the condition of io.WriteString on the response and its Content-Type; written into a buffer, it is read back
// from it (testdata/go/cases/xsscopy).
func TestGoXSSCopy(t *testing.T) {
	t.Parallel()
	src, err := os.ReadFile("../../testdata/go/cases/xsscopy/app.go")
	if err != nil {
		t.Fatal(err)
	}
	categories := map[string]string{"F": "xss", "C": "css_injection", "R": "command_injection", "Q": ""}
	want := map[string]string{}
	for _, m := range regexp.MustCompile(`(?m)^func (\w+[FCRQ])\(`).FindAllStringSubmatch(string(src), -1) {
		want[m[1]] = categories[m[1][len(m[1])-1:]]
	}
	if len(want) != 18 {
		t.Fatalf("read %d functions of the fixture", len(want))
	}
	var rep report.Report
	rivusJSON(t, &rep, "analyze", "./cases/xsscopy")
	got := map[string][]string{}
	for _, f := range rep.Findings {
		if f.Category == "xss" || f.Category == "css_injection" || f.Category == "command_injection" {
			fn := f.Sink.Func[strings.LastIndex(f.Sink.Func, ".")+1:]
			got[fn] = append(got[fn], f.Category)
		}
	}
	for fn, w := range want {
		found := map[string]bool{}
		for _, c := range got[fn] {
			found[c] = true
		}
		if w == "" && len(found) != 0 || w != "" && (len(found) != 1 || !found[w]) {
			t.Errorf("%s: found %v, want %q", fn, got[fn], w)
		}
	}
}
