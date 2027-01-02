package taint

import (
	"fmt"
	"strings"
	"unicode/utf8"

	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/model"
	"github.com/yagihash/rivus/internal/sg"
)

// The value of a map under a constant key (a string or an integer literal) has a cell of its own, "[=s:name]" or "[=i:3]", as the
// element k of an array has "[k]" (elemidx.go): `m["a"] = x` and a read of `m["b"]` do not meet. It is told apart from the numeric
// "[k]" of the keys that goir/mapelem.go proves nothing else can change: that one drops the note for the whole map it is proved
// for; this one is for every map, and says only which key the access names, so it needs no proof. The relation of "[]" (any
// key: a key that is not a constant, a range, a whole copy) to the cells is the one of "[k]" (segCompat): each sees the other, so
// a write under an unknown key still reaches the read of a constant key. The map's own keys stay in "[k]" (a letter).
//
// Go and Dart: the instruction says Keyed, and the key is a constant of the function (sg.KConst). Rust: a model names the cell
// (`arg0[arg1]`, model.Selector.KeyArg) and the key is a constant that the argument copies; the cell of the keys of the map stays
// "[k]" and a key that is not a constant is "[]".
//
// A model's `recv[argN]` puts the same cells below a receiver of any type: the constant argument picks a part of it (a generated
// accessor that takes the index of a field).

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
	seg := s.keySegOf(in.Args[1])
	if seg == "" {
		s.noteMapKeyParam(in.Args[1])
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

// modelCell is the cell that a model's selector names at the value v for a write (a destination), "" for the whole position. `argN[argM]`
// (Selector.KeyArg) is the cell of the constant key that argM is, or any key ("[]") where it is not constant; where v is no map (the
// same generic model is applied to a Vec or to a container of the project) it names the whole position, as the model did before the cell.
// `recv[argM]` names the cell whatever the receiver is.
func (s *state) modelCell(cc *callCtx, sel model.Selector, v *sg.Value) string {
	if sel.KeyArg == 0 {
		return sel.Cell
	}
	if !keyedPosition(sel, v) || sel.KeyArg-1 >= len(cc.args) {
		return ""
	}
	if seg := constKeySeg(throughCopies(cc.args[sel.KeyArg-1])); seg != "" {
		return seg
	}
	return sel.Cell
}

// keyedPosition reports whether the selector with a key (Selector.KeyArg) has cells at v: a receiver of any type, and an argument
// that is a map.
func keyedPosition(sel model.Selector, v *sg.Value) bool {
	return sel.Kind == model.SelRecv || isMapType(v.Type)
}

// readCell is where a flow reads what its source names at the value v (locs are the locations of v), and what of it to leave out
// (skip, nil: nothing). A source with a key (`argN[argM]`, Selector.KeyArg) of a map reads the cell of the key (and "[]", any key)
// and the whole map but the keys of it and the values under the other constant keys: a write through an alias of the whole map
// (the value that get_mut, values_mut and iter_mut hand out) lands beside the cells, not in one, and may be a write to this key.
// What a parameter holds as the map itself is read at the cells only (a summary says which cell of the parameter it reads, and the
// caller's cell is found by it). The value of a parameter that was put into the map (in a cell, or written through values_mut or
// iter_mut) is a value of the map like any other. The cells of the other sources are suffixed to each location, as before. A part of a receiver (`recv[argM]`) with a constant is read at its own cell only, which sees what was written under
// any key; a "[]" read of a parameter would see, at the caller, every part of the receiver.
func (s *state) readCell(cc *callCtx, sel model.Selector, v *sg.Value, locs []Loc) ([]Loc, func(f found) bool) {
	if sel.Part != "" {
		return suffix(locs, model.PartStep(sel.Part)), nil // a part of the position (`from: recv.value`)
	}
	if sel.KeyArg == 0 {
		if sel.Cell != "" {
			return s.mapCellLocs(v, locs, sel.Cell), nil
		}
		return locs, nil
	}
	if !keyedPosition(sel, v) {
		return locs, nil
	}
	own := ""
	if sel.KeyArg-1 < len(cc.args) {
		own = constKeySeg(throughCopies(cc.args[sel.KeyArg-1]))
	}
	cells := []string{"[]"}
	if own != "" {
		cells = []string{own}
		if sel.Kind != model.SelRecv {
			cells = append(cells, "[]")
		}
	}
	out := append([]Loc(nil), locs...)
	for _, c := range cells {
		out = append(out, s.mapCellLocs(v, locs, c)...)
	}
	return out, func(f found) bool {
		if f.E.Kind == Param && !hasElementCell(f.E.Path()) && !hasElementCell(f.Cell.Path) && !s.writtenToEveryKey(f.Cell) {
			return true // the whole of a parameter that is at the whole of the map: its cells are read by the cells above
		}
		for i := 0; i < len(f.Cell.Path); {
			seg, end := segAt(f.Cell.Path, i)
			if seg == "[k]" {
				return true
			}
			if isKeySeg(seg) {
				// the first key of the path is this map's; the ones after it are the keys of the maps held in the value (a nested
				// map written through get_mut, `m.get_mut("k").unwrap().get_mut("a")`), which the read of this key does not decide
				return own != "" && seg != own
			}
			i = end
		}
		return false
	}
}

// mapCellLocs is the cell of locs that a read names. A map that was made by an assignment (`let m = HashMap::from(..)`,
// `.collect()`) holds its cells below the "/*" of the variable that a pointer to it points to, as the cells of one that insert
// filled do too (insert writes both): a read through that pointer reads both.
func (s *state) mapCellLocs(v *sg.Value, locs []Loc, cell string) []Loc {
	out := suffix(locs, cell)
	if isMapType(v.Type) && pointsToContainerVar(s, v) {
		out = append(out, suffix(suffix(locs, "*"), cell)...)
	}
	return out
}

// hasKeySeg reports whether the path goes through the cell of a constant key of a map.
func hasKeySeg(p string) bool {
	for i := 0; i < len(p); {
		seg, end := segAt(p, i)
		if isKeySeg(seg) {
			return true
		}
		i = end
	}
	return false
}

// hasElementCell reports whether the path goes through "[]" or the cell of a key of a map, or through a part that the
// types lack, which may be either (typedCell).
func hasElementCell(p string) bool {
	if unknownPartAt(p) >= 0 {
		return true
	}
	for i := 0; i < len(p); {
		seg, end := segAt(p, i)
		if seg == "[]" || isKeySeg(seg) {
			return true
		}
		i = end
	}
	return false
}

// keyIsUnknown reports whether the key argument that sel names is not a constant.
func (s *state) keyIsUnknown(cc *callCtx, sel model.Selector) bool {
	return sel.KeyArg-1 >= len(cc.args) || constKeySeg(throughCopies(cc.args[sel.KeyArg-1])) == ""
}

// indexOfMapByConst reports whether the call is the lookup `m["k"]` of a map by a constant key. The result is the value of that key, not
// the storage of the whole map (the model names the cell: `arg0[arg1]`), so it is no alias of the argument, which would read the
// values of the other keys through it.
func indexOfMapByConst(in *sg.Instr) bool {
	return in.Callee != nil && in.Callee.Symbol == symIndexModel && len(in.Args) > 1 && isMapType(in.Args[0].Type) && constKeySeg(throughCopies(in.Args[1])) != ""
}
