package valuecalls

import "github.com/yagihash/rivus/internal/ir"

// notOfType is, for each static type of a called value (ir.Callee.FuncType), the functions that cannot be that value
// (ir.Program.FuncTypes). Made from the header the first time it is asked for.
func (r *resolver) notOfType(t string) map[ir.FuncID]bool {
	if r.typeOut == nil {
		r.typeOut = map[string]map[ir.FuncID]bool{}
		for _, ft := range r.prog.FuncTypes {
			for _, not := range ft.NotSubtypeOf {
				m := r.typeOut[not]
				if m == nil {
					m = map[ir.FuncID]bool{}
					r.typeOut[not] = m
				}
				for _, id := range ft.Funcs {
					m[id] = true
				}
			}
		}
	}
	return r.typeOut[t]
}

// dropByType leaves out of found the functions whose type is not a subtype of the static type of the called value
// (Dart: `final Op f = o; f(1)` does not call a function of another type that flowed to `o`). It leaves found as it is
// when that would leave nothing: the value then comes from what the walk did not see, and the functions that were found
// stay (more than the truth, never less).
func (r *resolver) dropByType(c *ir.Callee, found map[ir.FuncID]*found) {
	if c.FuncType == "" || len(found) == 0 {
		return
	}
	not := r.notOfType(c.FuncType)
	if len(not) == 0 {
		return
	}
	kept := 0
	for id := range found {
		if !not[id] {
			kept++
		}
	}
	if kept == 0 || kept == len(found) {
		return
	}
	for id := range found {
		if not[id] {
			delete(found, id)
		}
	}
}
