package model

import (
	"cmp"
	"slices"
	"strings"

	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/sigcheck"
)

// By default a declaration of a package or a type takes out the bodies of all its functions, and a function of it that has no
// row is assumed to pass what it is given (with a note). With ReadUnmodeled, a declaration that is shipped with rivus takes out
// only the bodies that a row stands for: a Go or Dart function with no sanitizer and no propagator row is read, and so is one
// whose rows are all for another signature than the one that the version in use has (Go: DropMismatched; Dart: the extractor
// holds them against the program, DropReported). What the user declared, by a rule file
// or by a flag, is left out as before, and so is what cannot be read (cgo, assembly, a Dart external function, a dependency
// that the flags leave out). Rust is not read this way.

// ReadUnmodeled switches the reading of the functions that no row stands for on. Call it before the code is read.
func (r *Rules) ReadUnmodeled() { r.readUnmodeled = true }

// ReadsUnmodeled reports whether ReadUnmodeled was called.
func (r *Rules) ReadsUnmodeled() bool { return r != nil && r.readUnmodeled }

// DropMismatched takes out of the index the sanitizer and propagator rows whose signature is not the one that the function of
// their symbol has in ix (the types of the program that was loaded), so that the function has no model and its body is read. A
// row without a signature, or for a function that the program does not have, stays. Sources and sinks stay. What a propagator
// row marked its function with (Calls, ReadImpls, SelfFirst) goes with it, unless a row that stays says the same. Call it again when
// rows were added (AddSets, Expand, ExpandMajors). The index is an argument and never a field: one that a long-lived value
// such as Rules holds makes the work of the self-analysis grow.
func (r *Rules) DropMismatched(ix *sigcheck.Index) {
	r.dropRows(func(symbol, signature string) bool {
		return signature != "" && ix.Check(symbol, signature) == sigcheck.Mismatch
	})
}

// RowSignature is a symbol and the type that a sanitizer or propagator row writes for it.
type RowSignature struct {
	Symbol    string `json:"symbol"`
	Signature string `json:"signature"`
}

// DartRowSignatures are the signatures that the rows of the sets write for Dart symbols, once each and in order. Only the
// Dart extractor can hold them against the program.
func DartRowSignatures(sets []*RuleSet) []RowSignature {
	seen := map[RowSignature]bool{}
	var out []RowSignature
	add := func(symbol, signature string) {
		s := RowSignature{symbol, signature}
		if signature != "" && ir.LangOf(ir.FuncID(symbol)) == ir.LangDart && !seen[s] {
			seen[s] = true
			out = append(out, s)
		}
	}
	for _, rs := range sets {
		for _, p := range rs.Sanitizers {
			add(p.Symbol, p.Signature)
		}
		for _, p := range rs.Propagators {
			add(p.Symbol, p.Signature)
		}
	}
	slices.SortFunc(out, func(a, b RowSignature) int {
		return cmp.Or(strings.Compare(a.Symbol, b.Symbol), strings.Compare(a.Signature, b.Signature))
	})
	return out
}

// DropReported is DropMismatched for the rows that an extractor found to be for another signature than the program's. Call it
// before Canonicalize: the rows are named as they were handed to the extractor.
func (r *Rules) DropReported(rows map[RowSignature]bool) {
	if len(rows) == 0 {
		return
	}
	r.dropRows(func(symbol, signature string) bool { return rows[RowSignature{symbol, signature}] })
}

// dropRows takes out of the index the sanitizer and propagator rows that differs names (DropMismatched).
func (r *Rules) dropRows(differs func(symbol, signature string) bool) {
	for sym, rows := range r.Sanitizers {
		bad := func(s Sanitizer) bool { return differs(sym, s.Signature) }
		if !slices.ContainsFunc(rows, bad) {
			continue
		}
		if kept := slices.DeleteFunc(slices.Clone(rows), bad); len(kept) > 0 {
			r.Sanitizers[sym] = kept
		} else {
			delete(r.Sanitizers, sym)
		}
	}
	for sym, rows := range r.Propagators {
		bad := func(p Propagator) bool { return differs(sym, p.Signature) }
		if !slices.ContainsFunc(rows, bad) {
			continue
		}
		kept := slices.DeleteFunc(slices.Clone(rows), bad)
		unmark := func(marks map[string]bool, says func(Propagator) bool) {
			if !slices.ContainsFunc(kept, says) {
				delete(marks, sym)
			}
		}
		unmark(r.Calls, func(p Propagator) bool { return len(p.Calls) > 0 })
		unmark(r.ReadImpls, func(p Propagator) bool { return p.readImpls })
		unmark(r.SelfFirst, func(p Propagator) bool { return p.selfFirst })
		if len(kept) > 0 {
			r.Propagators[sym] = kept
		} else {
			delete(r.Propagators, sym)
		}
	}
	r.keptUnits = keptUnits(r.Propagators)
}

// ReadsUnrowed reports whether the Dart package of the declaration is read, to leave out only what a row stands for: with
// ReadUnmodeled, when rivus ships the declaration. (The Go loader asks SkipsPackage.)
func (r *Rules) ReadsUnrowed(d Declaration) bool {
	return r.ReadsUnmodeled() && !d.User && strings.HasPrefix(d.Package, "package:")
}

// UnrowedDartPackages are the packages the Dart extractor is told to read for the rows to decide: those of ReadsUnrowed, and
// those of the types that rivus ships a declaration of. It has to know them because a function that it cannot read (an
// external constructor) must stay without a body there.
func (r *Rules) UnrowedDartPackages() []string {
	var out []string
	for _, d := range r.Declared {
		if r.ReadsUnrowed(d) {
			out = append(out, d.Package)
		}
	}
	for _, t := range r.DeclaredTypes {
		if pkg := UnitOf(t.Type); r.ReadsUnmodeled() && !t.User && strings.HasPrefix(pkg, "package:") {
			out = append(out, pkg)
		}
	}
	return out
}

// userDeclares reports whether a declaration that the user gave covers the unit.
func (r *Rules) userDeclares(unit string) bool {
	return slices.ContainsFunc(r.Declared, func(d Declaration) bool { return d.User && d.Covers(unit) })
}

// ReadsAnyway reports whether a set names the function, or its type, as one whose body is read although a row stands for it
// (only with ReadUnmodeled).
func (r *Rules) ReadsAnyway(name string) bool {
	for _, rs := range r.Sets {
		if slices.Contains(rs.ReadAnyway, name) || slices.Contains(rs.ReadAnyway, StripTypeArgs(name)) {
			return true
		}
		if slices.ContainsFunc(rs.ReadAnywayTypes, func(t string) bool {
			return TypeDeclaration{name: typeName(t)}.Matches(name)
		}) {
			return true
		}
	}
	return false
}
