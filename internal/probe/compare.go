package probe

import (
	"slices"
	"sort"
	"strings"
)

// Verdict is how the body and the rows agree about one flow.
type Verdict string

const (
	// Match: the body and the rows say the same.
	Match Verdict = "match"
	// NotInRow: the body has a flow that no row says.
	NotInRow Verdict = "not in the row"
	// NotInBody: a row says a flow that the body does not have.
	NotInBody Verdict = "not in the body"
	// CannotConfirm: the analysis cannot tell, which is neither agreement nor disagreement.
	CannotConfirm Verdict = "cannot confirm"
)

// Entry is one flow of a function and its verdict. From is "recv" or "argN"; To is "resultN", "recv", "argN",
// "global pkg.Name", "throw", "sink:<category>", or "" for the whole of From (nothing goes anywhere, or nothing can be
// told of it).
type Entry struct {
	From, To string
	Verdict  Verdict
	// Numeric says of a NotInRow or a NotInBody, with Config.Numeric, that the flow is one of numbers: the body has it,
	// or the row says it (in numeric_flows alone), only for -numeric-taint.
	Numeric bool
}

// FuncReport is the verdicts of one target.
type FuncReport struct {
	Symbol string
	// Why is set when nothing about the function can be told.
	Why     string
	Entries []Entry
}

func compare(t target, r row, b body) FuncReport {
	rep := FuncReport{Symbol: t.symbol, Why: b.why}
	// the flows of the body are held against the rows where a row says where data goes, and where there is no row
	compareFlows := r.flows || !r.any
	all := map[flow]bool{}
	for _, set := range []map[flow]bool{r.says, b.flows, b.doubted} {
		for f := range set {
			all[f] = true
		}
	}
	named := map[string]bool{}
	for f := range all {
		if !compareFlows && !f.isSink() && !r.says[f] {
			continue
		}
		var v Verdict
		switch {
		case b.why != "" || b.unread[f.from] || b.doubted[f] && !b.flows[f]:
			v = CannotConfirm
		case b.flows[f] && r.says[f]:
			v = Match
		case b.flows[f]:
			v = NotInRow
		default:
			v = NotInBody
		}
		named[f.from] = true
		numeric := v == NotInRow && b.numeric[f] || v == NotInBody && r.numeric[f]
		rep.Entries = append(rep.Entries, Entry{From: f.from, To: f.to, Verdict: v, Numeric: numeric})
	}
	for _, from := range t.froms() {
		switch {
		case named[from]:
		case b.why != "" || b.unread[from]:
			rep.Entries = append(rep.Entries, Entry{From: from, Verdict: CannotConfirm})
		case compareFlows:
			rep.Entries = append(rep.Entries, Entry{From: from, Verdict: Match})
		}
	}
	order := t.froms()
	sort.Slice(rep.Entries, func(i, j int) bool {
		a, b := rep.Entries[i], rep.Entries[j]
		if a.From != b.From {
			return slices.Index(order, a.From) < slices.Index(order, b.From)
		}
		return strings.Compare(a.To, b.To) < 0
	})
	return rep
}
