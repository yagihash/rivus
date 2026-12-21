package extractstats

import (
	"errors"
	"fmt"
	"strings"
	"testing"
)

func TestParseReadsTheLastLineAndNamesTheLargestPackages(t *testing.T) {
	var pkgs []string
	for i := range TopPackages + 2 {
		pkgs = append(pkgs, fmt.Sprintf(`{"package":"p%02d","dep":true,"files":1,"functions":2,"ir_bytes":%d}`, i, 100+i))
	}
	stderr := "Compiling\n" + Prefix + `{"stage_ms":{"old":1},"packages":[]}` + "\n" +
		Prefix + `{"stage_ms":{"resolve":5,"lower":7},"packages":[` + strings.Join(pkgs, ",") + "]}\nmore\n"
	l, err := Parse("dart", []byte(stderr))
	if err != nil {
		t.Fatal(err)
	}
	if l.Language != "dart" || l.Packages != 22 || l.Files != 22 || l.Functions != 44 || len(l.TopPackages) != TopPackages {
		t.Fatalf("%+v", l)
	}
	if l.TopPackages[0].Package != "p21" || l.TopPackages[TopPackages-1].Package != "p02" {
		t.Errorf("not the largest by the bytes of IR: %+v", l.TopPackages)
	}
	if got := l.Lines(); got[0] != "dart: lower 7 ms, resolve 5 ms; 22 packages, 22 files, 44 functions" ||
		got[1] != "  p21: 1 files, 2 functions, 121 bytes of IR (dependency)" {
		t.Errorf("%q", got[:2])
	}
}

func TestParseAtTheBoundary(t *testing.T) {
	if _, err := Parse("rust", []byte("warning: x\n  "+Prefix+"{}\n")); !errors.Is(err, ErrNoLine) {
		t.Errorf("a line that does not start with the prefix: %v", err)
	}
	for _, body := range []string{
		`not json`,
		`{"stage_ms":{"a":-1}}`,
		`{"packages":[{"package":"a","files":-1}]}`,
		`{"something":1}`,
	} {
		if _, err := Parse("rust", []byte(Prefix+body)); err == nil || errors.Is(err, ErrNoLine) {
			t.Errorf("%s: %v", body, err)
		}
	}
	l, err := Parse("rust", []byte(Prefix+`{"stage_ms":{"a\u001b":1},"packages":[{"package":"c\u001b[2J\u202e","files":1,"functions":1}]}`))
	if err != nil {
		t.Fatal(err)
	}
	if l.TopPackages[0].Package != "c[2J" || l.StageMilli["a"] != 1 {
		t.Errorf("control characters are not removed: %+v", l)
	}
}

func TestWithoutKeepsTheOtherLines(t *testing.T) {
	got := Without([]byte("a\n" + Prefix + "{}\nb"))
	if string(got) != "a\nb" {
		t.Errorf("%q", got)
	}
}
