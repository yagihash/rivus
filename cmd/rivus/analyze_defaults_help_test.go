package main

import (
	"bytes"
	"flag"
	"strings"
	"testing"
)

// -k and -dep-k write their defaults in the usage text; flag must not add a second "(default N)".
func TestAnalyzeKDefaultShownOnce(t *testing.T) {
	o := newAnalyzeOpts()
	fs := flag.NewFlagSet("analyze", flag.ContinueOnError)
	o.register(fs)
	var buf bytes.Buffer
	fs.SetOutput(&buf)
	fs.PrintDefaults()
	for _, name := range []string{"-k ", "-dep-k "} {
		found := false
		for _, line := range strings.Split(buf.String(), "\n") {
			if strings.HasPrefix(line, "  "+name) {
				found = true
			}
		}
		if !found {
			t.Fatalf("no %s flag in the usage", name)
		}
	}
	lines := strings.Split(buf.String(), "\n")
	for i, line := range lines {
		if strings.HasPrefix(line, "  -k ") || strings.HasPrefix(line, "  -dep-k ") {
			if i+1 >= len(lines) {
				t.Fatalf("%q has no usage line after it", strings.TrimSpace(line))
			}
			if n := strings.Count(lines[i+1], "(default "); n != 1 {
				t.Errorf("%q: %d times \"(default \":\n%s", strings.TrimSpace(line), n, lines[i+1])
			}
		}
	}
	if o.k != 3 || o.depK != 2 {
		t.Errorf("defaults k=%d depK=%d, want 3 and 2", o.k, o.depK)
	}
}
