package probe

import (
	"fmt"
	"go/ast"
	"go/types"
	"maps"
	"path"
	"slices"
	"strings"

	"golang.org/x/tools/go/packages"

	"github.com/yagihash/rivus/internal/frontend/gossa"
	"github.com/yagihash/rivus/internal/goenv"
	"github.com/yagihash/rivus/internal/model"
	"github.com/yagihash/rivus/internal/model/builtin"
	"github.com/yagihash/rivus/internal/packs/models"
)

// Groups of the names that Bundled takes beside the names of single files.
const (
	bundledStd   = "std"   // the model files of the Go standard library
	bundledPacks = "packs" // the model files of the Go packs
)

// bundledSets are the shipped rule sets that the names say, each once.
func bundledSets(names []string) ([]*model.RuleSet, error) {
	var files []string
	for _, name := range names {
		var group []string
		switch name {
		case bundledStd:
			std, err := builtin.StandardModels()
			if err != nil {
				return nil, err
			}
			for _, f := range std {
				group = append(group, f.Name)
			}
		case bundledPacks:
			packs, err := models.Files.ReadDir(".")
			if err != nil {
				return nil, err
			}
			for _, f := range packs {
				if path.Ext(f.Name()) == ".yaml" {
					group = append(group, f.Name())
				}
			}
		default:
			if builtin.LanguageOf(name) != "go" {
				return nil, fmt.Errorf("probe: %q is no model file of Go: only the rows of Go are compared", name)
			}
			files = append(files, name)
		}
		// a group has the files of every language
		files = append(files, slices.DeleteFunc(group, func(f string) bool { return builtin.LanguageOf(f) != "go" })...)
	}
	slices.Sort(files)
	var out []*model.RuleSet
	for _, f := range slices.Compact(files) {
		rs, err := builtin.RuleSet(f)
		if err != nil {
			return nil, err
		}
		out = append(out, rs)
	}
	return out, nil
}

// rowSymbols are the functions that the rows of the sets name, by the import path of their package, each once and in
// order.
func rowSymbols(sets []*model.RuleSet) map[string][]string {
	r := model.Merge(sets...)
	seen := map[string]bool{}
	for _, keys := range []func(func(string) bool){
		maps.Keys(r.Propagators), maps.Keys(r.Sanitizers), maps.Keys(r.Sinks), maps.Keys(r.CallSources),
	} {
		for s := range keys {
			seen[s] = true
		}
	}
	out := map[string][]string{}
	for _, s := range slices.Sorted(maps.Keys(seen)) {
		out[model.UnitOf(s)] = append(out[model.UnitOf(s)], s)
	}
	return out
}

// machinery says whether a package of the standard library is what the language runs on rather than what a function
// hands its work to. Its bodies are not read: they are large, made of unsafe and assembly, and reading them cuts the
// analysis of whatever reaches them, so that nothing of it can be told.
func machinery(path string) bool {
	first, _, _ := strings.Cut(path, "/")
	switch first {
	case "runtime", "internal", "vendor", "reflect", "sync", "syscall", "unsafe", "C":
		return true
	}
	return false
}

// stdCallees are the packages of the standard library, without the machinery, that the functions of the symbols call,
// directly or through functions of their own package. Their bodies are read with that of the package, as a function often
// only hands on to one of them. The other imports are not: every body that is read makes the analysis heavier, and
// their rows say what a call of them does.
func stdCallees(dir, pkgPath string, symbols []string) ([]string, error) {
	mode := packages.NeedName | packages.NeedFiles | packages.NeedCompiledGoFiles | packages.NeedImports | packages.NeedDeps |
		packages.NeedModule | packages.NeedSyntax | packages.NeedTypes | packages.NeedTypesInfo
	pkgs, err := packages.Load(&packages.Config{Dir: dir, Mode: mode}, pkgPath)
	if err != nil {
		return nil, err
	}
	std := gossa.StdlibOf(dir, goenv.Env{})
	seen := map[string]bool{}
	for _, p := range pkgs {
		decls := map[*types.Func]*ast.FuncDecl{}
		var work []*types.Func
		for _, f := range p.Syntax {
			for _, d := range f.Decls {
				if fd, ok := d.(*ast.FuncDecl); ok {
					if fn, ok := p.TypesInfo.Defs[fd.Name].(*types.Func); ok {
						decls[fn] = fd
						if slices.Contains(symbols, fn.FullName()) {
							work = append(work, fn)
						}
					}
				}
			}
		}
		done := map[*types.Func]bool{}
		for len(work) > 0 {
			fn := work[len(work)-1]
			work = work[:len(work)-1]
			fd := decls[fn]
			if done[fn] || fd == nil {
				continue
			}
			done[fn] = true
			ast.Inspect(fd, func(n ast.Node) bool {
				id, ok := n.(*ast.Ident)
				if !ok {
					return true
				}
				used, ok := p.TypesInfo.Uses[id].(*types.Func)
				if !ok || used.Pkg() == nil {
					return true
				}
				if used.Pkg() == p.Types {
					work = append(work, used.Origin())
				} else if path := used.Pkg().Path(); p.Imports[path] != nil && std(p.Imports[path]) && !machinery(path) {
					seen[path] = true
				}
				return true
			})
		}
	}
	return slices.Sorted(maps.Keys(seen)), nil
}
