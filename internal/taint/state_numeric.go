package taint

import (
	"sort"
	"strings"

	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/sg"
)

// numericStop is the first place where the data of a source site stopped at a number
// or a bool in a function.
type numericStop struct {
	label string
	pos   ir.Pos
}

// noteNumericStop records that data that came from a source (a concrete label) was about to
// become a number or a bool, where it is not followed: the place where an input is parsed
// into a number, or measured.
func (s *state) noteNumericStop(e Elem, w *why, v *sg.Value) {
	origin := e.Origin()
	if isUnchecked(origin) {
		return
	}
	if _, ok := s.numericStops[origin]; ok {
		return
	}
	pos := v.Pos
	if w != nil && w.pos != (cpos{}) {
		pos = w.pos.pos()
	}
	if s.numericStops == nil {
		s.numericStops = map[string]numericStop{}
	}
	s.numericStops[origin] = numericStop{label: e.Label(), pos: pos}
}

// countNumericStop counts one dropped element (summary.numeric_stops). v is the number or bool that it did not enter: when
// that is a character read, every element counts (a parameter's too: the text is the parameter); otherwise only the data
// of a source does (the symbolic elements of parameters are everywhere and say nothing).
func (s *state) countNumericStop(v *sg.Value, e Elem) {
	if e.Kind == Real && isUnchecked(e.Origin()) {
		return
	}
	if isCharRead(v) {
		s.charCount++
	} else if e.Kind == Real {
		s.numericCount++
	}
}

// isCharRead reports whether the value is one element read out of text (not at a constant index): a byte or a rune of a string (s[i], range s,
// codeUnitAt, chars()), or of a byte or rune sequence. By its type where the language keeps byte, rune and char apart
// from the other numbers (Go, Rust), and by the instruction that made it.
func isCharRead(v *sg.Value) bool {
	if v == nil {
		return false
	}
	if constIndexRead(v) {
		return false // s[0]: one place of the text, not the text handled one character at a time
	}
	v = throughCopies(v)
	in := v.Instr
	if in != nil && in.IR != nil && in.IR.CharRead {
		return true // what the extractor says (ir.Instr.CharRead)
	}
	// The rest is the judgment that the core keeps for the languages whose extractor does not set CharRead yet (Dart, Rust),
	// and for the values that are one by their type (Go's byte and rune). It names the languages' own symbols, and is used only
	// to count (numeric_stops): the decision of what flows must read the attribute alone. To be removed (issue 185).
	switch string(v.Type) {
	case "byte", "rune", "char":
		return true
	}
	if in == nil {
		return false
	}
	switch in.Op {
	case ir.OpFieldLoad:
		// Rust: the value inside the Option that Iterator::next of the bytes or the chars of a str gave
		if len(in.Args) > 0 && in.Args[0] != nil {
			if nx := throughCopies(in.Args[0]); nx.Instr != nil && nx.Instr.Op == ir.OpCall && calleeSymbol(nx.Instr) == "std::iter::Iterator::next" &&
				len(nx.Instr.Args) > 0 && nx.Instr.Args[0] != nil {
				it := string(nx.Instr.Args[0].Type)
				return strings.Contains(it, "std::str::Bytes") || strings.Contains(it, "std::str::Chars") || strings.Contains(it, "std::str::CharIndices")
			}
		}
	case ir.OpIndexLoad:
		// s[i] of a string, or u[i] of the code units or the runes of one (Dart)
		return len(in.Args) > 0 && in.Args[0] != nil && (in.Args[0].Class == ir.ClassString || isTextSequence(in.Args[0]))
	case ir.OpCall:
		sym := calleeSymbol(in)
		for _, n := range charReadSymbols {
			if strings.HasSuffix(sym, n) {
				return true
			}
		}
		// the element of a loop over the code units or the runes of a string (Dart: iter.start(s.codeUnits), then iter.next)
		if sym == "iter.next" && len(in.Args) > 0 && in.Args[0] != nil {
			if st := throughCopies(in.Args[0]); st.Instr != nil && st.Instr.Op == ir.OpCall && calleeSymbol(st.Instr) == "iter.start" &&
				len(st.Instr.Args) > 0 && st.Instr.Args[0] != nil {
				return isTextSequence(st.Instr.Args[0])
			}
		}
	}
	return false
}

