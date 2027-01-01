package taint

// A function that uses a parameter as the key of a map, analysed with the constant a caller gives it.
//
// `func (c *Ctx) Set(k, v string) { c.m[k] = v }` writes "any key" of the map when it is summarised: the summary does not know
// which key the caller means, and a read of `c.Get("user")` after `c.Set("tok", t)` finds the write (container_element_imprecision).
// A literal there would have a cell of its own (mapkeycells.go). The summary says which parameters the function uses as a key
// it does not know (Summary.KeyParams: the key of a keyed access that is such a parameter, or one that is passed on to a
// function that does), and a caller whose argument at one is a constant has the callee analysed again with the constant: the
// key read from the parameter has the cell of that constant. Everything else of the analysis is as for a function value
// (funcspec.go): the same key, the same depth limit, the findings not kept (funcspec_found.go), and the summary applied at the call in place of the
// general one. The functions of Go and Dart only (a key of Rust is named by its own models).

import (
	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/sg"
)

// keySegOf is the cell segment of the constant key v (constKeySeg), of the constant v is a copy of (`final want = "b"; m[want]`),
// or of the constant that a caller gave to the parameter v is a copy of. A variable assigned more than one constant is a φ, not
// a copy: it is any key (""), so that the cell of either constant is read.
func (s *state) keySegOf(v *sg.Value) string {
	if seg := constKeySeg(v); seg != "" {
		return seg
	}
	if v == nil {
		return ""
	}
	// A key held in a variable (`want := "b"; m[want]`) reaches here as a copy of the constant.
	v = throughCopies(v)
	if seg := constKeySeg(v); seg != "" {
		return seg
	}
	if s.spec == nil {
		return ""
	}
	if v.Kind == sg.KParam && v.Func == s.fn {
		return s.spec.consts[v.Param]
	}
	return ""
}

// noteKeyParam records that the key v is a parameter of this function that no constant was given for (Summary.KeyParams).
func (s *state) noteKeyParam(v *sg.Value) {
	if !s.hasKeyedElems() || v == nil {
		return
	}
	s.recordKeyParam(v)
}

// noteMapKeyParam is noteKeyParam for the key of a map, of an index or of an append, where a Dart function does not note it: a function
// that passes a parameter to `m[k]` would have each caller with a constant analysed again, and the analyses of a chain of calls
// grow as the square (as the cube in a cycle) of its length. Dart's key parameters are those of the records of a list
// (keyedelem.go) and the parameters that are passed on to a function that has one.
func (s *state) noteMapKeyParam(v *sg.Value) {
	if ir.LangOf(ir.FuncID(s.fn.ID)) == ir.LangDart {
		return
	}
	s.noteKeyParam(v)
}

// recordKeyParam notes v if it is a parameter of this function that no constant was given for.
func (s *state) recordKeyParam(v *sg.Value) {
	v = throughCopies(v)
	if v.Kind != sg.KParam || v.Func != s.fn {
		return
	}
	if _, given := s.spec.constOf(v.Param); given {
		return
	}
	if s.keyParams == nil {
		s.keyParams = map[int]bool{}
	}
	s.keyParams[v.Param] = true
}

func (sp *specCtx) constOf(param int) (string, bool) {
	if sp == nil {
		return "", false
	}
	seg, ok := sp.consts[param]
	return seg, ok
}

// constSeedsOf are the constant keys that the arguments at the key parameters of fn are, sorted by parameter.
func (s *state) constSeedsOf(fn *sg.Func, sum *Summary, argv []*sg.Value) []constSeed {
	if len(sum.KeyParams) == 0 || !s.hasKeyedElems() || ir.LangOf(ir.FuncID(fn.ID)) != ir.LangGo && ir.LangOf(ir.FuncID(fn.ID)) != ir.LangDart && ir.LangOf(ir.FuncID(fn.ID)) != ir.LangRust {
		return nil
	}
	var out []constSeed
	for _, i := range sum.KeyParams { // sorted
		if i >= len(argv) || argv[i] == nil {
			continue
		}
		if seg := s.keySegOf(argv[i]); seg != "" {
			out = append(out, constSeed{i, seg})
		}
	}
	return out
}
