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
	facts := &s.eng.declared
	if facts.unsafeFns[s.fn] {
		return l
	}
	decls, canon := facts.decls, facts.canon
	// pend are the steps that are left to take before a field of base can be read
	pend, base := peelType(canon.Canon(string(v.Type)))
	if len(pend) > 0 && pend[0] == "*" {
		pend = pend[1:] // the place of a reference is what it refers to
	}
	// whether base is a struct whose fields are all known
	isStruct := func() bool {
		ti := decls[base]
		return ti != nil && len(ti.Fields) > 0 && !facts.unsafeTypes[base]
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

// declaredFacts are what the declared types of the program say, and where they do not hold. They are made when the engine
// is (declaredFactsOf) and not when first asked for: the walk of the copies reads them, and a table that is filled in below
// it is one more write that the analysis of rivus by itself has to follow through every load.
type declaredFacts struct {
	// decls are the types of the program and those of the libraries (ir.Program.LibraryTypes)
	decls ir.Declarations
	canon ir.TypeCanon
	// the functions that convert to or from unsafe.Pointer or uintptr, and the types such a conversion reads as another: what
	// their declared fields say does not hold there. A conversion in a dependency whose body is not read is not seen.
	unsafeFns   map[*sg.Func]bool
	unsafeTypes map[string]bool
}

func declaredFactsOf(p *sg.Program) declaredFacts {
	d := declaredFacts{unsafeFns: map[*sg.Func]bool{}, unsafeTypes: map[string]bool{}}
	if p == nil || p.IR == nil {
		return d
	}
	canon := p.IR.CanonType()
	d.decls, d.canon = p.IR.Declarations(), canon
	isAddress := func(t string) bool { return strings.Contains(t, "unsafe.Pointer") || t == "uintptr" }
	for _, fn := range p.Funcs {
		for _, b := range fn.Blocks {
			for _, in := range b.Instrs {
				if in.Op != ir.OpConvert || len(in.Args) == 0 || len(in.Dsts) == 0 {
					continue
				}
				from, to := canon.Canon(string(in.Args[0].Type)), canon.Canon(string(in.Dsts[0].Type))
				if !isAddress(from) && !isAddress(to) {
					continue
				}
				d.unsafeFns[fn] = true
				for _, t := range []string{from, to} {
					_, base := peelType(t)
					d.unsafeTypes[base] = true
				}
			}
		}
	}
	return d
}
