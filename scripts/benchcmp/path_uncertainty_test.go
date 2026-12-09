package main

import (
	"strings"
	"testing"
)

// A row with a path counts the uncertainties of the functions of the path only; a row without one keeps the functions that the function of the row calls.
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
		{"off the path: a function that the row only calls", true, nil, unc("x.helper", "fixture.go"), SilentMiss},
		{"the same row without a path keeps the old rule", false, nil, unc("x.helper", "fixture.go"), UncertainMiss},
		{"on the path: a hop's callee", true, []Hop{helperHop}, unc("x.helper", "fixture.go"), UncertainMiss},
		{"on the path: the function of the row", true, nil, unc("x.flow_call", "fixture.go"), UncertainMiss},
		{"off the path: another function of the fixture", true, []Hop{helperHop}, unc("x.flow_plain", "fixture.go"), SilentMiss},
		{"a hop with no callee (a capture) adds nothing", true, []Hop{{Site: Pos{"fixture.go", 15, 2}}}, unc("x.helper", "fixture.go"), SilentMiss},
	} {
		r := row("flow_call", true, false, 14, 7, 16, 2)
		r.OnPath, r.Hops = tc.onPath, tc.hops
		if got := ClassifyAll("go", []Truth{r}, result(t, src, nil, []string{tc.unc}))[0]; got.Class != tc.class {
			t.Errorf("%s: %s, want %s", tc.name, got.Class, tc.class)
		}
	}
}

// Without a Source (Dart, Rust) the names of the hops stand for the functions of the path.
func TestUncertainOnPathNoSource(t *testing.T) {
	hop := Hop{Name: "helper", Decl: Pos{"fixture.go", 11, 6}, Site: Pos{"fixture.go", 15, 2}}
	for _, tc := range []struct {
		name string
		hops []Hop
		unc  string
		want Class
	}{
		{"a hop's callee", []Hop{hop}, unc("x.helper", "fixture.go"), UncertainMiss},
		{"not on the path", nil, unc("x.helper", "fixture.go"), SilentMiss},
	} {
		r := row("flow_call", true, false, 14, 7, 16, 2)
		r.OnPath, r.Hops = true, tc.hops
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
