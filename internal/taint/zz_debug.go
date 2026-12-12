package taint

import (
	"fmt"

	"github.com/yagihash/rivus/internal/sg"
)

func debugDump(s *state) {
	out := ""
	for _, b := range s.fn.Blocks {
		for _, in := range b.Instrs {
			f, fn := "", ""
			if in.IR != nil {
				f, fn = in.IR.Field, string(in.IR.Func)
			}
			ids := func(vs []*sg.Value) []string {
				var r []string
				for _, v := range vs {
					r = append(r, fmt.Sprintf("%p", v))
				}
				return r
			}
			callee := ""
			if in.Callee != nil {
				callee = string(in.Callee.Func)
			}
			out += fmt.Sprintf("DBG %s b%d: %v dst=%v args=%v field=%q func=%q callee=%q\n", s.fn.ID, b.Index, in.Op, ids(in.Dsts), ids(in.Args), f, fn, callee)
		}
	}
	panic(out)
}
