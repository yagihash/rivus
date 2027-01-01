package probe

import (
	"slices"

	"github.com/yagihash/rivus/internal/sg"
	"github.com/yagihash/rivus/internal/sites"
	"github.com/yagihash/rivus/internal/taint"
)

// body is what the analysis found of the body of a target.
type body struct {
	// why is set when nothing about the function can be told, and says why; cut says that it is because the analysis
	// was cut short.
	why string
	cut bool
	// flows are those found by a way that rests on no guess: they are facts of the body whatever else of the
	// position cannot be told.
	flows map[flow]bool
	// unconfirmed are the flows that were found by ways that rest on no guess, but none of which says that the flow is
	// there for the caller, with why.
	unconfirmed map[flow]string
	// notes are the kinds of uncertainty on the ways of flows and unconfirmed.
	notes map[flow][]string
	// doubted are the flows that were found by a way that does not tell them for certain.
	doubted map[flow]bool
	// unread are the positions whose flows cannot all be told.
	unread map[string]bool
	// numbers are the positions that are a number or a bool themselves and no character: nothing comes from them without
	// -numeric-taint.
	numbers map[string]bool
	// numeric are the flows that only -numeric-taint makes (Config.Numeric).
	numeric map[flow]bool
}

// Why a flow that has a way without a guess cannot be confirmed.
const (
	onlyScratch = "goes only into a sync.Pool that the package keeps to itself"
	onlyUnread  = "goes only into a package variable that nothing reads"
)

// found records a flow, by a way that is certain or one that doubt is on. why, when set, says that the way does not tell
// the flow for the caller; notes are the kinds of uncertainty on the way.
func (b body) found(f flow, doubt bool, why string, notes []string) {
	switch {
	case doubt:
		b.doubted[f] = true
		return
	case why != "":
		b.unconfirmed[f] = why
	default:
		b.flows[f] = true
	}
	for _, n := range notes {
		if i, ok := slices.BinarySearch(b.notes[f], n); !ok {
			b.notes[f] = slices.Insert(b.notes[f], i, n)
		}
	}
}

// beyond are the flows of b that only -numeric-taint makes: those that plain, the same body analysed without it, has not
// found in any way, and those from a number or a bool that is no character. The summary of plain names flows of such a
// parameter too (a number handed to fmt.Sprintf), but no character of a text is passed as it.
func (b body) beyond(plain body) map[flow]bool {
	out := map[flow]bool{}
	for f := range b.flows {
		if b.numbers[f.from] || !plain.flows[f] && !plain.doubted[f] {
			out[f] = true
		}
	}
	return out
}

type bodies struct {
	eng   *taint.Engine
	graph *sg.Program
	sites *sites.Result
	vars  map[string]packageVar
	// unfinished are the functions that a run which was stopped had not analysed, or not to the end.
	unfinished map[string]bool
}

func (b *bodies) of(t target) body {
	out := body{flows: map[flow]bool{}, unconfirmed: map[flow]string{}, notes: map[flow][]string{}, doubted: map[flow]bool{}, unread: map[string]bool{}, numbers: map[string]bool{}}
	fn := b.graph.ByID[t.symbol]
	if fn == nil || len(fn.Blocks) == 0 {
		out.why = "no body is read"
		return out
	}
	sum := b.eng.SummaryOf(fn)
	if sum == nil {
		out.why = "the function has no summary"
		// a run that was stopped before it reached the function, or what it calls
		out.cut = b.incomplete(fn) != ""
		return out
	}
	for i, v := range fn.Params {
		if p := t.position(i); p != "" && taint.IsNumberOrBool(v) && !taint.IsCharacterType(v.Type) {
			out.numbers[p] = true
		}
	}
	if cut := b.incomplete(fn); cut != "" {
		out.why, out.cut = "the analysis of "+cut+" was cut short or made coarse", true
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
				var why string
				switch {
				case o.Kind == "param" && inScratchPool(t.positionType(o.Index), false, o.Path):
					why = onlyScratch
				case o.Kind == "global" && o.Global != nil:
					switch v, ok := b.vars[o.Global.Name]; {
					case !ok:
					case !v.exported && !v.read:
						why = onlyUnread
					case inScratchPool(v.typ, !v.exported, o.Path):
						why = onlyScratch
					}
				}
				out.found(flow{from, to}, e.Assumed(), why, e.NoteKinds())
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
		for _, c := range site.AllCategories() {
			out.found(flow{from, sinkPrefix + c}, r.Unsure || r.Assumed(), "", r.NoteKinds())
		}
	}
	for _, i := range unread {
		if p := t.position(i); p != "" {
			out.unread[p] = true
		}
	}
	return out
}

// partial says that the run may have left the summary of the function short of what another run says of it.
func (b *bodies) partial(id string) bool {
	fn := b.graph.ByID[id]
	return b.unfinished[id] || fn != nil && b.eng.Incomplete(fn)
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
		if b.eng.Incomplete(f) || b.unfinished[f.ID] {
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
