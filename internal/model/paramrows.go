package model

import "slices"

// Where the parameters that a function receives come from is said by broad rules (of a type, of a marker method) and by
// rules that name the function. They add up, except where both are BySpecificity: then, for a parameter that a rule
// naming the function points at, the broad ones say nothing.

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

// namesFunction reports whether the rule is one of the rows of a model file that name the function, not a broad rule
// expanded to it.
func (s *Source) namesFunction() bool { return s.BySpecificity && s.Kind == KindParam && !s.expanded }

// NamedParam reports whether a rule that names the function decides where its parameter i comes from, rows being the
// param rules of the function (ParamFuncs) and i and recv as in ParamsAt. A rule that names no parameter and has no
// labels (`value_from: none`) decides every one of them.
func NamedParam(rows []Source, recv bool, i int) bool {
	return slices.ContainsFunc(rows, func(s Source) bool {
		if !s.namesFunction() {
			return false
		}
		return len(s.Labels) == 0 && len(s.Params) == 0 && !s.Recv || slices.Contains(s.ParamsAt(recv, i+1), i)
	})
}

// Overridden reports whether the rule says nothing of a parameter that a rule naming the function decides (NamedParam):
// it is a broad rule made of a model file. A rule of a rule file always adds up.
func (s *Source) Overridden() bool { return s.BySpecificity && !s.namesFunction() }
