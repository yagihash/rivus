package modelfile

import "github.com/yagihash/rivus/internal/model"

// Header is what a model file says of itself, without its rows being lowered: of its rule set, the library that loads it
// (Pack) and the versions it was checked against. ok is false for what is not a model file, and for a file that asks for a
// body not to be read: what it declares comes out of its rows, so it takes RuleSet.
func (l *Layered) Header(file FileID) (header *model.RuleSet, ok bool) {
	m := l.models[file]
	if m == nil || m.Bodies.replaces() {
		return nil, false
	}
	lw := &lowering{l: l, m: m}
	lw.record()
	return &lw.rs, true
}
