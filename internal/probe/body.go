package probe

import (
	"github.com/yagihash/rivus/internal/sg"
	"github.com/yagihash/rivus/internal/sites"
	"github.com/yagihash/rivus/internal/taint"
)

// body is what the analysis found of the body of a target.
type body struct {
	// why is set when nothing about the function can be told, and says why.
	why   string
	flows map[flow]bool
	// doubted are the flows that were found by a way that does not tell them for certain.
	doubted map[flow]bool
	// unread are the positions whose flows cannot all be told.
	unread map[string]bool
}

type bodies struct {
	eng   *taint.Engine
	graph *sg.Program
	sites *sites.Result
}

func (b *bodies) of(t target) body {
	out := body{flows: map[flow]bool{}, doubted: map[flow]bool{}, unread: map[string]bool{}}
	fn := b.graph.ByID[t.symbol]
	if fn == nil || len(fn.Blocks) == 0 {
		out.why = "no body is read"
		return out
	}
	sum := b.eng.SummaryOf(fn)
	if sum == nil {
		out.why = "the function has no summary"
		return out
	}
	if cut := b.incomplete(fn); cut != "" {
		out.why = "the analysis of " + cut + " was cut short or made coarse"
	}
	unread := sum.Unread()
	for _, o := range sum.Outputs {
		var to string
		switch o.Kind {
		case "result":
			to = resultPosition(o.Index)
		case "param":
			to = t.position(o.Index)
		case "global":
			if o.Global != nil {
				to = globalPrefix + o.Global.Name
			}
		case "throw":
			to = throwPosition
		}
		for _, e := range o.Elems {
			if e.E.Kind != taint.Param {
				continue
			}
			// what was dropped from an output may be a flow of its own
			if o.Trimmed {
				unread = append(unread, int(e.E.Param))
			}
			if from := t.position(int(e.E.Param)); from != "" && to != "" && from != to {
				out.flows[flow{from, to}] = true
			}
		}
	}
	for _, r := range sum.Sinks {
		site := b.sites.ByID[r.Site]
		if r.Elem.Kind != taint.Param || site == nil {
			continue
		}
		from := t.position(int(r.Elem.Param))
		if from == "" {
			continue
		}
		categories := site.Categories
		if len(categories) == 0 {
			categories = []string{site.Category}
		}
		for _, c := range categories {
			f := flow{from, sinkPrefix + c}
			if r.Unsure {
				out.doubted[f] = true
			} else {
				out.flows[f] = true
			}
		}
	}
	for _, i := range unread {
		if p := t.position(i); p != "" {
			out.unread[p] = true
		}
	}
	return out
}

// incomplete is a function among fn and what it reaches whose summary may miss flows, "" when there is none.
func (b *bodies) incomplete(fn *sg.Func) string {
	seen := map[*sg.Func]bool{fn: true}
	work := []*sg.Func{fn}
	visit := func(f *sg.Func) {
		if f != nil && !seen[f] {
			seen[f] = true
			work = append(work, f)
		}
	}
	for len(work) > 0 {
		f := work[len(work)-1]
		work = work[:len(work)-1]
		if b.eng.Incomplete(f) {
			return f.ID
		}
		for _, bl := range f.Blocks {
			for _, in := range bl.Instrs {
				visit(in.Static)
				for _, c := range in.CandidateFns {
					visit(c)
				}
			}
		}
	}
	return ""
}