// constIndexRead reports whether the value is an element at a constant index (through copies and conversions: Rust
// `s.as_bytes()[0] as char`).
func constIndexRead(v *sg.Value) bool {
	for i := 0; i < 8 && v != nil && v.Instr != nil; i++ {
		in := v.Instr
		switch {
		case (in.Op == ir.OpCopy || in.Op == ir.OpConvert) && len(in.Args) == 1:
			v = in.Args[0]
		case in.Op == ir.OpIndexLoad && len(in.Args) > 1 && in.Args[1] != nil:
			return throughCopies(in.Args[1]).Kind == sg.KConst
		default:
			return false
		}
	}
	return false
}

// constStringByteRead reports whether the value is the byte at a constant index of a string (Go: t[0]), through copies and
// conversions. It is not a character read for the count (isCharRead), but the data of a text that stops there is as lost for
// the callers as at s[i]: they are told too (Summary.CharStopped).
func constStringByteRead(v *sg.Value) bool {
	for i := 0; i < 8 && v != nil && v.Instr != nil; i++ {
		in := v.Instr
		switch {
		case (in.Op == ir.OpCopy || in.Op == ir.OpConvert) && len(in.Args) == 1:
			v = in.Args[0]
		case in.Op == ir.OpIndexLoad && len(in.Args) > 1 && in.Args[0] != nil && in.Args[1] != nil:
			return in.Args[0].Class == ir.ClassString && throughCopies(in.Args[1]).Kind == sg.KConst
		default:
			return false
		}
	}
	return false
}

// isCharType reports whether the value is a byte, a rune or a char by its type: a function that returns one makes text of it
// (the callback of strings.Map), so what it does with a character is not nothing for its callers.
func isCharType(v *sg.Value) bool {
	switch string(v.Type) {
	case "byte", "rune", "char":
		return true
	}
	return false
}

// throughCopies follows copies back to the value that was made (a few steps: a copy chain is short), as far as it stays the
// same (copiedFrom).
func throughCopies(v *sg.Value) *sg.Value {
	for i := 0; i < 8; i++ {
		from := copiedFrom(v)
		if from == nil {
			break
		}
		v = from
	}
	return v
}

// copiedFrom is what v is a copy of, when the two are the same value or the same container, and nil else. A slice expression
// (View) of a slice or of an array is taken as the container it is a part of. A part of anything else, a text (`k[1:]`) or a
// type parameter that may be one, is another value: read as `k`, it would be compared and used as a key as `k`'s constant,
// and the branch or the cell that holds the flow would be left out.
func copiedFrom(v *sg.Value) *sg.Value {
	in := v.Instr
	if in == nil || in.Op != ir.OpCopy || len(in.Args) != 1 || in.Args[0] == nil {
		return nil
	}
	if from := in.Args[0]; in.IR == nil || !in.IR.View || from.Class == ir.ClassContainer || from.Class == ir.ClassPointer {
		return from
	}
	return nil
}

func calleeSymbol(in *sg.Instr) string {
	if in.Callee == nil {
		return ""
	}
	return in.Callee.Symbol
}

// isTextSequence reports whether the value is the code units or the runes of a text (Dart: s.codeUnits, s.runes; Rust: s.as_bytes()).
func isTextSequence(v *sg.Value) bool {
	v = throughCopies(v)
	if v.Instr == nil || v.Instr.Op != ir.OpCall {
		return false
	}
	sym := calleeSymbol(v.Instr)
	return strings.HasSuffix(sym, "String.codeUnits") || strings.HasSuffix(sym, "String.runes") || strings.HasSuffix(sym, "::as_bytes")
}

// charReadSymbols end the symbols of the calls that give one character (a code unit) of a text.
var charReadSymbols = []string{".codeUnitAt"}

// charStopDetail starts the detail of the note that a call is given when data of a source is passed to a function that reads it
// one character at a time (Summary.CharStopped).
const charStopDetail = "char_read_in_callee: "

// numStopDetail starts the detail of the note that a call is given when data of a source is passed to a function where it stops at a
// number or a bool (a comparison, a length) and goes nowhere else, in a function that has a sink (Summary.NumberStopped).
const numStopDetail = "number_stop_in_callee: "

