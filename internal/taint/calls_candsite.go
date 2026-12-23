package taint

import (
	"slices"
	"sort"
	"sync"

	"github.com/yagihash/rivus/internal/sg"
)

// candSite is what the calls of a function value at one call site share. The candidates of a site are set before the
// analysis, and one site is analysed many times (every pass, every analysis with function values given), so what
// depends on the whole list is made once: a call then costs what it applies, not the number of candidates. Nothing
// writes to it once it is made.
type candSite struct {
	// ids are the candidates sorted; the notes of the site hold this list itself (shared), not a copy
	ids []string
	// at are the places of each candidate in Callee.ValueCands, ascending
	at map[string][]int
	// byParam are the places in Callee.ValueCands by the parameter they came through (ir.ValueCand.Param), ascending
	byParam map[int][]int
}

// candSite is the table of the call site, made by the first call that asks for it.
func (e *Engine) candSite(in *sg.Instr) *candSite {
	f, ok := e.candSites.Load(in)
	if !ok {
		f, _ = e.candSites.LoadOrStore(in, sync.OnceValue(func() *candSite {
			cands := in.Callee.ValueCands
			e.candidatesExamined.Add(int64(len(cands)))
			c := &candSite{ids: make([]string, len(cands)), at: make(map[string][]int, len(cands)), byParam: map[int][]int{}}
			for i, vc := range cands {
				id := string(vc.ID)
				c.ids[i] = id
				c.at[id] = append(c.at[id], i)
				c.byParam[vc.Param] = append(c.byParam[vc.Param], i)
			}
			sort.Strings(c.ids)
			return c
		}))
	}
	return f.(func() *candSite)()
}

// shared is the sorted candidates for a note. Its capacity is its length, so that an append to the note's list copies.
func (c *candSite) shared() []string { return slices.Clip(c.ids) }

// ofOrigin are the places of the candidates that are among the functions of the origin, ascending: the order in which
// the candidates are applied does not depend on the origin's.
func (c *candSite) ofOrigin(o *originSet) []int {
	var out []int
	for _, a := range o.alts {
		out = append(out, c.at[a.id]...)
	}
	slices.Sort(out)
	return slices.Compact(out)
}

// intersect is the values of a that are in b; both are ascending.
func intersect(a, b []int) []int {
	var out []int
	for _, v := range a {
		if _, ok := slices.BinarySearch(b, v); ok {
			out = append(out, v)
		}
	}
	return out
}
