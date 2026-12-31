package main

import (
	"fmt"
	"io"
	"slices"
	"strings"

	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/model"
	"github.com/yagihash/rivus/internal/report"
	"github.com/yagihash/rivus/internal/taint"
)

// flagDeclaration is the name of the declarations that -body-replaced makes.
const flagDeclaration = "-body-replaced"

// bodyReplacedSet is the rule set of the packages that -body-replaced names. nil when none is named.
func (c *common) bodyReplacedSet() (*model.RuleSet, error) {
	if len(c.bodyReplaced) == 0 {
		return nil, nil
	}
	rs := &model.RuleSet{Origin: flagDeclaration, From: model.FromBodyReplaced, DefaultOrigin: model.OriginHuman}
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
// dependency's, and the code of the project only by an OwnCode declaration. A function with a ReadsBody row (or made in one) is
// kept, and a function of the project that a row of bodies.replaced_by_rows stands for is left to dropRowReplacedBodies. It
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
	cover := newDeclarationCover(rules)
	// the units that the extractor was told not to read: nothing of them is in the program to be left out here
	for _, n := range prog.BodiesNotRead {
		for _, i := range cover.unit(n.Unit) {
			declared[i] += n.Functions
			matched[i] = true
		}
	}
	for i, n := 0, src.Len(); i < n; i++ {
		h := src.Head(i)
		if h.Gone {
			continue
		}
		idx, leftOut := cover.function(h)
		if len(idx) == 0 {
			continue
		}
		for _, k := range idx {
			matched[k] = true
		}
		if !leftOut {
			continue
		}
		for _, k := range idx {
			count[k]++
		}
		rules.NoteLeftOut(string(h.ID), ruleName(h))
		src.Drop(ir.Ref{ID: h.ID, Seq: i})
	}
	warnUnmatched := func(from model.SetFrom, source, key, value string) {
		if warn == nil {
			return
		}
		if from == model.FromBodyReplaced {
			fmt.Fprintf(warn, "rivus: warning: -body-replaced %s: no function of a dependency is in this program (a package of the project is always read, and a package that is not used has nothing to leave out)\n", value)
			return
		}
		// text of a rule file, and the rule files of the analysed directory are loaded by default
		fmt.Fprintf(warn, "rivus: warning: %s: %s %s names no function of this program that it can leave out\n",
			sanitizeForTerminal([]byte(source)), key, sanitizeForTerminal([]byte(value)))
	}
	for i, d := range decls {
		// -dep-depth lists every package that is deep enough, some with no function: that is nothing the user wrote
		if !matched[i] && d.User && d.From != model.FromDepDepth {
			res.unmatched = append(res.unmatched, report.UnmatchedDeclaration{Package: d.Package, DeclaredIn: rules.Written(d.Source)})
			warnUnmatched(d.From, rules.Written(d.Source), "replaced package", d.Package)
		}
		if count[i] > 0 || declared[i] > 0 {
			res.packages = append(res.packages, report.BodyReplacedPackage{Package: d.Package, DeclaredIn: rules.Written(d.Source), Pack: d.Pack, Reason: rules.Written(d.Reason), OwnCode: d.OwnCode, Functions: count[i], FunctionsDeclared: declared[i]})
		}
	}
	for i, t := range types {
		k := len(decls) + i
		if !matched[k] && t.User {
			res.unmatched = append(res.unmatched, report.UnmatchedDeclaration{Type: t.Type, DeclaredIn: rules.Written(t.Source)})
			warnUnmatched(t.From, rules.Written(t.Source), "bodies.replaced_by_rows type", t.Type)
		}
		if count[k] > 0 {
			res.types = append(res.types, report.BodyReplacedType{Type: t.Type, DeclaredIn: rules.Written(t.Source), Pack: t.Pack, Reason: rules.Written(t.Reason), OwnCode: t.OwnCode, Functions: count[k]})
		}
	}
	return res
}

// noteLeftOutBodies records the functions that the declarations and the rows of bodies.replaced_by_rows leave out
// (dropReplacedBodies, dropRowReplacedBodies) and drops none: `rivus sites` lists the sites in their bodies, and a call
// of one takes its rows as in analyze.
func noteLeftOutBodies(src ir.Source, rules *model.Rules) {
	if src == nil {
		return
	}
	cover := newDeclarationCover(rules)
	_, rowDropped := rowReplacedFunctions(src, rules)
	for i, n := 0, src.Len(); i < n; i++ {
		h := src.Head(i)
		if h.Gone {
			continue
		}
		if _, leftOut := cover.function(h); leftOut || rowDropped[h.ID] {
			rules.NoteLeftOut(string(h.ID), ruleName(h))
		}
	}
}

