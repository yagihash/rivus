package sites

import "github.com/yagihash/rivus/internal/model"

// RowWrite is the site that stands for a call that a row of a model says writes to the content of a value that may be
// one that sinks ask for (when_arg_type), while no row says that the call is a sink (internal/taint/rowwrite.go). It is
// not listed and never a finding: the analysis says it in a note. sinks are those that the site asks its question for,
// and id tells it from every other site.
func (res *Result) RowWrite(call Call, sinks []model.Sink, id string) *Site {
	out := &Site{
		ID: id, Role: RoleSink, Kind: "call", Func: call.Func, Symbol: call.Symbol,
		Position: call.Pos.Position(), RowWrite: true, Sink: sinks, irpos: call.Pos,
		Labels: acceptsOf(sinks), Category: sinks[0].Category, Categories: categoriesOf(sinks),
	}
	return out
}
