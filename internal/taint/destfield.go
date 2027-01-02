package taint

import (
	"fmt"
	"strings"

	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/model"
	"github.com/yagihash/rivus/internal/sg"
)

// unresolvedField says why the names of a field cannot tell a part of a value of type t apart, and "" where they can: a
// name that no instruction of the program uses, or (byType) one that the type does not declare.
func (s *state) unresolvedField(t ir.TypeID, names []string, byType bool) string {
	if bad := s.eng.unknownFieldNames(names); len(bad) > 0 {
		return fmt.Sprintf("which is no field the program has (%s)", strings.Join(bad, ", "))
	}
	if byType {
		if typ, name, ok := s.eng.undeclaredField(t, names); ok {
			return fmt.Sprintf("but %s declares no field %s", typ, name)
		}
	}
	return ""
}

// peelType splits a type into the steps of an access path that stand before a field of what it holds and the type that is
// left: "*" for a reference (a pointer, a slice, a map) and "[]" for the elements of a container, so a slice is "*", "[]"
// and an array is "[]".
func peelType(t string) (steps []string, base string) {
	for {
		switch {
		case strings.HasPrefix(t, "*"):
			steps, t = append(steps, "*"), t[1:]
		case strings.HasPrefix(t, "["), strings.HasPrefix(t, "map["):
			end, depth := -1, 0
			for i := strings.IndexByte(t, '['); i < len(t) && end < 0; i++ {
				switch t[i] {
				case '[':
					depth++
				case ']':
					if depth--; depth == 0 {
						end = i
					}
				}
			}
			if end < 0 {
				return steps, t
			}
			if strings.HasPrefix(t, "[]") || strings.HasPrefix(t, "map[") {
				steps = append(steps, "*")
			}
			steps, t = append(steps, "[]"), t[end+1:]
		default:
			return steps, strings.TrimSuffix(t, "?")
		}
	}
}

// unlistedSteps are what may stand before a field below a field whose type is not listed: nothing (a struct held by
// value), a pointer or an interface, a slice or a map (of values or of pointers), an array. A path that the program does not
// have is never read, so each is written.
var unlistedSteps = [][]string{nil, {"*"}, {"*", "[]"}, {"*", "[]", "*"}, {"[]"}}

// fieldPaths are the paths from the location of v to the field that names spell, as a read of it spells them: the pointers
// and the containers on the way are steps of their own. The declared types give the path where they are listed. The struct
// of a library need not be listed: v is taken for one where its type or its class says so, and what stands before a name
// below it is not known (unlistedSteps), nor below a pointer to a type that is not listed. Where not even the steps before
// the first name can be told (an interface, a named slice or pointer type, each given as it is), why says so.
func (s *state) fieldPaths(v *sg.Value, names []string) (paths []string, why string) {
	e := s.eng
	if e.prog == nil || e.prog.IR == nil {
		return nil, "and the fields of its type are not listed"
	}
	e.loadTypes()
	canon := e.prog.IR.CanonType()
	dart := ir.LangOf(ir.FuncID(s.fn.ID)) == ir.LangDart
	t, listed := v.Type, true
	paths = []string{""}
	for i, n := range names {
		options := unlistedSteps
		if listed {
			steps, base := peelType(canon.Canon(string(t)))
			// a reference, or an element of a container, of a named type; a struct held by value; an object of Dart
			told := len(steps) > 0 && base != "any" && base != "interface{}" && base != "interface {}" ||
				v.Class == ir.ClassStruct || dart && !strings.Contains(base, "<")
			switch {
			case i == 0 && len(steps) > 0 && steps[0] == "*":
				steps = steps[1:] // the location of a reference is what it refers to
			case i > 0 && dart && len(steps) == 0:
				steps = []string{"*"} // an object of Dart is held by reference
			}
			options = [][]string{steps}
			next, d := ir.Declarations(e.typeInfo).Field(base, n)
			switch {
			case d == ir.DeclNo:
				return nil, fmt.Sprintf("but %s declares no field %s", base, n)
			case d == ir.DeclYes:
				t = next
			case i == 0 && !told:
				return nil, fmt.Sprintf("and the type %q does not say where a field of it is", base)
			default:
				// before the first name too: what a pointer to a named type refers to may be a slice, a map or a reference
				listed = false
				options = nil
				for _, u := range unlistedSteps {
					options = append(options, append(append([]string(nil), steps...), u...))
				}
			}
		}
		// paths that the depth limit makes one are kept once, which also bounds their number
		var out []string
		seen := map[string]bool{}
		for _, p := range paths {
			for _, steps := range options {
				q := p
				for _, st := range append(append([]string(nil), steps...), n) {
					q = pathJoin(q, st)
				}
				if key, _ := s.trunc(unknownRoot, q, s.k()); !seen[key] {
					seen[key] = true
					out = append(out, q)
				}
			}
		}
		paths = out
	}
	return paths, ""
}

