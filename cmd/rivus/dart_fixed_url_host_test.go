package main

import (
	"strings"
	"testing"
)

// The Dart counterpart of TestGoFixedURLHost (testdata/dart/cases/fixedhost): interpolation, Uri.parse and the redirects
// of shelf. The sources (the `Request` of package:shelf), the redirects and the requests of dart:io are built-in rows: the fixture
// has no rules of its own.
func TestDartFixedURLHost(t *testing.T) {
	t.Parallel()
	fx := dartFixture(t, "fixedhost")
	want := map[string]bool{}
	for _, line := range strings.Split(fx.read(t, "app.dart"), "\n") {
		name, ok := strings.CutPrefix(line, "Object ")
		if !ok {
			continue
		}
		name = name[:strings.IndexByte(name, '(')]
		want[name] = strings.HasSuffix(name, "Q")
	}
	if len(want) < 14 {
		t.Fatalf("read %d functions of the fixture: %v", len(want), want)
	}
	for _, flags := range [][]string{nil, {"-numeric-taint"}} {
		rep := fx.analyze(t, flags)
		got := map[string]bool{}
		for _, f := range rep.Findings {
			if f.Category == "ssrf" || f.Category == "open_redirect" {
				got[f.Sink.Func[strings.LastIndex(f.Sink.Func, "#")+1:]] = true
			}
		}
		for name, q := range want {
			if got[name] != q {
				t.Errorf("%v: %s: finding = %v, want %v", flags, name, got[name], q)
			}
		}
	}
}
