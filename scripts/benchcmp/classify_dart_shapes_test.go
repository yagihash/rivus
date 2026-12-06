package main

import (
	"fmt"
	"testing"
)

// The shapes of the uncertainties that the Dart rows of match_caveat really have (rivus-bench 0b5b654, rivus acc91447): rivus says that it could not
// confirm a call, and the call is not one of the harness. They are counted; only the harness is not. Dart has no Source, so the function of a row
// is the only link between the row and an uncertainty.
func TestDartUncertaintyShapes(t *testing.T) {
	hit := finding(7, 13, 8, 6)
	const fix = "file:///work/fixtures/dart/binaryexpression--plus/fixture.dart"
	at := func(fn, sym, file string) string {
		return fmt.Sprintf(`{"func":%q,"symbol":%q,"position":{"file":%q,"line":24,"column":20}}`, fn, sym, file)
	}
	for _, tc := range []struct {
		name string
		find []string
		unc  string
		want Class
	}{
		// counted: the library and the types of the fixture that rivus does not resolve
		{"num.toInt (dynamic_dispatch)", nil, at(fix+"#flow_plain", "dart:core#num.toInt", "fixture.dart"), UncertainMiss},
		{"EnumName.name", nil, at(fix+"#flow_plain", "dart:core#EnumName.name", "fixture.dart"), UncertainMiss},
		{"method of a class of the fixture", nil, at(fix+"#flow_plain", fix+"#Box.v", "fixture.dart"), UncertainMiss},
		{"constructor of a class of the fixture", nil, at(fix+"#flow_plain", fix+"#AB.new", "fixture.dart"), UncertainMiss},
		{"operator method of a class of the fixture", nil, at(fix+"#flow_plain", fix+"#Box.+", "fixture.dart"), UncertainMiss},
		{"no symbol (unsupported_construct)", nil, at(fix+"#flow_plain", "", "fixture.dart"), UncertainMiss},
		{"num.toInt, missed", nil, at(fix+"#flow_plain", "dart:core#num.toInt", "fixture.dart"), UncertainMiss},
		{"in a closure of the function", nil, at(fix+"#flow_plain.<closure>", "dart:core#num.toInt", "fixture.dart"), UncertainMiss},
		// a found row reads the uncertainties of its finding only, not these
		{"counted shape, but the row is found", []string{hit}, at(fix+"#flow_plain", "dart:core#num.toInt", "fixture.dart"), Match},
		// counted for the function that it is in, not for another one
		{"in another function", nil, at(fix+"#flow_other", "dart:core#num.toInt", "fixture.dart"), SilentMiss},
		// not counted: no function, or the harness
		{"whole run (depth_limit)", []string{hit}, at("", "", ""), Match},
		{"rt call: t", []string{hit}, at(fix+"#flow_plain", "package:rivus_bench_rt/rt.dart#t", "fixture.dart"), Match},
		{"rt call: _Frame.inFixture", []string{hit}, at(fix+"#flow_plain", "package:rivus_bench_rt/rt.dart#_Frame.inFixture", "fixture.dart"), Match},
		{"in the body of rt (same function name)", []string{hit}, at("package:rivus_bench_rt/rt.dart#flow_plain", "dart:core#StackTrace.toString", "/work/harness/rt/dart/lib/rt.dart"), Match},
	} {
		rows := ClassifyAll("dart", []Truth{row("flow_plain", true, false, 7, 7, 8, 2)}, result(t, nil, tc.find, []string{tc.unc}))
		if rows[0].Class != tc.want {
			t.Errorf("%s: class %s, want %s", tc.name, rows[0].Class, tc.want)
		}
	}
}
