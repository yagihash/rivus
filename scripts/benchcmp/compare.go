package main

import "sort"

// Class is how a row of the ground truth and the output of rivus agree: the seven classes of the table of the goal. "Uncertainty" of a row is
// defined once, in Result.uncertainFor, and is the same for a flow and for a control.
type Class int

const (
	Match                  Class = iota // a flow, reported, and no uncertainty in its function or the functions it calls: 正しく検出
	MatchCaveat                         // a flow, reported, with an uncertainty: 正しく検出(注意つき)
	SilentMiss                          // a flow, not reported, no uncertainty: サイレントな見逃し
	UncertainMiss                       // a flow, not reported, with an uncertainty: uncertainty つきの見逃し
	FalsePositive                       // a control (no flow), reported, no uncertainty: 誤検出
	UncertainFalsePositive              // a control, reported, with an uncertainty: uncertainty つきの誤検出
	ControlOK                           // a control, not reported: 正しく検出なし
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
}

func (c Class) String() string { return slugs[c] }

// Classify says how the row t agrees with the result res of its fixture. Whether the flow is implicit (control dependence) does not change the
// class: Row.Implicit counts it apart.
func Classify(t Truth, res *Result) Class {
	reported := res.found(t)
	uncertain := res.uncertainFor(t.Func)
	switch {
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
	// Approx: the uncertainty of the row may be only the one of the guess of the callees (see Result.approxFor). Only a row with an uncertainty has it.
	Approx bool
}

// Kind is the kind of syntax of the fixture of the row.
func (r Row) Kind() string { return Kind(r.Fixture) }

// ClassifyAll classifies the rows of a fixture.
func ClassifyAll(lang string, rows []Truth, res *Result) []Row {
	out := make([]Row, 0, len(rows))
	for _, t := range rows {
		c := Classify(t, res)
		out = append(out, Row{Lang: lang, Truth: t, Class: c, LineOnly: (c == SilentMiss || c == UncertainMiss || c == ControlOK) && res.foundOnLines(t),
			Approx: (c == MatchCaveat || c == UncertainMiss || c == UncertainFalsePositive) && res.approxFor(t.Func)})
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

// Counts is the number of rows of each class; Implicit counts the flows by control dependence apart (a control is never counted there).
//
// LineOnly and Approx count apart the rows that have the mark (Row.LineOnly, Row.Approx), by class, the flows by control dependence with the others.
// They are a part of Plain and Implicit, never added to them.
type Counts struct {
	Plain    [numClasses]int
	Implicit [numClasses]int
	LineOnly [numClasses]int
	Approx   [numClasses]int
}

// Total is the number of rows.
func (c Counts) Total() int {
	n := 0
	for i := range c.Plain {
		n += c.Plain[i] + c.Implicit[i]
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
	if r.Flow && r.Implicit {
		c.Implicit[r.Class]++
	} else {
		c.Plain[r.Class]++
	}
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