// fieldDests are the places below locs, the places of the value v, that a flow into the field to.Field writes. Where the
// name is not there, or where the field is cannot be told, the value is written whole and the note says so. A numbered
// field of a result is written as it is.
//
// The names of a move of a standard library model of rivus are not looked for in the program: they are checked against the declared types of the
// library (TestShippedRowsNameRealFields), and a field that the program never names is still not the rest of the value. A
// user's name that the program does not have may be a misspelling, so the value is written whole.
func (s *state) fieldDests(cc *callCtx, to model.Selector, v *sg.Value, locs []Loc) ([]Loc, *Uncertainty) {
	names := to.FieldPath()
	if names == nil {
		return suffixField(locs, to.Field), nil
	}
	var paths []string
	var why string
	if !cc.standard {
		why = s.unresolvedField(v.Type, names, false)
	}
	if why == "" {
		paths, why = s.fieldPaths(v, names)
	}
	if why != "" {
		return locs, s.newNote(cc.in, KindFieldUnresolved,
			fmt.Sprintf("the model of %s names the field %s, %s: the flow writes the value whole", cc.sym, strings.Join(names, "."), why), cc.sym)
	}
	var out []Loc
	for _, l := range locs {
		// Where the type is not listed, paths are guesses of where the field is (unlistedSteps). One that the declared types
		// rule out is left unwritten when they hold another: no read has its path, and written it would be in the one cell of
		// the parts that the value does not have (typedCell), with the other fields written so.
		at := len(out)
		var ruledOut []Loc
		for _, p := range paths {
			d := Loc{l.Root, l.Path + p} // p starts with "/"
			if _, end := s.typedWalk(d); end.ruledOut() {
				ruledOut = append(ruledOut, d)
				continue
			}
			out = append(out, d)
		}
		if len(out) == at {
			out = append(out, ruledOut...)
		}
	}
	return out, nil
}

// argFieldDests is fieldDests for the argument v, whose places are here, and for the values that were put into it where it
// is a slice. A slice of interfaces made here, as a variadic call makes one, is told by each of its elements: the slice
// says nothing of them and is not written.
func (s *state) argFieldDests(cc *callCtx, to model.Selector, v *sg.Value, here []Loc) (out, alias []Loc, note *Uncertainty) {
	add := func(e *sg.Value, locs []Loc) {
		l, n := s.fieldDests(cc, to, e, locs)
		out = append(out, l...)
		if note == nil {
			note = n
		}
	}
	elems := s.variadicElems(v)
	if len(elems) == 0 || !interfaceSlice(string(v.Type)) {
		add(sg.Unboxed(v), here)
	}
	for _, e := range elems {
		o, a := s.elemDests(e)
		alias = append(alias, a...)
		add(sg.Unboxed(e), o)
	}
	if len(elems) == 0 {
		if rest, a := s.sliceElemDests(v); len(rest) > 0 {
			alias = append(alias, a...)
			add(&sg.Value{Type: "any"}, rest) // a slice of interfaces that is not made here: what its elements hold is not known
		}
	}
	return out, alias, note
}
