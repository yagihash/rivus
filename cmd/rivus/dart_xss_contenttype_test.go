package main

import (
	"slices"
	"strings"
	"testing"
)

// A shelf Response whose Content-Type is a constant that a browser does not run as HTML (the `headers:` of the same call, or
// a top-level const/final map literal that it is given) is not an xss sink; everything else is, as before
// (testdata/dart/cases/xsscontenttype). A function whose name ends in Q has an xss finding, one whose name ends in CSS
// (text/css) a css_injection finding and no xss, any other none. The source (the
// `Request` of package:shelf) and the sinks (the `Response` constructors) are the built-in rows of dart-shelf.yaml: the fixture has
// no rules of its own, and its lib/app.dart is written against those rows.
func TestDartXSSContentType(t *testing.T) {
	t.Parallel()
	fx := dartFixture(t, "xsscontenttype")
	src := fx.read(t, "app.dart")
	want := map[string]string{}
	for _, line := range strings.Split(src, "\n") {
		if !strings.HasPrefix(line, "Response ") {
			continue
		}
		name := strings.TrimPrefix(line, "Response ")
		name = name[:strings.IndexByte(name, '(')]
		switch {
		case strings.HasSuffix(name, "CSS"):
			want[name] = "css_injection"
		case strings.HasSuffix(name, "Q"):
			want[name] = "xss"
		default:
			want[name] = ""
		}
	}
	if len(want) < 20 {
		t.Fatalf("read %d functions of the fixture: %v", len(want), want)
	}
	for _, flags := range [][]string{nil, {"-numeric-taint"}} {
		rep := fx.analyze(t, flags)
		got := map[string][]string{}
		for _, f := range rep.Findings {
			if f.Category != "xss" && f.Category != "css_injection" {
				continue
			}
			name := f.Sink.Func[strings.LastIndex(f.Sink.Func, "#")+1:]
			if !slices.Contains(got[name], f.Category) {
				got[name] = append(got[name], f.Category)
			}
		}
		for name, q := range want {
			if strings.Join(got[name], ",") != q {
				t.Errorf("%v: %s: categories of the response findings = %v, want %q", flags, name, got[name], q)
			}
		}
	}
}
