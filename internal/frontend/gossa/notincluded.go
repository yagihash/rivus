package gossa

import (
	"context"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"golang.org/x/mod/modfile"
	"golang.org/x/tools/go/packages"

	"github.com/yagihash/rivus/internal/goenv"
	"github.com/yagihash/rivus/internal/ir"
)

// ModulesNotIncluded lists the Go modules under dir that a load of patterns (targets are what it gave) left out:
// a directory with a go.mod of its own is not part of the module above it, so `./...` does not reach it. A module is
// in the load when it is a main one (go.work `use`s it) or holds one of the packages that were asked for. Only the
// modules below what the patterns name count, and none under testdata, vendor, node_modules or a directory whose name
// starts with "_" or ".", which the patterns of the go command do not enter either. dir is walked once, and the go
// command runs only when a module is found.
//
// A module that a replace directive links in is listed too: the packages of it that are imported are read, the others
// (its commands, say) are not.
func ModulesNotIncluded(ctx context.Context, dir string, patterns []string, env goenv.Env, targets []*packages.Package) ([]ir.ModuleNotIncluded, error) {
	root, err := filepath.Abs(dir)
	if err != nil {
		return nil, err
	}
	root = resolved(root)
	nested := nestedModules(root)
	if len(nested) == 0 {
		return nil, nil
	}

	// the main modules, as the go command says them: it is what reads go.work (and GOWORK)
	cmd := env.Command(ctx, dir, "list", "-m", "-f", "{{.Path}}\t{{.Dir}}")
	out, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("go list -m: %w", err)
	}
	included := map[string]bool{}
	var mains []moduleAt
	for _, line := range strings.Split(string(out), "\n") {
		if path, d, ok := strings.Cut(strings.TrimRight(line, "\r"), "\t"); ok && d != "" {
			m := moduleAt{path, resolved(d)}
			mains = append(mains, m)
			included[m.dir] = true
		}
	}
	for _, p := range targets {
		if p.Module != nil && p.Module.Dir != "" {
			included[resolved(p.Module.Dir)] = true
		}
	}

	scopes := patternScopes(root, patterns, mains)
	var left []ir.ModuleNotIncluded
	for _, d := range nested {
		at := d + string(filepath.Separator)
		if included[d] || !hasAnyPrefix(at, scopes) {
			continue
		}
		rel, err := filepath.Rel(root, d)
		if err != nil {
			return nil, err
		}
		m := ir.ModuleNotIncluded{Dir: filepath.ToSlash(rel)}
		// the module path is only a name to show: a go.mod that cannot be read leaves it out
		m.Module = declaredModule(d)
		left = append(left, m)
	}
	sort.Slice(left, func(i, j int) bool { return left[i].Dir < left[j].Dir })
	return left, nil
}

// nestedModules are the directories below root that have a go.mod of their own, where the patterns of the go command enter.
func nestedModules(root string) []string {
	var nested []string
	// a directory that cannot be read is passed over, as the patterns of the go command pass it over
	_ = filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil || path == root {
			return nil
		}
		name := d.Name()
		if d.IsDir() {
			if name == "testdata" || name == "vendor" || name == "node_modules" || strings.HasPrefix(name, "_") || strings.HasPrefix(name, ".") {
				return filepath.SkipDir
			}
		} else if name == "go.mod" && filepath.Dir(path) != root {
			nested = append(nested, filepath.Dir(path))
		}
		return nil
	})
	return nested
}

// declaredModule is the module path that the go.mod of dir declares, "" when it cannot be read.
func declaredModule(dir string) string {
	b, err := os.ReadFile(filepath.Join(dir, "go.mod"))
	if err != nil {
		return ""
	}
	return modfile.ModulePath(b)
}

type moduleAt struct{ path, dir string }

// patternScopes turns the package patterns into prefixes of the directories (each ending in a separator, unless the
// pattern has "..." in the middle of a name) that they reach. A directory pattern is read from root, an import path by
// the main modules. A pattern that names files, or packages of no main module, reaches no directory.
func patternScopes(root string, patterns []string, mains []moduleAt) []string {
	if len(patterns) == 0 {
		patterns = []string{"./..."}
	}
	sep := string(filepath.Separator)
	// under is the prefix for the part of a pattern before its "..." (all of it when it has none), taken from base
	under := func(base, before string, wild bool) string {
		p := filepath.Join(base, filepath.FromSlash(before))
		if !wild || before == "" || before == "." || strings.HasSuffix(before, "/") {
			p = strings.TrimSuffix(p, sep) + sep
		}
		return p
	}
	var out []string
	for _, pattern := range patterns {
		before, _, wild := strings.Cut(pattern, "...")
		switch {
		case pattern == "all":
			out = append(out, under(root, "", false))
		case strings.HasPrefix(pattern, "file=") || strings.HasSuffix(pattern, ".go"):
		case filepath.IsAbs(pattern):
			// resolved as root is, so that the two compare
			p := under(resolved(before), "", false)
			if wild && !strings.HasSuffix(before, "/") {
				p = strings.TrimSuffix(p, sep)
			}
			out = append(out, p)
		case pattern == "." || pattern == ".." || strings.HasPrefix(pattern, "./") || strings.HasPrefix(pattern, "../"):
			out = append(out, under(root, before, wild))
		default:
			for _, m := range mains {
				if rest, ok := strings.CutPrefix(before, m.path+"/"); ok {
					out = append(out, under(m.dir, rest, wild))
				} else if before == m.path {
					out = append(out, under(m.dir, "", false))
				} else if wild && strings.HasPrefix(m.path+"/", before) {
					out = append(out, under(m.dir, "", false))
				}
			}
		}
	}
	return out
}

func hasAnyPrefix(s string, prefixes []string) bool {
	for _, p := range prefixes {
		if strings.HasPrefix(s, p) {
			return true
		}
	}
	return false
}
