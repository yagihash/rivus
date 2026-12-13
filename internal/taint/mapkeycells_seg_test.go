package taint

import (
	"testing"

	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/sg"
)

// A key is text of the analysed program: its control characters (but newline and tab) are escaped in the segment.
func TestConstKeySegEscapesControlCharacters(t *testing.T) {
	seg := func(s string) string {
		return constKeySeg(&sg.Value{Kind: sg.KConst, Const: &ir.Const{Kind: ir.ConstString, Value: s}})
	}
	for in, want := range map[string]string{
		"a/b%":     "[=s:a%2Fb%25]",
		"a\x1b[0m": "[=s:a%1B[0m]",
		"a\x00b":   "[=s:a%00b]",
		"a\x7fb":   "[=s:a%7Fb]",
		"a\nb\tc":  "[=s:a\nb\tc]",
		"\xff":     "[=s:\xff]",
		"\xfe":     "[=s:\xfe]",
	} {
		if got := seg(in); got != want {
			t.Errorf("constKeySeg(%q) = %q, want %q", in, got, want)
		}
	}
}
