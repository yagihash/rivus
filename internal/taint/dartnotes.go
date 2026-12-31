package taint

import (
	"slices"

	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/sg"
)

// Two shapes of Dart whose flow is not followed, each with a note where it happens: a getter of a `dynamic` value that may be
// a collection (the extractor reads it as a field of that name, which the elements are not), and a variable that is assigned
// after a closure which reads it after an `await` was made (the closure is applied where it is called, with what the variable
// held then).

const dynamicElemDetail = "a getter of a dynamic value that may be a list or another Iterable (first, last, single) is read as a field of that name: the element it hands back is not followed (rivus' limit, not the code's)"

const lateCaptureDetail = "a variable is assigned after a closure that reads it after an awaited call was made: what is assigned here may not reach that read (rivus' limit, not the code's)"

func (s *state) dartMissNotes() {
	if ir.LangOf(ir.FuncID(s.fn.ID)) != ir.LangDart || s.inDep() {
		return
	}
	for _, b := range s.fn.Blocks {
		for _, in := range b.Instrs {
			switch {
			case readsDynamicElem(in):
				s.newNote(in, KindUnsupported, dynamicElemDetail, "")
			case in.Op == ir.OpCall && in.Static != nil:
				// the call that hands a collection to a parameter that is read so: the flow is lost between the two
				args := in.CallArgs()
				for i, a := range args {
					if a != nil && a.Class == ir.ClassContainer && i < len(in.Static.Params) && readsElemOf(in.Static, in.Static.Params[i]) {
						s.newNote(in, KindUnsupported, dynamicElemDetail, "")
						break
					}
				}
			case in.Op == ir.OpMakeClosure && in.IR != nil:
				s.lateCaptureNotes(in, s.eng.prog.ByID[string(in.IR.Func)])
			}
		}
	}
}

// readsDynamicElem says whether in reads, from a value of the type dynamic, a getter by which an Iterable hands out an element.
func readsDynamicElem(in *sg.Instr) bool {
	if in.Op != ir.OpFieldLoad || in.IR == nil || len(in.Args) == 0 || in.Args[0] == nil || in.Args[0].Type != "dynamic" {
		return false
	}
	switch in.IR.Field {
	case "first", "last", "single":
		return true
	}
	return false
}

// readsElemOf says whether fn reads such a getter of its parameter p.
func readsElemOf(fn *sg.Func, p *sg.Value) bool {
	for _, b := range fn.Blocks {
		for _, in := range b.Instrs {
			if readsDynamicElem(in) && in.Args[0] == p {
				return true
			}
		}
	}
	return false
}

// lateCaptureNotes notes the stores, reachable from the make_closure mk, into the cell of a variable that fn (the closure) reads
// after an await.
func (s *state) lateCaptureNotes(mk *sg.Instr, fn *sg.Func) {
	if fn == nil {
		return
	}
	var cells []*sg.Value
	for i, v := range fn.FreeVars {
		if i < len(mk.Args) && loadedAfterAwait(fn, v) {
			cells = append(cells, mk.Args[i])
		}
	}
	if len(cells) == 0 {
		return
	}
	for _, in := range runsAfter(mk) {
		if in.Op == ir.OpStore && len(in.Args) > 0 && slices.Contains(cells, in.Args[0]) {
			s.newNote(in, KindUnsupported, lateCaptureDetail, "")
		}
	}
}

// loadedAfterAwait says whether fn loads the cell after a call that it awaits. (An await of a value that is not the call just
// made, `await f`, has no mark in the IR and is not seen.)
func loadedAfterAwait(fn *sg.Func, cell *sg.Value) bool {
	for _, b := range fn.Blocks {
		for _, await := range b.Instrs {
			if await.Op != ir.OpCall || await.IR == nil || !await.IR.Await {
				continue
			}
			if slices.ContainsFunc(runsAfter(await), func(in *sg.Instr) bool {
				return in.Op == ir.OpLoad && len(in.Args) > 0 && in.Args[0] == cell
			}) {
				return true
			}
		}
	}
	return false
}

// runsAfter are the instructions that can run after from: the rest of its block, and every instruction of the blocks that
// can follow it, its own among them when it is in a loop.
func runsAfter(from *sg.Instr) []*sg.Instr {
	seen := map[*sg.Block]bool{}
	queue := slices.Clone(from.Block.Succs)
	var later []*sg.Instr
	for len(queue) > 0 {
		b := queue[0]
		queue = queue[1:]
		if !seen[b] {
			seen[b] = true
			later = append(later, b.Instrs...)
			queue = append(queue, b.Succs...)
		}
	}
	if seen[from.Block] {
		return later
	}
	return append(slices.Clone(from.Block.Instrs[from.Index+1:]), later...)
}
