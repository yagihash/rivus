package main

import (
	"fmt"
	"io"
	"strings"

	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/model"
	"github.com/yagihash/rivus/internal/report"
)

// dropRowReplacedBodies removes from the program the functions that a row of bodies.replaced_by_rows stands for,
// the code of the project's own included, with the closures made in them: a call of one is the model's row. The extractor
// read them, and they are taken out of the IR here. The rules are the ones that were expanded and renamed to the names of the
// program. It adds what the rows did to res, the counts of the project's code that countLeftOut made; with no such row
// res is returned as it is.
func dropRowReplacedBodies(src ir.Source, rules *model.Rules, res *report.ReplacedBodies, warn io.Writer) *report.ReplacedBodies {
	rows := rules.ReplacingRows()
	if src == nil || len(rows) == 0 {
		return res
	}
	met, drop := rowReplacedFunctions(src, rules)
	if res == nil {
		res = &report.ReplacedBodies{}
	}
	for _, r := range rows {
		if !met[r] {
			res.UnmatchedRows = append(res.UnmatchedRows, report.ReplacedRow{Symbol: r.Symbol, File: rules.Written(r.File)})
			if warn != nil {
				// both are text of a rule file, and the rule files of the analysed directory are loaded by default
				fmt.Fprintf(warn, "rivus: warning: %s: the row of %s stands for a body (bodies.replaced_by_rows) and met no function of this program\n",
					sanitizeForTerminal([]byte(rules.Written(r.File))), sanitizeForTerminal([]byte(r.Symbol)))
			}
		}
	}
	if len(drop) == 0 {
		return res
	}
	for i, n := 0, src.Len(); i < n; i++ {
		if h := src.Head(i); !h.Gone && drop[h.ID] {
			rules.NoteLeftOut(string(h.ID), ruleName(h))
			src.Drop(ir.Ref{ID: h.ID, Seq: i})
			res.Functions++
		}
	}
	// the dependencies that only the code that was left out reached are left out too, as for a declared package
	ir.PruneDepsOf(src)
	return res
}

// rowReplacedFunctions is the functions that the rows of bodies.replaced_by_rows take out, with the closures made in them, and
// the rows that met a function.
func rowReplacedFunctions(src ir.Source, rules *model.Rules) (met map[*model.ReplacingRow]bool, drop map[ir.FuncID]bool) {
	met = map[*model.ReplacingRow]bool{}
	drop = map[ir.FuncID]bool{}
	n := src.Len()
	for i := range n {
		h := src.Head(i)
		// a bound method value and a thunk are wrappers go/ssa makes: they call the method, and that call is the row's
		if h.Gone || methodWrapper(h.ID) {
			continue
		}
		for _, r := range rules.Replacing(ruleName(h)) {
			met[r] = true
			drop[h.ID] = true
		}
	}
	if len(drop) == 0 {
		return met, drop
	}
	outer := map[string]bool{}
	for id := range drop {
		outer[model.ClosureName(string(id))] = true
	}
	for i := range n {
		if h := src.Head(i); !h.Gone && madeIn(string(h.ID), outer) {
			drop[h.ID] = true
		}
	}
	return met, drop
}

// methodWrapper reports whether the function of the ID is one that go/ssa makes for a method value or a method
// expression. It has the symbol and blocks of a function, and is not the body of the method.
func methodWrapper(id ir.FuncID) bool {
	return strings.HasSuffix(string(id), "$bound") || strings.HasSuffix(string(id), "$thunk")
}

// ruleName is the name a row is matched to the function by: its symbol, or for a closure its ID. It can differ from the
// name the function is listed by (declaredName): the symbol of a Rust method of a generic impl has no type parameters, that
// of a Dart setter no `=`, and the closure of a method of a generic Go type keeps the type arguments of its receiver.
func ruleName(h ir.Head) string {
	if h.Symbol != "" {
		return h.Symbol
	}
	return model.ClosureName(string(h.ID))
}

// madeIn reports whether the function of the ID is a closure made, however deep, in one of the functions of ids: Go and
// Dart name a closure `f$1`, Rust `f::{closure#0}`. The names are without type arguments.
func madeIn(id string, names map[string]bool) bool {
	if ir.IsClosureID(id) {
		for i := strings.LastIndex(id, "::{closure#"); i > 0; i = strings.LastIndex(id, "::{closure#") {
			id = id[:i]
			if names[id] {
				return true
			}
		}
		return false
	}
	id = model.ClosureName(id)
	for _, p := range ir.ParentFuncIDs(id) {
		if p != id && names[p] {
			return true
		}
	}
	return false
}

// reachedOnlyFrom counts the named functions of the project, not in drop, that the functions of drop reach and that
// nothing else does: what is reached from the functions nothing refers to without passing through drop is reached anyway.
func reachedOnlyFrom(src ir.Source, drop map[ir.FuncID]bool) int {
	n := src.Len()
	targets := map[ir.FuncID][]ir.FuncID{}
	referred := map[ir.FuncID]bool{}
	for i := range n {
		h := src.Head(i)
		if h.Gone {
			continue
		}
		add := func(id ir.FuncID) {
			targets[h.ID] = append(targets[h.ID], id)
			if id != h.ID {
				referred[id] = true
			}
		}
		if t, ok := src.(ir.Targeter); ok {
			for _, id := range t.Targets(i) {
				add(id)
			}
		} else {
			ir.Targets(ir.Must(src, ir.Ref{ID: h.ID, Seq: i}), add)
		}
	}
	reach := func(from []ir.FuncID, through func(ir.FuncID) bool) map[ir.FuncID]bool {
		seen := map[ir.FuncID]bool{}
		for len(from) > 0 {
			id := from[len(from)-1]
			from = from[:len(from)-1]
			for _, t := range targets[id] {
				if !seen[t] && through(t) {
					seen[t] = true
					from = append(from, t)
				}
			}
		}
		return seen
	}
	var roots, dropped []ir.FuncID
	for i := range n {
		h := src.Head(i)
		switch {
		case h.Gone:
		case drop[h.ID]:
			dropped = append(dropped, h.ID)
		case !referred[h.ID]:
			roots = append(roots, h.ID)
		}
	}
	below := reach(dropped, func(ir.FuncID) bool { return true })
	live := reach(roots, func(id ir.FuncID) bool { return !drop[id] })
	count := 0
	for i := range n {
		h := src.Head(i)
		if !h.Gone && !h.Dep && h.Symbol != "" && !madeByCompiler(h) && !drop[h.ID] && below[h.ID] && !live[h.ID] {
			count++
		}
	}
	return count
}
