package taint

// The columns of a summary are built by append, and a summary stays for the whole analysis: the room that append left over
// stays with it.

// clip gives the outputs of a summary that is made, and the elements of each, arrays without much room to spare. The summary
// is not read by another goroutine yet.
func (sum *Summary) clip() {
	sum.Outputs = clipped(sum.Outputs)
	for i := range sum.Outputs {
		sum.Outputs[i].Elems = clipped(sum.Outputs[i].Elems)
	}
}

// clipped is s, or a copy of it of its length when the room to spare is more than an eighth of the length. Below that it
// is not copied: the allocator rounds a size up to a size class, by about as much, so a copy would give little back.
// (slices.Clip would free nothing: it keeps the array.)
func clipped[T any](s []T) []T {
	if cap(s)-len(s) <= len(s)/8 {
		return s
	}
	out := make([]T, len(s))
	copy(out, s)
	return out
}
