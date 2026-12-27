package main

import (
	"testing"

	"github.com/yagihash/rivus/internal/model"
)

// A line of mismatch drops a row, so it has to name one that was asked about; other lines of the standard error are left.
func TestNoteRowMismatches(t *testing.T) {
	asked := model.RowSignature{Symbol: "package:a/a.dart#[]=", Signature: "void Function(int, String)"}
	line := rowMismatchPrefix + `{"symbol":"package:a/a.dart#[]=","signature":"void Function(int, String)"}` + "\n"
	for name, c := range map[string]struct {
		stderr string
		want   int
		fails  bool
	}{
		"among other lines":  {stderr: "warning\n" + line + line + "rivus-extract-stats: {}\n", want: 1},
		"no newline":         {stderr: line[:len(line)-1], want: 1},
		"nothing":            {stderr: ""},
		"not at the start":   {stderr: "x " + line},
		"cut short":          {stderr: line[:len(line)-5], fails: true},
		"another row":        {stderr: rowMismatchPrefix + `{"symbol":"package:a/a.dart#f","signature":"x"}`, fails: true},
		"another signature":  {stderr: rowMismatchPrefix + `{"symbol":"package:a/a.dart#[]=","signature":"x"}`, fails: true},
		"nothing after it":   {stderr: rowMismatchPrefix, fails: true},
		"control characters": {stderr: rowMismatchPrefix + "\x1b[31m", fails: true},
	} {
		t.Run(name, func(t *testing.T) {
			o := withRun(analyzeOpts{})
			o.rowSignatures = []model.RowSignature{asked}
			err := o.noteRowMismatches([]byte(c.stderr))
			if (err != nil) != c.fails || len(o.rowMismatches) != c.want {
				t.Errorf("error %v, %d rows; want error %v, %d rows", err, len(o.rowMismatches), c.fails, c.want)
			}
		})
	}
}
