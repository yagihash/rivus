package taint

// wrappedSlotAliases are the entries of a Dart function for a cell of a parameter or of a result that points to an object the
// function made, which holds a pointer to a parameter in turn (`subs.add(Entry(sub))`, `e = Entry(sub)`): the caller reads the
// parameter's object through the cell and that object's. slotAliasOuts says only the cells that point to a parameter themselves.
// The entries are Spare: they must not push the other aliases of the function out of its summary (boundAliases).
func (s *state) wrappedSlotAliases(g *heldGraph, rets []Loc, idx []int) []AliasOut {
	var out []AliasOut
	for slot, targets := range s.ptrAlias {
		from := s.slotOwners(slot, rets, idx)
		if len(from) == 0 {
			continue
		}
		for _, t := range sortedLocs(targets) { // which entries a walk keeps must not depend on the order of the map
			if t.Path != "" || !s.madeInside(t.Root) {
				continue
			}
			for _, f := range from {
				for _, a := range s.heldParams(g, t, f.Path+"/*", slot.Root) {
					// (a parameter's own cell that leads back to itself says nothing)
					if f.Kind == OutParam && f.Index == a.Param && a.Path == a.TPath {
						continue
					}
					a.Kind, a.Index, a.Spare = f.Kind, f.Index, spareSome
					out = append(out, a)
				}
			}
		}
	}
	return out // (boundAliases sorts them: the order of the map does not show)
}
