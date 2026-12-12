package taint

import (
	"strings"

	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/sg"
)

// backgroundNoteDetail is the detail of the note that a callback run on its own (a call row of mode go: `thread::spawn`) puts on the
// hops of the call (callrows.go).
const backgroundNoteDetail = "the callback runs on its own; the order of effects is not modelled"

// A closure that `thread::spawn` runs holds what it captured in the fields of its environment. A number, a string or a bool that
// `move` put there is a copy that the thread owns: whatever the order of the thread and its parent, the sink reads the value that
// was put there. The order matters only for what the two share (a reference to a variable, a pointer, an `Arc`, a `Mutex`, an
// atomic, a channel, a struct), so the note is taken off a hop only where copiedFreeVar says that the sink reads such a field.
// A capture by reference is a pointer to the variable, which the environment holds (its class is pointer), so it keeps the note,
// as every other class does. It is the same judgement as copiedParam (gocopied.go), for the values a closure captured instead of
// the arguments of a `go` statement; the two are kept in step.

// copiedFreeVar reports whether the sink reach reads a field of the environment of the closure fn, which env (the alloc that made
// it) filled with a number, a string or a bool.
func (e *Engine) copiedFreeVar(env *sg.Value, fn *sg.Func, sr SinkReach) bool {
	el := sr.Elem
	if env == nil || env.Func == nil || sr.Field != "" || el.Kind != Param || el.Mods() != "" || el.Param != 0 {
		return false
	}
	name, ok := strings.CutPrefix(el.Path(), "/"+fn.ID+".")
	if !ok || name == "" || strings.ContainsAny(name, "/.[") {
		return false // not one field of the environment (a path into what it holds is not a copy of the field)
	}
	field := fn.ID + "." + name
	var class ir.TypeClass
	n := 0
	for _, b := range env.Func.Blocks {
		for _, in := range b.Instrs {
			if in.Op == ir.OpFieldStore && in.IR != nil && in.IR.Field == field && len(in.Args) == 2 && in.Args[0] == env {
				class = in.Args[1].Class
				n++
			}
		}
	}
	return n == 1 && copyClass(class)
}

// withoutBackgroundNote is the notes without the note of a callback that runs on its own.
func withoutBackgroundNote(notes []*Uncertainty) []*Uncertainty {
	for i, n := range notes {
		if n != nil && n.Kind == KindConcurrency && n.Detail == backgroundNoteDetail {
			out := append(make([]*Uncertainty, 0, len(notes)), notes[:i]...)
			for _, m := range notes[i+1:] {
				if m == nil || m.Kind != KindConcurrency || m.Detail != backgroundNoteDetail {
					out = append(out, m)
				}
			}
			return out
		}
	}
	return notes
}
