package main

import (
	"golang.org/x/tools/go/ssa"

	"github.com/yagihash/rivus/internal/extractstats"
	"github.com/yagihash/rivus/internal/frontend/gossa"
)

// goExtractStats counts the functions of the Go program that were lowered, and the files that have them, for each
// package. The wrappers that go/ssa makes belong to no package and are counted together.
func goExtractStats(p *gossa.Program, stageMilli map[string]int64) *extractstats.Language {
	type key struct {
		pkg string
		dep bool
	}
	pkgs := map[key]*extractstats.Package{}
	files := map[key]map[string]bool{}
	for _, fn := range p.Funcs {
		k := key{pkg: packageOfFunc(fn), dep: !p.Own[fn]}
		c := pkgs[k]
		if c == nil {
			c = &extractstats.Package{Package: k.pkg, Dep: k.dep}
			pkgs[k], files[k] = c, map[string]bool{}
		}
		c.Functions++
		if f := p.Fset.Position(fn.Pos()).Filename; f != "" && !files[k][f] {
			files[k][f] = true
			c.Files++
		}
	}
	list := make([]extractstats.Package, 0, len(pkgs))
	for _, c := range pkgs {
		list = append(list, *c)
	}
	l := extractstats.New(langGo, stageMilli, list)
	return &l
}

func packageOfFunc(fn *ssa.Function) string {
	for f := fn; f != nil; f = f.Parent() {
		if f.Pkg != nil {
			return f.Pkg.Pkg.Path()
		}
		if o := f.Origin(); o != nil && o.Pkg != nil {
			return o.Pkg.Pkg.Path()
		}
	}
	return "(synthetic)"
}

func (m *extractMetrics) addGo(l *loaded) {
	if l.goStats != nil {
		m.langs = append(m.langs, *l.goStats)
	}
}
