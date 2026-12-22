package main

import (
	"strings"

	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/model"
	"github.com/yagihash/rivus/internal/report"
	"github.com/yagihash/rivus/internal/sites"
	"github.com/yagihash/rivus/internal/taint"
)

// countLeftOut sets in res what the functions of the project in drop are and what sinks their bodies have. It is asked
// before they are dropped. The unit is a function of the source: what the Go compiler makes of one (the instances of a
// generic function, the wrappers of a method) is counted once, with the sinks of the one that has the most.
func countLeftOut(res *report.ReplacedBodies, src ir.Source, texts ir.Texts, rules *model.Rules, drop map[ir.FuncID]bool) {
	sinks := sites.CountSinks(src, texts, rules, drop)
	var fs []report.ReplacedFunction
	at := map[string]int{}
	for i, n := 0, src.Len(); i < n; i++ {
		h := src.Head(i)
		id := string(h.ID)
		if h.Gone || h.Dep || !drop[h.ID] || strings.HasSuffix(id, "$bound") || strings.HasSuffix(id, "$thunk") {
			continue
		}
		name := declaredName(id, h.Symbol)
		k, ok := at[name]
		if !ok {
			k = len(fs)
			at[name] = k
			fs = append(fs, report.ReplacedFunction{Func: name, Package: taint.UnitOf(name)})
		}
		// the functions of one entry need not all be matched by one name
		// a closure of an instance of a generic function is matched by the name cut at the type arguments, which is that of
		// the function it is made in: that row is not one of its own
		if by := ruleName(h); h.Symbol != "" || declaredName(by, "") == declaredName(id, "") {
			fs[k].HasModel = fs[k].HasModel || rules.HasModel(by)
		}
		fs[k].Sinks = max(fs[k].Sinks, sinks[h.ID])
	}
	res.SetProject(fs)
}

// declaredName is the name of the function of the source that the function of the ID is, or is made from. For Go it is
// the symbol, which the instances of a generic function and the wrappers of a method share, and for a closure the ID
// without type arguments. The IDs of Dart and Rust name one function of the source each. The numbered `init#1` of a Go
// package share a symbol and are different functions.
func declaredName(id, symbol string) string {
	if strings.Contains(id, "::") || strings.Contains(id, ".dart") || strings.Contains(id, "#") {
		return id
	}
	if symbol != "" {
		return symbol
	}
	var b strings.Builder
	depth := 0
	for _, r := range id {
		switch {
		case r == '[':
			depth++
		case r == ']':
			depth--
		case depth == 0:
			b.WriteRune(r)
		}
	}
	return b.String()
}
