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
		// C1 and the characters that turn the direction of the text: escaped as the bytes of their UTF-8
		"a\u0080b": "[=s:a%C2%80b]",
		"a\u009fb": "[=s:a%C2%9Fb]",
		"a\u202eb": "[=s:a%E2%80%AEb]",
		"a\u2066b": "[=s:a%E2%81%A6b]",
		"a\u200fb": "[=s:a%E2%80%8Fb]",
		"a\u061cb": "[=s:a%D8%9Cb]",
		// text that is not a control stays: U+00A0 (no-break space), U+00E9, U+2065 (unassigned), U+4E2D
		"\u00a0\u00e9\u2065\u4e2d": "[=s:\u00a0\u00e9\u2065\u4e2d]",
		// a byte that is not UTF-8 stays itself, next to an escaped one: the lead byte of U+202E cut short is not U+202E
		"a\xe2\x80b": "[=s:a\xe2\x80b]",
		"\xc2\x80":   "[=s:%C2%80]",
		"\xc2":       "[=s:\xc2]",
	} {
		if got := seg(in); got != want {
			t.Errorf("constKeySeg(%q) = %q, want %q", in, got, want)
		}
	}
}

// Two keys that differ by a byte that is not UTF-8 stay two cells, and so do a key and its escaped form.
func TestConstKeySegKeepsDifferentKeysApart(t *testing.T) {
	seg := func(s string) string {
		return constKeySeg(&sg.Value{Kind: sg.KConst, Const: &ir.Const{Kind: ir.ConstString, Value: s}})
	}
	keys := []string{"\xc2", "\xc2\x80", "\xe2\x80", "\xe2\x80\xae", "\u202e", "%C2%80", "\xff", "\xfe", "\ufffd"}
	seen := map[string]string{}
	for _, k := range keys {
		s := seg(k)
		if prev, ok := seen[s]; ok && prev != k {
			t.Errorf("keys %q and %q have the same segment %q", prev, k, s)
		}
		seen[s] = k
	}
}
