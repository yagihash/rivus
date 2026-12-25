package taint

import (
	"github.com/yagihash/rivus/internal/sg"
	"github.com/yagihash/rivus/internal/sites"
)

// receivedSources puts the taint of the source sites of an awaited iter.next on the value it receives (the param_type rows that name its
// type): the call stands for an operation of the language, so it does not go through call, which reads the sites of the other calls.
func (s *state) receivedSources(in *sg.Instr) {
	for _, site := range s.eng.sites.ByIRInstr[sites.IRInstr{Func: s.fn.IR.ID, Block: in.IRBlock, Instr: in.IRIndex}] {
		if site.Role != sites.RoleSource {
			continue
		}
		for _, l := range site.Labels {
			s.add(Loc{own(in.Dsts[2]), ""}, s.sourceElem(l, site.ID, typeOf(in.Dsts[2])), s.origin(in.Pos, "source: received "+site.Symbol))
		}
	}
}
