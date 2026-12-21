package goir

import (
	"go/constant"
	"go/types"
	"strings"

	"golang.org/x/tools/go/ssa"

	"github.com/yagihash/rivus/internal/ir"
)

// A format that has only %T verbs prints the type of its operands and nothing of what they hold, but the model of
// fmt.Sprintf (`args -> result`) cannot tell: it does not read the format. So the call of such a function is given
// an empty operand slice here, where the format is read, and the model stays one row for every format.
// Only the shape that is sure is taken: a constant format, plain verbs (no `*` width, no `[n]` index), every verb %T (or %%),
// and no more operands than verbs (an extra operand is printed as `%!(EXTRA ...)` with its value).
func (c *conv) dropTypeOnlyOperands(in *ir.Instr, sym string, args []ssa.Value) {
	rule, ok := stdRuleOf(sym)
	if !ok || rule.kind != stdFmt || rule.format < 0 || rule.operand >= len(args) || rule.format >= len(args) {
		return
	}
	k, ok := args[rule.format].(*ssa.Const)
	if !ok || k.Value == nil || k.Value.Kind() != constant.String {
		return
	}
	verbs, ok := typeOnlyVerbs(constant.StringVal(k.Value))
	if !ok {
		return
	}
	n, ok := operandCount(args[rule.operand])
	if !ok || n > verbs {
		return
	}
	in.Args[rule.operand] = c.val(ssa.NewConst(nil, args[rule.operand].Type()))
}

// operandCount gives the number of operands of a variadic `...any` argument: the length of the array that the slice is made on (a nil operand
// counts, as it does not have a type that variadicTypes could give), and 0 for a nil slice.
func operandCount(v ssa.Value) (int, bool) {
	switch v := v.(type) {
	case *ssa.Const:
		return 0, true
	case *ssa.Slice:
		alloc, ok := v.X.(*ssa.Alloc)
		if !ok {
			return 0, false
		}
		p, ok := alloc.Type().(*types.Pointer)
		if !ok {
			return 0, false
		}
		arr, ok := p.Elem().(*types.Array)
		if !ok {
			return 0, false
		}
		return int(arr.Len()), true
	}
	return 0, false
}

// typeOnlyVerbs gives the number of %T verbs of a format whose every verb is %T or %%, and whether the format is of that shape.
func typeOnlyVerbs(s string) (n int, ok bool) {
	for i := 0; i < len(s); i++ {
		if s[i] != '%' {
			continue
		}
		i++
		for i < len(s) && strings.IndexByte("+-# 0123456789.", s[i]) >= 0 {
			i++
		}
		if i >= len(s) {
			return 0, false
		}
		switch s[i] {
		case 'T':
			n++
		case '%':
		default:
			return 0, false
		}
	}
	return n, n > 0
}
