package taint

// keptResultAliases are the entries of a Dart function for a result that a cell of a parameter holds as well (`c = x;
// return x`, `m[k] = x; return x`): the result is what the cell points to (aliasRet), so a write through either is read
// through the other. It is what sharedObjectAliases says of a Go function, read from ptrAlias as the rest of what Dart says
// is, so that a store that a called function or a model made counts too. An element of a list or a map is a cell as well:
// which element it is is not told, so the result is every one (a missed flow otherwise; the finding has a pointer_alias
// note). The cell must point to the result itself, not to a part of it or to what it is a part of.
func (s *state) keptResultAliases(rets []Loc, idx []int) []AliasOut {
	results := map[Loc][]int{} // the results that are at each place
	for n, l := range rets {
		results[l] = append(results[l], idx[n])
	}
	var out []AliasOut
	for slot, targets := range s.ptrAlias {
		p, ok := s.paramRoot[slot.Root]
		if !ok {
			continue
		}
		for t := range targets {
			for _, i := range results[t] {
				out = append(out, AliasOut{Kind: aliasRet, Index: i, Param: p, TPath: slot.Path + "/*", Spare: spareKept})
			}
		}
	}
	return out // (boundAliases sorts them: the order of the map does not show)
}
