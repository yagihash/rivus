package main

import (
	"fmt"
	"strings"
	"testing"
)

// uncAt is an uncertainty of the function fn at a line of fixture.go.
func uncAt(fn string, line int) string {
	return fmt.Sprintf(`{"func":%q,"position":{"file":"fixture.go","line":%d,"column":3}}`, fn, line)
}

// A row with a path counts the uncertainties on the lines that the path names (the call of a hop, the source, the sink); an uncertainty elsewhere, in a
// function of the path too, is not counted. A row without a path keeps the functions that the function of the row calls.
func TestUncertainOnPath(t *testing.T) {
	src := writeFixture(t)
	helperHop := Hop{Name: "helper", Decl: Pos{"fixture.go", 11, 6}, Site: Pos{"fixture.go", 15, 2}}
	for _, tc := range []struct {
		name   string
		onPath bool
		hops   []Hop
		unc    string
		class  Class
	}{
		{"off the path: a function that the row only calls", true, nil, uncAt("x.helper", 11), SilentMiss},
		{"the same row without a path keeps the old rule", false, nil, uncAt("x.helper", 11), UncertainMiss},
		{"in a function of the path, on a line that the path does not name", true, []Hop{helperHop}, uncAt("x.helper", 11), SilentMiss},
		{"in the function of the row, on a line that the path does not name", true, []Hop{helperHop}, uncAt("x.flow_call", 14+1000), SilentMiss},
		{"at the site of a hop", true, []Hop{helperHop}, uncAt("x.flow_call", 15), UncertainMiss},
		{"at the source", true, []Hop{helperHop}, uncAt("x.flow_call", 14), UncertainMiss},
		{"at the sink", true, []Hop{helperHop}, uncAt("x.flow_call", 16), UncertainMiss},
		{"another function of the fixture", true, []Hop{helperHop}, uncAt("x.flow_plain", 7), SilentMiss},
		{"a hop with no callee (a capture) has its site", true, []Hop{{Site: Pos{"fixture.go", 15, 2}}}, uncAt("x.flow_call", 15), UncertainMiss},
	} {
		r := row("flow_call", true, false, 14, 7, 16, 2)
		r.OnPath, r.Hops = tc.onPath, tc.hops
		if got := ClassifyAll("go", []Truth{r}, result(t, src, nil, []string{tc.unc}))[0]; got.Class != tc.class {
			t.Errorf("%s: %s, want %s", tc.name, got.Class, tc.class)
		}
	}
}

// Without a Source (Dart, Rust) the places are compared the same way.
func TestUncertainOnPathNoSource(t *testing.T) {
	hop := Hop{Name: "helper", Decl: Pos{"fixture.go", 11, 6}, Site: Pos{"fixture.go", 15, 2}}
	for _, tc := range []struct {
		name string
		unc  string
		want Class
	}{
		{"at a hop's site", uncAt("x.flow_call", 15), UncertainMiss},
		{"in the callee, off the lines", uncAt("x.helper", 11), SilentMiss},
	} {
		r := row("flow_call", true, false, 14, 7, 16, 2)
		r.OnPath, r.Hops = true, []Hop{hop}
		if got := ClassifyAll("dart", []Truth{r}, result(t, nil, nil, []string{tc.unc}))[0]; got.Class != tc.want {
			t.Errorf("%s: %s, want %s", tc.name, got.Class, tc.want)
		}
	}
}

func TestParseTruthHops(t *testing.T) {
	line := `{"fixture":"p","func":"f","id":"a","flow":true,"source":"e.go:1:2","sink":"e.go:3:4","type":"string","hops":[{"callee":"svc/s.go:41:17 saver.Handle","edge":"dispatch","site":"e.go:47:9"},{"edge":"capture","site":"e.go:5:5"}]}` + "\n"
	rows, err := ParseTruth(strings.NewReader(line))
	if err != nil {
		t.Fatal(err)
	}
	want := []Hop{{Name: "saver.Handle", Decl: Pos{"svc/s.go", 41, 17}, Site: Pos{"e.go", 47, 9}}, {Site: Pos{"e.go", 5, 5}}}
	if len(rows[0].Hops) != 2 || rows[0].Hops[0] != want[0] || rows[0].Hops[1] != want[1] {
		t.Errorf("hops = %+v, want %+v", rows[0].Hops, want)
	}
}

