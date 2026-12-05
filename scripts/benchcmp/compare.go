package main

// Class is how a row of the ground truth and the output of rivus agree. The order is the order of the weight of a failure in the goal: a flow that
// is lost without a word is the worst, and a finding that is marked as uncertain costs less than one that is not.
type Class int

const (
	Match                  Class = iota // a flow, reported
	SilentMiss                          // a flow, not reported, and nothing unconfirmed in its function
	UncertainMiss                       // a flow, not reported, but rivus said it left something unconfirmed in the function
	FalsePositive                       // a control (no flow), reported with no uncertainty
	UncertainFalsePositive              // a control, reported with an uncertainty on the path
	ControlOK                           // a control, not reported
	ImplicitMatch                       // a flow by control dependence, reported
	ImplicitSilentMiss                  // ... not reported, nothing unconfirmed
	ImplicitUncertainMiss               // ... not reported, with an uncertainty in the function
	numClasses
)

// Classify says how the row t agrees with the result res of its fixture. A flow by control dependence (implicit) is counted apart; a control is
// a control whether it is implicit or not.
func Classify(t Truth, res *Result) Class {
	reported, certain := res.found(t)
	if !t.Flow {
		switch {
		case !reported:
			return ControlOK
		case certain:
			return FalsePositive
		default:
			return UncertainFalsePositive
		}
	}
	switch {
	case reported && t.Implicit:
		return ImplicitMatch
	case reported:
		return Match
	case res.uncertainIn(t.Func) && t.Implicit:
		return ImplicitUncertainMiss
	case res.uncertainIn(t.Func):
		return UncertainMiss
	case t.Implicit:
		return ImplicitSilentMiss
	default:
		return SilentMiss
	}
}

// Counts is the number of rows of each class.
type Counts [numClasses]int

// Total is the number of rows.
func (c Counts) Total() int {
	n := 0
	for _, v := range c {
		n += v
	}
	return n
}

// Tally counts the rows per kind of syntax.
type Tally map[string]*Counts

// Add classifies the row t and counts it under the kind of its fixture.
func (ty Tally) Add(t Truth, res *Result) Class {
	c := Classify(t, res)
	k := Kind(t.Fixture)
	if ty[k] == nil {
		ty[k] = &Counts{}
	}
	ty[k][c]++
	return c
}
