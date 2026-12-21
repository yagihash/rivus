package main

import (
	"fmt"
	"io"
	"sort"

	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/model"
	"github.com/yagihash/rivus/internal/report"
	"github.com/yagihash/rivus/internal/taint"
)

// flagDeclaration is the origin of the declarations that -body-replaced makes.
const flagDeclaration = "-body-replaced"

// bodyReplacedSet is the rule set of the packages that -body-replaced names. nil when none is named.
func (c *common) bodyReplacedSet() (*model.RuleSet, error) {
	if len(c.bodyReplaced) == 0 {
		return nil, nil
	}
	rs := &model.RuleSet{Origin: flagDeclaration, DefaultOrigin: model.OriginHuman}
	seen := map[string]bool{}
	for _, p := range c.bodyReplaced {
		if err := model.CheckPackage(p); err != nil {
			return nil, fmt.Errorf("-body-replaced: %w", err)
		}
		if seen[p] {
			continue
		}
		seen[p] = true
		rs.BodyReplaced = append(rs.BodyReplaced, model.BodyReplaced{Package: p, Reason: "named on the command line: the model is taken to stand for the body; nothing was checked"})
	}
	return rs, nil
}

// dropReplacedBodies removes from the program the functions of the dependencies in the packages that the rules
// declare, before the graph is built: the functions have no body, as they have none under -no-deps, so a call of one
// is the model when there is a row for it and unmodeled_library_call when there is none. Only the functions that
// the extractor marked as a dependency's are left out: the code of the project is always read. It returns what was
// left out, per declaration (sorted), and warns of what the command line named and that left out nothing.
func dropReplacedBodies(src ir.Source, rules *model.Rules, warn io.Writer) []report.BodyReplacedPackage {
	decls := rules.Declared
	if src == nil || len(decls) == 0 {
		return nil
	}
	prog := src.Header()
	count := make([]int, len(decls))
	declared := make([]int, len(decls)) // what the extractor was told not to read: counted, not dropped
	cache := map[string][]int{}         // unit -> the declarations that name it
	covering := func(unit string) []int {
		if v, ok := cache[unit]; ok {
			return v
		}
		var idx []int
		if rules.ReplacedBody(unit) {
			for i, d := range decls {
				if d.Covers(unit) {
					idx = append(idx, i)
				}
			}
		}
		cache[unit] = idx
		return idx
	}
	// the units that the extractor was told not to read: nothing of them is in the program to be left out here
	for _, n := range prog.BodiesNotRead {
		for _, i := range covering(n.Unit) {
			declared[i] += n.Functions
		}
	}
	for i, n := 0, src.Len(); i < n; i++ {
		h := src.Head(i)
		if h.Gone || !h.Dep {
			continue
		}
		if idx := covering(taint.UnitOf(string(h.ID))); len(idx) > 0 {
			for _, k := range idx {
				count[k]++
			}
			src.Drop(ir.Ref{ID: h.ID, Seq: i})
		}
	}
	var res []report.BodyReplacedPackage
	for i, d := range decls {
		if count[i] == 0 && declared[i] == 0 {
			if d.Source == flagDeclaration && warn != nil {
				fmt.Fprintf(warn, "rivus: warning: -body-replaced %s: no function of a dependency is in this program (a package of the project is always read, and a package that is not used has nothing to leave out)\n", d.Package)
			}
			continue
		}
		res = append(res, report.BodyReplacedPackage{Package: d.Package, DeclaredIn: d.Source, Reason: d.Reason, Functions: count[i], FunctionsDeclared: declared[i]})
	}
	sort.SliceStable(res, func(i, j int) bool {
		if res[i].Package != res[j].Package {
			return res[i].Package < res[j].Package
		}
		return res[i].DeclaredIn < res[j].DeclaredIn
	})
	return res
}

// dropFunctions removes from the program the functions of dependencies whose IDs are in ids (the ones that a limit stopped in an earlier
// analysis), as dropReplacedBodies does for a package: a call of one is the model's row, or unmodeled_library_call. It returns how many it removed.
func dropFunctions(src ir.Source, ids map[string]bool) int {
	if src == nil || len(ids) == 0 {
		return 0
	}
	n := 0
	for i, l := 0, src.Len(); i < l; i++ {
		h := src.Head(i)
		if h.Gone || !h.Dep || !ids[string(h.ID)] {
			continue
		}
		src.Drop(ir.Ref{ID: h.ID, Seq: i})
		n++
	}
	return n
}
