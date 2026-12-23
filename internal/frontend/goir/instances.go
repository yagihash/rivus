package goir

import (
	"sort"
	"strings"

	"github.com/yagihash/rivus/internal/ir"
)

// instanceNames collects the names with type arguments that the converted functions use: the symbols of the methods of
// generic types and interfaces (defined or called) and the types of the parameters. A method held as a value is found
// through the call in its wrapper, which is converted too. The rows that name one without type arguments are made rows
// of each (model.Rules.ExpandInstances).
type instanceNames map[string]bool

func (n instanceNames) add(name string) {
	if strings.Contains(name, "[") {
		n[name] = true
	}
}

func (n instanceNames) addFunc(f *ir.Func) {
	n.add(f.Symbol)
	for _, p := range f.Params {
		n.add(string(p.Type))
	}
	for bi := range f.Blocks {
		for ii := range f.Blocks[bi].Instrs {
			if c := f.Blocks[bi].Instrs[ii].Callee; c != nil {
				n.add(c.Symbol)
			}
		}
	}
}

func (n instanceNames) sorted() []string {
	out := make([]string, 0, len(n))
	for name := range n {
		out = append(out, name)
	}
	sort.Strings(out)
	return out
}
