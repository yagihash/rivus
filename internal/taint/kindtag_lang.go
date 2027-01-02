package taint

import (
	"slices"
	"strings"

	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/sg"
)

// kindLang is what differs between the languages in finding the tags of kinds (kindtag.go).
type kindLang interface {
	// typeOf is the type of the struct or the class that a field of v is read or written through.
	typeOf(v *sg.Value) string
	// mayTag says whether no code that is not seen may write the field of the type.
	mayTag(typ, field string) bool
	// addressed are the fields whose address is taken.
	addressed() []fieldKey
	// made says whether the field stores of this function to o are those of the making of the object.
	made(o *sg.Value, uses map[*sg.Value][]*sg.Instr) bool
	// readTags are the tags that the field_load may find a value below. tagged are the types that write the field with a tag.
	readTags(in *sg.Instr, keys map[string]string, every map[string][]string, tagged map[string]bool) []string
	// sameKind says whether obj, whose kind the load read, is still of that kind in the arm `to` of the branch of `at`.
	sameKind(obj *sg.Value, load *sg.Instr, at, to *sg.Block, uses map[*sg.Value][]*sg.Instr) bool
}

// goKindLang: a struct is a value of its static type, which the whole of a variable can be written over.
type goKindLang struct{ c *fieldConsts }

func goKinds(c *fieldConsts) kindLang { return goKindLang{c} }

func (l goKindLang) typeOf(v *sg.Value) string { return l.c.goStructOf(v) }

func (l goKindLang) mayTag(typ, field string) bool {
	ti := l.c.goTypes[typ]
	return ti != nil && ti.Writes != ir.WritesUnseen && !l.c.outward.writes(ir.LangGo, typ, field)
}

func (l goKindLang) addressed() []fieldKey {
	var out []fieldKey
	for k := range l.c.goAddressed {
		out = append(out, k)
	}
	return out
}

// a value stored as a whole may be of another kind than the one the variable was made with
func (goKindLang) made(o *sg.Value, uses map[*sg.Value][]*sg.Instr) bool {
	return privateVar(o, uses) && !slices.ContainsFunc(uses[o], func(u *sg.Instr) bool { return u.Op == ir.OpStore })
}

func (l goKindLang) readTags(in *sg.Instr, keys map[string]string, every map[string][]string, _ map[string]bool) []string {
	t := l.typeOf(in.Args[0])
	if key, ok := keys[t]; !ok || key == in.IR.Field || !scalar(in.Dsts[0]) {
		return nil
	}
	return every[t]
}

func (goKindLang) sameKind(obj *sg.Value, load *sg.Instr, at, to *sg.Block, uses map[*sg.Value][]*sg.Instr) bool {
	return sameKindIn(obj, load, at, to, uses)
}

// dartKindLang: an object is a reference to what one call of a constructor made, so its kind field, written only there, is
// the same wherever the reference goes. A value may be held by a wider type (dynamic, Object: a pattern reads through it).
type dartKindLang struct{ c *fieldConsts }

func dartKinds(c *fieldConsts) kindLang { return dartKindLang{c} }

func (dartKindLang) typeOf(v *sg.Value) string { return strings.TrimSuffix(string(v.Type), "?") }

// The field is `final` (ir.FieldInfo.Final), so no code, read or not, writes it after the object is made. A class that
// another type extends or implements (or that does so) has no tags: its field may be a getter there.
func (l dartKindLang) mayTag(typ, field string) bool {
	ti := l.c.goTypes[typ]
	return ti != nil && len(l.c.related[typ]) <= 1 &&
		slices.ContainsFunc(ti.Fields, func(f ir.FieldInfo) bool { return f.Name == field && f.Final })
}

func (dartKindLang) addressed() []fieldKey { return nil }

// (kindCreation has seen that the kind field of a tagged type is stored only to an object just made)
func (dartKindLang) made(o *sg.Value, _ map[*sg.Value][]*sg.Instr) bool {
	return o.Instr != nil && o.Instr.Op == ir.OpAlloc
}

// A read through a type that is no class of the program may be of an object of any tagged class that writes the field. A
// class is a type the program has a record of: that something was allocated with a type does not make it one (a record literal
// allocates a `dynamic`).
func (l dartKindLang) readTags(in *sg.Instr, _ map[string]string, every map[string][]string, tagged map[string]bool) []string {
	if len(tagged) == 0 {
		return nil
	}
	t := l.typeOf(in.Args[0])
	if _, ok := l.c.goTypes[t]; ok {
		if !tagged[t] {
			return nil
		}
		return every[t]
	}
	var out []string
	for t := range tagged {
		out = append(out, every[t]...)
	}
	slices.Sort(out)
	return slices.Compact(out)
}

// A reference is a value of SSA: nothing writes it over.
func (dartKindLang) sameKind(*sg.Value, *sg.Instr, *sg.Block, *sg.Block, map[*sg.Value][]*sg.Instr) bool {
	return true
}
