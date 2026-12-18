package main

import (
	"strings"
	"testing"
)

// A shelf Response whose Content-Type is a constant that a browser does not run as HTML (the `headers:` of the same call, or
// a top-level const/final map literal that it is given) is not an xss sink; everything else is, as before
// (testdata/dart/cases/xsscontenttype). A function whose name ends in Q has a finding, one that does not has none.
func TestDartXSSContentType(t *testing.T) {
	t.Parallel()
	fx := dartFixture(t, "xsscontenttype")
	src := fx.read(t, "app.dart")
	want := map[string]bool{}
	for _, line := range strings.Split(src, "\n") {
		if !strings.HasPrefix(line, "Response ") {
			continue
		}
		name := strings.TrimPrefix(line, "Response ")
		name = name[:strings.IndexByte(name, '(')]
		want[name] = strings.HasSuffix(name, "Q")
	}
	if len(want) < 20 {
		t.Fatalf("read %d functions of the fixture: %v", len(want), want)
	}
	for _, flags := range [][]string{nil, {"-numeric-taint"}} {
		rep := fx.analyze(t, flags)
		got := map[string]bool{}
		for _, f := range rep.Findings {
			if f.Category != "xss" {
				continue
			}
			got[f.Sink.Func[strings.LastIndex(f.Sink.Func, "#")+1:]] = true
		}
		for name, q := range want {
			if got[name] != q {
				t.Errorf("%v: %s: xss finding = %v, want %v", flags, name, got[name], q)
			}
		}
	}
}
