package taint

import "github.com/yagihash/rivus/internal/sg"

// expandKeep is expandParam with the cells kept apart (keepAll), remembered for the application of the summary like
// expandElem does: the elements of a large cell that keep their shape are many, and the same element is read by
// several outputs of the summary. What is made is not changed after it is returned.
func (s *state) expandKeep(e Elem, argv []*sg.Value) []expanded {
	if e.Kind == Real || s.keepMemo == nil {
		return s.expandParam(e, argv, true)
	}
	if r, ok := s.keepMemo[e]; ok {
		return r
	}
	r := s.expandParam(e, argv, true)
	s.keepMemo[e] = r
	return r
}
