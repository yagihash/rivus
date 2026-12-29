package main

import (
	"bytes"
	"encoding/json"
	"flag"
	"testing"

	"github.com/yagihash/rivus/internal/report"
)

// The report of an analysis, with and without findings and at each -detail, is written as json.Encoder writes it.
func TestReportsAreWrittenAsTheEncoderWritesThem(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		dir      string
		findings bool
	}{
		{"../../testdata/go", true},
		{"../../testdata/go-unwrap", false},
	} {
		fs := flag.NewFlagSet("analyze", flag.ContinueOnError)
		o := withRun(analyzeOpts{})
		o.register(fs)
		if err := fs.Parse([]string{"-C", c.dir}); err != nil {
			t.Fatal(err)
		}
		rep, err := o.analyze([]string{"./..."})
		if err != nil {
			t.Fatal(err)
		}
		if got := len(rep.Findings) > 0; got != c.findings {
			t.Fatalf("%s: findings %v, want %v: the test needs both kinds", c.dir, got, c.findings)
		}
		for _, detail := range report.DetailLevels {
			r, err := rep.WithDetail(detail)
			if err != nil {
				t.Fatal(err)
			}
			var want, got bytes.Buffer
			enc := json.NewEncoder(&want)
			enc.SetIndent("", "  ")
			enc.SetEscapeHTML(false)
			if err := enc.Encode(r); err != nil {
				t.Fatal(err)
			}
			if err := writeJSON(&got, r); err != nil {
				t.Fatal(err)
			}
			if !bytes.Equal(got.Bytes(), want.Bytes()) {
				t.Errorf("%s -detail %s: %d bytes, want the %d bytes of the encoder", c.dir, detail, got.Len(), want.Len())
			}
		}
	}
}
