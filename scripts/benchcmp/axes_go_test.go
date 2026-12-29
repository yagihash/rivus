package main

import (
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"
)

// A fixture of an axis of mod_cache runs alone with the module cache of the bench and the rules of its own module; another fixture is measured as before.
func TestAxesGoModCache(t *testing.T) {
	bench := t.TempDir()
	row := func(fixture, axis string) string {
		return `{"fixture":"` + fixture + `","id":"int--flow","flow":true,"func":"f","source":"fixture.go:1:1","sink":"fixture.go:2:1","type":"int","axis":"` + axis + `","variant":"v","pair":"p"}` + "\n"
	}
	writeFiles(t, bench, map[string]string{
		"axes/go/_meta.json":                              `{"mod_cache":{"dir":"harness/rt/go-modcache","modules":[{"module":"example.invalid/a","version":"v1.0.0","axes":["options"]},{"module":"example.invalid/b","version":"v1.0.0","axes":["dep"]}]}}`,
		"harness/rt/go-modcache/x/y.go":                   "",
		"axes/go/fixtures/ctx--local/fixture.go":          "package main\n",
		"axes/go/truth/ctx--local.flow.jsonl":             row("ctx--local", "ctx"),
		"axes/go/fixtures/options--func-const/go.mod":     "module optionsapp\n",
		"axes/go/fixtures/options--func-const/fixture.go": "package main\n",
		"axes/go/truth/options--func-const.flow.jsonl":    row("options--func-const", "options"),
		"axes/go/fixtures/dep--call/go.mod":               "module depapp\n",
		"axes/go/fixtures/dep--call/fixture.go":           "package main\n",
		"axes/go/truth/dep--call.flow.jsonl":              row("dep--call", "dep"),
	})
	t.Setenv("GOMODCACHE", "/the/user/cache")
	tmp := t.TempDir()
	log := filepath.Join(tmp, "log")
	rivus := filepath.Join(tmp, "rivus")
	// a line per run: the cache, the source rule and the arguments
	writeScript(t, rivus, `rules=; prev=
for a in "$@"; do [ "$prev" = -rules ] && [ -z "$rules" ] && rules=$a; prev=$a; done
echo "$GOMODCACHE $(grep -m1 'function:' "$rules" | awk '{print $3}') $*" >>`+log+`
echo '{"findings":[],"summary":{},"stats":{}}'`)
	l, ok, err := axesLang(registry["go"], bench, tmp)
	if err != nil || !ok {
		t.Fatalf("axesLang: ok=%v err=%v", ok, err)
	}
	// the planning pass of the batches notes the fixture of the base module only
	units.mu.Lock()
	units.planning, units.planned, units.seen = true, nil, map[string]bool{}
	units.mu.Unlock()
	_, err = runAxesLang(l, rivus, bench, tmp, 1)
	units.mu.Lock()
	planned := units.planned
	units.planning, units.planned, units.seen = false, nil, nil
	units.mu.Unlock()
	if err != nil {
		t.Fatal(err)
	}
	if len(planned) != 1 || !strings.HasSuffix(strings.Join(planned[0].Args, " "), "ctx--local") {
		t.Errorf("planned for a batch: %v, want ctx--local only", planned)
	}
	if _, err := os.Stat(log); err == nil {
		t.Error("the planning pass ran rivus")
	}
	if _, err := runAxesLang(l, rivus, bench, tmp, 1); err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(log)
	if err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.TrimSpace(string(b)), "\n")
	sort.Strings(lines) // the fixtures run at the same time: the order of the runs is not fixed
	if len(lines) != 3 {
		t.Fatalf("runs:\n%s", b)
	}
	want := []string{
		"/the/user/cache " + modulePath + "/axes/go/fixtures/ctx--local.source ",
		filepath.Join(bench, "harness/rt/go-modcache") + " optionsapp.source ",
		filepath.Join(bench, "harness/rt/go-modcache") + " depapp.source ",
	}
	sort.Strings(want)
	for i, want := range want {
		if !strings.HasPrefix(lines[i], want) {
			t.Errorf("run %d: %q, want the prefix %q", i, lines[i], want)
		}
	}
}

// A mod_cache that would leave a fixture to the cache of the user is refused.
func TestReadModCacheRefused(t *testing.T) {
	for name, meta := range map[string]string{
		"no module":           `{"mod_cache":{"dir":"cache","modules":[]}}`,
		"module without axes": `{"mod_cache":{"dir":"cache","modules":[{"axes":["dep"]},{"module":"example.invalid/b"}]}}`,
		"axes beside the dir": `{"mod_cache":{"dir":"cache","axes":["options"]}}`,
		"dir outside":         `{"mod_cache":{"dir":"../cache","modules":[{"axes":["dep"]}]}}`,
	} {
		bench := t.TempDir()
		writeFiles(t, bench, map[string]string{"axes/go/_meta.json": meta, "cache/x": ""})
		if _, err := readModCache(bench); err == nil {
			t.Errorf("%s: accepted", name)
		}
	}
}
