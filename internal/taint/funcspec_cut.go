package taint

import (
	"strings"

	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/sg"
)

// A call that gives more function values than maxSpecSeeds is not analysed with them (specSummary), and says so. The notes
// of an analysis with function values given are dropped, but this one is not: the entry of the analysis keeps it
// (specEntry.cuts) and whoever applies the entry says it. So the result has the notes of the analyses that its functions
// used in their last visit, and not of one that an earlier round asked for.

// seedCutPrefix starts the detail of the note.
const seedCutPrefix = "func_value_limit: "

// seedCutKey is what tells one such note from another.
type seedCutKey struct {
	fn, callee string
	pos        ir.Pos
}

// noteSeedCut records that the call of fn at in gave too many function values.
func (s *state) noteSeedCut(in *sg.Instr, fn *sg.Func) {
	callee := s.eng.funcID(fn)
	u := newUncertainty(KindDepthLimit, seedCutPrefix+"the call gives "+callee+" more than "+itoa(maxSpecSeeds)+
		" function values: it is not analysed with them, and a function value that it calls may not be followed (rivus' limit, not the code's)", callee)
	u.Func = s.eng.funcID(s.fn)
	u.pos = in.Pos
	s.sayCut(u)
}

// sayCut adds the note to those of this analysis, once.
func (s *state) sayCut(u *Uncertainty) {
	k := seedCutKey{u.Func, u.Symbol, u.pos}
	if s.inDep() || s.cutsSaid[k] {
		return
	}
	if s.cutsSaid == nil {
		s.cutsSaid = map[seedCutKey]bool{}
	}
	s.cutsSaid[k] = true
	s.uncertain = append(s.uncertain, u)
}

// seedCuts are the notes of noteSeedCut among those of an analysis.
func seedCuts(uncertain []*Uncertainty) []*Uncertainty {
	var out []*Uncertainty
	for _, u := range uncertain {
		if strings.HasPrefix(u.Detail, seedCutPrefix) {
			out = append(out, u)
		}
	}
	return out
}
