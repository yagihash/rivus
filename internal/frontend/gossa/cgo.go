package gossa

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"go/ast"
	"go/build"
	"go/parser"
	"go/token"
	"path/filepath"
	"slices"
	"sort"
	"strings"

	"golang.org/x/tools/go/packages"

	"github.com/yagihash/rivus/internal/goenv"
)

// cgoLeftOut are the files of pkg that an untrusted read, which turns cgo off, does not read although a build with cgo
// would: go list puts them among the files that the build constraints leave out.
func cgoLeftOut(pkg *packages.Package, env goenv.Env, tests bool) []string {
	with := build.Default
	with.GOOS, with.GOARCH = env.Platform()
	with.BuildTags = nil
	without := with
	with.CgoEnabled, without.CgoEnabled = true, false
	var out []string
	for _, f := range pkg.IgnoredFiles {
		if !strings.HasSuffix(f, ".go") || !tests && strings.HasSuffix(f, "_test.go") {
			continue
		}
		dir, name := filepath.Split(f)
		// a file that cannot be matched is told: it is not read, and nothing says that it would not be built
		built, err := with.MatchFile(dir, name)
		if err == nil && !built {
			continue
		}
		plain, perr := without.MatchFile(dir, name)
		if err != nil || perr != nil || !plain || importsC(f) {
			out = append(out, f)
		}
	}
	return out
}

func importsC(file string) bool {
	f, _ := parser.ParseFile(token.NewFileSet(), file, nil, parser.ImportsOnly)
	return f == nil || slices.ContainsFunc(f.Imports, func(i *ast.ImportSpec) bool { return i.Path.Value == `"C"` })
}

// droppedByCgoOff are the packages that the patterns name with cgo on and that the load, with cgo off, does not have at
// all: go list leaves a directory with nothing to build out of a pattern such as ./... without a word. Each is given
// with its files as the ones left out.
func droppedByCgoOff(ctx context.Context, env goenv.Env, dir string, patterns []string, loaded []*packages.Package) ([]*packages.Package, error) {
	args := append([]string{"-json=ImportPath,Dir,GoFiles,CgoFiles,TestGoFiles,XTestGoFiles", "--"}, patterns...)
	out, err := env.ListWithCgo(ctx, dir, args...).Output()
	if err != nil {
		return nil, fmt.Errorf("go list: %w", err)
	}
	have := map[string]bool{}
	for _, pkg := range loaded {
		have[pkg.PkgPath] = true
	}
	var dropped []*packages.Package
	for dec := json.NewDecoder(bytes.NewReader(out)); dec.More(); {
		var p struct {
			ImportPath, Dir           string
			GoFiles, CgoFiles         []string
			TestGoFiles, XTestGoFiles []string
		}
		if err := dec.Decode(&p); err != nil {
			return nil, fmt.Errorf("go list: %w", err)
		}
		if have[p.ImportPath] {
			continue
		}
		pkg := &packages.Package{PkgPath: p.ImportPath}
		for _, f := range slices.Concat(p.GoFiles, p.CgoFiles, p.TestGoFiles, p.XTestGoFiles) {
			pkg.IgnoredFiles = append(pkg.IgnoredFiles, filepath.Join(p.Dir, f))
		}
		dropped = append(dropped, pkg)
	}
	return dropped, nil
}

// addCgoUnread records as unread the files that cgo being off left out of the packages whose source is read (skip says
// which are not), and returns them.
func (p *Program) addCgoUnread(pkgs []*packages.Package, env goenv.Env, tests bool, skip func(*packages.Package) bool) map[string]bool {
	left := map[string]map[string]bool{} // by package: the test variants of a package list its files again
	all := map[string]bool{}
	packages.Visit(pkgs, nil, func(pkg *packages.Package) {
		if skip(pkg) {
			return
		}
		for _, f := range cgoLeftOut(pkg, env, tests) {
			if all[f] {
				continue
			}
			all[f] = true
			if left[pkg.PkgPath] == nil {
				left[pkg.PkgPath] = map[string]bool{}
			}
			left[pkg.PkgPath][f] = true
		}
	})
	paths := make([]string, 0, len(left))
	for path := range left {
		paths = append(paths, path)
	}
	sort.Strings(paths)
	for _, path := range paths {
		var names []string
		funcs := 0
		for f := range left[path] {
			names = append(names, filepath.Base(f))
			// what parses of a file with a syntax error is counted
			if syntax, _ := parser.ParseFile(token.NewFileSet(), f, nil, parser.SkipObjectResolution); syntax != nil {
				funcs += declaredFuncs(&packages.Package{Syntax: []*ast.File{syntax}})
			}
		}
		sort.Strings(names)
		p.LoadErrors = append(p.LoadErrors, LoadError{
			Package:    path,
			Message:    fmt.Sprintf("not analysed: cgo is off for untrusted code, so the file(s) that use it are not read: %s; their %d function(s) are not in the result", strings.Join(names, ", "), funcs),
			Unread:     true,
			UnreadKind: "cgo",
			Functions:  funcs,
		})
	}
	return all
}