// An uncertain_miss row with a path names the uncertainties that made it so (kind, place, role) in its uncertainty_kinds column.
func TestUncertainMissNamesItsUncertainties(t *testing.T) {
	src := writeFixture(t)
	r := row("flow_call", true, false, 14, 7, 16, 2)
	r.OnPath, r.Hops = true, []Hop{{Name: "helper", Decl: Pos{"fixture.go", 11, 6}, Site: Pos{"fixture.go", 15, 2}}}
	got := ClassifyAll("go", []Truth{r}, result(t, src, nil, []string{uncAt("x.flow_call", 15), uncAt("x.flow_call", 99)}))[0]
	if got.Class != UncertainMiss || len(got.Kinds) != 1 || !strings.HasSuffix(got.Kinds[0], ":15:3/hop1") || !strings.Contains(got.Kinds[0], "@") {
		t.Fatalf("class %s kinds %v", got.Class, got.Kinds)
	}
}

// uncKindAt is an uncertainty of a kind at a line of fixture.go.
func uncKindAt(kind string, line int) string {
	return fmt.Sprintf(`{"kind":%q,"func":"x.flow_call","position":{"file":"fixture.go","line":%d,"column":3}}`, kind, line)
}

// The whole of the column: the kind, the place and the role. A line that the path names twice (the sink and the call of a hop) gives one entry per role.
func TestUncertainMissKindsInFull(t *testing.T) {
	src := writeFixture(t)
	hop := Hop{Name: "helper", Decl: Pos{"fixture.go", 11, 6}, Site: Pos{"fixture.go", 15, 2}}
	sameLine := Hop{Name: "helper", Decl: Pos{"fixture.go", 11, 6}, Site: Pos{"fixture.go", 16, 2}}
	for _, tc := range []struct {
		name string
		hops []Hop
		uncs []string
		want []string
	}{
		{"a hop", []Hop{hop}, []string{uncKindAt("unresolved_call", 15)}, []string{"unresolved_call@fixture.go:15:3/hop1"}},
		{"the source", []Hop{hop}, []string{uncKindAt("numeric_stop", 14)}, []string{"numeric_stop@fixture.go:14:3/source"}},
		{"the sink and a hop on the same line", []Hop{sameLine}, []string{uncKindAt("unresolved_call", 16)},
			[]string{"unresolved_call@fixture.go:16:3/hop1", "unresolved_call@fixture.go:16:3/sink"}},
		{"sorted, each once", []Hop{hop}, []string{uncKindAt("b_kind", 15), uncKindAt("a_kind", 15), uncKindAt("a_kind", 15)},
			[]string{"a_kind@fixture.go:15:3/hop1", "b_kind@fixture.go:15:3/hop1"}},
	} {
		r := row("flow_call", true, false, 14, 7, 16, 2)
		r.OnPath, r.Hops = true, tc.hops
		got := ClassifyAll("go", []Truth{r}, result(t, src, nil, tc.uncs))[0]
		if got.Class != UncertainMiss || strings.Join(got.Kinds, "|") != strings.Join(tc.want, "|") {
			t.Errorf("%s: class %s kinds %v, want %v", tc.name, got.Class, got.Kinds, tc.want)
		}
	}
}

// A numeric_stop in the function of a row with a path counts wherever it stands (a context that has no call has no hop at the line of the stop); another
// kind does not, and neither does a numeric_stop in another function.
func TestNumericStopInTheFunctionOfAPathRow(t *testing.T) {
	hop := Hop{Site: Pos{"fixture.rs", 15, 2}}
	rustUnc := func(kind, fn string, line int) string {
		return fmt.Sprintf(`{"kind":%q,"func":%q,"position":{"file":"fixture.rs","line":%d,"column":3}}`, kind, fn, line)
	}
	for _, tc := range []struct {
		name string
		unc  string
		want Class
		kind string
	}{
		{"numeric_stop in the function of the row", rustUnc("numeric_stop", "c::fixture::flow_elem", 20), UncertainMiss, "numeric_stop@fixture.rs:20:3/func"},
		{"another kind in the function of the row", rustUnc("unresolved_call", "c::fixture::flow_elem", 20), SilentMiss, ""},
		{"numeric_stop in another function", rustUnc("numeric_stop", "c::fixture::flow_field", 20), SilentMiss, ""},
		{"numeric_stop in a function that ends with the name", rustUnc("numeric_stop", "c::fixture::not_flow_elem", 20), SilentMiss, ""},
		{"numeric_stop at the site of a hop", rustUnc("numeric_stop", "c::fixture::flow_field", 15), UncertainMiss, "numeric_stop@fixture.rs:15:3/hop1"},
	} {
		r := row("flow_elem", true, false, 14, 7, 16, 2)
		r.OnPath, r.Hops = true, []Hop{hop}
		got := ClassifyAll("rust", []Truth{r}, result(t, nil, nil, []string{tc.unc}))[0]
		if got.Class != tc.want || (tc.kind != "" && strings.Join(got.Kinds, "|") != tc.kind) {
			t.Errorf("%s: class %s kinds %v, want %s %q", tc.name, got.Class, got.Kinds, tc.want, tc.kind)
		}
	}
}
