package main

import (
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/yagihash/rivus/internal/taint"
)

// What the closures of a Dart dependency drop is said on the call of the project that gives such a value
// (testdata/dart/closuredrop).
func TestDartDroppedCapture(t *testing.T) {
	t.Parallel()
	read := func(name string) string {
		b, err := os.ReadFile(filepath.Join("..", "..", "testdata", "dart", "closuredrop", name))
		if err != nil {
			t.Fatal(err)
		}
		return string(b)
	}
	app := read("app.dart")
	rep := dartHostedDep(t, app, read("dep.dart"))
	found := sinkFuncs(rep)
	cases := regexp.MustCompile(`(?m)^void (\w+[FNC])\(\)`).FindAllStringSubmatch(app, -1)
	if len(cases) < 10 {
		t.Fatalf("only %d cases read from app.dart", len(cases))
	}
	for _, m := range cases {
		name := m[1]
		if want := strings.HasSuffix(name, "F"); found[name] != want {
			t.Errorf("%s: finding = %v, want %v", name, found[name], want)
		}
		if strings.HasSuffix(name, "F") {
			continue
		}
		noted := slices.ContainsFunc(rep.Uncertainties, func(u *taint.Uncertainty) bool {
			return strings.HasSuffix(u.Func, "#"+name) && strings.HasPrefix(u.Detail, "capture_unbound: what is passed")
		})
		if want := strings.HasSuffix(name, "N"); noted != want {
			t.Errorf("%s: capture_unbound note = %v, want %v", name, noted, want)
		}
	}
}
