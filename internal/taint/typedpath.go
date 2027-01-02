package taint

import (
	"strings"

	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/sg"
)

// Which paths the declared types of Go allow.
//
// A walk that puts one path after another (retPointees, heldStep) can go on below a place that was cut, and write steps that
// no value of the type has (`/Instr/Instr`, `/*/*/Args`). Such a path cannot be dropped: a real flow is sometimes found only
// by it. But it does not have to be asked about as it is: typedPlace cuts it before the first step that the types rule out, so
// that the many places that differ below that step are one.

// typedPlace is l with its path ended before the first step that the declared types rule out: a field that a listed struct does
// not declare, a "*" or a "[]" on a struct, and a field read of a pointer or of a container as it is. Where the types do not tell
// (an interface, any, a type parameter, a named container or a type that is not listed, a root without a type, a captured
// value), the path is left as it is from there on. It is left as it is too in a function that converts to or from
// unsafe.Pointer or uintptr, and from a type that such a conversion reads as another.
func (s *state) typedPlace(l Loc) Loc {
	v := l.Root.V
	if l.Path == "" || v == nil {
		return l
	}
	unsafe := s.eng.unsafeConversions()
	if unsafe.fns[s.fn] {
		return l
	}
	decls, canon := s.eng.allDeclarations(), s.eng.prog.IR.CanonType()
	// pend are the steps that are left to take before a field of base can be read
	pend, base := peelType(canon.Canon(string(v.Type)))
	if len(pend) > 0 && pend[0] == "*" {
		pend = pend[1:] // the place of a reference is what it refers to
	}
	// whether base is a struct whose fields are all known
	isStruct := func() bool {
		ti := decls[base]
		return ti != nil && len(ti.Fields) > 0 && !unsafe.types[base]
	}
	for i := 0; i < len(l.Path); {
		seg, end := segAt(l.Path, i)
		switch {
		case seg == "*" || seg == "[]" || isCellSeg(seg):
			want := "*"
			if seg != "*" {
				want = "[]"
			}
			if len(pend) == 0 {
				if isStruct() {
					return Loc{l.Root, l.Path[:i]}
				}
				return l
			}
			if pend[0] != want {
				return l
			}
			pend = pend[1:]
		case !isFieldSeg(seg) || !isStruct():
			return l
		case len(pend) > 0: // a field of a pointer or of a container, not of what it holds
			return Loc{l.Root, l.Path[:i]}
		default:
			next, d := decls.Field(base, seg)
			switch d {
			case ir.DeclNo:
				return Loc{l.Root, l.Path[:i]}
			case ir.DeclUntold:
				return l
			}
			pend, base = peelType(canon.Canon(string(next)))
		}
		i = end
	}
	return l
}

// unsafeConversions are the functions that convert to or from unsafe.Pointer or uintptr, and the types such a conversion reads
// as another: what their declared fields say does not hold there. A conversion in a dependency whose body is not read is
// not seen.
type unsafeConversions struct {
	fns   map[*sg.Func]bool
	types map[string]bool
}

func (e *Engine) unsafeConversions() unsafeConversions {
	e.unsafeOnce.Do(func() {
		u := unsafeConversions{fns: map[*sg.Func]bool{}, types: map[string]bool{}}
		canon := e.prog.IR.CanonType()
		isAddress := func(t string) bool { return strings.Contains(t, "unsafe.Pointer") || t == "uintptr" }
		for _, fn := range e.prog.Funcs {
			for _, b := range fn.Blocks {
				for _, in := range b.Instrs {
					if in.Op != ir.OpConvert || len(in.Args) == 0 || len(in.Dsts) == 0 {
						continue
					}
					from, to := canon.Canon(string(in.Args[0].Type)), canon.Canon(string(in.Dsts[0].Type))
					if !isAddress(from) && !isAddress(to) {
						continue
					}
					u.fns[fn] = true
					for _, t := range []string{from, to} {
						_, base := peelType(t)
						u.types[base] = true
					}
				}
			}
		}
		e.unsafe = u
	})
	return e.unsafe
}
