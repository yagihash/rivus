package report

import (
	"sort"
	"strings"

	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/sites"
	"github.com/yagihash/rivus/internal/taint"
)

// CallbackParamUnresolved is the registrations whose handler was not found.
type CallbackParamUnresolved struct {
	Count int                           `json:"count"`
	Sites []CallbackParamUnresolvedSite `json:"sites"`
}

// CallbackParamUnresolvedSite is one call.
type CallbackParamUnresolvedSite struct {
	// Func is the function that makes the call, Symbol the function that is called (the one the rule names).
	Func     string      `json:"func"`
	Position ir.Position `json:"position"`
	Symbol   string      `json:"symbol"`
}

// callbackParamUnresolved lists the notes that say that the handler of a registration was not found.
func callbackParamUnresolved(us []*taint.Uncertainty) *CallbackParamUnresolved {
	var out []CallbackParamUnresolvedSite
	for _, u := range us {
		if u.Kind == taint.KindUnresolvedCallee && strings.HasPrefix(u.Detail, sites.CallbackUnresolvedPrefix) {
			out = append(out, CallbackParamUnresolvedSite{Func: u.Func, Position: u.Position, Symbol: u.Symbol})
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
	return &CallbackParamUnresolved{Count: len(w), Sites: w}
}
