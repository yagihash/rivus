package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"slices"

	"github.com/yagihash/rivus/internal/model"
	"github.com/yagihash/rivus/internal/modelfile"
	"github.com/yagihash/rivus/internal/sigcheck"
)

// rowSignaturePrefix is what a line of the standard error of the Dart extractor starts with, when it says what the program
// says of a signature it was given (--row-signature).
const rowSignaturePrefix = "rivus-row-signature: "

// dartAnswer is what such a line says. Result is a name of SignatureCheck (extractor/dart/lib/signature.dart).
type dartAnswer struct {
	Symbol    string   `json:"symbol"`
	Signature string   `json:"signature"`
	Result    string   `json:"result"`
	Actual    []string `json:"actual"`
}

// dartUnreadable is the Result of a signature that Dart does not read as a function type.
const dartUnreadable = "unreadable"

// dartJudgements are the other results, as judgements.
var dartJudgements = map[string]judgement{
	"match":      {result: sigcheck.Match},
	"mismatch":   {result: sigcheck.Mismatch},
	"notFound":   {result: sigcheck.NotFound},
	"typeErrors": {result: sigcheck.Undecided, reason: sigcheck.TypeErrors},
}

// askedSignatures are the signed Dart entries that the extractor is to judge, each pair of a symbol and a signature once.
func (c *common) askedSignatures() []modelfile.Signed {
	var out []modelfile.Signed
	for _, row := range c.bundles.signaturesOf(model.LangDart) {
		if !slices.Contains(out, row.Signed) {
			out = append(out, row.Signed)
		}
	}
	return out
}

// rowSignatureArgs are the flags that hand the signatures to the extractor.
func (o *analyzeOpts) rowSignatureArgs() []string {
	var args []string
	for _, s := range o.askedSignatures() {
		args = append(args, "--row-signature", s.Function, s.Signature)
	}
	return args
}

// noteRowSignatures reads what the extractor said of the signatures on its standard error, which carries other lines too.
// Every signature that was asked about has to be answered: a line that answers none, or says a result that is not known,
// is an error, and so is a signature without an answer, so that no entry is kept or left out in silence.
func (o *analyzeOpts) noteRowSignatures(stderr []byte) error {
	o.dartAnswers = nil
	asked := o.askedSignatures()
	if len(asked) == 0 {
		return nil
	}
	answers := map[modelfile.Signed]dartAnswer{}
	for line := range bytes.Lines(stderr) {
		rest, ok := bytes.CutPrefix(line, []byte(rowSignaturePrefix))
		if !ok {
			continue
		}
		var a dartAnswer
		err := json.Unmarshal(rest, &a)
		s := modelfile.Signed{Language: model.LangDart, Function: a.Symbol, Signature: a.Signature}
		if _, known := dartJudgements[a.Result]; err != nil || !slices.Contains(asked, s) || !known && a.Result != dartUnreadable {
			return fmt.Errorf("a line about a signature answers nothing that was asked: %s", sanitizeForTerminal(bytes.TrimSpace(line)))
		}
		answers[s] = a
	}
	if len(answers) < len(asked) {
		return fmt.Errorf("%d of %d signatures got no answer (`rivus setup dart` builds the extractor of this rivus again)", len(asked)-len(answers), len(asked))
	}
	o.dartAnswers = answers
	return nil
}

// judgeDartSignatures turns the answers of the extractor into judgements (useJudgements). A signature that Dart does not
// read is refused with the place of its entry.
func (o *analyzeOpts) judgeDartSignatures(rules *model.Rules) error {
	if len(o.dartAnswers) == 0 {
		return nil
	}
	judged := map[modelfile.Signed]judgement{}
	for _, row := range o.bundles.signaturesOf(model.LangDart) {
		a := o.dartAnswers[row.Signed]
		if a.Result == dartUnreadable {
			msg := fmt.Sprintf("%s:%d: %s: signature %q does not read as a type of Dart: write it as a function type, such as `String Function(int)`",
				row.File.Name, row.Line, modelfile.CodeSignatureSyntax, row.Signature)
			return fmt.Errorf("%s", sanitizeForTerminal([]byte(msg)))
		}
		j := dartJudgements[a.Result]
		j.actual = a.Actual
		judged[row.Signed] = j
	}
	return o.useJudgements(rules, judged)
}
