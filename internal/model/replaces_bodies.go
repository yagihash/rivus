package model

import (
	"errors"
	"sort"
	"strings"
)

// ReplacingRow is a row of a set with ReplacesBodies that stands for the body of the functions it names, the code of
// the project's own included. The copies that Expand, ExpandMajors and Canonicalize make of the row share it, so whether the
// row met a function is asked of the row as the file has it.
type ReplacingRow struct {
	// Symbol is the name as the file writes it.
	Symbol string
	File   string
}

// saysWhatItDoes reports whether the row says how the function behaves, not only that it is a place of a rule.
func (p Propagator) saysWhatItDoes() bool {
	return len(p.Flows) > 0 || len(p.NumericFlows) > 0 || p.Pure || len(p.Calls) > 0
}

// validateReplacesBodies refuses what would not do what it says: the key in a rule file that rivus ships (the analysis of
// the library itself would lose every function the file names), ReadsBody in a shipped file (it would keep bodies that a
// user's declaration leaves out), and FlowsUnlessBody (the body when there is one) with a body that is taken away.
func (rs *RuleSet) validateReplacesBodies() error {
	if rs.ReplacesBodies && (rs.builtin || rs.Pack != nil) {
		return errors.New("replaces_bodies is for the rule files of the user only, not for the built-in rules and the packs")
	}
	for _, p := range rs.Propagators {
		if p.ReadsBody && !rs.userWritten() {
			return &ItemError{ItemFunction, p.Symbol, errors.New("reads_body is for the rule files of the user only, not for the built-in rules and the packs")}
		}
		if rs.ReplacesBodies && !p.ReadsBody && p.FlowsUnlessBody {
			return &ItemError{ItemFunction, p.Symbol, errors.New("bodies.read_anyway keeps the row for where there is a body, and bodies.replaced_by_rows of this file takes this one away: name the function in read_anyway, or write moves")}
		}
	}
	return nil
}

// markReplacing gives the rows that stand for bodies their ReplacingRow. It writes into the rows of the set:
// match: implementations copies the rows from the set.
func (rs *RuleSet) markReplacing() {
	if !rs.ReplacesBodies {
		return
	}
	for i := range rs.Propagators {
		if p := &rs.Propagators[i]; p.replacing == nil && !p.ReadsBody && p.saysWhatItDoes() {
			p.replacing = &ReplacingRow{Symbol: p.Symbol, File: rs.Origin}
		}
	}
}

// ReadAllBodies makes the rows of a ReplacesBodies set replace nothing (-read-declared-bodies).
func (r *Rules) ReadAllBodies() { r.readAllBodies = true }

// ReplacingRows are all the rows that stand for bodies, in the order of the file and the name, each once. Nil when there is
// none or ReadAllBodies was called.
func (r *Rules) ReplacingRows() []*ReplacingRow {
	if r == nil || r.readAllBodies {
		return nil
	}
	seen := map[*ReplacingRow]bool{}
	var out []*ReplacingRow
	for _, ps := range r.Propagators {
		for _, p := range ps {
			if p.replacing != nil && !seen[p.replacing] {
				seen[p.replacing] = true
				out = append(out, p.replacing)
			}
		}
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].File != out[j].File {
			return out[i].File < out[j].File
		}
		return out[i].Symbol < out[j].Symbol
	})
	return out
}

// Replacing are the rows that stand for the body of the function of the name (a symbol, or the ID of a closure). A row
// of the name with ReadsBody keeps the body: nil then.
func (r *Rules) Replacing(name string) []*ReplacingRow {
	if r == nil || r.readAllBodies || name == "" {
		return nil
	}
	var out []*ReplacingRow
	for _, p := range r.Propagators[name] {
		if p.ReadsBody {
			return nil
		}
		if p.replacing != nil {
			out = append(out, p.replacing)
		}
	}
	return out
}

// FuncRowName is the name a row is matched to a function by: its symbol, or for a closure its ID. It can differ from the
// name the function is listed by: the symbol of a Rust method of a generic impl has no type parameters, that of a Dart
// setter no `=`, and the closure of a method of a generic Go type keeps the type arguments of its receiver.
func FuncRowName(id, symbol string) string {
	if symbol != "" {
		return symbol
	}
	return ClosureName(id)
}

// ClosureName is the name a rule gives the function of the ID when it has no symbol (a closure): the ID without the type
// arguments of an instance of a generic function of Go (F$1[string] is F$1).
func ClosureName(id string) string {
	if strings.Contains(id, "::") || strings.HasPrefix(id, "package:") || strings.HasPrefix(id, "(") {
		return id
	}
	if i := strings.IndexByte(id, '['); i > 0 {
		return id[:i]
	}
	return id
}
