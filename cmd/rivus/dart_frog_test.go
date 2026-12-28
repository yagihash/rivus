package main

import (
	"strings"
	"testing"
)

// The routes of a dart_frog project (testdata/dart/cases/dartfrog): the `RequestContext` of a handler, and the `String` parameters that
// come with it (the segments of the path), are user input; the body of a `Response` is an xss sink and the `location` of a redirect an
// open redirect, but `Response.json` is not. A function of lib/cases.dart whose name ends in Q has a finding, one that does not has none;
// the functions whose name starts with `number` are stopped by the default numeric stop and have a finding under -numeric-taint.
// The source (`RequestContext.request` and the path arguments of `onRequest`) and the sinks are the built-in rows of
// dart-dart_frog.yaml: the fixture has no rules of its own, and its routes are written against those rows.
func TestDartFrog(t *testing.T) {
	t.Parallel()
	fx := dartFixture(t, "dartfrog")
	src := fx.read(t, "cases.dart")
	want := map[string]bool{}
	for _, line := range strings.Split(src, "\n") {
		for _, pre := range []string{"Response ", "Future<Response> "} {
			if name, ok := strings.CutPrefix(line, pre); ok {
				name = name[:strings.IndexByte(name, '(')]
				want[name] = strings.HasSuffix(name, "Q") || strings.HasSuffix(name, "CSS")
			}
		}
	}
	if len(want) < 12 {
		t.Fatalf("read %d functions of the fixture: %v", len(want), want)
	}
	for _, flags := range [][]string{nil, {"-numeric-taint"}} {
		rep := fx.analyze(t, flags)
		got := map[string]bool{}
		routes := map[string]bool{}
		sqlRoutes := map[string]bool{}
		twice := 0
		for _, f := range rep.Findings {
			if f.Category == "sql_injection" {
				i := strings.Index(f.Sink.Func, "/routes/")
				if i < 0 {
					t.Errorf("%v: sql_injection finding whose sink %q is not under /routes/", flags, f.Sink.Func)
					continue
				}
				sqlRoutes[f.Sink.Func[i:strings.LastIndex(f.Sink.Func, "#")]] = true
				continue
			}
			if strings.Contains(f.Sink.Func, "/routes/") {
				routes[f.Sink.Func[strings.Index(f.Sink.Func, "/routes/"):strings.LastIndex(f.Sink.Func, "#")]] = true
			}
			if strings.Contains(f.Sink.Func, "/routes/twice.dart#") {
				twice++
			}
			name := f.Sink.Func[strings.LastIndex(f.Sink.Func, "#")+1:]
			got[name] = true
			if _, fixed := want[name]; fixed && (f.Category == "css_injection") != strings.HasSuffix(name, "CSS") {
				t.Errorf("%v: %s: category %s", flags, name, f.Category)
			}
		}
		for name, q := range want {
			if strings.HasPrefix(name, "number") && flags != nil {
				q = true
			}
			if got[name] != q {
				t.Errorf("%v: %s: finding = %v, want %v", flags, name, got[name], q)
			}
		}
		for _, r := range []string{"/routes/index.dart", "/routes/items/%5Bid%5D.dart", "/routes/pair/%5Ba%5D/%5Bb%5D.dart", "/routes/twice.dart"} {
			if !routes[r] {
				t.Errorf("%v: the route %s has no finding: %v", flags, r, routes)
			}
		}
		if numberRoute := routes["/routes/number/%5Bn%5D.dart"]; numberRoute != (flags != nil) {
			t.Errorf("%v: routes/number/[n].dart (int.parse of a path argument): finding = %v, want %v", flags, numberRoute, flags != nil)
		}
		if twice != 1 {
			t.Errorf("%v: routes/twice.dart (two parameters of the context type) has %d findings, want 1", flags, twice)
		}
		// the statement of routes/search.dart is built from the query; routes/users/[id].dart binds a parameter and has a number
		// (under -numeric-taint the number is a finding too, as for the functions of lib/cases.dart)
		if !sqlRoutes["/routes/search.dart"] || (flags == nil && len(sqlRoutes) != 1) {
			t.Errorf("%v: sql_injection in the routes = %v, want /routes/search.dart (and, by default, only it)", flags, sqlRoutes)
		}
	}
}
