package taint

import (
	"sort"

	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/sg"
)

// DroppedGlobal is a package variable that holds nothing, and the number of functions that wrote to it.
type DroppedGlobal struct {
	Symbol    string `json:"symbol"`
	Functions int    `json:"functions"`
}

// dropsWrite reports whether what is added to the cell is not kept: a cell of a package variable that holds nothing, or of the writer that
// is made of the value of such a variable (heldBy). A function that itself assigns the variable is the exception: it put there what it
// writes to (a file of its own), and may read it back, so its cells are kept; they still do not leave it (summarize). The write is
// recorded, once for the function and the variable, in both cases.
func (s *state) dropsWrite(l Loc) bool {
	v := l.Root.V
	if v == nil {
		return false
	}
	var name string
	switch {
	case v.Kind == sg.KGlobal:
		name = v.Name
	case l.Path == "": // what the value of the variable holds goes below the path of the interface, not here
		name = heldBy(v)
	}
	if name == "" || !s.eng.rules.HoldsNothing(name) {
		return false
	}
	s.eng.noteHeldNothing(name, s.fn)
	return !s.assignsGlobal(name)
}

// heldBy is the package variable whose pointer the interface value v was made of ("" : none). The conversion has a cell of its own, where
// a write through the interface lands next to the variable's: fmt.Fprintln(os.Stderr, x) writes to both.
func heldBy(v *sg.Value) string {
	converted := false
	for i := 0; i < 4 && v != nil && v.Kind == sg.KResult && v.Instr != nil && v.Instr.IR != nil; i++ {
		in := v.Instr
		switch {
		case in.Op == ir.OpGlobalLoad && converted && pointerLike(v):
			return in.IR.Global
		case in.Op == ir.OpConvert && len(in.Args) == 1 && (in.IR.Operator == "make_interface" || in.IR.Operator == "change_interface"):
			converted = converted || in.IR.Operator == "make_interface"
			v = in.Args[0]
		default:
			return ""
		}
	}
	return ""
}

// assignsGlobal reports whether the function stores a value into the package variable itself.
func (s *state) assignsGlobal(name string) bool {
	if s.assigned == nil {
		s.assigned = map[string]bool{}
		for _, b := range s.fn.Blocks {
			for _, in := range b.Instrs {
				if in.Op == ir.OpGlobalStore && in.IR != nil {
					s.assigned[in.IR.Global] = true
				}
			}
		}
	}
	return s.assigned[name]
}

func (e *Engine) noteHeldNothing(name string, fn *sg.Func) {
	e.heldMu.Lock()
	defer e.heldMu.Unlock()
	if e.heldNothing == nil {
		e.heldNothing = map[string]map[*sg.Func]bool{}
	}
	if e.heldNothing[name] == nil {
		e.heldNothing[name] = map[*sg.Func]bool{}
	}
	e.heldNothing[name][fn] = true
}

func (e *Engine) droppedGlobals() []DroppedGlobal {
	e.heldMu.Lock()
	defer e.heldMu.Unlock()
	var out []DroppedGlobal
	for name, fns := range e.heldNothing {
		out = append(out, DroppedGlobal{name, len(fns)})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Symbol < out[j].Symbol })
	return out
}

// heldNothingRecords is one uncertainty for each package variable that holds nothing and was written to.
func (e *Engine) heldNothingRecords() []*Uncertainty {
	e.heldMu.Lock()
	defer e.heldMu.Unlock()
	names := make([]string, 0, len(e.heldNothing))
	for name := range e.heldNothing {
		names = append(names, name)
	}
	sort.Strings(names)
	var out []*Uncertainty
	for _, name := range names {
		fns := make([]*sg.Func, 0, len(e.heldNothing[name]))
		for fn := range e.heldNothing[name] {
			fns = append(fns, fn)
		}
		sort.Slice(fns, func(i, j int) bool {
			if fns[i].Dep != fns[j].Dep {
				return !fns[i].Dep // the code of the project first
			}
			return fns[i].ID < fns[j].ID
		})
		u := newUncertainty(KindGlobalHoldsNothing, "global_holds_nothing: "+itoa(len(fns))+" function(s) wrote data that rivus follows to "+name+
			", which a rule says holds nothing (what is written to it goes out of the program): the data is not followed through it. "+
			"A program that reads it back (os.Pipe, a replaced os.Stdout) is not followed; \"holds: everything\" in a rule file follows it", name)
		u.Func = fns[0].ID
		u.pos = fns[0].Pos
		for i, fn := range fns {
			if i >= 10 {
				break
			}
			u.Candidates = append(u.Candidates, fn.ID)
		}
		e.fill(u)
		out = append(out, u)
	}
	return out
}
