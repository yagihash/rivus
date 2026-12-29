package ir

import "strings"

// Declared says what the listed types tell of a field of a type.
type Declared int

const (
	DeclUntold Declared = iota // the type, or one that it extends, is not listed
	DeclYes
	DeclNo
)

// Declarations are the listed types (Program.Types) by their ID.
type Declarations map[string]*TypeInfo

// Undeclared walks the names of a field down from the type t, through pointers, and gives the first type that is listed
// and does not declare the next name, with that name. ok is false where every name is declared, and where the types do
// not tell (an interface, a generic or function-local type, a container, a supertype of the SDK).
func (d Declarations) Undeclared(canon TypeCanon, t TypeID, names []string) (typ, name string, ok bool) {
	for _, n := range names {
		id := strings.TrimSuffix(strings.TrimLeft(canon.Canon(string(t)), "*"), "?")
		next, decl := d.Field(id, n)
		if decl == DeclNo {
			return id, n, true
		}
		if decl == DeclUntold {
			break
		}
		t = next
	}
	return "", "", false
}

// Info is the declaration of the field name of the type id or of what it extends, nil where the listed types have none.
func (d Declarations) Info(id, name string) *FieldInfo {
	ti := d[id]
	if ti == nil {
		return nil
	}
	for i := range ti.Fields {
		if ti.Fields[i].Name == name {
			return &ti.Fields[i]
		}
	}
	return nil // a Go type has no supertypes, and only Go says Func
}

// Field looks for the field in the type id and in what it extends, and gives its declared type.
func (d Declarations) Field(id, name string) (TypeID, Declared) {
	return d.field(id, name, map[string]bool{})
}

func (d Declarations) field(id, name string, seen map[string]bool) (TypeID, Declared) {
	ti := d[id]
	if ti == nil {
		return "", DeclUntold
	}
	seen[id] = true
	for _, f := range ti.Fields {
		if f.Name == name {
			return f.Type, DeclYes
		}
	}
	out := DeclNo
	for _, sup := range ti.Supers {
		if seen[string(sup)] {
			continue
		}
		switch t, decl := d.field(string(sup), name, seen); decl {
		case DeclYes:
			return t, decl
		case DeclUntold:
			out = DeclUntold
		}
	}
	return "", out
}

// Declarations are all the types that the program says anything of: those of the functions that were converted, over
// those of the packages none of whose functions was.
func (p *Program) Declarations() Declarations {
	d := Declarations{}
	for i := range p.LibraryTypes {
		d[string(p.LibraryTypes[i].ID)] = &p.LibraryTypes[i]
	}
	for i := range p.Types {
		d[string(p.Types[i].ID)] = &p.Types[i]
	}
	return d
}
