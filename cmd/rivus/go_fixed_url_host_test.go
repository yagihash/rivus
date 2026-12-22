package main

import (
	"os"
	"strings"
	"testing"

	"github.com/yagihash/rivus/internal/report"
)

// A URL whose constant beginning names the host is not an ssrf or open_redirect sink; one whose host the value can still
// change is (testdata/go/cases/fixedhost). A function whose name ends in Q has a finding, one that does not has none, and
// the sinks taken away are counted.
func TestGoFixedURLHost(t *testing.T) {
	t.Parallel()
	src, err := os.ReadFile("../../testdata/go/cases/fixedhost/app.go")
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]bool{}
	for _, line := range strings.Split(string(src), "\n") {
		name, ok := strings.CutPrefix(line, "func ")
		if !ok {
			continue
		}
		name = name[:strings.IndexByte(name, '(')]
		if name != "q" && name != "parameterBase" {
			want[name] = strings.HasSuffix(name, "Q")
		}
	}
	// the request of parameterBase takes a parameter for its base: the finding is its caller's flow, at its sink
	want["parameterBase"] = true
	delete(want, "callerOfParameterBaseQ")
	var rep report.Report
	rivusJSON(t, &rep, "analyze", "./cases/fixedhost")
	got := map[string]bool{}
	for _, f := range rep.Findings {
		if f.Category == "ssrf" || f.Category == "open_redirect" {
			got[f.Sink.Func[strings.LastIndex(f.Sink.Func, ".")+1:]] = true
		}
	}
	for name, q := range want {
		if got[name] != q {
			t.Errorf("%s: finding = %v, want %v", name, got[name], q)
		}
	}
	counts := map[string]int{}
	for _, s := range rep.Summary.SinksSuppressedByCondition {
		if s.Reason == "fixed_url_host" {
			counts[s.Category] = s.Count
		}
	}
	if counts["ssrf"] == 0 || counts["open_redirect"] != 1 {
		t.Errorf("suppressed by fixed_url_host = %v", counts)
	}
}
