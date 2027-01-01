package probe

import (
	"go/types"
	"strings"

	"golang.org/x/tools/go/ssa"

	"github.com/yagihash/rivus/internal/frontend/gossa"
)

// A sync.Pool that a package keeps to itself is a work area: what is put into it is not seen outside, unless another
// function of the package takes it out and gives it on, which is not told by a flow of the function that put it there.

// packageVar is a package variable, as far as it says whether data is put where others can take it.
type packageVar struct {
	typ      types.Type
	exported bool
	// read says that a loaded function does more with the variable than write it as a whole.
	read bool
}

// packageVars are the package variables of the program, by the name that the analysis gives them. It reads the bodies,
// so it comes before they are converted.
func packageVars(prog *gossa.Program) map[string]packageVar {
	read := map[*ssa.Global]bool{}
	for _, fn := range prog.Funcs {
		for _, b := range fn.Blocks {
			for _, in := range b.Instrs {
				store, _ := in.(*ssa.Store)
				for _, op := range in.Operands(nil) {
					if g, ok := (*op).(*ssa.Global); ok && (store == nil || op != &store.Addr) {
						read[g] = true
					}
				}
			}
		}
	}
	out := map[string]packageVar{}
	for _, p := range prog.SSA.AllPackages() {
		for name, m := range p.Members {
			g, ok := m.(*ssa.Global)
			if !ok {
				continue
			}
			ptr, ok := g.Type().(*types.Pointer)
			if !ok {
				continue
			}
			out[p.Pkg.Path()+"."+name] = packageVar{ptr.Elem(), g.Object() != nil && g.Object().Exported(), read[g]}
		}
	}
	return out
}

// inScratchPool says whether the path, below a value of type t, goes into a sync.Pool that is not reachable from outside
// the package: hidden says that the value itself is not (an unexported variable), and a field on the way that is not
// exported hides what is below it, unless it is embedded: what it holds is promoted. A step that cannot be told says no.
func inScratchPool(t types.Type, hidden bool, path string) bool {
	segs := strings.Split(path, "/")[1:]
	for {
		if isPool(t) {
			return hidden
		}
		if len(segs) == 0 {
			return false
		}
		seg := segs[0]
		segs = segs[1:]
		switch u := t.Underlying().(type) {
		case *types.Pointer:
			if seg != "*" {
				// a field is named without the step through the pointer
				segs = append([]string{seg}, segs...)
			}
			t = u.Elem()
		case *types.Struct:
			if seg == "*" {
				continue // the step through the pointer that led here
			}
			f := fieldOf(u, seg)
			if f == nil {
				return false
			}
			hidden = hidden || !f.Exported() && !f.Embedded()
			t = f.Type()
		case interface{ Elem() types.Type }: // a slice, an array, a map, a channel
			if seg != "[]" {
				return false
			}
			t = u.Elem()
		default:
			return false
		}
	}
}

func fieldOf(s *types.Struct, name string) *types.Var {
	for f := range s.Fields() {
		if f.Name() == name {
			return f
		}
	}
	return nil
}

// isPool says whether t is sync.Pool, or a pointer to one.
func isPool(t types.Type) bool {
	if p, ok := t.Underlying().(*types.Pointer); ok {
		t = p.Elem()
	}
	n, ok := types.Unalias(t).(*types.Named)
	return ok && n.Obj().Name() == "Pool" && n.Obj().Pkg() != nil && n.Obj().Pkg().Path() == "sync"
}
