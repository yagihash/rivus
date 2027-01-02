package probe

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"

	"golang.org/x/tools/go/packages"

	"github.com/yagihash/rivus/internal/goenv"
	"github.com/yagihash/rivus/internal/model"
)

// expandMajors replaces what rows write with /v* (a package and its symbols) by that of each major of the module that
// dir requires. A package that no required module fits keeps the name as it is written, and cannot be loaded.
func expandMajors(ctx context.Context, dir string, symbols map[string][]string) (map[string][]string, error) {
	var mods []string
	out := map[string][]string{}
	for pkg, of := range symbols {
		var majors []string
		if model.HasMajorWildcard(pkg) {
			if mods == nil {
				list, err := goenv.Env{}.Command(ctx, dir, "list", "-mod=readonly", "-m", "-f", "{{.Path}}", "all").Output()
				if err != nil {
					return nil, fmt.Errorf("probe: go list -m all: %w", err)
				}
				mods = strings.Fields(string(list))
			}
			majors = model.MajorsIn(pkg, mods)
		}
		if len(majors) == 0 {
			out[pkg] = append(out[pkg], of...)
		}
		for _, m := range majors {
			name := model.ConcreteMajor(pkg, m)
			for _, s := range of {
				out[name] = append(out[name], model.ConcreteMajor(s, m))
			}
		}
	}
	for pkg := range out {
		out[pkg] = slices.Compact(slices.Sorted(slices.Values(out[pkg])))
	}
	return out, nil
}

// loadable says what keeps the package from being loaded in dir: missing is the first error of the package or of what it
// imports (a module that is not there), and err that the load itself did not run. A package with an error is not probed:
// what is read of it would lack bodies, and its functions would count as if they had none.
func loadable(ctx context.Context, dir, pkg string) (missing, err error) {
	pkgs, err := packages.Load(&packages.Config{
		Context: ctx, Dir: dir, Mode: packages.NeedName | packages.NeedFiles | packages.NeedImports | packages.NeedDeps,
	}, pkg)
	if err != nil {
		return nil, err
	}
	if len(pkgs) == 0 {
		return errors.New("no package of that name"), nil
	}
	packages.Visit(pkgs, nil, func(p *packages.Package) {
		if missing == nil && len(p.Errors) > 0 {
			missing = p.Errors[0]
		}
	})
	return missing, nil
}
