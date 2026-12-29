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

	"golang.org/x/mod/modfile"
)

// The dependencies of the Go axes (rivus-bench v0.67.0): the fixtures of some axes are modules of their own, which call a module that is in a module cache
// committed in the bench, not in the one of the user. _meta.json of axes/go says where that cache is and, per module of it, which axes need it (`mod_cache`:
// `dir` and `modules`); a bench without the key has none.

// modCache is the module cache of the bench. The zero value is a bench that has none.
type modCache struct {
	dir  string // absolute
	axes []string
}

// needs says whether the fixture (<axis>--<variant>) is a module of its own that calls a module of the cache.
func (c modCache) needs(fixture string) bool {
	axis, _, _ := strings.Cut(fixture, "--")
	return slices.Contains(c.axes, axis)
}

// env is what rivus gets in its environment for a fixture: the cache for the fixtures that need it, nothing for the others, which are read with the one of
// the user as before.
func (c modCache) env(fixture string) []string {
	if !c.needs(fixture) {
		return nil
	}
	return []string{"GOMODCACHE=" + c.dir}
}

// readModCache reads mod_cache of axes/go/_meta.json. The directory must be one below the checkout: a bench cannot point rivus at another place.
func readModCache(bench string) (modCache, error) {
	f := filepath.Join(axesRoot(bench, "go"), "_meta.json")
	b, err := os.ReadFile(f)
	if errors.Is(err, fs.ErrNotExist) {
		return modCache{}, nil
	}
	if err != nil {
		return modCache{}, err
	}
	var meta struct {
		ModCache *struct {
			Dir     string `json:"dir"`
			Modules []struct {
				Axes []string `json:"axes"`
			} `json:"modules"`
		} `json:"mod_cache"`
	}
	if err := json.Unmarshal(b, &meta); err != nil {
		return modCache{}, fmt.Errorf("%s: %w", f, err)
	}
	m := meta.ModCache
	if m == nil {
		return modCache{}, nil
	}
	// one cache holds every module, so only the axes matter; a module without one would be measured without the cache
	var axes []string
	for i, mod := range m.Modules {
		if len(mod.Axes) == 0 {
			return modCache{}, fmt.Errorf("%s: mod_cache.modules[%d] names no axis", f, i)
		}
		axes = append(axes, mod.Axes...)
	}
	if !filepath.IsLocal(m.Dir) || len(axes) == 0 {
		return modCache{}, fmt.Errorf("%s: mod_cache needs a dir below the checkout and at least one module with an axis, got dir %q, %d modules", f, m.Dir, len(m.Modules))
	}
	dir, err := filepath.Abs(filepath.Join(bench, m.Dir))
	if err != nil {
		return modCache{}, err
	}
	if st, err := os.Stat(dir); err != nil || !st.IsDir() {
		return modCache{}, fmt.Errorf("%s: mod_cache.dir %q is not a directory of the checkout", f, m.Dir)
	}
	return modCache{dir: dir, axes: axes}, nil
}

// goModulePath is the module path of the go.mod in dir.
func goModulePath(dir string) (string, error) {
	f := filepath.Join(dir, "go.mod")
	b, err := os.ReadFile(f)
	if err != nil {
		return "", err
	}
	p := modfile.ModulePath(b)
	if p == "" {
		return "", fmt.Errorf("%s: no module line", f)
	}
	return p, nil
}
