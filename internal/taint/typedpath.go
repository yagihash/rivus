package taint

import (
	"strings"

	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/sg"
)

// Which paths the declared types of Go allow.
//
// A place, and the path of the element of a parameter, say "this part of the value". The walks that put one path after
// another (a path of a recursive structure after each field of a struct, what a call hands back after where it was put) write
// steps that no value of the type has (`/Use/*/*/Use` below a string, `/*/[]` right below a struct), by the thousand, and each
// was a place, a cell and an element of its own. Such a path cannot be dropped: a real flow is sometimes found only by it.
// The parts that a value does not have are kept as one place instead, the one part unknownPart below it ("X/?", typedCell).
// What was put at such a path was seen by a read of the same path and by a read of X as a whole: the first now reads "X/?"
// and the second reads all that is below X, so every read that saw it still does. A read of X alone, or of a field that X
// has, does not see it, as before. What is new is only that the parts X does not have are not told apart from each other:
//
//   - below a struct, a pointer or a container that is a cut, and is said as one (the path was cut);
//   - below a value of a basic type (a string, a number) there was nothing to tell apart, so nothing is said. The part is
//     not the value itself: a read of the value alone would then find what only a read below it found.
//
// The cell of a constant key that a model gives to a value that is no map stays a place of its own (typedKeyed).
// A read where the types do not tell meets the part under its own name, and the other way round (typedmeet.go).
//
// It is the same for the code of the project and that of its dependencies. The places that are written (placeOf) and read
// (collect) and the paths of the elements of a parameter that an enclosing object gives (appendEnclosing) all go through
// typedCell: a value put at one name of a place and read at another would be lost. unknownPart is one step and has nothing
// below it, so it does not count in the depth of a path (trunc): counted, the depth would cut it at a value that is as deep as
// the limit, and what was put there would be on the whole value, where a read of each of its fields finds it.

// unknownPart is the step of the parts that the declared type of the value above it does not have (typedCell).
const unknownPart = "?"

// basicTypes are the names of the types below which there is nothing. uintptr is left out: it may hold an address.
var basicTypes = map[string]bool{
	"bool": true, "string": true, "byte": true, "rune": true,
	"int": true, "int8": true, "int16": true, "int32": true, "int64": true,
	"uint": true, "uint8": true, "uint16": true, "uint32": true, "uint64": true,
	"float32": true, "float64": true, "complex64": true, "complex128": true,
}

// typedEnd is how the walk of the declared types ends at a step of a path.
type typedEnd uint8

const (
	typedHeld    typedEnd = iota // every step is one that the types have, or one they do not tell of
	typedNothing                 // the step is below a value of a basic type
	typedMissing                 // the step is a part that a struct, a pointer or a container does not have
	// the step is the cell of a constant key below a value that is no map. Only a model writes one: it says that the value
	// keeps what it is given by key. Its word stands and the cell is a place of its own (a read of another key does not
	// find it); a read of it reads the part that the value lacks too, where what was put at its elements without a key is.
	typedKeyed
	// the types do not tell what the step is, or anything below it (typedWalk)
	typedUntold
)

// ruledOut says that the types ruled out the step at which the walk ended.
func (e typedEnd) ruledOut() bool { return e == typedNothing || e == typedMissing || e == typedKeyed }

// typedWalk walks the path of l down the declared type of its root and gives the offset of the first step that the types
// rule out, and how: a field that a listed struct does not declare, a "*" or a "[]" on a struct, a field read of a pointer or of
// a container as it is, a "[]" right below a pointer and a "*" on an array held by value (typedMissing), and any step below
// a basic type but the "[]" of a string, which gives a byte (typedNothing). A named type that is no struct is followed to
// what it is declared as. Where the types do not tell (an interface, any, a type parameter, a function, a channel, a type that
// is not listed, a root without a type, a captured value, the key of a map), the path is held from there on, and the walk
// says from which step (typedUntold, which readsBeside uses). It is held too in a
// function that converts to or from unsafe.Pointer or uintptr, from a type that such a conversion reads as another, and in a
// language other than Go.
func (s *state) typedWalk(l Loc) (int, typedEnd) {
	typ := walkedType(l.Root)
	if !s.isGo || l.Path == "" {
		return len(l.Path), typedHeld
	}
	if typ == "" {
		return 0, typedUntold
	}
	facts := &s.eng.declared
	if facts.unsafeFns[s.fn] {
		return 0, typedUntold
	}
	// The walk is a function of the type and the path alone, and a summary that is applied asks for the same ones again
	// and again: each is walked once for each analysis of a function.
	paths := s.walked[typ]
	if w, ok := paths[l.Path]; ok {
		return int(w.at), w.end
	}
	at, end := facts.walk(typ, l.Path)
	if paths == nil {
		if s.walked == nil {
			s.walked = map[ir.TypeID]map[string]walkAnswer{}
		}
		paths = map[string]walkAnswer{}
		s.walked[typ] = paths
	}
	paths[l.Path] = walkAnswer{int32(at), end}
	return at, end
}

// walkAnswer is what declaredFacts.walk gives (state.walked): the offset in the path, and how it ends. There are
// hundreds of thousands of them in a large function, so they are kept small.
type walkAnswer struct {
	at  int32
	end typedEnd
}

