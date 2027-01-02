package taint

// rowWriteWays keeps the ways of a summary to the writes of rows (rowwrite.go) small. Such a way only ever gives one
// note at its site, so what it tells a caller is which part of which parameter is written there. A write of a whole
// object (the data of a template) reads every path below the parameter, and among functions that call each other on a
// tree those paths have no end in sight: past maxOutElems of them for one site and parameter, as for an output
// (widen), one way stands for all of them. It reads more than they did, which can add a note and never take one away.
func (s *state) rowWriteWays(sinks []*SinkReach) []*SinkReach {
	type key struct {
		site, mods, cap string
		param           int32
	}
	keyOf := func(k *SinkReach) (key, bool) {
		if site := s.eng.siteOf(k.Site); site == nil || !site.RowWrite {
			return key{}, false
		}
		return key{k.Site, k.Elem.Mods(), capScope(k.Elem.Path()), k.Elem.Param}, true
	}
	count := map[key]int{}
	for _, k := range sinks {
		if by, ok := keyOf(k); ok {
			count[by]++
		}
	}
	at := map[key]int{}
	out := sinks[:0:0]
	for _, k := range sinks {
		by, ok := keyOf(k)
		if !ok || count[by] <= maxOutElems {
			out = append(out, k)
			continue
		}
		whole := *k
		whole.Elem.path = intern(by.cap)
		whole.Elem = readingToo(whole.Elem, k.Elem)
		whole.Field = ""
		i, have := at[by]
		if !have {
			at[by] = len(out)
			out = append(out, &whole)
			continue
		}
		// mergeSinkReach keeps the element of one of the two, which are both copies made here
		elem := readingToo(out[i].Elem, whole.Elem)
		m := mergeSinkReach(out[i], &whole)
		m.Elem = elem
		out[i] = m
	}
	return out
}
