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
	// NumberArg: the flow is from a number or a bool, which is not followed without -numeric-taint, and no row of the
	// function has numeric_moves to hold it against: it is not compared.
	NumberArg Verdict = "number argument"
)

// Entry is one flow of a function and its verdict. From is "recv" or "argN"; To is "resultN", "recv", "argN",
// "global pkg.Name", "throw", "sink:<category>", or "" for the whole of From (nothing goes anywhere, or nothing can be
// told of it).
type Entry struct {
	From, To string
	Verdict  Verdict
	// Numeric says of a NotInRow or a NotInBody, with Config.Numeric, that the flow is one of numbers: the body has it,
	// or the row says it (in NumericFlows alone), only for -numeric-taint.
	Numeric bool
	// FieldsOnly says of a Match or a NotInBody that the rows say the flow of a field only (`arg0.F`, `result0.F`): no row
	// says it of the whole of From and To. The body is compared whole, so it does not tell which field.
	FieldsOnly bool
	// Reason says of a CannotConfirm why a flow that the body has by a way without a guess is not confirmed.
	Reason string `json:",omitempty"`
	// Notes are the kinds of uncertainty on the ways of a flow that the body has, by which they were found.
	Notes []string `json:",omitempty"`
}

// FuncReport is the verdicts of one target.
type FuncReport struct {
	Symbol string
	// Why is set when nothing about the function can be told.
	Why string
	// Cut says that Why is that the analysis was cut short (time, size), so that a longer one might tell.
	Cut bool
	// CutBy says which limit of the package stopped the run of the batch of the function, when Cut is set and one did.
	// Another cut in the same run (the time of one function) is not told apart.
	CutBy Outcome `json:",omitempty"`
	// NoRow says that no row names the function: its flows are counted apart from those that a row leaves out.
	NoRow bool
	// Trusted is set when the function was compared trusting the rows of its callees, because a limit cut the comparison
	// that read their bodies (trust.go).
	Trusted *Trust `json:",omitempty"`
	Entries []Entry
}

func compare(t target, r row, b body) FuncReport {
	rep := FuncReport{Symbol: t.symbol, Why: b.why, Cut: b.cut, NoRow: !r.any}
	// a number is compared where it is followed: with -numeric-taint, or by rows that say what numbers do
	skipped := func(from string) bool { return b.numbers[from] && !r.numbersCompared }
	// the flows of the body are held against the rows where a row says where data goes, and where there is no row
	compareFlows := r.flows || !r.any
	all := map[flow]bool{}
	for f := range r.says {
		all[f] = true
	}
	for _, set := range []map[flow]bool{b.flows, b.doubted} {
		for f := range set {
			all[f] = true
		}
	}
	for f := range b.unconfirmed {
		all[f] = true
	}
	// without -numeric-taint, what numeric_moves say of a number is held against the body too
	for f := range r.numberSays {
		if b.numbers[f.from] {
			all[f] = true
		}
	}
	named := map[string]bool{}
	for f := range all {
		if !compareFlows && !f.isSink() && r.says[f] == 0 {
			continue
		}
		said := r.says[f]
		if b.numbers[f.from] {
			said = max(said, r.numberSays[f])
		}
		var v Verdict
		var reason string
		switch {
		case b.why != "":
			v = CannotConfirm
		case skipped(f.from):
			v = NumberArg
		case (b.flows[f] || b.unconfirmed[f] != "") && said != 0:
			v = Match
		case b.flows[f]:
			v = NotInRow
		case b.unconfirmed[f] != "":
			v, reason = CannotConfirm, b.unconfirmed[f]
		case b.doubted[f] || b.unread[f.from]:
			v = CannotConfirm
		default:
			v = NotInBody
		}
		named[f.from] = true
		numeric := v == NotInRow && b.numeric[f] || v == NotInBody && r.numeric[f]
		fields := (v == Match || v == NotInBody) && said == ofAField
		e := Entry{From: f.from, To: f.to, Verdict: v, Numeric: numeric, FieldsOnly: fields, Reason: reason}
		if v == NotInRow || reason != "" {
			e.Notes = b.notes[f]
		}
		rep.Entries = append(rep.Entries, e)
	}
	for _, from := range t.froms() {
		switch {
		case named[from]:
		case b.why == "" && skipped(from):
			rep.Entries = append(rep.Entries, Entry{From: from, Verdict: NumberArg})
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
