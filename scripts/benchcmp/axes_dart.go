package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

// The hosted dependencies of the Dart axes (rivus-bench v0.61.0): some axes pass values to a package that is in a pub cache committed in the bench, not
// under the workspace. _meta.json of axes/dart says where that cache is and which axes need it (`pub_cache`); a bench without the key has none.

// pubCache is the pub cache of the bench. The zero value is a bench that has none.
type pubCache struct {
	dir  string // absolute
	axes []string
}

// env is what `dart pub get` and rivus get in their environment, so that both see the committed packages.
func (c pubCache) env() []string {
	if c.dir == "" {
		return nil
	}
	return []string{"PUB_CACHE=" + c.dir}
}

// needs says whether the fixture (<axis>--<variant>) calls a package of the cache.
func (c pubCache) needs(fixture string) bool {
	axis, _, _ := strings.Cut(fixture, "--")
	return slices.Contains(c.axes, axis)
}

// readPubCache reads pub_cache of axes/dart/_meta.json. The directory must be one below the checkout: a bench cannot point rivus at another place.
func readPubCache(bench string) (pubCache, error) {
	f := filepath.Join(axesRoot(bench, "dart"), "_meta.json")
	b, err := os.ReadFile(f)
	if errors.Is(err, fs.ErrNotExist) {
		return pubCache{}, nil
	}
	if err != nil {
		return pubCache{}, err
	}
	var meta struct {
		PubCache *struct {
			Dir  string   `json:"dir"`
			Axes []string `json:"axes"`
		} `json:"pub_cache"`
	}
	if err := json.Unmarshal(b, &meta); err != nil {
		return pubCache{}, fmt.Errorf("%s: %w", f, err)
	}
	p := meta.PubCache
	if p == nil {
		return pubCache{}, nil
	}
	if !filepath.IsLocal(p.Dir) || len(p.Axes) == 0 {
		return pubCache{}, fmt.Errorf("%s: pub_cache needs a dir below the checkout and at least one axis, got dir %q, axes %q", f, p.Dir, p.Axes)
	}
	dir, err := filepath.Abs(filepath.Join(bench, p.Dir))
	if err != nil {
		return pubCache{}, err
	}
	if st, err := os.Stat(dir); err != nil || !st.IsDir() {
		return pubCache{}, fmt.Errorf("%s: pub_cache.dir %q is not a directory of the checkout", f, p.Dir)
	}
	return pubCache{dir: dir, axes: p.Axes}, nil
}

// dartAxesPubspec is the pubspec.yaml of the Dart axes: their own, which names the hosted packages, or in a bench without one that of fixtures/dart.
func dartAxesPubspec(bench string) string {
	own := filepath.Join(axesRoot(bench, "dart"), "pubspec.yaml")
	if _, err := os.Stat(own); !errors.Is(err, fs.ErrNotExist) {
		return own
	}
	return dartFixturesPubspec(bench)
}

// depsRead fails when rivus says that part of the code is missing: in a fixture that calls a dependency, its flows would be counted without the body
// of the dependency, as if they were measured with it.
func depsRead(res *Result) error {
	const kind = "missing_source"
	missing := slices.ContainsFunc(res.Uncertainties, func(u Uncertainty) bool { return u.Kind == kind }) ||
		slices.ContainsFunc(res.Findings, func(f Finding) bool { return slices.Contains(f.Kinds, kind) })
	if missing {
		return errors.New("rivus: a dependency was not read (missing_source): the rows of this fixture are not measured without it")
	}
	return nil
}
