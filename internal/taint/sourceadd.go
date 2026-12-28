package taint

import (
	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/model"
	"github.com/yagihash/rivus/internal/sites"
)

// addSource puts on dst, a value of type typ, what the source site gives: the element of each of its labels, and where
// the rules say that the value is checked from the start, what a sanitizer with that check would make of it. Every
// place where a source gives a value goes through here.
func (s *state) addSource(dst Loc, site *sites.Site, typ ir.TypeID, w *why) {
	for _, label := range site.Labels {
		e := s.sourceElem(label, site.ID, typ)
		check, ok := model.SharedCheck(site.Src, label)
		if !ok {
			s.add(dst, e, w)
			continue
		}
		for _, x := range sanitize([]Elem{e}, opOf(check), s.eng.rules) {
			s.add(dst, x, w)
		}
	}
}
