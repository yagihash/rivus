package main

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/yagihash/rivus/internal/report"
)

// A function of a Go dependency that calls a function value it is given does not read what a closure of the project
// captured: where that holds a value from a source or a parameter and the call can take it out, a note says so at the
// call, and nowhere else. The same library as the project's own code has the flows and no note
// (testdata/go-dep-called).
func TestDepCalledCapture(t *testing.T) {
	t.Parallel()
	fixture, err := filepath.Abs(filepath.Join("..", "..", "testdata", "go-dep-called"))
	if err != nil {
		t.Fatal(err)
	}
	read := func(name string) string {
		b, err := os.ReadFile(filepath.Join(fixture, name))
		if err != nil {
			t.Fatal(err)
		}
		return string(b)
	}
	analyze := func(t *testing.T, app string, env []string, model string) (findings, noted []string) {
		t.Helper()
		out := runIn(t, binary, app, env, "analyze", "-rules", model, "-rules", filepath.Join(fixture, "rules.yaml"), "./...")
		var rep report.Report
		if err := json.Unmarshal(out, &rep); err != nil {
			t.Fatalf("%v\n%s", err, out)
		}
		names := map[string]bool{}
		for _, u := range rep.Uncertainties {
			if strings.HasPrefix(u.Detail, "capture_unbound") {
				names[u.Symbol[strings.LastIndex(u.Symbol, ".")+1:]] = true
			}
		}
		for f := range sinkFuncs(rep) {
			findings = append(findings, f[strings.LastIndex(f, ".")+1:])
		}
		slices.Sort(findings)
		return findings, slices.Sorted(maps.Keys(names))
	}

	t.Run("dependency", func(t *testing.T) {
		t.Parallel()
		app, env := moduleCacheApp(t, "example.invalid/depcall", read("app/go.mod"), read("app/main.go"), map[string]string{"go.mod": read("lib/go.mod"), "lib.go": read("lib/lib.go")})
		findings, noted := analyze(t, app, env, filepath.Join(fixture, "model.yaml"))
		if want := []string{"option", "rowed", "std"}; !slices.Equal(findings, want) {
			t.Errorf("findings in %v, want %v", findings, want)
		}
		if want := []string{"DeferSrc", "DirectDrop", "DirectParam", "DirectSrc", "Fill", "ForwardSrc", "GoSrc", "InnerSrc", "KeptSrc", "Name", "PassedSrc", "Put", "Register", "WithHook", "WrappedSrc"}; !slices.Equal(noted, want) {
			t.Errorf("notes on %v, want %v", noted, want)
		}
	})

	// a project whose module path has no dot is not taken for the standard library
	t.Run("module without a dot", func(t *testing.T) {
		t.Parallel()
		rename := func(s string) string { return strings.ReplaceAll(s, "example.com/app", "app") }
		app, env := moduleCacheApp(t, "example.invalid/depcall", rename(read("app/go.mod")), read("app/main.go"), map[string]string{"go.mod": read("lib/go.mod"), "lib.go": read("lib/lib.go")})
		model := filepath.Join(t.TempDir(), "model.yaml")
		write(t, model, rename(read("model.yaml")))
		_, noted := analyze(t, app, env, model)
		if !slices.Contains(noted, "ForwardSrc") {
			t.Errorf("notes on %v, want one on ForwardSrc", noted)
		}
	})

	t.Run("own code", func(t *testing.T) {
		t.Parallel()
		app := t.TempDir()
		write(t, filepath.Join(app, "go.mod"), read("app/go.mod")+"\nreplace example.invalid/depcall => ./lib\n")
		write(t, filepath.Join(app, "main.go"), read("app/main.go"))
		write(t, filepath.Join(app, "lib", "go.mod"), read("lib/go.mod"))
		write(t, filepath.Join(app, "lib", "lib.go"), read("lib/lib.go"))
		findings, noted := analyze(t, app, nil, filepath.Join(fixture, "model.yaml"))
		for _, f := range []string{"directSrc", "passedSrc", "wrappedSrc", "param", "filled", "option", "rowed", "std", "forwarded", "spawned", "deferred", "inner", "hooked", "registered", "named"} {
			if !slices.Contains(findings, f) {
				t.Errorf("no finding in %s: %v", f, findings)
			}
		}
		if len(noted) != 0 {
			t.Errorf("notes on %v, want none", noted)
		}
	})
}

// moduleCacheApp writes an app that requires the module dep at v1.0.0, and returns it with the environment in which the go
// command puts that module, made of files, in a module cache of its own.
func moduleCacheApp(t *testing.T, dep, gomod, main string, files map[string]string) (app string, env []string) {
	t.Helper()
	proxy := t.TempDir()
	dir := filepath.Join(proxy, filepath.FromSlash(dep), "@v")
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	for name, body := range files {
		w, err := zw.Create(dep + "@v1.0.0/" + name)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := w.Write([]byte(body)); err != nil {
			t.Fatal(err)
		}
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	write(t, filepath.Join(dir, "v1.0.0.info"), `{"Version":"v1.0.0","Time":"2024-01-01T00:00:00Z"}`)
	write(t, filepath.Join(dir, "v1.0.0.mod"), files["go.mod"])
	write(t, filepath.Join(dir, "list"), "v1.0.0\n")
	write(t, filepath.Join(dir, "v1.0.0.zip"), buf.String())
	app = t.TempDir()
	write(t, filepath.Join(app, "go.mod"), gomod)
	write(t, filepath.Join(app, "main.go"), main)
	cache := t.TempDir()
	// the module cache is read only: it is made writable before the temporary directory is removed
	t.Cleanup(func() {
		_ = filepath.Walk(cache, func(p string, _ os.FileInfo, err error) error {
			if err == nil {
				_ = os.Chmod(p, 0o777)
			}
			return nil
		})
	})
	return app, []string{"GOPROXY=file://" + proxy, "GOSUMDB=off", "GOFLAGS=-mod=mod", "GOMODCACHE=" + cache, "GOWORK=off"}
}
