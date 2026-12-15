package constcmp

import (
	"go/constant"
	"go/token"
	"testing"

	"github.com/yagihash/rivus/internal/lang"
)

func TestCanCompare(t *testing.T) {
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
		if got := canCompare(c.l, c.op, c.r); got != c.ok {
			t.Errorf("%s: got %v", name, got)
		}
	}
}

func TestAlign(t *testing.T) {
	f, tr := constant.MakeBool(false), constant.MakeBool(true)
	zero, one, two := constant.MakeInt64(0), constant.MakeInt64(1), constant.MakeInt64(2)
	for name, c := range map[string]struct {
		l, r constant.Value
		eq   bool // whether the pair is comparable and equal after Align
		ok   bool // whether the pair is comparable after Align
	}{
		"false is 0":     {f, zero, true, true},
		"0 is false":     {zero, f, true, true},
		"true is 1":      {tr, one, true, true},
		"true is not 0":  {tr, zero, false, true},
		"bool against 2": {tr, two, false, false},
		"bool, bool":     {tr, tr, true, true},
		"int, int":       {one, two, false, true},
	} {
		l, r := align(c.l, c.r)
		if got := canCompare(l, token.EQL, r); got != c.ok {
			t.Errorf("%s: canCompare %v", name, got)
		} else if got && constant.Compare(l, token.EQL, r) != c.eq {
			t.Errorf("%s: equal %v", name, !c.eq)
		}
	}
}

func TestFoldBoolInt(t *testing.T) {
	tr, one := constant.MakeBool(true), constant.MakeInt64(1)
	for _, c := range []struct {
		lg        lang.Lang
		op        token.Token
		res, done bool
	}{
		{lang.Go, token.EQL, false, false},
		{lang.Dart, token.EQL, false, true},
		{lang.Dart, token.NEQ, true, true},
		{lang.Dart, token.LSS, false, false},
		{lang.Rust, token.EQL, true, true},
	} {
		res, done := Fold(c.lg, tr, c.op, one)
		if res != c.res || done != c.done {
			t.Errorf("%s %v: got %v, %v", c.lg, c.op, res, done)
		}
	}
}

func TestFoldUnknownLang(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Error("an unknown language was folded as Go")
		}
	}()
	Fold(lang.Lang("perl"), constant.MakeInt64(1), token.EQL, constant.MakeInt64(1))
}