// walk is the walk of typedWalk for a type and a path where the declared types hold. It reads nothing that changes after
// the engine is made.
func (facts *declaredFacts) walk(typ ir.TypeID, path string) (int, typedEnd) {
	// pend are the steps that are left to take before a field of base can be read
	pend, base := peelType(facts.canon.Canon(string(typ)))
	pend, base = facts.open(pend, base)
	if len(pend) > 0 && pend[0] == "*" {
		pend = pend[1:] // the place of a reference is what it refers to
	}
	for i := 0; i < len(path); {
		seg, end := segAt(path, i)
		pend, base = facts.open(pend, base)
		// whether base is a struct whose fields are all known, or a type that has nothing below it
		ti := facts.decls[base]
		isStruct := ti != nil && len(ti.Fields) > 0 && !facts.unsafeTypes[base]
		isBasic := basicTypes[base] && !facts.unsafeTypes[base]
		// what a step that is not there ends the walk as
		none := typedMissing
		if isBasic && len(pend) == 0 {
			none = typedNothing
		}
		switch {
		case !isStruct && !isBasic:
			return i, typedUntold
		case isKindTag(seg):
			// the tag of a kind says which of the values the object is (kindtag.go): it is no part of it
		case seg == "*":
			if len(pend) == 0 || pend[0] != "*" { // "*" of a struct, of a basic value or of an array held by value
				return i, none
			}
			pend = pend[1:]
		case seg == "[]" || isCellSeg(seg):
			if len(pend) > 1 && pend[0] == "*" && pend[1] == "[]" {
				pend = pend[1:] // the elements of a slice or a map, read without the step of its storage
			}
			switch {
			case len(pend) == 0 && base == "string":
				base = "byte"
			case len(pend) > 0 && pend[0] == "[]":
				pend = pend[1:]
			case isKeySeg(seg) && none == typedMissing:
				return i, typedKeyed
			case len(pend) == 0 || len(pend) == 1 || pend[1] == "*": // the elements of a struct, of a basic value or of a pointer
				return i, none
			default:
				return i, typedUntold
			}
		case seg == "[k]":
			if len(pend) == 0 {
				return i, none
			}
			return i, typedUntold // the type of the keys is not walked
		case !isFieldSeg(seg):
			return i, typedUntold
		case len(pend) > 0 || isBasic: // a field of a pointer or of a container, not of what it holds, or of a basic value
			return i, none
		default:
			next, d := facts.decls.Field(base, seg)
			switch d {
			case ir.DeclNo:
				return i, typedMissing
			case ir.DeclUntold:
				return i, typedUntold
			}
			pend, base = peelType(facts.canon.Canon(string(next)))
		}
		i = end
	}
	return len(path), typedHeld
}

// walkedType is the type that typedWalk walks the paths below root down, and "" for a root that has none to walk: one result
// of several, a result of the function, a value without a type.
func walkedType(root Root) ir.TypeID {
	if root.V == nil || root.Idx >= 0 {
		return ""
	}
	return root.V.Type
}

// typedPlace is l with its path ended before the first step that the declared types rule out (typedWalk): the place that
// holds the part.
func (s *state) typedPlace(l Loc) Loc {
	at, end := s.typedWalk(l)
	if !end.ruledOut() {
		return l
	}
	return Loc{l.Root, l.Path[:at]}
}

// typedCell is the path that stands in the cells for the path p below root, and whether it is a cut of p. cut is p cut at
// the depth (trunc), and wasCut whether that cut anything: they stand where the depth cuts p before the first step that the
// declared types rule out, as they did before the types were asked. Else p ends before that step. Where the value above
// has parts, unknownPart is put there, and it is a cut: the parts that the value lacks are not told apart. Below a basic
// value nothing is cut, as there was nothing to tell apart (see the top of the file).
func (s *state) typedCell(root Root, p, cut string, wasCut bool) (string, bool) {
	at, end := s.typedWalk(Loc{root, p})
	if !end.ruledOut() || end == typedKeyed || len(cut) <= at {
		return cut, wasCut
	}
	return p[:at] + "/" + unknownPart, end == typedMissing
}

// unknownPartAt is where the step unknownPart of p starts, and -1 when p has none.
func unknownPartAt(p string) int {
	const step = "/" + unknownPart
	if strings.IndexByte(p, unknownPart[0]) < 0 {
		return -1 // nearly every path: trunc asks for each
	}
	for from := 0; ; {
		i := strings.Index(p[from:], step)
		if i < 0 {
			return -1
		}
		i += from
		if end := i + len(step); end == len(p) || p[end] == '/' {
			return i
		}
		from = i + len(step)
	}
}

// open follows base, when it is a named type that is no struct, to what it is declared as, until two steps are known (as
// many as typedPlace looks at) or base is a type with nothing to follow. Two rounds are enough: what a type is declared as
// is no name of another such type, so each round adds a step or ends.
func (d *declaredFacts) open(pend []string, base string) ([]string, string) {
	for range 2 {
		if len(pend) >= 2 || d.unsafeTypes[base] {
			break
		}
		u, ok := d.decls.Underlying(base)
		if !ok {
			break
		}
		more, b := peelType(d.canon.Canon(string(u)))
		pend, base = append(pend[:len(pend):len(pend)], more...), b
	}
	return pend, base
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
