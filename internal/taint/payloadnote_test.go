package taint

import (
	"testing"

	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/sg"
)

// The note of an empty read of an Option's content is put only when the data of a source is below the holder of the Option that is
// read (`/a` of `/a/Some.0`): data in another field (`/b`) is not what the read missed.
func TestNotePayloadEmptyNeedsDataBelowTheHolder(t *testing.T) {
	cases := []struct {
		name string
		at   string // where the data of the source is, below the argument
		ep   string
		want bool
	}{
		{"the same holder, another step below it", "/a/*/[]", "/a/Some.0", true},
		{"another field", "/b", "/a/Some.0", false},
		{"a field that starts with the same letters", "/ab", "/a/Some.0", false},
		{"the argument is the Option", "/*/[]", "/Some.0", true},
		{"the argument is the Option, data in a field", "/b", "/Some.0", true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			s := newChainState()
			s.expandMemo = map[Elem][]expanded{}
			root := Root{&sg.Value{Class: ir.ClassStruct}, -1}
			s.cellsOf(root)[c.at] = Set{RealElem("user_input", "site-1"): &why{}}
			s.notePayloadEmpty(Elem{Kind: Param, Param: 0}, c.ep, []Loc{{root, ""}})
			if got := s.payloadEmpty != 0; got != c.want {
				t.Errorf("note = %v, want %v", got, c.want)
			}
		})
	}
}
