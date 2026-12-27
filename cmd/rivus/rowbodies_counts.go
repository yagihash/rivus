package main

import (
	"maps"
	"strings"

	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/model"
	"github.com/yagihash/rivus/internal/report"
	"github.com/yagihash/rivus/internal/sites"
	"github.com/yagihash/rivus/internal/taint"
)

// removedBodies is what the rows of bodies.replaced_by_rows and the OwnCode declarations take out of the program.
type removedBodies struct {
	// counts is what they take of the project's code; nil when there is nothing to say of it
	counts *report.ReplacedBodies
	// names are what the functions of the project that are taken out call and hold (unmatchedRules)
	names progNames
}

// countLeftOut reads what is about to be left out. It is asked before any function is dropped: the sinks and the calls
// are read from the bodies. The unit is a function of the source: what the Go compiler makes of one (the instances of a
// generic function, the wrappers of a method) is counted once, with the sinks of the one that has the most.
func countLeftOut(src ir.Source, texts ir.Texts, rules *model.Rules) removedBodies {
	if src == nil {
		return removedBodies{}
	}
	drop := ownCodeDeclaredOut(src, rules)
	if len(rules.ReplacingRows()) > 0 {
		_, rows := rowReplacedFunctions(src, rules)
		maps.Copy(drop, rows)
	}
	if len(drop) == 0 {
		return removedBodies{}
	}
	sinks := sites.CountSinks(src, texts, rules, drop)
	var fs []report.ReplacedFunction
	at := map[string]int{}
	for i, n := 0, src.Len(); i < n; i++ {
		h := src.Head(i)
		id := string(h.ID)
		if h.Gone || h.Dep || !drop[h.ID] || strings.HasSuffix(id, "$bound") || strings.HasSuffix(id, "$thunk") {
			continue
		}
		if madeByCompiler(h) && !(id == taint.UnitOf(id)+".init" && sinks[h.ID] > 0) {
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
	res := &report.ReplacedBodies{ReachedOnlyFromReplaced: reachedOnlyFrom(src, drop)}
	res.SetProject(fs)
	if res.Project == 0 && res.ReachedOnlyFromReplaced == 0 {
		res = nil
	}
	return removedBodies{counts: res, names: programNames(src, func(h ir.Head) bool { return !h.Dep && drop[h.ID] }, nil)}
}

// madeByCompiler reports whether nothing of the source is the body of the function. These are what the Go compiler makes:
// a package initializer, which has no position (it is listed when the initializers of the package's variables have
// sinks), and the wrapper of a method of another receiver (a promoted method), whose call of the method is not a sink of
// any body of the source.
func madeByCompiler(h ir.Head) bool {
	id := string(h.ID)
	return h.File == "" || h.Symbol != "" && declaredName(id, h.Symbol) == h.Symbol && declaredName(id, "") != declaredName(h.Symbol, "")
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
