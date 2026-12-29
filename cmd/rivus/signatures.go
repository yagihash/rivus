package main

import (
	"cmp"
	"fmt"
	"go/types"
	"io"
	"slices"
	"strings"

	"golang.org/x/tools/go/packages"

	"github.com/yagihash/rivus/internal/model"
	"github.com/yagihash/rivus/internal/modelfile"
	"github.com/yagihash/rivus/internal/report"
	"github.com/yagihash/rivus/internal/sigcheck"
)

// goSignature is what the types of a Go program say of a signed entry.
type goSignature struct {
	result sigcheck.Result
	reason string   // of sigcheck.Undecided
	actual []string // of sigcheck.Mismatch
}

// judgeSignature holds the signature of an entry against the program. An entry for every major of a module (/v*) is held
// against each major that the program has: it is left out only where none has the type.
func judgeSignature(ix *sigcheck.Index, s modelfile.Signed) goSignature {
	symbols := []string{s.Function}
	if model.HasMajorWildcard(s.Function) {
		symbols = nil
		for _, major := range model.MajorsIn(s.Function, ix.Paths()) {
			symbols = append(symbols, model.ConcreteMajor(s.Function, major))
		}
	}
	out := goSignature{result: sigcheck.NotFound}
	for _, symbol := range symbols {
		result, reason := ix.Judge(symbol, s.Signature)
		switch {
		case result == sigcheck.NotFound:
			continue
		case out.result == sigcheck.NotFound:
			out.result, out.reason = result, reason
		case out.result != result:
			return goSignature{result: sigcheck.Undecided, reason: report.SignatureMajors}
		}
		if result == sigcheck.Mismatch {
			out.actual = append(out.actual, ix.Types(symbol)...)
		}
	}
	slices.Sort(out.actual)
	out.actual = slices.Compact(out.actual)
	return out
}

// checkGoSignatures holds the signed entries against the types of the loaded packages, and where one does not fit,
// layers the files again without it and makes rules anew. A run without such an entry does nothing here.
func (c *common) checkGoSignatures(rules *model.Rules, pkgs []*packages.Package) error {
	signed := c.bundles.signaturesOf(model.LangGo)
	if len(signed) == 0 {
		return nil
	}
	roots := make([]*types.Package, 0, len(pkgs))
	for _, pkg := range pkgs {
		if pkg.Types != nil {
			roots = append(roots, pkg.Types)
		}
	}
	// the index is not kept: one that a long-lived value holds makes the work of the self-analysis grow
	ix := sigcheck.NewIndex(roots)
	c.goSignatures, c.mismatched = map[modelfile.Signed]goSignature{}, nil
	for _, row := range signed {
		j := judgeSignature(ix, row.Signed)
		c.goSignatures[row.Signed] = j
		if j.result == sigcheck.Mismatch {
			if c.mismatched == nil {
				c.mismatched = map[modelfile.Signed]bool{}
			}
			c.mismatched[row.Signed] = true
		}
	}
	if c.mismatched == nil {
		return nil
	}
	c.relaid = true
	return c.relayRules(rules)
}

// signatureChecks are the signed entries that were not found to fit, in the order of their places. read are the languages
// that the run read (nil: the program is an IR file), typed says that the Go code was read with its types.
func (c *common) signatureChecks(read []string, typed bool) []report.SignatureCheck {
	if c.bundles == nil {
		return nil
	}
	var out []report.SignatureCheck
	for _, row := range c.bundles.signatures {
		if read != nil && !slices.Contains(read, row.Language) {
			continue
		}
		check := report.SignatureCheck{Result: report.SignatureUnverified, Language: row.Language, Symbol: row.Function,
			File: row.File.Name, Line: row.Line, Signature: row.Signature}
		switch {
		case row.Language != model.LangGo:
			check.Reason = report.SignatureLanguage
		case !typed:
			check.Reason = report.SignatureNoTypes
		default:
			switch j := c.goSignatures[row.Signed]; j.result {
			case sigcheck.Mismatch:
				check.Result, check.Actual = report.SignatureMismatch, j.actual
			case sigcheck.Undecided:
				check.Reason = j.reason
			default:
				continue // it fits, or the program does not have the function
			}
		}
		out = append(out, check)
	}
	slices.SortFunc(out, func(a, b report.SignatureCheck) int {
		return cmp.Or(strings.Compare(a.File, b.File), cmp.Compare(a.Line, b.Line))
	})
	return out
}

// noteSignatureChecks tells on w, a line for each, the signed entries that were not found to fit.
func noteSignatureChecks(w io.Writer, checks []report.SignatureCheck) {
	for _, s := range checks {
		line := fmt.Sprintf("%s:%d: the entry of %s is used, but its signature %s was not checked (%s); summary.signature_checks", s.File, s.Line, s.Symbol, s.Signature, s.Reason)
		if s.Result == report.SignatureMismatch {
			line = fmt.Sprintf("%s:%d: the entry of %s is not used: it says signature %s, the function has %s; summary.signature_checks", s.File, s.Line, s.Symbol, s.Signature, strings.Join(s.Actual, " and "))
		}
		// a file of the project writes the names and the type: all on one line, without control characters
		fmt.Fprintf(w, "rivus: %s\n", sanitizeForTerminal([]byte(strings.ReplaceAll(line, "\n", " "))))
	}
}
