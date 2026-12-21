package taint

import (
	"sort"
	"strings"
)

// modelStopCounts gathers the places where models removed taint (state.suppressed) into one row for each model.
type modelStopCounts map[string]*ModelStop

func (m modelStopCounts) add(sp *Suppression) {
	k := strings.Join([]string{sp.Model.Symbol, sp.Model.Role, sp.Model.Origin}, "|")
	row := m[k]
	if row == nil {
		row = &ModelStop{Symbol: sp.Model.Symbol, Role: sp.Model.Role, Origin: sp.Model.Origin}
		m[k] = row
	}
	row.Sites++
	for _, l := range sp.Labels {
		row.Labels = addSorted(row.Labels, l)
	}
	for _, o := range sp.Origins {
		row.Origins = addSorted(row.Origins, o)
	}
}

// list returns the rows sorted by symbol, role and origin; nil when no model removed anything.
func (m modelStopCounts) list() []ModelStop {
	if len(m) == 0 {
		return nil
	}
	out := make([]ModelStop, 0, len(m))
	for _, r := range m {
		out = append(out, *r)
	}
	sort.Slice(out, func(i, j int) bool {
		a, b := out[i], out[j]
		if a.Symbol != b.Symbol {
			return a.Symbol < b.Symbol
		}
		if a.Role != b.Role {
			return a.Role < b.Role
		}
		return a.Origin < b.Origin
	})
	return out
}
