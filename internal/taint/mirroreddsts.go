package taint

// dstSet is where one output of a summary is written, with what mirror adds to it for one set of cut names.
type dstSet struct {
	dsts     []Loc
	list     *dstList    // dsts as the output writes them (applySummary)
	counts   map[Loc]int // how many times each destination is in dsts (plainDst)
	mirrored map[Loc]int
	ptrCut   map[Loc]bool // the destinations that only ptrCutMirror adds
}

// mirroredDsts is base followed by what mirror says of each of seeds. base is not written to.
//
// The set may hold thousands of destinations (the elements of a list as a receiver), so it grows in place: base
// is clipped once, which makes the first append copy it, and later appends go to the copy. That is safe
// because dsts has one owner while it grows, and nothing appends to or writes into it after it is returned.
// Clipping at every append instead would copy the whole set each time, which is quadratic in its size.
func (s *state) mirroredDsts(base, seeds []Loc, cutNames []string) dstSet {
	ds := dstSet{dsts: base[:len(base):len(base)]}
	for _, sd := range seeds {
		plain := map[Loc]bool{}
		for _, m := range s.mirror(sd, cutNames, false) {
			plain[m] = true
		}
		for _, m := range s.mirror(sd, cutNames, true) {
			ds.dsts = append(ds.dsts, m)
			if ds.mirrored == nil {
				ds.mirrored = map[Loc]int{}
			}
			ds.mirrored[m]++
			if !plain[m] {
				if ds.ptrCut == nil {
					ds.ptrCut = map[Loc]bool{}
				}
				ds.ptrCut[m] = true
			}
		}
	}
	if ds.mirrored != nil {
		ds.counts = make(map[Loc]int, len(ds.dsts))
		for _, x := range ds.dsts {
			ds.counts[x]++
		}
	}
	return ds
}
