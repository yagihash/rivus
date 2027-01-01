package taint

import (
	"slices"
	"strings"
	"testing"
)

// A write deeper than the access path depth, read by a callee that is given an address in the middle of the path
// (testdata/go/cases/fielddepth).
func TestFieldDepth(t *testing.T) { checkCase(t, "fielddepth") }

// What only a read that was cut finds says so, and nothing else does.
func TestFieldDepthCutNote(t *testing.T) {
	res, _ := runCase(t, "fielddepth")
	for _, f := range res.Findings {
		src := f.Source.Snippet
		tag := src[strings.Index(src, "@source(")+len("@source(") : len(src)-1]
		// the note of the caller's read: a callee that cuts its own read says so with its own name
		caller := map[string]string{"deep": "DeepF", "long": "LongF", "return": "ReturnF", "out": "OutF"}[tag]
		var got []string
		for _, u := range f.Uncertainties {
			if u.Kind == KindAccessPathTruncated && strings.Contains(u.Detail, "the value was read at") &&
				!strings.Contains(u.Detail, ".read") {
				got = append(got, u.Detail)
			}
		}
		if caller == "" && len(got) != 0 || caller != "" && !slices.ContainsFunc(got, func(d string) bool {
			return strings.Contains(d, "fielddepth."+caller+")")
		}) {
			t.Errorf("%s -> %s: notes of the caller's cut reads: %q", src, f.Sink.Snippet, got)
		}
	}
}
