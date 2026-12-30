package taint

import (
	"fmt"
	"slices"
	"sort"

	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/libfacts"
	"github.com/yagihash/rivus/internal/model"
	"github.com/yagihash/rivus/internal/sg"
	"github.com/yagihash/rivus/internal/sites"
)

// A row of a model that writes to the content of a value (`to: recv.content`) says nothing of what the value is. Where
// it may be one that sinks ask for with `when_arg_type` (an http.ResponseWriter that a bufio.Writer wraps), the write
// leaves the program and no rule says that it is a sink: it is said in a note. The way is carried as one to a sink that
// is not one in itself (writercond.go), so that the callers of a helper say what it was given; it is never a finding.

// responseSinks are the sinks whose condition is on the type of an argument or of the receiver, as one question: the
// types that any of them asks for. nil when no sink asks.
type responseSinks struct {
	cond       model.ArgTypeCond
	sinks      []model.Sink // one for each category, for the labels that the row writes are asked with
	categories map[string]bool
	// decided are the symbols that have such a sink: sites has asked the question of their calls already.
	decided map[string]bool
}

func newResponseSinks(rules *model.Rules) *responseSinks {
	if rules == nil {
		return nil
	}
	symbols := make([]string, 0, len(rules.Sinks))
	for sym := range rules.Sinks {
		symbols = append(symbols, sym)
	}
	sort.Strings(symbols)
	types := map[string]bool{}
	decided := map[string]bool{}
	accepts := map[string]map[string]bool{}
	anyLabel := map[string]bool{}
	for _, sym := range symbols {
		for _, k := range rules.Sinks[sym] {
			c := k.WhenArgType
			if c == nil || c.Of == model.CondVararg {
				continue
			}
			decided[sym] = true
			for _, t := range c.Types {
				types[t] = true
			}
			if accepts[k.Category] == nil {
				accepts[k.Category] = map[string]bool{}
			}
			anyLabel[k.Category] = anyLabel[k.Category] || len(k.Accepts) == 0
			for _, a := range k.Accepts {
				accepts[k.Category][a] = true
			}
		}
	}
	if len(types) == 0 {
		return nil
	}
	out := &responseSinks{cond: model.ArgTypeCond{Of: model.CondArg}, categories: map[string]bool{}, decided: decided}
	for t := range types {
		out.cond.Types = append(out.cond.Types, t)
	}
	slices.Sort(out.cond.Types)
	categories := make([]string, 0, len(accepts))
	for c := range accepts {
		categories = append(categories, c)
	}
	slices.Sort(categories)
	for _, c := range categories {
		var labels []string
		if !anyLabel[c] {
			for a := range accepts[c] {
				labels = append(labels, a)
			}
			slices.Sort(labels)
		}
		out.categories[c] = true
		out.sinks = append(out.sinks, model.Sink{Category: c, Accepts: labels, UndecidedArg: true, WhenArgType: &out.cond})
	}
	return out
}

// rowWriterOrigin is writerOrigin of the value that a row writes into: through the rows with alias that made it
// (aliasRowSources), and φ. A value of a concrete type that no such row made, and that no parameter or captured
// variable gives, is itself what is written to: it is not a response.
func (s *state) rowWriterOrigin(v *sg.Value) (from writerFrom) {
	c := &s.eng.responses.cond
	canon := s.eng.sites.Canon
	seen := map[*sg.Value]bool{}
	work := []*sg.Value{v}
	for len(work) > 0 {
		x := work[len(work)-1]
		work = work[:len(work)-1]
		if x == nil || seen[x] {
			continue
		}
		seen[x] = true
		if _, args, ok := s.madeByRow(x); ok {
			work = append(work, args...)
			continue
		}
		var o writerFrom
		switch {
		case x.Kind == sg.KPhi:
			work = append(work, x.Instr.Args...)
			continue
		case libfacts.KeepsWrites[canon.Canon(string(x.Type))]:
			continue
		case x.Class == ir.ClassInterface, x.Kind == sg.KParam, x.Kind == sg.KFreeVar:
			o = writerOrigin(x, c, canon)
		default:
			continue
		}
		from.holds = from.holds || o.holds
		from.open = from.open || o.open
		from.params |= o.params
	}
	return from
}

// leftByDecided says that v holds something that sites cannot see at a call that it decided: what a row with alias made,
// or a parameter or captured variable of a type that is no interface, which its callers may give such a value. Of the
// rest, the sink of the call, or that there is none (a Content-Type that was set, a type that no response can be), is
// said already.
func (s *state) leftByDecided(v *sg.Value) bool {
	seen := map[*sg.Value]bool{}
	work := []*sg.Value{v}
	for len(work) > 0 {
		x := unconverted(work[len(work)-1])
		work = work[:len(work)-1]
		if x == nil || seen[x] {
			continue
		}
		seen[x] = true
		if _, _, ok := s.madeByRow(x); ok {
			return true
		}
		switch {
		case x.Kind == sg.KPhi:
			work = append(work, x.Instr.Args...)
		case (x.Kind == sg.KParam || x.Kind == sg.KFreeVar) && x.Class != ir.ClassInterface:
			return true
		}
	}
	return false
}

// rowWrite takes what a row writes into the content of v, for the note.
func (s *state) rowWrite(cc *callCtx, v *sg.Value, src []found) {
	r := s.eng.responses
	if r == nil || !s.isGo || s.inDep() || cc.in.IR == nil {
		return
	}
	if r.decided[cc.sym] && !s.leftByDecided(v) {
		return
	}
	from := s.rowWriterOrigin(v)
	w := writerCond{params: from.params, open: from.open || from.holds}
	if w.params == 0 && !w.open {
		return
	}
	at := sites.IRInstr{Func: s.fn.IR.ID, Block: cc.in.IRBlock, Instr: cc.in.IRIndex}
	for _, own := range s.eng.sites.ByIRInstr[at] {
		// a sink of the call says it already, as a finding or as a note
		if own.Role == sites.RoleSink && slices.ContainsFunc(own.AllCategories(), func(c string) bool { return r.categories[c] }) {
			return
		}
	}
	site := s.rowWriteSite(cc.in, cc.sym, r)
	for _, f := range src {
		s.reachWith(site, f, cc.in, nil, "", w)
	}
}

func (s *state) rowWriteSite(in *sg.Instr, symbol string, r *responseSinks) *sites.Site {
	id := fmt.Sprintf("rowwrite:%s:%d:%d:%d", s.fn.ID, in.IRBlock, in.IRIndex, in.Pos.Offset)
	if have, ok := s.eng.rowWrites.Load(id); ok {
		return have.(*sites.Site)
	}
	site := s.eng.sites.RowWrite(sites.Call{Func: s.fn.ID, Symbol: symbol, Pos: in.Pos}, r.sinks, id)
	s.eng.table.lift(site) // before the ID can be seen
	have, _ := s.eng.rowWrites.LoadOrStore(id, site)
	return have.(*sites.Site)
}