// declarationCover says which declarations of packages and types name a function, and whether they take its body out.
type declarationCover struct {
	rules *model.Rules
	cache map[string][]int // unit -> the declarations that name it
}

func newDeclarationCover(rules *model.Rules) declarationCover {
	return declarationCover{rules: rules, cache: map[string][]int{}}
}

// unit is the declarations of packages that name the unit, by their index in rules.Declared.
func (c declarationCover) unit(unit string) []int {
	if v, ok := c.cache[unit]; ok {
		return v
	}
	var idx []int
	if c.rules.ReplacedBody(unit) {
		for i, d := range c.rules.Declared {
			if d.Covers(unit) {
				idx = append(idx, i)
			}
		}
	}
	c.cache[unit] = idx
	return idx
}

// function is the declarations that take the function, the packages by their index in rules.Declared and then the types
// after them, and whether the body is left out: a ReadsBody row keeps it, and a function of the project that a row of
// bodies.replaced_by_rows stands for is that row's to leave out.
func (c declarationCover) function(h ir.Head) (idx []int, leftOut bool) {
	id := string(h.ID)
	name := ruleName(h)
	// a bound method value and a thunk are wrappers go/ssa makes: they call the method, and that call is replaced
	wrapper := strings.HasSuffix(id, "$bound") || strings.HasSuffix(id, "$thunk")
	if !wrapper || h.Dep {
		for _, k := range c.unit(taint.UnitOf(id)) {
			if h.Dep || c.rules.Declared[k].OwnCode {
				idx = append(idx, k)
			}
		}
	}
	if !wrapper {
		for k, t := range c.rules.DeclaredTypes {
			if (h.Dep || t.OwnCode) && t.Matches(name) {
				idx = append(idx, len(c.rules.Declared)+k)
			}
		}
	}
	leftOut = len(idx) > 0 && !keepsBody(c.rules, id, name) && (h.Dep || len(c.rules.Replacing(name)) == 0)
	if leftOut && c.rules.ReadsUnmodeled() && ir.LangOf(h.ID) != ir.LangRust && !c.userDeclared(idx) {
		leftOut = rowStandsFor(c.rules, id, name)
	}
	return idx, leftOut
}

// userDeclared reports whether one of the declarations (indexes as function gives them) is the user's.
func (c declarationCover) userDeclared(idx []int) bool {
	n := len(c.rules.Declared)
	return slices.ContainsFunc(idx, func(i int) bool {
		if i < n {
			return c.rules.Declared[i].User
		}
		return c.rules.DeclaredTypes[i-n].User
	})
}

// rowStandsFor reports whether a model row stands for the body of the function, or of one that the closure is made in, and
// none of them is one to be read anyway (model.Rules.ReadUnmodeled).
func rowStandsFor(rules *model.Rules, id, name string) bool {
	names := []string{name}
	for _, p := range ir.ParentFuncIDs(id)[1:] {
		names = append(names, model.ClosureName(p))
	}
	return slices.ContainsFunc(names, rules.HasModel) && !slices.ContainsFunc(names, rules.ReadsAnyway)
}

// ownCodeDeclaredOut is the functions of the project that the OwnCode declarations take out. It reads nothing when
// no declaration is one.
func ownCodeDeclaredOut(src ir.Source, rules *model.Rules) map[ir.FuncID]bool {
	out := map[ir.FuncID]bool{}
	if src == nil || !rules.HasDeclared() ||
		!slices.ContainsFunc(rules.Declared, func(d model.Declaration) bool { return d.OwnCode }) &&
			!slices.ContainsFunc(rules.DeclaredTypes, func(t model.TypeDeclaration) bool { return t.OwnCode }) {
		return out
	}
	cover := newDeclarationCover(rules)
	for i, n := 0, src.Len(); i < n; i++ {
		if h := src.Head(i); !h.Gone && !h.Dep {
			if _, leftOut := cover.function(h); leftOut {
				out[h.ID] = true
			}
		}
	}
	return out
}

// keepsBody reports whether a ReadsBody row names the function, or one that the closure is made in.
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
