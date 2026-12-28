package sites

import (
	"slices"
	"sort"
	"strings"

	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/model"
)

// ParamSources are the parameters of fn, as indexes into fn.Params, that a row of the function or a type row makes
// sources. The values that a callback receives are not among them.
func ParamSources(fn *ir.Func, rules *model.Rules, canon ir.TypeCanon) []int {
	var out []int
	add := func(_, _ string, _ model.Source, i int) { out = append(out, i) }
	declared := 0
	for _, p := range fn.Params {
		if !p.Captured {
			declared++
		}
	}
	rowParams(fn, rules, declared, add)
	typeParams(fn, rules, canon, add)
	slices.Sort(out)
	return slices.Compact(out)
}

// rowParams gives add the parameters that the rows naming the function make sources, declared being how many it declares.
func rowParams(fn *ir.Func, rules *model.Rules, declared int, add func(kind, sym string, src model.Source, i int)) {
	sym := fn.Symbol
	if sym == "" {
		return
	}
	for _, src := range rules.ParamFuncs[sym] {
		if len(src.Labels) == 0 {
			continue
		}
		for _, i := range src.ParamsAt(fn.Recv, declared) {
			if !src.Overridden(rules.ParamFuncs[sym], fn.Recv, i) {
				add(model.KindParam, sym, src, i)
			}
		}
	}
}

// typeParams gives add the parameters that the type rows make sources.
func typeParams(fn *ir.Func, rules *model.Rules, canon ir.TypeCanon, add func(kind, sym string, src model.Source, i int)) {
	// a String parameter is one site for a set of labels, however many parameters of the type the function has or rows say it
	type sibKey struct {
		param  int
		labels string
	}
	siblingDone := map[sibKey]bool{}
	// with what it checks: a rule that leaves the value unchecked is not dropped for one that says it is checked
	labelsKey := func(src model.Source) string {
		l := append([]string(nil), src.Labels...)
		sort.Strings(l)
		return strings.Join(l, ",") + "\x00" + src.CheckedText()
	}
	// whether a row that names the function has parameter i to itself, over the type rule src
	named := func(src model.Source, i int) bool {
		return fn.Symbol != "" && src.Overridden(rules.ParamFuncs[fn.Symbol], fn.Recv, i)
	}
	for i, prm := range fn.Params {
		if prm.Captured {
			continue
		}
		t := string(prm.Type)
		for _, src := range rules.ParamTypes {
			if src.Type == t || canon.Canon(src.Type) == canon.Canon(t) {
				if !named(src, i) {
					add(model.KindParamType, t, src, i)
				}
				if src.Siblings && src.SiblingsFunc.Match(fn.Symbol) {
					for j, other := range fn.Params {
						if j != i && !other.Captured && other.Class == ir.ClassString && !named(src, j) && !siblingDone[sibKey{j, labelsKey(src)}] {
							siblingDone[sibKey{j, labelsKey(src)}] = true
							add(model.KindParamType, t, src, j)
						}
					}
				}
			}
		}
	}
}
