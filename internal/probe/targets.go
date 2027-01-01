package probe

import (
	"fmt"
	"go/types"
	"slices"
	"sort"

	"golang.org/x/tools/go/packages"
	"golang.org/x/tools/go/ssa"

	"github.com/yagihash/rivus/internal/frontend/gossa"
)

// target is a function to probe, with what its signature says of its positions.
type target struct {
	symbol   string
	recv     bool
	params   int // without the receiver
	variadic bool
	results  int
	pkg      string // the import path, "" when the function is of no package (a wrapper)
	sig      *types.Signature
}

func targetOf(fn *ssa.Function) target {
	sig := fn.Signature
	t := target{
		symbol:   gossa.FuncID(fn),
		recv:     sig.Recv() != nil,
		params:   sig.Params().Len(),
		variadic: sig.Variadic(),
		results:  sig.Results().Len(),
		sig:      sig,
	}
	if fn.Pkg != nil {
		t.pkg = fn.Pkg.Pkg.Path()
	}
	return t
}

// targetsOf are the exported functions and the exported methods of the exported types of the packages (those promoted
// from an embedded type of the same module too, under the symbol that declares them), and the functions named, each once
// and in the order of their symbols. A function without a body is a target too.
func targetsOf(prog *gossa.Program, pkgs, funcs []string) ([]target, error) {
	found := map[string]target{}
	add := func(fn *ssa.Function) {
		if fn != nil {
			t := targetOf(fn)
			found[t.symbol] = t
		}
	}
	modules := map[string]string{}
	packages.Visit(prog.Initial, nil, func(p *packages.Package) {
		if p.Module != nil {
			modules[p.PkgPath] = p.Module.Path
		}
	})
	for _, path := range pkgs {
		var pkg *types.Package
		for _, p := range prog.SSA.AllPackages() {
			if p.Pkg.Path() == path {
				pkg = p.Pkg
			}
		}
		if pkg == nil {
			return nil, fmt.Errorf("probe: the package %s is not among what was loaded", path)
		}
		for _, name := range pkg.Scope().Names() {
			switch obj := pkg.Scope().Lookup(name).(type) {
			case *types.Func:
				if obj.Exported() {
					add(prog.SSA.FuncValue(obj))
				}
			case *types.TypeName:
				named, ok := obj.Type().(*types.Named)
				if !obj.Exported() || obj.IsAlias() || !ok || types.IsInterface(named) {
					continue
				}
				for m := range named.Methods() {
					if m.Exported() {
						add(prog.SSA.FuncValue(m))
					}
				}
				// what a method promoted from another module (the standard library counts as one) does is said by the rows of
				// that one; a method of an embedded interface has no body and FuncValue gives nil for it
				for sel := range types.NewMethodSet(types.NewPointer(named)).Methods() {
					m, ok := sel.Obj().(*types.Func)
					if ok && len(sel.Index()) > 1 && m.Exported() && m.Pkg() != nil && modules[m.Pkg().Path()] == modules[path] {
						add(prog.SSA.FuncValue(m.Origin()))
					}
				}
			}
		}
	}
	if len(funcs) > 0 {
		for _, fn := range prog.Funcs {
			if slices.Contains(funcs, gossa.FuncID(fn)) {
				add(fn)
			}
		}
		for _, name := range funcs {
			if _, ok := found[name]; !ok {
				return nil, fmt.Errorf("probe: no function %s with a body was loaded", name)
			}
		}
	}
	out := make([]target, 0, len(found))
	for _, t := range found {
		out = append(out, t)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].symbol < out[j].symbol })
	return out, nil
}

// withBody splits the symbols into those that some loaded function with a body has, and the rest.
func withBody(prog *gossa.Program, symbols []string) (found, not []string) {
	has := map[string]bool{}
	for _, fn := range prog.Funcs {
		if len(fn.Blocks) > 0 {
			has[gossa.FuncID(fn)] = true
		}
	}
	for _, s := range symbols {
		if has[s] {
			found = append(found, s)
		} else {
			not = append(not, s)
		}
	}
	return found, not
}

// declared are the rule names of the functions and methods declared in the packages of the targets: those with a body,
// and those without one (assembly, a function of the runtime). It goes by what the source declares, not by the converted
// code: an instance of generic code has the name of its declaration, and so has a wrapper that the compiler makes of a
// method of an interface, which declares no body. It is asked before the conversion, which lets go of the bodies.
func declared(prog *gossa.Program, targets []target) (bodied, bodiless []string) {
	probed := map[string]bool{}
	for _, t := range targets {
		probed[t.pkg] = true
	}
	add := func(obj *types.Func) {
		switch fn := prog.SSA.FuncValue(obj); {
		case fn == nil:
		case len(fn.Blocks) > 0:
			bodied = append(bodied, gossa.Symbol(fn))
		default:
			bodiless = append(bodiless, gossa.Symbol(fn))
		}
	}
	for _, p := range prog.SSA.AllPackages() {
		if !probed[p.Pkg.Path()] {
			continue
		}
		for _, name := range p.Pkg.Scope().Names() {
			switch obj := p.Pkg.Scope().Lookup(name).(type) {
			case *types.Func:
				add(obj)
			case *types.TypeName:
				if named, ok := obj.Type().(*types.Named); ok && !obj.IsAlias() && !types.IsInterface(named) {
					for m := range named.Methods() {
						add(m)
					}
				}
			}
		}
	}
	return bodied, bodiless
}

// rootsOfTarget are the symbols that the analysis of a target starts from: the target, and the initializer of its
// package, which is what the package does when it is loaded. Without it a package variable that holds a function (a table
// of checks) would hold nothing, and a target that calls through it would have another summary than in an analysis of
// everything.
func rootsOfTarget(t target) []string {
	if t.pkg == "" {
		return []string{t.symbol}
	}
	return []string{t.symbol, t.pkg + ".init"}
}

// rootsOf picks what the conversion starts from: the roots of the targets.
func rootsOf(targets []target) func(*ssa.Function) bool {
	symbols := map[string]bool{}
	for _, t := range targets {
		for _, s := range rootsOfTarget(t) {
			symbols[s] = true
		}
	}
	return func(fn *ssa.Function) bool { return symbols[gossa.FuncID(fn)] }
}
