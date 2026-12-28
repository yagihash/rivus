package taint

import (
	"strings"

	"github.com/yagihash/rivus/internal/model"
	"github.com/yagihash/rivus/internal/sg"
	"github.com/yagihash/rivus/internal/sites"
)

// fieldWriteSinks looks at the assignment in for the sinks that it is (model.Sink.FieldWrite): the assigned value
// reaches the sink whole, or, where the sink names a field below the assigned one, by what it holds there.
func (s *state) fieldWriteSinks(in *sg.Instr) {
	for _, site := range s.eng.sites.ByIRInstr[sites.IRInstr{Func: s.fn.IR.ID, Block: in.IRBlock, Instr: in.IRIndex}] {
		if site.Role != sites.RoleSink || site.Kind != sites.KindFieldWrite {
			continue
		}
		s.sinkInside = true
		v := in.Args[1]
		for i := range site.Sink {
			field := site.Sink[i].Field
			if field == "" {
				for _, f := range s.flatten(s.locs(v)) {
					s.reach(site, f, in, nil, "")
				}
				continue
			}
			// The names are of the rule, which says them of the declared types: a name that the program never uses is still
			// not the rest of the value (declared), unlike one that the type does not have.
			r := fieldReader{symbol: site.Symbol, who: "the sink " + site.Symbol, what: "the sink", declared: true}
			for _, h := range s.readField(in, r, v, field, model.FieldNames(field)) {
				s.reach(site, h.found, in, h.note, strings.Join(h.rest, "."))
			}
		}
	}
}
