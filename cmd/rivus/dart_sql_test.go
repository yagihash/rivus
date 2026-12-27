package main

import (
	"regexp"
	"strings"
	"testing"
)

// The SQL drivers of Dart (testdata/dart/cases/dartsql: sqlite3, postgres, mysql1, mysql_client and drift): the text of a statement is a
// sql_injection sink, the bound parameters, a constant and a number (the default numeric stop) are not. A function whose name ends in Q has
// a finding, one that does not has none. The sinks are the built-in rows of dart-sql.yaml and the source is stdin: the fixture has
// no rules of its own.
func TestDartSQLDrivers(t *testing.T) {
	t.Parallel()
	fx := dartFixture(t, "dartsql")
	re := regexp.MustCompile(`(?m)^(?:Future<void>|void) (\w+)\(`)
	want := map[string]bool{}
	for _, m := range re.FindAllStringSubmatch(fx.read(t, "cases.dart"), -1) {
		want[m[1]] = strings.HasSuffix(m[1], "Q")
	}
	if len(want) < 40 {
		t.Fatalf("read %d functions of the fixture: %v", len(want), want)
	}
	for _, flags := range [][]string{nil, {"-numeric-taint"}} {
		rep := fx.analyze(t, flags)
		got := map[string]bool{}
		for _, f := range rep.Findings {
			if f.Category == "sql_injection" {
				got[f.Sink.Func[strings.LastIndex(f.Sink.Func, "#")+1:]] = true
			}
		}
		for name, q := range want {
			// a number is stopped by default and is a finding under -numeric-taint
			if flags != nil && strings.HasSuffix(name, "Number") {
				q = true
			}
			if got[name] != q {
				t.Errorf("%v: %s: finding = %v, want %v", flags, name, got[name], q)
			}
		}
	}
}
