package taint

import (
	"strings"

	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/sg"
)

// goNoteDetail is the detail of the note that a `go` statement puts on the hops of the call (calls.go).
const goNoteDetail = "the callee runs in another goroutine; the order of effects is not modelled"

// A `go` statement copies its arguments when it runs, and the sink is inside the goroutine: whatever the order, a value
// that came in as a number, a string or a bool (or as one element a channel carries) reaches the sink the same way. The
// order matters only for a value shared across the goroutine boundary (a pointer, a global, a captured variable, a
// channel's contents), so the note is taken off a hop only where copiedParam says the sink reads a copy. The sends and
// receives of a channel carry their own note (seqdrop.go), so a channel argument needs no note of the `go` statement
// for what its elements are. Anything that is not clearly a copy (a struct, an array, a pointer, a slice, a map, a
// function, an interface, a path into the argument, a captured variable) keeps the note.

// The note of a `go` statement is judged in two places, each for what it can see: goMark (seqmark.go) and keepSeqNotes
// (seqdrop.go) drop it where the channels and values handed over cannot make the order matter, at the path's steps;
// copiedParam drops it where the sink reads a parameter that was a copy, at the point the summary is applied
// (summary_apply.go), where the callee's parameter is known.

// copiedParam reports whether the sink reach reads a parameter of fn that the `go` statement handed over as a copy. Rust's
// `thread::spawn` has the same judgement for the values a closure captured: copiedFreeVar (rustcopied.go).
func (e *Engine) copiedParam(fn *sg.Func, sr SinkReach) bool {
	el := sr.Elem
	if sr.Field != "" || el.Kind != Param || el.Mods() != "" || int(el.Param) < 0 || int(el.Param) >= len(fn.Params) {
		return false
	}
	p := fn.Params[el.Param]
	switch el.Path() {
	case "":
		return copyClass(p.Class)
	case "/[]":
		t, ok := strings.CutPrefix(string(p.Type), "chan ")
		if !ok {
			return false
		}
		c, known := e.classOfType(ir.TypeID(t))
		return known && copyClass(c)
	}
	return false
}

func copyClass(c ir.TypeClass) bool {
	return c == ir.ClassNumber || c == ir.ClassString || c == ir.ClassBool
}

// classOfType gives the class of a type by what the values of the program of that type say (the IR carries no table of
// types); it is not known for a type no value has.
func (e *Engine) classOfType(t ir.TypeID) (ir.TypeClass, bool) {
	e.typeClassOnce.Do(func() {
		m := map[ir.TypeID]ir.TypeClass{}
		add := func(v *sg.Value) {
			if v != nil && v.Type != "" && v.Class != "" {
				m[v.Type] = v.Class
			}
		}
		for _, f := range e.prog.Funcs {
			for _, v := range f.Params {
				add(v)
			}
			for _, v := range f.FreeVars {
				add(v)
			}
			for _, b := range f.Blocks {
				for _, in := range b.Instrs {
					for _, d := range in.Dsts {
						add(d)
					}
				}
			}
		}
		e.typeClasses = m
	})
	c, ok := e.typeClasses[t]
	return c, ok
}

// withoutGoNote is the notes without the note of a `go` statement (a copy when it takes one off).
func withoutGoNote(notes []*Uncertainty) []*Uncertainty {
	for i, n := range notes {
		if n != nil && n.Kind == KindConcurrency && n.Detail == goNoteDetail {
			out := append(make([]*Uncertainty, 0, len(notes)), notes[:i]...)
			for _, m := range notes[i+1:] {
				if m == nil || m.Kind != KindConcurrency || m.Detail != goNoteDetail {
					out = append(out, m)
				}
			}
			return out
		}
	}
	return notes
}
