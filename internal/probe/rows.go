package probe

import (
	"maps"

	"github.com/yagihash/rivus/internal/model"
)

// row is what the rows of a symbol say of it.
type row struct {
	// any says that some row names the symbol; flows that a row says where the data goes (a propagator or a
	// sanitizer), without which the flows of the body are not held against it.
	any, flows bool
	says       map[flow]extent
	// numbersCompared says that flows from a number or a bool are held against the rows: they are analysed with
	// numeric taint, or a row has NumericFlows. numberSays are what those say, without numeric taint.
	numbersCompared bool
	numberSays      map[flow]extent
	// numeric are those of says that only NumericFlows say.
	numeric map[flow]bool
}

// extent is how much of its two positions a row says a flow of: the zero value is a flow that no row says.
type extent int

const (
	// ofAField: the rows that say the flow read or write a field (`arg0.F`, `result0.F`); none says it of the whole.
	ofAField extent = iota + 1
	ofTheWhole
)

// rowOf is what the rows say of the target; with numeric, their NumericFlows too.
func rowOf(rules *model.Rules, t target, numeric bool) row {
	r := row{says: map[flow]extent{}, numberSays: map[flow]extent{}, numeric: map[flow]bool{}, numbersCompared: numeric}
	addTo := func(says map[flow]extent, flows []model.Flow) {
		r.flows = true
		for _, f := range flows {
			from, err := model.ParseSource(f.From)
			if err != nil {
				continue // Validate has refused it
			}
			to, err := model.ParseDest(f.To)
			if err != nil {
				continue
			}
			said := ofTheWhole
			if from.Field != "" || to.Field != "" {
				said = ofAField
			}
			for _, a := range t.selected(from) {
				for _, b := range t.selected(to) {
					if a != b {
						says[flow{a, b}] = max(says[flow{a, b}], said)
					}
				}
			}
		}
	}
	add := func(flows []model.Flow) { addTo(r.says, flows) }
	for _, p := range rules.Propagators[t.symbol] {
		add(p.Flows)
		if len(p.NumericFlows) > 0 {
			r.numbersCompared = true
			if !numeric {
				addTo(r.numberSays, p.NumericFlows)
			}
		}
	}
	for _, s := range rules.Sanitizers[t.symbol] {
		add(s.FlowsFor(true))
	}
	for _, s := range rules.Sinks[t.symbol] {
		var positions []string
		for _, i := range s.WholeArgs(t.params) {
			positions = append(positions, argPosition(i))
		}
		if s.Recv && t.recv {
			positions = append(positions, recvPosition)
		}
		for _, p := range s.Parts {
			if p.Recv && t.recv {
				positions = append(positions, recvPosition)
			}
			if p.Arg != nil && *p.Arg < t.params {
				positions = append(positions, argPosition(*p.Arg))
			}
		}
		if len(s.Varargs.Index) > 0 && t.variadic {
			positions = append(positions, argPosition(t.params-1))
		}
		for _, p := range positions {
			r.says[flow{p, sinkPrefix + s.Category}] = ofTheWhole
		}
	}
	// last, so that what another row or a sink says without the flag is not taken for a flow of numbers
	if numeric {
		before := maps.Clone(r.says)
		for _, p := range rules.Propagators[t.symbol] {
			add(p.NumericFlows)
		}
		for f := range r.says {
			if before[f] == 0 {
				r.numeric[f] = true
			}
		}
	}
	r.any = r.flows || len(rules.Sinks[t.symbol]) > 0 || len(rules.CallSources[t.symbol]) > 0
	return r
}

// selected are the positions of the target that a selector of a flow names.
func (t target) selected(s model.Selector) []string {
	var out []string
	switch s.Kind {
	case model.SelRecv:
		if t.recv {
			out = append(out, recvPosition)
		}
	case model.SelArg:
		switch {
		case s.All:
			for i := range t.params {
				out = append(out, argPosition(i))
			}
		case s.Index < t.params:
			out = append(out, argPosition(s.Index))
		case t.variadic:
			out = append(out, argPosition(t.params-1))
		}
	case model.SelVararg:
		if t.variadic {
			out = append(out, argPosition(t.params-1))
		}
	case model.SelResult:
		switch {
		case s.All:
			for i := range t.results {
				out = append(out, resultPosition(i))
			}
		case s.Index < t.results:
			out = append(out, resultPosition(s.Index))
		}
	}
	return out
}
