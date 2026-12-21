package report

import (
	"sort"
	"strings"

	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/taint"
)

// UnresolvedSites are the calls at which a row of a rule names a function that was not found.
type UnresolvedSites struct {
	Count int              `json:"count"`
	Sites []UnresolvedSite `json:"sites"`
}

// UnresolvedSite is one call.
type UnresolvedSite struct {
	// Func is the function that makes the call, Symbol the function that is called (the one the rule names).
	Func     string      `json:"func"`
	Position ir.Position `json:"position"`
	Symbol   string      `json:"symbol"`
}

// unresolvedSites lists the calls of the unresolved_callee notes whose detail starts with prefix.
func unresolvedSites(us []*taint.Uncertainty, prefix string) *UnresolvedSites {
	var out []UnresolvedSite
	for _, u := range us {
		if u.Kind == taint.KindUnresolvedCallee && strings.HasPrefix(u.Detail, prefix) {
			out = append(out, UnresolvedSite{Func: u.Func, Position: u.Position, Symbol: u.Symbol})
		}
	}
	if len(out) == 0 {
		return nil
	}
	sort.Slice(out, func(i, j int) bool {
		a, b := out[i], out[j]
		if a.Position.File != b.Position.File {
			return a.Position.File < b.Position.File
		}
		if a.Position.Line != b.Position.Line {
			return a.Position.Line < b.Position.Line
		}
		if a.Position.Column != b.Position.Column {
			return a.Position.Column < b.Position.Column
		}
		if a.Func != b.Func {
			return a.Func < b.Func
		}
		return a.Symbol < b.Symbol
	})
	// the same call can be noted once for each analysis of its function: one entry for a place
	w := out[:1]
	for _, s := range out[1:] {
		if s != w[len(w)-1] {
			w = append(w, s)
		}
	}
	return &UnresolvedSites{Count: len(w), Sites: w}
}
