package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"slices"

	"github.com/yagihash/rivus/internal/model"
)

// rowMismatchPrefix is what a line of the standard error of the Dart extractor starts with, when it says that a row it was
// given (--row-signature) is for another type than the one the function has.
const rowMismatchPrefix = "rivus-row-mismatch: "

// listRowSignatures sets the signatures that the Dart extractor is to check, with readUnmodeled: those of the rules, and those
// of every Dart pack that rivus ships, because most packs are added after the code is read (finishRules).
func (o *analyzeOpts) listRowSignatures(rules *model.Rules, langs []string) error {
	o.rowSignatures, o.rowMismatches = nil, nil
	if !o.readUnmodeled || !slices.Contains(langs, langDart) {
		return nil
	}
	sets := slices.Clone(rules.Sets)
	if !o.noBuiltin {
		shipped, err := loadShippedPacks(o.scope)
		if err != nil {
			return err
		}
		for _, p := range shipped {
			rs, err := p.RuleSet()
			if err != nil {
				return err
			}
			sets = append(sets, rs)
		}
	}
	o.rowSignatures = model.DartRowSignatures(sets)
	return nil
}

// rowSignatureArgs are the flags that hand the signatures to the extractor.
func (o *analyzeOpts) rowSignatureArgs() []string {
	var args []string
	for _, s := range o.rowSignatures {
		args = append(args, "--row-signature", s.Symbol, s.Signature)
	}
	return args
}

// noteRowMismatches reads what the extractor said of the signatures on its standard error. The standard error carries other
// lines too; one with the prefix that is not a row that was asked about is an error, so that no row is kept or dropped in
// silence.
func (o *analyzeOpts) noteRowMismatches(stderr []byte) error {
	if len(o.rowSignatures) == 0 {
		return nil
	}
	for line := range bytes.Lines(stderr) {
		rest, ok := bytes.CutPrefix(line, []byte(rowMismatchPrefix))
		if !ok {
			continue
		}
		var s model.RowSignature
		if err := json.Unmarshal(rest, &s); err != nil || !slices.Contains(o.rowSignatures, s) {
			return fmt.Errorf("a line of signature mismatch names no row that was asked about: %s", sanitizeForTerminal(bytes.TrimSpace(line)))
		}
		if o.rowMismatches == nil {
			o.rowMismatches = map[model.RowSignature]bool{}
		}
		o.rowMismatches[s] = true
	}
	return nil
}
