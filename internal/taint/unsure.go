package taint

import (
	"sort"

	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/model"
	"github.com/yagihash/rivus/internal/sg"
)

// What is passed to a call that is not read may reach anywhere or nowhere, and data that becomes a number or a bool is
// not followed. With Options.TrackUnread a summary says which parameters that happens to, in the function or in what it
// calls, so that the absence of a flow from them is not read as a fact. The notes of the analysis do not say it: they are not kept for the functions of dependencies.

// IsNumberOrBool says whether the value is a number or a bool as a whole: without -numeric-taint taint stops there, but
// for a character (IsCharacterType), which -char-taint follows.
func IsNumberOrBool(v *sg.Value) bool { return v.Class == ir.ClassNumber || v.Class == ir.ClassBool }

// unsureParams is Summary.Unsure: with Options.TrackUnread, what markUnread and markUnreadThrough recorded, the
// parameters whose data stopped at a number or a bool (numStopped, also one that has another flow, which
// Summary.NumberStopped leaves out), and, unless numbers are followed, the parameters that are a number or a bool
// themselves: taint starts no flow there. All of them when a function that is called is held in a global variable and is
// not known (ir.UnresolvedGlobal), here or in what is called: what it reads is not told by what it is given.
func (s *state) unsureParams() []int {
	if !s.eng.opts.TrackUnread {
		return nil
	}
	for p := range s.numStopped {
		s.addUnsure(p)
	}
	if !s.eng.opts.NumericTaint {
		for i, p := range s.fn.Params {
			if IsNumberOrBool(p) {
				s.addUnsure(i)
			}
		}
	}
	if s.unresolved[ir.UnresolvedGlobal] {
		for i := range s.fn.Params {
			s.addUnsure(i)
		}
	}
	return sortedKeys(s.unsure)
}

// markUnread records the parameters of this function whose data is among the operands of a call that is not read.
func (s *state) markUnread(cc *callCtx) {
	if !s.eng.opts.TrackUnread {
		return
	}
	for _, f := range s.flatten(valuesLocs(s, cc.argv())) {
		if f.E.Kind == Param {
			s.addUnsure(int(f.E.Param))
		}
	}
}

// markUnreadParsed records the parameters whose data a model row reads into a struct that it sends nothing to: the row
// sends data to other results only (time.Parse: to the error), so the struct may hold data that is not followed.
func (s *state) markUnreadParsed(cc *callCtx, flows []model.Flow) {
	if !s.eng.opts.TrackUnread {
		return
	}
	covered := map[int]bool{}
	toResult := false
	for _, fl := range flows {
		to, err := model.ParseDest(fl.To)
		if err != nil || to.Kind != model.SelResult {
			continue
		}
		if to.All {
			return
		}
		toResult = true
		covered[to.Index] = true
	}
	if !toResult {
		return
	}
	for i, d := range cc.in.Dsts {
		if d != nil && d.Class == ir.ClassStruct && !covered[i] {
			s.markUnread(cc)
			return
		}
	}
}

// markUnreadThrough records the parameters of this function whose data a callee passes to what cannot be told: a call
// that is not read, a call that has too many candidates or none, or a read that the analysis does not follow.
func (s *state) markUnreadThrough(sum *Summary, argv []*sg.Value) {
	if !s.eng.opts.TrackUnread {
		return
	}
	for _, i := range unreadParams(sum) {
		if i >= len(argv) {
			continue
		}
		for _, x := range s.expandElem(ParamElem(i, ""), argv) {
			if x.E.Kind == Param {
				s.addUnsure(int(x.E.Param))
			}
		}
	}
}

func (s *state) addUnsure(p int) {
	if s.unsure == nil {
		s.unsure = map[int]bool{}
	}
	s.unsure[p] = true
}

// unreadParams are the parameters of a summary whose flows cannot all be told.
func unreadParams(sum *Summary) []int {
	set := map[int]bool{}
	for _, list := range [][]int{sum.Unsure, sum.Opaque, sum.LimitedParams, sum.UnresolvedParams} {
		for _, i := range list {
			set[i] = true
		}
	}
	for _, cs := range sum.CharStopped {
		set[cs.Param] = true
	}
	return sortedKeys(set)
}

func sortedKeys(set map[int]bool) []int {
	var out []int
	for p := range set {
		out = append(out, p)
	}
	sort.Ints(out)
	return out
}

func unionSorted(a, b []int) []int {
	set := map[int]bool{}
	for _, list := range [][]int{a, b} {
		for _, p := range list {
			set[p] = true
		}
	}
	return sortedKeys(set)
}

// Unread are the parameters (indexes into the function's parameters) whose flows the summary cannot all tell. It needs
// Options.TrackUnread.
func (s *Summary) Unread() []int { return unreadParams(s) }

// SummaryOf is the summary of the function after Run, nil when it has none.
func (e *Engine) SummaryOf(fn *sg.Func) *Summary { return e.summaryOf(fn) }

// Incomplete says whether the analysis of the function was cut short or did not converge, or its summary was made
// coarse: its summary may miss flows.
func (e *Engine) Incomplete(fn *sg.Func) bool {
	sum := e.summaryOf(fn)
	return e.degraded[fn] != 0 || e.notConvergedSet[fn.ID] || (sum != nil && sum.Coarse != nil)
}
