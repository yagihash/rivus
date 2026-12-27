package model

import (
	"go/types"

	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/sigcheck"
)

// GoProgram is what Fit reads of a Go program that was loaded and converted to the IR, besides the header (goir.Converted).
type GoProgram interface {
	Resolver
	// CallResolver is part of it, and not only asked of the Resolver when it has it (Expand): a program that cannot answer
	// would leave out what a row with marker_call says, without a word.
	CallResolver
	// PackagePaths are the import paths of the packages of the program, the dependencies included.
	PackagePaths() []string
	// TypesPackages are the same packages with their types. It is read only for rules that read the unmodeled functions.
	TypesPackages() []*types.Package
}

// Fit makes the rules fit the program that was read: the rows that stand for implementations, major versions and instances
// are made, and what the rules name is renamed to the names of the program. It is the one place that says in which order, and
// whatever analyses a program with rules calls it once, after every rule set is in them: rules that are made anew (a pack
// added after the read) are fitted as a whole. The rows of extends: are not made here (ExpandSubtypes, which analyze and
// sites call next: it names its rows by the methods that the program has). code is the program or its header. prog is nil for a program that is not Go.
//
// The outcome of the rows of match: implementations is returned, also with an error. The error is that of Validate, which is
// asked for Go only, where the copies of the rows can disagree where the rows did not. It is asked before the renaming: rows
// that only the aliases of another language of the program give one name are not refused, as in a program without Go.
func (r *Rules) Fit(code *ir.Program, prog GoProgram, maxImpl int) ([]Expansion, error) {
	var out []Expansion
	if prog != nil {
		// before DropMismatched and ExpandInstances, which read the rows by the names that have the major
		r.ExpandMajors(prog.PackagePaths())
		out = r.Expand(prog, maxImpl)
		// after Expand: the rows that it added may be for another signature than the program's (ReadUnmodeled)
		if r.ReadsUnmodeled() {
			// the index is made here and not kept from the load: see DropMismatched
			r.DropMismatched(sigcheck.NewIndex(prog.TypesPackages()))
		}
		// after Expand: its rows are named by the interface, and a row without type arguments is made for each instance
		r.ExpandInstances(code.InstancesWithCanonical())
		// after every copy is made and every row that does not fit is dropped, and before Validate, which would refuse a
		// row for what a copy that does not stay says
		r.preferOwnRows()
		if err := r.Validate(); err != nil {
			return out, err
		}
	}
	// after every row is made: the copies are renamed like the rows they are made of
	if len(code.TypeAliases) > 0 {
		r.Canonicalize(code.CanonType())
	}
	return out, nil
}
