package taint

import (
	"strings"

	"github.com/yagihash/rivus/internal/model"
	"github.com/yagihash/rivus/internal/sg"
	"github.com/yagihash/rivus/internal/sites"
)

// exitSinks looks, at the return in, at what the function holds then at the places of its parameters that are sinks
// (model.Sink.OnReturn): the function is assigned to a field whose caller uses them after it returns.
func (s *state) exitSinks(in *sg.Instr) {
	for _, site := range s.eng.sites.ByIRInstr[sites.IRInstr{Func: s.fn.IR.ID, Instr: sites.ExitInstr}] {
		s.sinkInside = true
		for i := range site.Sink {
			sink := &site.Sink[i]
			for _, a := range sink.Args {
				s.exitPlace(in, site, a, "")
			}
			for _, p := range sink.Parts {
				if p.Arg != nil {
					s.exitPlace(in, site, *p.Arg, p.Field)
				}
			}
		}
	}
}

// exitPlace is one place of exitSinks: the parameter arg of the function type, whole (field "") or a field below it.
func (s *state) exitPlace(in *sg.Instr, site *sites.Site, arg int, field string) {
	if arg >= len(site.ExitParams) || site.ExitParams[arg] >= len(s.fn.Params) {
		return
	}
	idx := site.ExitParams[arg]
	v := s.fn.Params[idx]
	if field == "" {
		for _, f := range s.flatten(s.locs(v)) {
			if !s.asReceived(v, idx, f) {
				s.reach(site, f, in, nil, "")
			}
		}
		return
	}
	// the names are of the rule, which says them of the declared types (as fieldWriteSinks does)
	r := fieldReader{symbol: site.Symbol, who: "the sink " + site.Symbol, what: "the sink", declared: true}
	for _, h := range s.readField(in, r, v, field, model.FieldNames(field)) {
		if !s.asReceived(v, idx, h.found) {
			s.reach(site, h.found, in, h.note, strings.Join(h.rest, "."))
		}
	}
}

// asReceived says whether f is what the parameter v (of position idx) held when the function was called, in the cell of
// the parameter as a whole: the function did not write it where the sink reads, so it is not what the function makes of
// the value. A request that a Director is given is a source itself, and a Director that writes a fixed host leaves it
// there.
func (s *state) asReceived(v *sg.Value, idx int, f found) bool {
	if f.Cell != (Loc{own(v), ""}) {
		return false
	}
	if f.Orig.Kind == Param {
		return int(f.Orig.Param) == idx
	}
	for _, src := range s.eng.sites.ByIRParam[sites.IRParam{Func: s.fn.IR.ID, Index: idx}] {
		if src.ID == f.Orig.Origin() {
			return true
		}
	}
	return false
}

// noteUnresolvedExit says, at an assignment to a field with a sink at a return, that the assigned function was not found.
func (s *state) noteUnresolvedExit(in *sg.Instr) {
	if why, ok := s.eng.sites.UnresolvedExits[sites.IRInstr{Func: s.fn.IR.ID, Block: in.IRBlock, Instr: in.IRIndex}]; ok {
		s.newNote(in, KindUnresolvedCallee, why, "")
	}
}
