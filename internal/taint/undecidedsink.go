package taint

import (
	"fmt"
	"sort"
	"strings"

	"github.com/yagihash/rivus/internal/model"
)

// undecidedSinkNotes takes out of the flows that reach a sink those of the sites that are not known to be one (the type
// of an argument or of the receiver is decided elsewhere, and no caller was seen to give one: writercond.go), and says
// each such place once, as a note.
func (e *Engine) undecidedSinkNotes(flows map[findingKey]*rawFinding) []*Uncertainty {
	seen := map[string]*Uncertainty{}
	for k, rf := range flows {
		if rf.site == nil || !rf.site.Undecided() || rf.decision != writerPending {
			continue
		}
		delete(flows, k)
		// a second value of already_checked is no tainted data: it is taken out as the others are, and says nothing
		if isUnchecked(k.origin) || seen[rf.site.ID] != nil || rf.site.CallerMustSetHeader() {
			continue
		}
		c := rf.site.Sink[0].WhenArgType
		which := fmt.Sprintf("argument %d", c.Arg)
		switch c.Of {
		case model.CondRecv:
			which = "the receiver"
		case model.CondVararg:
			which = fmt.Sprintf("variadic argument %d", c.Arg)
		}
		detail := fmt.Sprintf("tainted data is given to %s, and whether %s is a %s "+
			"is decided at run time: it is made elsewhere, so this call was not taken as a sink", rf.site.Symbol, which, strings.Join(c.Types, " or "))
		if rf.site.RowWrite {
			detail = fmt.Sprintf("tainted data is given to %s, which by its row writes to a value that is or may be a %s: "+
				"no rule says that this write is a sink, so this call was not taken as a sink", rf.site.Symbol, strings.Join(c.Types, " or "))
		}
		u := newUncertainty(KindDynamicDispatch, detail, rf.site.Symbol)
		u.Func = rf.site.Func
		u.pos = rf.site.Pos()
		e.fill(u)
		seen[rf.site.ID] = u
	}
	ids := make([]string, 0, len(seen))
	for id := range seen {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	out := make([]*Uncertainty, 0, len(ids))
	for _, id := range ids {
		out = append(out, seen[id])
	}
	return out
}
