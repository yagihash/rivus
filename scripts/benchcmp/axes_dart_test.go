package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// hostdepBench writes a bench with one Dart axes fixture, with a fake `dart` that records what `pub get` got. meta is axes/dart/_meta.json.
func hostdepBench(t *testing.T, meta string, ownPubspec bool) (bench, pubGot string) {
	t.Helper()
	bench = t.TempDir()
	const rt = "  path: ../../harness/rt/dart\n"
	files := map[string]string{
		"fixtures/dart/pubspec.yaml":                      "name: base\n" + rt,
		"harness/rt/dart-pubcache/hosted/x/y.dart":        "",
		"axes/dart/_meta.json":                            meta,
		"axes/dart/fixtures/hostdep--direct/fixture.dart": "",
		"axes/dart/truth/hostdep--direct.flow.jsonl":      `{"fixture":"hostdep--direct","id":"int--flow","flow":true,"func":"f","source":"fixture.dart:1:1","sink":"fixture.dart:2:1","type":"int","axis":"hostdep","variant":"direct","pair":"p"}` + "\n",
	}
	if ownPubspec {
		files["axes/dart/pubspec.yaml"] = "name: own\n" + rt
	}
	writeFiles(t, bench, files)
	pubGot = filepath.Join(t.TempDir(), "pub")
	dart := filepath.Join(t.TempDir(), "dart")
	writeScript(t, dart, "{ echo \"PUB_CACHE=$PUB_CACHE\"; head -1 pubspec.yaml; } > "+pubGot)
	t.Setenv("RIVUS_DART", dart)
	t.Setenv("PUB_CACHE", "/the/user/cache")
	return bench, pubGot
}

func writeScript(t *testing.T, path, body string) {
	t.Helper()
	if err := os.WriteFile(path, []byte("#!/bin/sh\n"+body+"\n"), 0o755); err != nil {
		t.Fatal(err)
	}
}

// measureHostdep runs the Dart axes of the bench with a rivus that records its PUB_CACHE and prints out.
func measureHostdep(t *testing.T, bench, out string) (rivusGot string, err error) {
	t.Helper()
	tmp := t.TempDir()
	got := filepath.Join(tmp, "env")
	rivus := filepath.Join(tmp, "rivus")
	writeScript(t, rivus, "echo \"PUB_CACHE=$PUB_CACHE\" > "+got+"\ncat <<'EOF'\n"+out+"\nEOF")
	l, ok, err := axesLang(registry["dart"], bench, tmp)
	if err != nil || !ok {
		t.Fatalf("axesLang: ok=%v err=%v", ok, err)
	}
	_, err = runAxesLang(l, rivus, bench, tmp, 1)
	b, _ := os.ReadFile(got)
	return strings.TrimSpace(string(b)), err
}

const hostdepMeta = `{"pub_cache":{"dir":"harness/rt/dart-pubcache","axes":["hostdep"]}}`

func TestAxesDartPubCache(t *testing.T) {
	const clean = `{"findings":[],"summary":{},"stats":{}}`
	for _, c := range []struct {
		name, meta string
		own        bool
		cache      string // "": the one of the user, left as it is
		pubspec    string
	}{
		{"with a cache", hostdepMeta, true, "harness/rt/dart-pubcache", "name: own"},
		{"a bench without one", `{}`, false, "", "name: base"},
	} {
		t.Run(c.name, func(t *testing.T) {
			bench, pubGot := hostdepBench(t, c.meta, c.own)
			want := "PUB_CACHE=/the/user/cache"
			if c.cache != "" {
				want = "PUB_CACHE=" + filepath.Join(bench, c.cache)
			}
			rivusGot, err := measureHostdep(t, bench, clean)
			if err != nil {
				t.Fatal(err)
			}
			pub, err := os.ReadFile(pubGot)
			if err != nil {
				t.Fatal(err)
			}
			if got := strings.TrimSpace(string(pub)); got != want+"\n"+c.pubspec {
				t.Errorf("pub get got %q, want %q and %q", got, want, c.pubspec)
			}
			if rivusGot != want {
				t.Errorf("rivus got %q, want %q", rivusGot, want)
			}
		})
	}
}

// A dependency that was not read stops the measurement, whether the whole result or a finding says it.
func TestAxesDartMissingDependency(t *testing.T) {
	for name, out := range map[string]string{
		"result":  `{"findings":[],"summary":{},"stats":{},"uncertainties":[{"kind":"missing_source"}]}`,
		"finding": `{"findings":[{"uncertainties":[{"kind":"missing_source"}]}],"summary":{},"stats":{}}`,
	} {
		t.Run(name, func(t *testing.T) {
			bench, _ := hostdepBench(t, hostdepMeta, true)
			if _, err := measureHostdep(t, bench, out); err == nil || !strings.Contains(err.Error(), "missing_source") {
				t.Errorf("err = %v, want one about missing_source", err)
			}
		})
	}
}

func TestReadPubCacheRefuses(t *testing.T) {
	for name, meta := range map[string]string{
		"outside the checkout": `{"pub_cache":{"dir":"../x","axes":["hostdep"]}}`,
		"absolute":             `{"pub_cache":{"dir":"/tmp","axes":["hostdep"]}}`,
		"not there":            `{"pub_cache":{"dir":"nowhere","axes":["hostdep"]}}`,
		"no axis":              `{"pub_cache":{"dir":"harness"}}`,
	} {
		t.Run(name, func(t *testing.T) {
			bench, _ := hostdepBench(t, meta, true)
			if _, err := readPubCache(bench); err == nil {
				t.Error("no error")
			}
		})
	}
}
