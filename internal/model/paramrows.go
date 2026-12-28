package model

import (
	"math"
	"slices"
)

// Where the parameters that a function receives come from is said by broad rules (of a type, of a marker method), by the
// rows of an interface method that stand for the function too (match: implementations), and by rows that name the
// function. They add up, except among those that are BySpecificity: for a parameter that a rule of a higher rank points
// at, the lower ones say nothing.

// paramCopy is how Expand or ExpandSubtypes made a param rule.
type paramCopy int

const (
	notCopied       paramCopy = iota // the rule as it is written
	copiedByMatch                    // of a row with match: implementations
	copiedFromBroad                  // of a marker or an extends rule
)

// rank orders the rules that are BySpecificity: broad rules, then the rows of an interface method, then the rows of the
// function itself.
func (s *Source) rank() int {
	switch {
	case s.Kind != KindParam || s.copied == copiedFromBroad:
		return 0
	case s.copied == copiedByMatch:
		return 1
	}
	return 2
}

// ParamsAt is the parameters that the rule names, as indexes into the parameters of a function of which the first is the
// receiver when recv, and declared is how many parameters the function declares (the receiver is one of them).
func (s *Source) ParamsAt(recv bool, declared int) []int {
	var out []int
	off := 0
	if recv {
		if s.Recv && declared > 0 {
			out = append(out, 0)
		}
		if !s.ArgsCountRecv {
			off = 1
		}
	}
	for _, i := range s.Params {
		if i >= 0 && i+off < declared {
			out = append(out, i+off)
		}
	}
	return out
}

// SaysNone reports whether the rule is what `value_from: none` of a function row makes: a param rule that names no
// parameter and has no labels.
func (s *Source) SaysNone() bool {
	return s.Kind == KindParam && len(s.Labels) == 0 && len(s.Params) == 0 && !s.Recv
}

// decides reports whether the rule says where parameter i comes from, with recv as in ParamsAt. A rule that names no
// parameter and has no labels (`value_from: none`) says it of every one of them.
func (s *Source) decides(recv bool, i int) bool {
	return len(s.Labels) == 0 && len(s.Params) == 0 && !s.Recv || slices.Contains(s.ParamsAt(recv, i+1), i)
}

// Overridden reports whether the rule says nothing of parameter i of the function, because a rule of a higher rank
// decides it, rows being the param rules of the function (ParamFuncs). A rule of a rule file always adds up.
func (s *Source) Overridden(rows []Source, recv bool, i int) bool {
	return slices.ContainsFunc(rows, func(r Source) bool { return s.overriddenBy(&r, recv, i) })
}

// overriddenBy reports whether the rule r is why s says nothing of parameter i.
func (s *Source) overriddenBy(r *Source, recv bool, i int) bool {
	return s.BySpecificity && r.BySpecificity && r.Kind == KindParam && r.rank() > s.rank() && r.decides(recv, i)
}

// outrankedBy is what the rows of the method itself (params, its param rules, and results, what its calls give) take from
// s, a copy of a row of an interface method: whose they are, and whether something of s stays in effect.
func (s *Source) outrankedBy(params, results []Source) (by winners, kept bool) {
	// a method that the copy is of has a receiver
	const recv = true
	if !s.SaysNone() {
		for _, i := range s.ParamsAt(recv, math.MaxInt) {
			taken := false
			for _, r := range params {
				if s.overriddenBy(&r, recv, i) {
					by.add(r.of)
					taken = true
				}
			}
			kept = kept || !taken
		}
		return by, kept
	}
	// `value_from: none` names no parameter: whatever source a row of the method itself says is one that it was to take
	// away. It is in effect nowhere only where that row decides every parameter: a source at the result leaves it to
	// take the parameters from the broad rules.
	kept = true
	for _, r := range results {
		if r.copied != copiedByMatch && r.BySpecificity {
			by.add(r.of)
		}
	}
	for _, r := range params {
		if r.BySpecificity && r.rank() > s.rank() {
			by.add(r.of)
			kept = kept && !r.SaysNone()
		}
	}
	return by, kept
}

// setsNone reports whether a row of the function itself says `value_from: none`, which no copy of the rows of an
// interface method is to outlive, whatever the copy says of: the parameters (Overridden) or what a call gives.
func setsNone(rows []Source) bool {
	return slices.ContainsFunc(rows, func(s Source) bool {
		return s.BySpecificity && s.rank() == 2 && s.SaysNone()
	})
}
