package report

import (
	"fmt"
	"sort"
	"strings"

	"github.com/yagihash/rivus/internal/taint"
)

// NoteSymbol is a symbol and how many notes on findings are about it, and in how many findings.
type NoteSymbol struct {
	Symbol   string `json:"symbol"`
	Notes    int    `json:"notes"`
	Findings int    `json:"findings"`
}

// SymbolCount is a symbol and how often it was uncertain.
type SymbolCount struct {
	Symbol string `json:"symbol"`
	Count  int    `json:"count"`
}

// Counts is a tally of uncertainties.
type Counts struct {
	Total         int            `json:"total"`
	ByKind        map[string]int `json:"by_kind"`
	ByAttribution map[string]int `json:"by_attribution"`
}

func bucket(n int) string {
	switch {
	case n == 0:
		return "0"
	case n == 1:
		return "1"
	case n <= 5:
		return "2-5"
	case n <= 20:
		return "6-20"
	}
	return "21+"
}

// DispatchNarrowed is what the narrowing of the candidates of Fn::call did (Summary.DispatchNarrowed).
type DispatchNarrowed struct {
	Calls  int `json:"calls"`
	Before int `json:"candidates_before"`
	After  int `json:"candidates_after"`
}

// CountFlows is the number of different flows among findings (taint.Finding.Flow).
func CountFlows(findings []*taint.Finding) int {
	flows := map[string]bool{}
	for _, f := range findings {
		flows[f.Flow] = true
	}
	return len(flows)
}

func summarize(r *Report) Summary {
	s := Summary{Findings: len(r.Findings), OnFindings: map[string]int{},
		Program:            Counts{ByKind: map[string]int{}, ByAttribution: map[string]int{}},
		DispatchCandidates: map[string]int{}, TopSymbols: map[string][]SymbolCount{}}
	s.Flows = CountFlows(r.Findings)
	tally := map[string]map[string]int{}
	count := func(group, symbol string) {
		if tally[group] == nil {
			tally[group] = map[string]int{}
		}
		tally[group][symbol]++
	}
	for _, u := range r.Uncertainties {
		s.Program.Total++
		s.Program.ByKind[u.Kind]++
		s.Program.ByAttribution[u.AttributableTo]++
		switch {
		case u.Kind == taint.KindDynamicDispatch && !strings.HasPrefix(u.Detail, "expansion_limit"):
			n := len(u.Candidates)
			s.DispatchCandidates[bucket(n)]++
			if u.NarrowedFrom > 0 {
				if s.DispatchNarrowed == nil {
					s.DispatchNarrowed = &DispatchNarrowed{}
				}
				s.DispatchNarrowed.Calls++
				s.DispatchNarrowed.Before += u.NarrowedFrom
				s.DispatchNarrowed.After += n
			}
			if n == 0 {
				count("dynamic_dispatch_without_implementation", u.Symbol)
			}
		case u.Kind == taint.KindUnmodeledLibraryCall:
			count(u.Kind, u.Symbol)
		}
	}
	for group, m := range tally {
		for sym, n := range m {
			s.TopSymbols[group] = append(s.TopSymbols[group], SymbolCount{sym, n})
		}
		sort.Slice(s.TopSymbols[group], func(i, j int) bool {
			a, b := s.TopSymbols[group][i], s.TopSymbols[group][j]
			if a.Count != b.Count {
				return a.Count > b.Count
			}
			return a.Symbol < b.Symbol
		})
		if len(s.TopSymbols[group]) > 10 {
			s.TopSymbols[group] = s.TopSymbols[group][:10]
		}
	}
	passStats := len(r.Stats.PackagesTop) > 0 || r.Stats.SummarySizes != nil
	type noteAcc struct{ notes, findings int }
	notes := map[string]map[string]*noteAcc{}
	for _, f := range r.Findings {
		seen := map[string]bool{}
		seenSym := map[[2]string]bool{}
		for _, u := range f.Uncertainties {
			if !seen[u.Kind] {
				seen[u.Kind] = true
				s.OnFindings[u.Kind]++
			}
			if !passStats {
				continue
			}
			if notes[u.Kind] == nil {
				notes[u.Kind] = map[string]*noteAcc{}
			}
			a := notes[u.Kind][u.Symbol]
			if a == nil {
				a = &noteAcc{}
				notes[u.Kind][u.Symbol] = a
			}
			a.notes++
			if k := [2]string{u.Kind, u.Symbol}; !seenSym[k] {
				seenSym[k] = true
				a.findings++
			}
			if u.Kind == taint.KindDynamicDispatch {
				if s.OnFindingsCandidates == nil {
					s.OnFindingsCandidates = map[string]int{}
				}
				s.OnFindingsCandidates[bucket(len(u.Candidates))]++
			}
		}
	}
	if passStats && len(notes) > 0 {
		s.OnFindingsTop = map[string][]NoteSymbol{}
		for kind, m := range notes {
			var l []NoteSymbol
			for sym, a := range m {
				l = append(l, NoteSymbol{Symbol: sym, Notes: a.notes, Findings: a.findings})
			}
			sort.Slice(l, func(i, j int) bool {
				if l[i].Notes != l[j].Notes {
					return l[i].Notes > l[j].Notes
				}
				return l[i].Symbol < l[j].Symbol
			})
			if len(l) > 10 {
				l = l[:10]
			}
			s.OnFindingsTop[kind] = l
		}
	}
	if st := r.Stats; st.LoadDependent {
		s.LoadDependent = true
		s.LoadDependentNote = loadDependentNote(&st)
	}
	s.Unread = unreadOf(r.LoadErrors)
	s.setShares()
	return s
}

// loadDependentNote says why the result of a run depends on the load of the machine: a clock, the memory, or both.
func loadDependentNote(st *taint.Stats) string {
	clock := fmt.Sprintf("this result depends on the load of the machine: %d function(s) were stopped by the time limit of one function (-func-timeout), %d by the time limit of the run (-timeout), and the run itself %s; the same run on a quieter machine may find more (the work limit alone, %d function(s), is the same everywhere)",
		st.FuncTimeouts, st.RunTimeouts, map[bool]string{true: "was stopped", false: "was not"}[st.TimedOut], st.BudgetExhausted)
	const memory = "the run was stopped by the memory limit (-stop-memory), and where it stops is not the same twice; a run with more memory may find more"
	switch {
	case !st.MemoryStopped:
		return clock
	case st.FuncTimeouts > 0 || st.RunTimeouts > 0 || st.TimedOut:
		return clock + "; " + memory
	}
	return "this result depends on the load of the machine: " + memory
}

// setShares sets the shares of the uncertainties of the program from their counts.
func (s *Summary) setShares() {
	if s.Program.Total > 0 {
		s.RivusShare = float64(s.Program.ByAttribution[taint.AttributableRivus]) / float64(s.Program.Total)
		s.DepthLimitShare = float64(s.Program.ByKind[taint.KindDepthLimit]) / float64(s.Program.Total)
	}
}
