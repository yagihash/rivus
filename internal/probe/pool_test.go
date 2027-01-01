package probe

import (
	"slices"
	"strings"
	"testing"
)

// A flow that only goes into a pool that nobody else can take from is not "not in the row": it is not confirmed, and it
// says why. What is also kept elsewhere, or put where another
// package can take it, is still "not in the row".
func TestUnconfirmedWays(t *testing.T) {
	r := probeLib(t, Config{Packages: []string{"example.com/lib"}})
	got := map[string]FuncReport{}
	for _, f := range r.Funcs {
		got[strings.Replace(f.Symbol, "example.com/lib.", "", 1)] = f
	}
	for name, want := range map[string]struct {
		entry  string
		reason string
	}{
		"Scratch":            {"arg0>global example.com/lib.scratch: cannot confirm", onlyScratch},
		"Classed":            {"arg0>global example.com/lib.pools: cannot confirm", onlyScratch},
		"Share":              {"arg0>global example.com/lib.Shared: not in the row", ""},
		"Remember":           {"arg0>global example.com/lib.Last: not in the row", ""},
		"Discard":            {"arg0>global example.com/lib.sink: cannot confirm", onlyUnread},
		"Publish":            {"arg0>global example.com/lib.Sink: not in the row", ""},
		"Stash":              {"arg0>global example.com/lib.looked: not in the row", ""},
		"(*Pooled).Work":     {"arg0>recv: cannot confirm", onlyScratch},
		"(*Pooled).Behind":   {"arg0>recv: cannot confirm", onlyScratch},
		"(*Pooled).Lend":     {"arg0>recv: not in the row", ""},
		"(*Pooled).Keep":     {"arg0>recv: not in the row", ""},
		"(*Pooled).Said":     {"arg0>recv: match", ""},
		"(*Embeds).Promoted": {"arg0>recv: not in the row", ""},
	} {
		f, ok := got[name]
		if !ok {
			t.Errorf("%s: not reported", name)
			continue
		}
		i := slices.Index(lines(f), want.entry)
		if i < 0 {
			t.Errorf("%s: %q does not have %q", name, lines(f), want.entry)
			continue
		}
		if e := f.Entries[i]; e.Reason != want.reason {
			t.Errorf("%s: reason %q, want %q", name, e.Reason, want.reason)
		}
	}
	// the kinds of uncertainty on the way are told with a flow that the rows do not say
	scratch := got["Scratch"].Entries
	if len(scratch) != 1 || !slices.Contains(scratch[0].Notes, "container_element_imprecision") {
		t.Errorf("notes of Scratch: %+v", scratch)
	}
}