func isCharStopNote(u *Uncertainty) bool {
	return u.Kind == KindNumericStop && (strings.HasPrefix(u.Detail, charStopDetail) || strings.HasPrefix(u.Detail, numStopDetail))
}

// posBefore orders places: the file, the line, the column.
func posBefore(a, b ir.Pos) bool {
	if a.File != b.File {
		return a.File < b.File
	}
	if a.Line != b.Line {
		return a.Line < b.Line
	}
	if a.Col != b.Col {
		return a.Col < b.Col
	}
	return a.Offset < b.Offset
}

// carriesOut reports whether the function has an output that can carry data out: a result, or a parameter that it can write
// into (a pointer, a slice or a map, an interface, a struct), that is not a number or a bool. A function that gives nothing
// but a number or a bool (a check of a name) loses nothing at a character read that -numeric-taint would keep: it is not
// told to its callers. Decided by the types of the signature, and by the calls that are given something made of a character read
// (passesCharOn).
func (s *state) carriesOut() bool {
	if s.carries != 0 {
		return s.carries > 0
	}
	s.carries = -1
	for _, p := range s.fn.Params {
		switch p.Class {
		case ir.ClassNumber, ir.ClassBool, ir.ClassString, ir.ClassFunc:
		default:
			s.carries = 1
		}
	}
	for _, b := range s.fn.Blocks {
		for _, in := range b.Instrs {
			if in.Op != sg.OpReturn {
				continue
			}
			for _, a := range in.Args {
				if a != nil && (a.Class != ir.ClassNumber && a.Class != ir.ClassBool || isCharType(a)) {
					s.carries = 1
				}
			}
		}
	}
	if s.carries < 0 && s.passesCharOn() {
		s.carries = 1
	}
	return s.carries > 0
}

// passesCharOn reports whether the function hands something made of a character read to a call that can take it out (Sink(string(s[i])),
// exec.Command(string(r)), sb.WriteRune(r)): what it gives out is not in its outputs, but a sink or a callee past the read is not
// reached without -numeric-taint, so the callers are told too. A call that only checks the character (unicode.IsLetter(r),
// strings.ContainsRune(set, r): it gives a number or a bool and writes into nothing) does not count: that is the check function that
// carriesOut leaves out.
func (s *state) passesCharOn() bool {
	for _, b := range s.fn.Blocks {
		for _, in := range b.Instrs {
			if in.Op != ir.OpCall {
				continue
			}
			passes, writable := false, false
			for _, a := range in.Args {
				if a == nil {
					continue
				}
				if madeOfCharRead(a, 0) {
					passes = true
				} else if a.Class != ir.ClassNumber && a.Class != ir.ClassBool && a.Class != ir.ClassString {
					writable = true // a pointer, a slice, a map, an interface, a receiver: the character can be written there
				}
			}
			if !passes {
				continue
			}
			if checkOnlyCallee(in) {
				continue // a check of the project that gives nothing out: validRune(r) (checkonly.go)
			}
			if len(in.Dsts) == 0 || writable {
				return true // nothing comes back (a sink, a writer), or there is somewhere to put it
			}
			for _, d := range in.Dsts {
				if d != nil && d.Class != ir.ClassNumber && d.Class != ir.ClassBool {
					return true
				}
			}
		}
	}
	return false
}

// madeOfCharRead reports whether the value is a character read, or is made of one by copies, conversions, operators and phis.
func madeOfCharRead(v *sg.Value, depth int) bool {
	if v == nil || depth > 6 {
		return false
	}
	if isCharRead(v) || constStringByteRead(v) {
		return true
	}
	in := v.Instr
	if in == nil {
		return false
	}
	switch in.Op {
	case ir.OpCopy, ir.OpConvert, ir.OpUnop, ir.OpBinop, sg.OpPhi:
		for _, a := range in.Args {
			if madeOfCharRead(a, depth+1) {
				return true
			}
		}
	}
	return false
}

