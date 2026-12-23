package main

import (
	"fmt"
	"io"
	"strings"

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

// replacedByDeclarations is what the declarations left out, and the ones of the user that named nothing.
type replacedByDeclarations struct {
	packages  []report.BodyReplacedPackage
	types     []report.BodyReplacedType
	unmatched []report.UnmatchedDeclaration
}

// count is how many declarations left something out.
func (r replacedByDeclarations) count() int { return len(r.packages) + len(r.types) }

// dropReplacedBodies removes from the program the functions that the declarations of packages and types name, before the
// graph is built: they have no body, as they have none under -no-deps, so a call of one is the model when there is a row
// for it and unmodeled_library_call when there is none. A declaration takes the functions that the extractor marked as a
// dependency's, and the code of the project only with own_code. A function with a reads_body row (or made in one) is
// kept, and a function of the project that a row with replaces_bodies stands for is left to dropRowReplacedBodies. It
// returns what was left out per declaration (sorted), and warns of the declarations of the user that named nothing.
func dropReplacedBodies(src ir.Source, rules *model.Rules, warn io.Writer) replacedByDeclarations {
	var res replacedByDeclarations
	if src == nil || !rules.HasDeclared() {
		return res
	}
	decls, types := rules.Declared, rules.DeclaredTypes
	prog := src.Header()
	// per declaration, the packages first and then the types
	count := make([]int, len(decls)+len(types))
	declared := make([]int, len(decls)) // what the extractor was told not to read: counted, not dropped
	matched := make([]bool, len(decls)+len(types))
	cache := map[string][]int{} // unit -> the declarations that name it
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
			matched[i] = true
		}
	}
	for i, n := 0, src.Len(); i < n; i++ {
		h := src.Head(i)
		if h.Gone {
			continue
		}
		id := string(h.ID)
		name := h.Symbol
		if name == "" {
			name = model.ClosureName(id)
		}
		// a bound method value and a thunk are wrappers go/ssa makes: they call the method, and that call is replaced
		wrapper := strings.HasSuffix(id, "$bound") || strings.HasSuffix(id, "$thunk")
		var idx []int
		if !wrapper || h.Dep {
			for _, k := range covering(taint.UnitOf(id)) {
				if h.Dep || decls[k].OwnCode {
					idx = append(idx, k)
				}
			}
		}
		if !wrapper {
			for k, t := range types {
				if (h.Dep || t.OwnCode) && t.Matches(name) {
					idx = append(idx, len(decls)+k)
				}
			}
		}
		if len(idx) == 0 {
			continue
		}
		for _, k := range idx {
			matched[k] = true
		}
		if keepsBody(rules, id, name) || (!h.Dep && len(rules.Replacing(name)) > 0) {
			continue
		}
		for _, k := range idx {
			count[k]++
		}
		src.Drop(ir.Ref{ID: h.ID, Seq: i})
	}
	warnUnmatched := func(source, key, value string) {
		if warn == nil {
			return
		}
		if source == flagDeclaration {
			fmt.Fprintf(warn, "rivus: warning: -body-replaced %s: no function of a dependency is in this program (a package of the project is always read, and a package that is not used has nothing to leave out)\n", value)
			return
		}
		// text of a rule file, and the rule files of the analysed directory are loaded by default
		fmt.Fprintf(warn, "rivus: warning: %s: %s %s names no function of this program that it can leave out (the code of the project is taken only with own_code: true)\n",
			sanitizeForTerminal([]byte(source)), key, sanitizeForTerminal([]byte(value)))
	}
	for i, d := range decls {
		// -dep-depth lists every package that is deep enough, some with no function: that is nothing the user wrote
		if !matched[i] && d.User && d.Source != flagDepDepth {
			res.unmatched = append(res.unmatched, report.UnmatchedDeclaration{Package: d.Package, DeclaredIn: d.Source})
			warnUnmatched(d.Source, "body_replaced_packages", d.Package)
		}
		if count[i] > 0 || declared[i] > 0 {
			res.packages = append(res.packages, report.BodyReplacedPackage{Package: d.Package, DeclaredIn: d.Source, Reason: d.Reason, OwnCode: d.OwnCode, Functions: count[i], FunctionsDeclared: declared[i]})
		}
	}
	for i, t := range types {
		k := len(decls) + i
		if !matched[k] && t.User {
			res.unmatched = append(res.unmatched, report.UnmatchedDeclaration{Type: t.Type, DeclaredIn: t.Source})
			warnUnmatched(t.Source, "body_replaced_types", t.Type)
		}
		if count[k] > 0 {
			res.types = append(res.types, report.BodyReplacedType{Type: t.Type, DeclaredIn: t.Source, Reason: t.Reason, OwnCode: t.OwnCode, Functions: count[k]})
		}
	}
	return res
}

// keepsBody reports whether a reads_body row names the function, or one that the closure is made in.
func keepsBody(rules *model.Rules, id, name string) bool {
	if rules.HasReadsBodyRow(name) {
		return true
	}
	// Rust: path::{closure#n}
	for i := strings.LastIndex(id, "::{closure#"); i > 0; i = strings.LastIndex(id, "::{closure#") {
		id = id[:i]
		if rules.HasReadsBodyRow(id) {
			return true
		}
	}
	// Go and Dart: f$1
	for _, p := range ir.ParentFuncIDs(id) {
		if rules.HasReadsBodyRow(model.ClosureName(p)) {
			return true
		}
	}
	return false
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
