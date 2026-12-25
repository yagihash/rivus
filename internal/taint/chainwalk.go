package taint

import "github.com/yagihash/rivus/internal/sg"

// chainMark ends a walk back along the values that one value was made from (a copy, a `toList()`) when it goes round: such a walk
// has no limit of length, as a write through the end of a long chain is a write to what the chain starts at. It marks one value of
// the walk and moves the mark twice as far each time (Brent), so a walk that meets no cycle costs no memory.
type chainMark struct {
	at          *sg.Value
	steps, span int
}

// seen says whether v closes a cycle of the walk. It is asked once for each value of the walk, in its order.
func (m *chainMark) seen(v *sg.Value) bool {
	if v == m.at {
		return true
	}
	if m.steps == m.span {
		m.at, m.steps, m.span = v, 0, max(1, 2*m.span)
	}
	m.steps++
	return false
}
