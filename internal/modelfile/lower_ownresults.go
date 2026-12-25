package modelfile

import "github.com/yagihash/rivus/internal/model"

// ownResults records which results the row of a function says by itself where they come from: `value_from: none` says
// it of every result, an item of value_from of the result it names. Items at an argument (what the call writes there)
// and with `as: parameter` say nothing of the results. The engine asks only where the function has a receiver.
func (lw *lowering) ownResults(row *Row) {
	if row.Kind != RowFunction {
		return
	}
	o := model.OwnResult{Symbol: row.Name}
	for _, p := range row.Parts {
		o.All = o.All || p.ValueFromNone > 0
	}
	for _, s := range gather(row.Parts, valueFrom) {
		switch at := s.v.At; {
		case at == nil || len(at.Steps) > 0:
		case at.Base == BaseResults || at.Base == BaseResult && at.Index < 0:
			o.All = true
		case at.Base == BaseResult && at.Index == 0:
			o.Results = []int{0}
		}
	}
	if o.All || len(o.Results) > 0 {
		lw.rs.OwnResults = append(lw.rs.OwnResults, o)
	}
}
