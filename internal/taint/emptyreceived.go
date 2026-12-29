package taint

import (
	"fmt"
	"slices"
	"strings"

	"github.com/yagihash/rivus/internal/model"
	"github.com/yagihash/rivus/internal/sg"
	"github.com/yagihash/rivus/internal/sites"
)

// A value that the outside hands to the code whole may not usually carry every field of its type: a request that a
// server received has a URL.Host only when the client sent the absolute form of the request line. The type row says
// which fields (model.Source.EmptyWhenReceived). A sink that reads one of them of that very value, with nothing written
// there, gives no finding but a note at its call (noteReceivedSent), so that code that only relays is not reported and
// the flow is not dropped without a word. The element of the source remembers the type as long as the data is the value
// itself or a copy of it (wholesource.go, receivedcopy.go), so a field that was written, a copy of a field into another
// value and what another model or an unread call made of the value are all reached as before.

// receivedEmptyTypes are the types (sites.TypeKey) that have a field of EmptyWhenReceived that a sink reads: only their
// sources keep the type for it, so that the elements are as before where no sink can use it.
func receivedEmptyTypes(rules *model.Rules) (types map[string]bool) {
	var read [][]string
	for _, sinks := range rules.Sinks {
		read = append(read, partsRead(sinks)...)
	}
	for _, src := range rules.ParamTypes {
		if slices.ContainsFunc(read, func(names []string) bool { return readsField(names, src.EmptyWhenReceived) }) {
			if types == nil {
				types = map[string]bool{}
			}
			types[sites.TypeKey(src.Type)] = true
		}
	}
	return types
}

// partsRead are the fields, by name, that the sinks read below a value.
func partsRead(sinks []model.Sink) (out [][]string) {
	for _, sk := range sinks {
		if sk.Field != "" {
			out = append(out, model.FieldNames(sk.Field))
		}
		for _, p := range sk.Parts {
			out = append(out, model.FieldNames(p.Field))
		}
	}
	return out
}

// readsField reports whether a read of the names below a value reads one of the fields (dotted), or below one of them.
func readsField(names []string, fields []string) bool {
	read := strings.Join(names, ".") + "."
	return slices.ContainsFunc(fields, func(f string) bool { return strings.HasPrefix(read, f+".") })
}

// emptyWhenReceived reports whether the sink, reading the field (dotted names) below the element f, reads a field that
// the received value usually does not carry: f is still the received value itself, no function that is not read has had it, and every
// rule of the source that gives the label says so.
func (s *state) emptyWhenReceived(f found, field string, in *sg.Instr) bool {
	if f.E.Kind != Real || f.E.path == 0 || field == "" || !s.eng.receivedEmpty[f.E.path.str()] ||
		s.markedByOther(f.Cell.Root, in) || s.hadByOther(f.E, in) {
		return false
	}
	src := s.eng.sites.ByID[f.E.Origin()]
	if src == nil {
		return false
	}
	names, gives := strings.Split(field, "."), false
	for _, r := range src.Src {
		if !slices.Contains(r.Labels, f.E.Label()) {
			continue
		}
		if !readsField(names, r.EmptyWhenReceived) {
			return false
		}
		gives = true
	}
	return gives
}

// noteReceivedSent records, at the call of the sink, that the received value f is passed on to it and no finding is
// made for the field it reads. It stands beside a finding at the same call too: that one is about a value that was
// written, this one about what was received. The notes of one call are one (collect joins them by function, symbol and
// place).
func (s *state) noteReceivedSent(site *sites.Site, f found, field string) {
	if s.inDep() || !s.eng.table.finds(site.ID, f.E.Label()) {
		return
	}
	u := newUncertainty(KindReceivedValueSent, fmt.Sprintf("received_value_sent: a received %s is passed on to %s, which reads its %s. "+
		"The field is usually empty as the value was received, so that gives no finding, but the sender can fill it (the URL.Host of an HTTP "+
		"request is set when the client sends the absolute form, GET http://host/…): check this if the program relays what it receives",
		f.E.path.str(), site.Symbol, field), site.Symbol)
	u.Func, u.pos = site.Func, site.Pos()
	s.uncertain = append(s.uncertain, u)
}
