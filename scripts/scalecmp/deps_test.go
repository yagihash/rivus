package main

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const placedShapes = `{"defaults":{"steps":2,"param":"n","gen":"rivus-bench"},
 "shapes":[{"name":"f","gen_shapes":"funnel","base":3,"fixed":{"place":"dep"}}]}`

// A placed shape is read with its module cache: no -no-deps, and the environment names the cache of the input.
func TestPlacedShapeRunsWithItsModuleCache(t *testing.T) {
	const ok = `{"stats":{"passes":2},"summary":{"findings":0,"dependency_sites":{"dependency_functions":7}},"uncertainties":[{"kind":"unmodeled_library_call","symbol":"encoding/json.NewEncoder"}]}`
	for name, c := range map[string]struct{ out, want string }{
		"read":               {ok, ""},
		"no dependency":      {`{"stats":{"passes":2},"summary":{"findings":0}}`, "dependency_functions is 0"},
		"a guessed function": {`{"stats":{"passes":2},"summary":{"dependency_sites":{"dependency_functions":7}},"uncertainties":[{"kind":"unmodeled_library_call","symbol":"example.invalid/funnellib.Run"}]}`, "was not read"},
		"source missing":     {`{"stats":{"passes":2},"summary":{"dependency_sites":{"dependency_functions":7}},"uncertainties":[{"kind":"missing_source","symbol":"l0000.go"}]}`, "was not read"},
	} {
		t.Run(name, func(t *testing.T) {
			bin := t.TempDir()
			log := filepath.Join(bin, "log")
			for file, body := range map[string]string{
				"harness": "#!/bin/sh\nwhile [ \"$1\" != \"-out\" ]; do shift; done\necho 'module scalebench' >\"$2/go.mod\"\n",
				"rivus":   "#!/bin/sh\necho \"$(pwd)|$GOMODCACHE|$GOPROXY|$*\" >>" + log + "\ncat <<'END'\n" + c.out + "\nEND\n",
			} {
				if err := os.WriteFile(filepath.Join(bin, file), []byte(body), 0o755); err != nil {
					t.Fatal(err)
				}
			}
			cfg, err := loadConfig(writeConfig(t, placedShapes))
			if err != nil {
				t.Fatal(err)
			}
			s := &cfg.Shapes[0]
			_, err = measure(context.Background(), &tools{harness: filepath.Join(bin, "harness"), benchDir: bin}, filepath.Join(bin, "rivus"), t.TempDir(), s, 3)
			if c.want == "" && err != nil || c.want != "" && (err == nil || !strings.Contains(err.Error(), c.want)) {
				t.Fatalf("error %v, want %q", err, c.want)
			}
			b, _ := os.ReadFile(log)
			f := strings.Split(strings.TrimSpace(string(b)), "|")
			if len(f) != 4 || !filepath.IsAbs(f[1]) || filepath.Base(f[1]) != "modcache" || filepath.Base(filepath.Dir(f[1])) != filepath.Base(f[0]) || f[2] != "off" {
				t.Errorf("rivus ran with %q", b)
			}
			if strings.Contains(f[len(f)-1], "-no-deps") || !strings.HasPrefix(f[len(f)-1], "analyze ") {
				t.Errorf("arguments %q", f[len(f)-1])
			}
		})
	}
}

// A placed Dart shape is made ready and read like wrapdep: in app/ with its pub cache and without -no-deps.
func TestPlacedDartShapeRunsWithItsPubCache(t *testing.T) {
	const own = `{"kind":"unmodeled_library_call","symbol":"package:scalebench/app.dart#SAppDriver.new"},{"kind":"unmodeled_library_call","symbol":"dart:core#StringBuffer.new"}`
	const read = `{"stats":{"passes":2},"summary":{"findings":0,"dependency_sites":{"dependency_functions":7}},"uncertainties":[` + own
	for name, c := range map[string]struct{ out, want string }{
		"read":               {read + `]}`, ""},
		"no dependency":      {`{"stats":{"passes":2},"summary":{"findings":0},"uncertainties":[]}`, "dependency_functions is 0"},
		"a guessed function": {read + `,{"kind":"unmodeled_library_call","symbol":"package:funnellib/funnellib.dart#run"}]}`, "was not read"},
	} {
		t.Run(name, func(t *testing.T) {
			s := &Shape{Name: "f", Gen: genBench, Lang: "dart", GenShapes: "funnel", Param: "n", Base: 3, Steps: 2, Record: []string{"passes"},
				Fixed: map[string]flagValue{placeFlag: placeDep}}
			log, err := measureWithStubs(t, s, c.out)
			if c.want == "" && err != nil || c.want != "" && (err == nil || !strings.Contains(err.Error(), c.want)) {
				t.Fatalf("error %v, want %q", err, c.want)
			}
			lines := strings.Split(strings.TrimSpace(log), "\n")
			if len(lines) != 2 || !strings.Contains(lines[0], "args=--suppress-analytics pub get --offline --enforce-lockfile") || !strings.Contains(lines[1], "args=analyze") {
				t.Fatalf("want pub get and one run of rivus (no index or graph):\n%s", log)
			}
			for _, l := range lines {
				if !strings.Contains(l, "/app cache=/") || !strings.Contains(l, "/pub-cache args=") || strings.Contains(l, "-no-deps") {
					t.Errorf("ran %s", l)
				}
			}
		})
	}
}

// -place dep is refused where nothing reads the dependency: it would be measured with -no-deps.
func TestPlaceDepIsForGoAndDartOfRivusBenchOnly(t *testing.T) {
	for _, shape := range []string{
		`{"name":"a","gen_shapes":"funnel","lang":"rust","base":3,"fixed":{"place":"dep"}}`,
		`{"name":"a","gen_shapes":"funnel","gen":"goscalegen","base":3,"fixed":{"place":"dep"}}`,
	} {
		if _, err := loadConfig(writeConfig(t, `{"defaults":{"steps":2,"param":"n","gen":"rivus-bench"},"shapes":[`+shape+`]}`)); err == nil {
			t.Errorf("%s: no error", shape)
		}
	}
}
