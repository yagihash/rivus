package constcmp

import (
	"go/constant"
	"go/token"
	"testing"
)

func TestComparable(t *testing.T) {
	i, s, b := constant.MakeInt64(1), constant.MakeString("a"), constant.MakeBool(true)
	for name, c := range map[string]struct {
		l  constant.Value
		op token.Token
		r  constant.Value
		ok bool
	}{
		"ints":         {i, token.LSS, i, true},
		"strings":      {s, token.LSS, s, true},
		"bool equal":   {b, token.EQL, b, true},
		"bool order":   {b, token.LSS, b, false},
		"int, string":  {i, token.EQL, s, false},
		"bool, string": {b, token.EQL, s, false},
	} {
		if got := Comparable(c.l, c.op, c.r); got != c.ok {
			t.Errorf("%s: got %v", name, got)
		}
	}
}
