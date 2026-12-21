package taint

import (
	"strings"

	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/model"
	"github.com/yagihash/rivus/internal/sg"
)

// sourceIsTargetType reports whether every value the flow reads has, as its type, the type that every argument it writes into
// points to (Flow.SameShapeIfTarget). errors.As stores the error it was given as it is when the error is of the target's type, so
// the shape is kept; it looks through Unwrap for any other, and what it stores is then a part of the argument. A type that is not
// known (an interface that no concrete value was converted to) is not the same.
func (s *state) sourceIsTargetType(cc *callCtx, from, to model.Selector) bool {
	srcs, dsts := s.selectVals(cc, from), s.selectVals(cc, to)
	if len(srcs) == 0 || len(dsts) == 0 {
		return false
	}
	for _, d := range dsts {
		pt := string(interfaceOrigin(d))
		if !strings.HasPrefix(pt, "*") {
			return false
		}
		for _, v := range srcs {
			if t := interfaceOrigin(v); t == "" || string(t) != pt[1:] {
				return false
			}
		}
	}
	return true
}

// interfaceOrigin is the type of the value that an interface was made from (the error or any that a call is given), or the type of
// v itself when it is not such an interface.
func interfaceOrigin(v *sg.Value) ir.TypeID {
	for i := 0; i < 4 && v != nil && v.Kind == sg.KResult && v.Instr != nil; i++ {
		in := v.Instr
		if in.Op != ir.OpConvert || in.IR == nil || len(in.Args) != 1 {
			break
		}
		switch in.IR.Operator {
		case "make_interface":
			return in.Args[0].Type
		case "change_interface":
			v = in.Args[0]
			continue
		}
		break
	}
	if v == nil {
		return ""
	}
	return v.Type
}
