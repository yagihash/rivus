package model

import (
	"slices"
	"strings"
)

// By default a declaration of a package or a type takes out the bodies of all its functions, and a function of it that has no
// row is assumed to pass what it is given (with a note). With ReadUnmodeled, a declaration that is shipped with rivus takes out
// only the bodies that a row stands for: a Go or Dart function with no sanitizer and no propagator row is read, and so is one
// whose rows are all for another signature than the one that the version in use has (the entry is left out as the files are
// layered, modelfile.Options.Mismatched). What the user declared, by a rule file
// or by a flag, is left out as before, and so is what cannot be read (cgo, assembly, a Dart external function, a dependency
// that the flags leave out). Rust is not read this way.

// ReadUnmodeled switches the reading of the functions that no row stands for on. Call it before the code is read.
func (r *Rules) ReadUnmodeled() { r.readUnmodeled = true }

// ReadsUnmodeled reports whether ReadUnmodeled was called.
func (r *Rules) ReadsUnmodeled() bool { return r != nil && r.readUnmodeled }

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
		if slices.ContainsFunc(rs.ReadAnywayTypes, func(t string) bool { return TypeCovers(t, name) }) {
			return true
		}
	}
	return false
}
