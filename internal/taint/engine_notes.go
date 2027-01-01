package taint

import (
	"sort"
	"strings"

	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/sg"
)

// errorFunctions are the functions that the load says hold a compile error (a load error with Func), with the first
// message and the number of them.
func (e *Engine) errorFunctions() map[string]string {
	e.loadOnce.Do(e.indexLoadErrors)
	return e.errFuncs
}

func (e *Engine) indexLoadErrors() {
	e.recovered = map[string]string{}
	for _, le := range e.loadErrors {
		if le.Unread && strings.HasPrefix(le.Message, ir.SyntaxErrorPrefix) {
			e.recovered[le.Package] = le.Message
		}
	}
	e.errFuncs = map[string]string{}
	count := map[string]int{}
	for _, le := range e.loadErrors {
		if le.Func == "" {
			continue
		}
		count[le.Func]++
		if _, ok := e.errFuncs[le.Func]; !ok {
			e.errFuncs[le.Func] = le.Message
		}
	}
	for fn, n := range count {
		if n > 1 {
			e.errFuncs[fn] += " (" + itoa(n) + " errors in the function)"
		}
	}
}

// recoveredFiles are the files that the load says were read on a tree that is not what their text says (a syntax
// error: the load error is unread, its package is the file, and its message starts with "syntax_error:"), with the
// message.
func (e *Engine) recoveredFiles() map[string]string {
	e.loadOnce.Do(e.indexLoadErrors)
	return e.recovered
}

// numericStopRecords turns what the analyses of the functions saw into one record for each
// source site. A stop that happens inside a callee, on the symbolic data of its parameter, is
// not seen: it is seen only when the callee is given the data itself.
// The record keeps the place of the first function only (a.first); Candidates lists up to ten of the functions (the first one
// included) without a place of their own, so a reader that wants the place of a given function's stop cannot get it from here.
func (e *Engine) numericStopRecords() []*Uncertainty {
	type agg struct {
		symbol, label string
		sites         map[string]bool
		funcs         []string
		first         ir.Pos
		fn            string
	}
	by := map[string]*agg{}
	fns := make([]*sg.Func, 0, len(e.states))
	for fn := range e.states {
		fns = append(fns, fn)
	}
	sort.Slice(fns, func(i, j int) bool {
		if fns[i].Dep != fns[j].Dep {
			return !fns[i].Dep // the code of the project first
		}
		return fns[i].ID < fns[j].ID
	})
	for _, fn := range fns {
		stops := e.states[fn].numericStops
		origins := make([]string, 0, len(stops))
		for o := range stops {
			origins = append(origins, o)
		}
		sort.Strings(origins)
		for _, origin := range origins {
			st := stops[origin]
			symbol := ""
			if site := e.sites.ByID[origin]; site != nil {
				symbol = site.Symbol
			}
			// One record for each kind of source (a request type is a source in every function that takes
			// one: a record for each of them says the same thing a hundred times)
			key := symbol + "|" + st.label
			a := by[key]
			if a == nil {
				a = &agg{symbol: symbol, label: st.label, sites: map[string]bool{}, first: st.pos, fn: e.funcID(fn)}
				by[key] = a
			}
			a.sites[origin] = true
			if len(a.funcs) < 10 {
				a.funcs = append(a.funcs, e.funcID(fn))
			}
		}
	}
	keys := make([]string, 0, len(by))
	for k := range by {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	var out []*Uncertainty
	for _, k := range keys {
		a := by[k]
		u := newUncertainty(KindNumericStop, "numeric_stop: the data of this source (label "+a.label+", "+itoa(len(a.sites))+" source sites) became a number or a bool, "+
			"which are not followed (-numeric-taint follows them); a sink that takes a size or a count is not reached by it. A stop inside a function "+
			"that is given the data only through its parameters is not recorded here", a.symbol)
		u.Func = a.fn
		u.pos = a.first
		u.Candidates = a.funcs
		e.fill(u)
		out = append(out, u)
	}
	return out
}

// depK is the access path depth of the functions of the dependencies.
func (e *Engine) depK() int {
	if e.opts.DepK > 0 {
		return e.opts.DepK
	}
	return e.opts.K
}

func (e *Engine) noteCoarsened(fn *sg.Func, truncated, widened bool) {
	why := ""
	switch {
	case truncated && widened:
		why = "access paths cut at depth k, and the cells of a parameter merged"
	case truncated:
		why = "access paths cut at depth k"
	default:
		why = "the cells of a parameter merged into the whole of it"
	}
	e.mu.Lock()
	e.coarsened[fn] = why
	e.mu.Unlock()
}

// noteCapMerged records that the cells of fn lost the part of a captured value by a merge.
func (e *Engine) noteCapMerged(fn *sg.Func) {
	e.mu.Lock()
	e.capMerged[fn] = true
	e.mu.Unlock()
}

// noteGuardLimit records the function of the analysis s, whose summary is sum, when guards were left out of a flow of it
// (capGuards) and they matter: taint is told apart by them only where something is sanitized, or a source's own label is
// returned. Every analysis asks: the one of the function and those with what a call gives it (specOf).
func (e *Engine) noteGuardLimit(s *state, sum *Summary) {
	if !s.guardOverflow || !sanitizes(sum) {
		return
	}
	fn := s.fn
	e.mu.Lock()
	e.guardLimit[fn] = true
	e.mu.Unlock()
}

// summaryOf is the summary of a function that has been analysed, or nil.
func (e *Engine) summaryOf(fn *sg.Func) *Summary {
	e.mu.RLock()
	defer e.mu.RUnlock()
	return e.summaries[fn]
}

// sanitizes reports whether the summary has a flow that passes a sanitizer
// or carries a label of a source.
func sanitizes(sum *Summary) bool {
	for _, o := range sum.Outputs {
		for _, oe := range o.Elems {
			if oe.E.Kind == Real && !oe.E.unchecked() || oe.E.Mods() != "" {
				return true
			}
		}
	}
	for _, sr := range sum.Sinks {
		if sr.Elem.Mods() != "" {
			return true
		}
	}
	return false
}

func (e *Engine) noteNotConverged(fn *sg.Func) {
	id := e.funcID(fn)
	e.mu.Lock()
	if !e.notConvergedSet[id] {
		if e.notConvergedSet == nil {
			e.notConvergedSet = map[string]bool{}
		}
		e.notConvergedSet[id] = true
		e.notConverged = append(e.notConverged, id)
	}
	e.mu.Unlock()
}
