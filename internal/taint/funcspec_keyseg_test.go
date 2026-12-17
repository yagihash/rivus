package taint

import (
	"testing"

	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/sg"
)

// The key of a lookup is the cell of its constant when the key is a copy of that constant only: a variable that two
// constants reach (`var k = 'a'; if (c) k = 'b'; m[k]`) and a key a caller gives stay any key, or a source put in the cell of
// the constant that was not chosen would be missed.
func TestKeySegOfCopiesAndAnyKey(t *testing.T) {
	str := func(v string) *sg.Value {
		return &sg.Value{Kind: sg.KConst, Const: &ir.Const{Kind: ir.ConstString, Value: v}}
	}
	copyOf := func(v *sg.Value) *sg.Value {
		return &sg.Value{Kind: sg.KResult, Instr: &sg.Instr{Op: ir.OpCopy, Args: []*sg.Value{v}}}
	}
	fn := &sg.Func{ID: "package:p/a.dart#f"}
	s := &state{fn: fn}
	b := str("b")
	want := constKeySeg(b)
	if want == "" {
		t.Fatal("no segment for a constant")
	}
	// (a) a copy of 'b' is the cell of 'b' only
	if got := s.keySegOf(copyOf(copyOf(b))); got != want {
		t.Errorf("copy of a constant: %q, want %q", got, want)
	}
	// (b) a φ of 'a' and 'b' is any key, and so is a copy of it
	phi := &sg.Value{Kind: sg.KPhi, Func: fn}
	if got := s.keySegOf(phi); got != "" {
		t.Errorf("phi: %q, want any key", got)
	}
	if got := s.keySegOf(copyOf(phi)); got != "" {
		t.Errorf("copy of a phi: %q, want any key", got)
	}
	// (c) a parameter nobody gave a constant for is any key
	param := &sg.Value{Kind: sg.KParam, Func: fn, Param: 0}
	if got := s.keySegOf(copyOf(param)); got != "" {
		t.Errorf("parameter: %q, want any key", got)
	}
}