// noteCharStopped records that the data of parameter p stopped at a character read in function f (the smallest id stays).
func (s *state) noteCharStopped(p int, f string) {
	if have, ok := s.charStopped[p]; ok && have <= f {
		return
	}
	if s.charStopped == nil {
		s.charStopped = map[int]string{}
	}
	s.charStopped[p] = f
}

// noteNumStopped records that the data of parameter p stopped at a number or a bool in function f (the smallest id stays).
func (s *state) noteNumStopped(p int, f string) {
	if have, ok := s.numStopped[p]; ok && have <= f {
		return
	}
	if s.numStopped == nil {
		s.numStopped = map[int]string{}
	}
	s.numStopped[p] = f
}

// numberStopped are the parameters that Summary.NumberStopped names: the data stopped at a number or a bool here (or in a function
// that this one passes the parameter to), and it went nowhere else (no output, no sink: the flow is lost there and nowhere is it
// kept). Whether a caller is told is for the caller to say: only when this function has a sink (Summary.SinkInside), because then
// what the number would have carried to it is what -numeric-taint follows; a function that only checks a value loses nothing that
// the caller would look for. The stop is passed on through the functions in between whether or not they have a sink.
func (s *state) numberStopped(sum *Summary) []CharStop {
	if len(s.numStopped) == 0 {
		return nil
	}
	// Every kind of output counts here (a result, a parameter written, a global, a throw), for sum.Outputs holds them all.
	live := map[int]bool{}
	for _, o := range sum.Outputs {
		for _, oe := range o.Elems {
			if oe.E.Kind == Param {
				live[int(oe.E.Param)] = true
			}
		}
	}
	for _, sr := range sum.Sinks {
		if sr.Elem.Kind == Param {
			live[int(sr.Elem.Param)] = true
		}
	}
	var out []CharStop
	for p, f := range s.numStopped {
		if !live[p] {
			out = append(out, CharStop{p, f})
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Param < out[j].Param })
	return out
}

// numericRoot reports whether the root is a number or a bool that is not followed (what `add` stops at).
func (s *state) numericRoot(r Root) bool {
	v := r.V
	return v != nil && r.Idx < 0 && !s.eng.opts.NumericTaint && (v.Class == ir.ClassNumber || v.Class == ir.ClassBool)
}

// numericLoc reports whether the location is a number or a bool as a whole, which taint stops at
// unless asked to follow it (a rule whose sink is a size or a count needs that): it cannot carry an
// injection (a path, a query, a command, a URL).
func (s *state) numericLoc(l Loc) bool {
	return l.Path == "" && s.numericRoot(l.Root)
}

// charEnters reports whether the element goes into a number that taint stops at otherwise (-char-taint): a
// character read (markChar), or an element that is one already (a call that makes a number of a text has taken the mark
// off what it read from the text: carried).
func (s *state) charEnters(e Elem) bool {
	return s.eng.opts.CharTaint && (s.markChar || e.char)
}

// carried is what an element is when it is read from where it was found, to be put into a cell. A model or a call that has
// no body (s.noChar) makes no character of a text: the mark stays only on what is read from a number (unicode.ToUpper(r)),
// not from a text (a length, a count, a parse of what was made of characters).
func (s *state) carried(f found) Elem {
	if s.noChar && f.E.char && !(f.Cell.Path == "" && s.numericRoot(f.Cell.Root)) {
		return f.E.WithChar(false)
	}
	return f.E
}

// withCharNote is the hop with the char_transform note added (a copy, like withCutNote): a character read out of a text,
// or something made of one, entered a number here, which taint does not follow without -char-taint. The seed of a
// parameter has none: nothing was read there.
func (s *state) withCharNote(w *why) *why {
	if w == nil || s.fn == nil || hasKind(w.notes(), KindCharTransform) || (w.from == nil && w.desc == "param") {
		return w
	}
	c := *w
	c.rare = w.copyRare()
	c.setNotes(appendNote(c.notes(), s.pathNote(KindCharTransform,
		"a character read out of a text (or a value made of one, by arithmetic with a constant or a conversion to a text) was followed here: "+
			"the value is taken to be made of the text, which is more than the code may do with it (a comparison or a count of the text, an "+
			"escaping that rewrites each character) (-char-taint; more flows than there are, never fewer)", w.pos.pos())))
	return &c
}
