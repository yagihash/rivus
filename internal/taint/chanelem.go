package taint

import (
	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/sg"
)

// A channel holds what is sent on it as its elements: a send is a store into the cells "<channel>/[]" and a receive is a
// load of them, so what the stores and the loads of the elements of a list know of the pointers in them holds for a
// channel too (a channel of channels, a reply channel in a struct that is sent).

// isChanSend reports whether in sends Args[1] on the channel Args[0].
func isChanSend(in *sg.Instr) bool {
	return in.Op == ir.OpCall && isCall(in, symChanSend) && len(in.Args) >= 2
}

// isChanRecv reports whether in receives from the channel Args[0] into Dsts[0].
func isChanRecv(in *sg.Instr) bool {
	return in.Op == ir.OpCall && isCall(in, symChanRecv) && len(in.Args) >= 1 && len(in.Dsts) >= 1
}
