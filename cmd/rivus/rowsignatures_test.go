package main

import (
	"testing"

	"github.com/yagihash/rivus/internal/model"
	"github.com/yagihash/rivus/internal/modelfile"
)

// Every signature that was asked about has to be answered, by a line that names it; other lines of the standard error are
// left.
func TestNoteRowSignatures(t *testing.T) {
	entry := func(function, signature string) modelfile.SignatureRow {
		return modelfile.SignatureRow{Signed: modelfile.Signed{Language: model.LangDart, Function: function, Signature: signature}}
	}
	// the same entry twice is asked once
	rows := []modelfile.SignatureRow{entry("package:a/a.dart#[]=", "void Function(int, String)"), entry("package:a/a.dart#[]=", "void Function(int, String)")}
	line := rowSignaturePrefix + `{"symbol":"package:a/a.dart#[]=","signature":"void Function(int, String)","result":"match","actual":[]}` + "\n"
	answer := func(symbol, signature, result string) string {
		return rowSignaturePrefix + `{"symbol":"` + symbol + `","signature":"` + signature + `","result":"` + result + `"}`
	}
	for name, c := range map[string]struct {
		stderr string
		fails  bool
	}{
		"among other lines":  {stderr: "warning\n" + line + line + "rivus-extract-stats: {}\n"},
		"no newline":         {stderr: line[:len(line)-1]},
		"no answer":          {stderr: "", fails: true},
		"not at the start":   {stderr: "x " + line, fails: true},
		"cut short":          {stderr: line + line[:len(line)-5], fails: true},
		"another row":        {stderr: line + answer("package:a/a.dart#f", "x", "match"), fails: true},
		"another signature":  {stderr: line + answer("package:a/a.dart#[]=", "x", "match"), fails: true},
		"an unknown result":  {stderr: answer("package:a/a.dart#[]=", "void Function(int, String)", "maybe"), fails: true},
		"nothing after it":   {stderr: line + rowSignaturePrefix, fails: true},
		"control characters": {stderr: line + rowSignaturePrefix + "\x1b[31m", fails: true},
	} {
		t.Run(name, func(t *testing.T) {
			o := withRun(analyzeOpts{})
			o.bundles = &ruleBundles{signatures: rows}
			if args := o.rowSignatureArgs(); len(args) != 3 {
				t.Errorf("arguments %q", args)
			}
			err := o.noteRowSignatures([]byte(c.stderr))
			want := 1
			if c.fails {
				want = 0
			}
			if (err != nil) != c.fails || len(o.dartAnswers) != want {
				t.Errorf("error %v, %d answers; want error %v, %d", err, len(o.dartAnswers), c.fails, want)
			}
		})
	}
}
