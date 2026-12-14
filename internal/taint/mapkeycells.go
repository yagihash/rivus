package taint

import (
	"fmt"
	"strings"
	"unicode/utf8"

	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/sg"
)

// The value of a map under a constant key (a string or an integer literal) has a cell of its own, "[=s:name]" or "[=i:3]", as the
// element k of an array has "[k]" (elemidx.go): `m["a"] = x` and a read of `m["b"]` do not meet. It is told apart from the numeric
// "[k]" of the keys that goir/mapelem.go proves nothing else can change: that one drops the note for the whole map it is proved
// for; this one is for every map, and says only which key the access names, so it needs no proof. The relation of "[]" (any
// key: a key that is not a constant, a range, a whole copy) to the cells is the one of "[k]" (segCompat): each sees the other, so
// a write under an unknown key still reaches the read of a constant key. The map's own keys stay in "[k]" (a letter).
//
// Go and Dart: the instruction says Keyed, and the key is a constant of the function (sg.KConst). Rust has its own cells for the
// keys of a HashMap, which this does not touch.

// keySegPrefix starts the segment of a constant key of a map.
const keySegPrefix = "[="

// maxKeySegLen bounds the text of a key that has a cell of its own: a longer key is any key.
const maxKeySegLen = 64

// isKeySeg reports whether the segment is the cell of a constant key of a map.
func isKeySeg(seg string) bool {
	return len(seg) > len(keySegPrefix) && strings.HasPrefix(seg, keySegPrefix) && seg[len(seg)-1] == ']'
}

// isCellSeg reports whether the segment is a "[k]" of an array or the cell of a constant key of a map.
func isCellSeg(seg string) bool { return isIdxSeg(seg) || isKeySeg(seg) }

// bidiControl says that r is a character that sets the direction of the text around it (the marks, the embeddings and
// overrides, the isolates): shown in a terminal, it can make a key read as another text.
func bidiControl(r rune) bool {
	return r == 0x061c || r == 0x200e || r == 0x200f || r >= 0x202a && r <= 0x202e || r >= 0x2066 && r <= 0x2069
}

// constKeySeg is the segment of the cell of the constant key v, and "" when v is not a string or an integer constant.
func constKeySeg(v *sg.Value) string {
	if v == nil || v.Kind != sg.KConst || v.Const == nil {
		return ""
	}
	var kind string
	switch v.Const.Kind {
	case ir.ConstString:
		kind = "s:"
	case ir.ConstInt:
		kind = "i:"
	default:
		return ""
	}
	if v.Const.Truncated || len(v.Const.Value) > maxKeySegLen {
		return ""
	}
	// the path is split at "/": it is written as %2F ("%" first, so that the two are not mixed)
	text := strings.ReplaceAll(strings.ReplaceAll(v.Const.Value, "%", "%25"), "/", "%2F")
	// the key is text of the analysed program and the path may reach output and logs: control characters (but newline and
	// tab) are written as %XX the same way: C0 and DEL, and, as the bytes of their UTF-8, C1 (U+0080..U+009F) and the
	// characters that turn the direction of the text (bidiControl)
	var sb strings.Builder
	// by byte, not by rune: a byte that is not UTF-8 must stay itself, not become U+FFFD (two keys would be one cell)
	for i := 0; i < len(text); {
		c := text[i]
		if c < 0x20 && c != '\n' && c != '\t' || c == 0x7f {
			fmt.Fprintf(&sb, "%%%02X", c)
			i++
			continue
		}
		if c >= 0x80 {
			if r, n := utf8.DecodeRuneInString(text[i:]); r != utf8.RuneError && (r >= 0x80 && r <= 0x9f || bidiControl(r)) {
				for _, b := range []byte(text[i : i+n]) {
					fmt.Fprintf(&sb, "%%%02X", b)
				}
				i += n
				continue
			}
		}
		sb.WriteByte(c)
		i++
	}
	text = sb.String()
	return keySegPrefix + kind + text + "]"
}

// keyedCellLocs are the cells of the value of a map that a keyed access names by a constant key (base is the map), and nil
// where the access names any key (or it is not a keyed access of a map).
func (s *state) keyedCellLocs(in *sg.Instr, base []Loc) []Loc {
	if in.IR == nil || strings.Contains(s.fn.ID, "::") || !in.IR.Keyed || in.IR.CharRead || in.IR.Elem != 0 || len(in.Args) < 2 {
		return nil
	}
	seg := constKeySeg(in.Args[1])
	if seg == "" {
		return nil
	}
	out := make([]Loc, len(base))
	for i, l := range base {
		out[i] = Loc{l.Root, pathJoin(l.Path, seg)}
	}
	return out
}

// valueKeySeg is the cell of a constant key that a read of "[]" found its value at (the last segment of the cell's path), and ""
// when the value was found at any other cell.
func valueKeySeg(cell string) string {
	i := strings.LastIndexByte(cell, '/')
	if i < 0 || !isKeySeg(cell[i+1:]) {
		return ""
	}
	return cell[i+1:]
}

// copyKeepsKeyCell is the destination of a copy of a container that moves "[]" to "[]" (`arg0[] -> result[]`) for the value that
// was found at the cell of a constant key: the same cell of the destination, so the keys stay apart.
func copyKeepsKeyCell(d Loc, from string) Loc {
	seg := valueKeySeg(from)
	if seg == "" || !strings.HasSuffix(d.Path, "/[]") {
		return d
	}
	return Loc{d.Root, d.Path[:len(d.Path)-len("[]")] + seg}
}
