package main

import "sort"

// Class is how a row of the ground truth and the output of rivus agree: the seven classes of the table of the goal. "Uncertainty" of a row is
// defined once, in Classify (the uncertainties of its own finding when it is reported, Result.uncertainFor when it is not), and is the same for a flow
// and for a control.
type Class int

const (
	Match                  Class = iota // a flow, reported, and its finding has no uncertainty: correctly detected
	MatchCaveat                         // a flow, reported, with an uncertainty: correctly detected (with caveat)
	SilentMiss                          // a flow, not reported, no uncertainty: silent miss
	UncertainMiss                       // a flow, not reported, with an uncertainty: miss with uncertainty
	FalsePositive                       // a control (no flow), reported, no uncertainty: false positive
	UncertainFalsePositive              // a control, reported, with an uncertainty: false positive with uncertainty
	ControlOK                           // a control, not reported: correctly not reported
	// An implicit flow (control dependence; rivus does not handle it by design) is none of the seven above: it has the two classes of its own, so that
	// it is never counted as a silent miss. Whether it has an uncertainty is not looked at.
	ImplicitReported    // an implicit flow, reported: implicit flow (reported)
	ImplicitNotReported // an implicit flow, not reported: implicit flow (not reported)
	numClasses
)

// slugs are the names of the classes in the TSV.
var slugs = [numClasses]string{
	Match:                  "match",
	MatchCaveat:            "match_caveat",
	SilentMiss:             "silent_miss",
	UncertainMiss:          "uncertain_miss",
	FalsePositive:          "false_positive",
	UncertainFalsePositive: "uncertain_false_positive",
	ControlOK:              "control_ok",
	ImplicitReported:       "implicit_reported",
	ImplicitNotReported:    "implicit_not_reported",
}

func (c Class) String() string { return slugs[c] }

// Classify says how the row t agrees with the result res of its fixture. An implicit flow (control dependence) has a class of its own (never one
// of the seven); a control is never implicit, even if its row says so.
func Classify(t Truth, res *Result) Class {
	reported, kinds := res.foundKinds(t)
	// a reported row is uncertain by the uncertainties of its own finding (the notes of its path included); a row that is not reported, by the ones of
	// the result that lie in the function of the flow and the functions of the fixture that it calls (a row that has a path: the lines of its hops' calls, its source and its sink, see uncertainForRow)
	uncertain := len(kinds) > 0
	if !reported {
		uncertain = res.uncertainForRow(t)
	}
	switch {
	case t.Flow && t.Implicit && reported:
		return ImplicitReported
	case t.Flow && t.Implicit:
		return ImplicitNotReported
	case !t.Flow && !reported:
		return ControlOK
	case !t.Flow && uncertain:
		return UncertainFalsePositive
	case !t.Flow:
		return FalsePositive
	case reported && uncertain:
		return MatchCaveat
	case reported:
		return Match
	case uncertain:
		return UncertainMiss
	default:
		return SilentMiss
	}
}

// Row is a row of the ground truth with its class.
type Row struct {
	Lang string
	Truth
	Class Class
	// LineOnly: the row is not reported at its columns but is on its lines (see Result.foundOnLines): a place that the two sides read differently.
	LineOnly bool
	// Approx: the uncertainty of the row may be only the one of the guess of the callees (see Result.approxFor). Only a row that is not reported and has an uncertainty has it (a reported row is uncertain by its own finding: nothing is guessed).
	Approx bool
	// Kinds: for a row that is reported, the kinds of the uncertainties of its findings (see Result.foundKinds); it is the reason of MatchCaveat and UncertainFalsePositive.
	// For an UncertainMiss row with a path, the uncertainties that made it so, with their places and roles (see Result.pathHits).
	Kinds []string
	// Mixed: for a control that is reported, where the uncertainties of its findings stand ("<kind>@<place>", see Result.foundNotes): the place where rivus
	// took the values for one. Empty for any other row.
	Mixed []string
	// Places and Dispatch: for a row that is reported, where the uncertainties of its findings stand ("<kind>@<function>@<place>") and the candidates of
	// its dynamic dispatches ("<function>@<place>=<candidate>|..."), see Result.foundPlaces. They only describe the row: the class does not read them.
	Places, Dispatch []string
	// Flat: for a control that is reported, the causes of the hops of its findings' paths that apply a summary that did not keep the shape of
	// what it read (see Result.foundFlat). It only describes the row.
	Flat []string
}

// Kind is the kind of syntax of the fixture of the row.
func (r Row) Kind() string { return Kind(r.Fixture) }

// ClassifyAll classifies the rows of a fixture.
func ClassifyAll(lang string, rows []Truth, res *Result) []Row {
	out := make([]Row, 0, len(rows))
	for _, t := range rows {
		c := Classify(t, res)
		_, kinds := res.foundKinds(t)
		if c == UncertainMiss && t.OnPath {
			kinds = res.pathHits(t)
		}
		places, dispatch := res.foundPlaces(t)
		out = append(out, Row{Places: places, Dispatch: dispatch, Lang: lang, Truth: t, Class: c, LineOnly: (c == SilentMiss || c == UncertainMiss || c == ControlOK || c == ImplicitNotReported) && res.foundOnLines(t),
			Approx: c == UncertainMiss && !t.OnPath && res.approxFor(t.Func), Kinds: kinds, Mixed: mixed(t, c, res), Flat: flatOf(t, c, res)})
	}
	return out
}

// SortRows puts the rows in the order of the output: language, fixture, id (the order of the file for the same id).
func SortRows(rows []Row) {
	sort.SliceStable(rows, func(i, j int) bool {
		a, b := rows[i], rows[j]
		if a.Lang != b.Lang {
			return a.Lang < b.Lang
		}
		if a.Fixture != b.Fixture {
			return a.Fixture < b.Fixture
		}
		return a.ID < b.ID
	})
}

// Counts is the number of rows of each class (the implicit flows have their own two classes).
//
// LineOnly and Approx count apart the rows that have the mark (Row.LineOnly, Row.Approx), by class. They are a part of Plain, never added to it.
type Counts struct {
	Plain    [numClasses]int
	LineOnly [numClasses]int
	Approx   [numClasses]int
}

// Total is the number of rows.
func (c Counts) Total() int {
	n := 0
	for i := range c.Plain {
		n += c.Plain[i]
	}
	return n
}

func (c *Counts) add(r Row) {
	if r.LineOnly {
		c.LineOnly[r.Class]++
	}
	if r.Approx {
		c.Approx[r.Class]++
	}
	c.Plain[r.Class]++
}

// Tally counts the rows per language and kind of syntax.
type Tally map[string]map[string]*Counts

// NewTally counts the rows.
func NewTally(rows []Row) Tally {
	ty := Tally{}
	for _, r := range rows {
		if ty[r.Lang] == nil {
			ty[r.Lang] = map[string]*Counts{}
		}
		k := r.Kind()
		if ty[r.Lang][k] == nil {
			ty[r.Lang][k] = &Counts{}
		}
		ty[r.Lang][k].add(r)
	}
	return ty
}

func flatOf(t Truth, c Class, res *Result) []string {
	if c == FalsePositive || c == UncertainFalsePositive {
		return res.foundFlat(t)
	}
	return nil
}

func mixed(t Truth, c Class, res *Result) []string {
	if c == FalsePositive || c == UncertainFalsePositive {
		return res.foundNotes(t)
	}
	return nil
}
