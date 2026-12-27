package main

import (
	"context"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestMaxLeavesOutTheLargerSizes(t *testing.T) {
	c, err := loadConfig(writeConfig(t, `{"defaults":{"steps":4,"param":"n","gen":"rivus-bench"},
	 "shapes":[{"name":"a","gen_shapes":"wrapdep","base":3,"max":6},{"name":"b","gen_shapes":"wrapdep","base":4,"max":4,"findings":1}]}`))
	if err != nil {
		t.Fatal(err)
	}
	if got := c.Shapes[0].sizes(); !slices.Equal(got, []int{3, 6}) {
		t.Errorf("sizes %v", got)
	}
	if got := c.Shapes[1].sizes(); !slices.Equal(got, []int{4}) {
		t.Errorf("sizes %v", got)
	}
	for name, shape := range map[string]string{
		"below base":       `{"name":"a","gen_shapes":"wrapdep","base":4,"max":3}`,
		"gate of one size": `{"name":"a","gen_shapes":"wrapdep","base":4,"max":4,"gate":["adds_total"],"max_ratio":2}`,
		"rust":             `{"name":"a","gen_shapes":"wrapdep","base":4,"lang":"rust"}`,
	} {
		if _, err := loadConfig(writeConfig(t, `{"defaults":{"steps":4,"param":"n","gen":"rivus-bench"},"shapes":[`+shape+`]}`)); err == nil {
			t.Errorf("%s: no error", name)
		}
	}
}

// measureWithStubs measures the shape at size 3 with stubs in place of the generator, dart and rivus. rivus writes out, and the log has where
// each of dart and rivus ran, with what PUB_CACHE and which arguments.
func measureWithStubs(t *testing.T, s *Shape, out string) (string, error) {
	t.Helper()
	bin := t.TempDir()
	log := filepath.Join(bin, "log")
	gen := `#!/bin/sh
while [ "$1" != "-out" ]; do shift; done
mkdir -p "$2/app" && echo 'module scalebench' >"$2/go.mod" && echo x >"$2/app/bench.dart"
`
	record := `echo "$(basename "$0") in $(pwd) cache=$PUB_CACHE args=$*" >>` + log + "\n"
	for name, body := range map[string]string{
		"harness": gen,
		"dart":    "#!/bin/sh\n" + record,
		"rivus":   "#!/bin/sh\n" + record + "cat <<'END'\n" + out + "\nEND\n",
	} {
		if err := os.WriteFile(filepath.Join(bin, name), []byte(body), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
	_, err := measure(context.Background(), &tools{harness: filepath.Join(bin, "harness"), benchDir: bin}, filepath.Join(bin, "rivus"), t.TempDir(), s, 3)
	b, _ := os.ReadFile(log)
	return string(b), err
}

func fakeWrapdep(t *testing.T, lang, out string, findings int) (string, error) {
	t.Helper()
	return measureWithStubs(t, &Shape{Name: "w", Gen: genBench, Lang: lang, GenShapes: "wrapdep", Param: "n", Base: 3, Steps: 2, Record: []string{"passes"}, Findings: &findings}, out)
}

const wrapdepOK = `{"stats":{"passes":2},"summary":{"findings":1,"dependency_sites":{"dependency_functions":3}},"uncertainties":[{"kind":"unmodeled_library_call","symbol":"dart:io#exit"},{"kind":"func_value_into_dependency","symbol":"package:wraplib/src/l0000.dart#wrap3"}]}`

func TestWrapdepDartRunsInAppWithItsPubCache(t *testing.T) {
	log, err := fakeWrapdep(t, "dart", wrapdepOK, 1)
	if err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.TrimSpace(log), "\n")
	if len(lines) != 2 {
		t.Fatalf("want pub get and one run of rivus (no index or graph):\n%s", log)
	}
	for i, want := range []string{"args=--suppress-analytics pub get --offline --enforce-lockfile", "args=analyze"} {
		if !strings.Contains(lines[i], "/app cache=/") || !strings.Contains(lines[i], "/pub-cache args=") || !strings.Contains(lines[i], want) {
			t.Errorf("line %d: %s", i, lines[i])
		}
	}
	if strings.Contains(log, "-no-deps") {
		t.Errorf("the dependency is not read:\n%s", log)
	}
}

func TestWrapdepGoReadsTheDependency(t *testing.T) {
	log, err := fakeWrapdep(t, "go", wrapdepOK, 1)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(log, "args=analyze") || strings.Contains(log, "-no-deps") {
		t.Errorf("rivus: %s", log)
	}
}

func TestWrapdepFailsOnAGuessOrAnotherNumberOfFindings(t *testing.T) {
	for name, c := range map[string]struct{ out, want string }{
		"dependency a library": {`{"stats":{"passes":2},"summary":{"findings":1},"uncertainties":[{"kind":"unmodeled_library_call","symbol":"example.invalid/wraplib.Wrap3"}]}`, "was not read"},
		"source missing":       {`{"stats":{"passes":2},"summary":{"findings":1},"uncertainties":[{"kind":"missing_source","symbol":"u0000.dart"}]}`, "was not read"},
		"flow lost":            {`{"stats":{"passes":2},"summary":{"findings":0},"uncertainties":[]}`, "0 findings, want 1"},
	} {
		t.Run(name, func(t *testing.T) {
			if _, err := fakeWrapdep(t, "go", c.out, 1); err == nil || !strings.Contains(err.Error(), c.want) {
				t.Errorf("error %v, want %q", err, c.want)
			}
		})
	}
}
