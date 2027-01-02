package ir

// aliasTable is the TypeCanon made of the aliases of: a program whose TypeAliases are no longer those gets a new one.
type aliasTable struct {
	of    []TypeAlias
	canon TypeCanon
}

// CanonType returns the aliases of the program as a TypeCanon: Canon gives the type behind the
// aliases of a type name, so two names of one type give one result. The aliases are resolved wherever
// they stand in the type, not only at its head: under the pointer and slice prefixes, and inside
// `map[string]Alias`, `Foo[Alias]`, `[]*Alias`, a function type. Without aliases it is the
// identity. It is a value with a method, not a func value: a closure handed to a helper that calls it
// is a capture rivus does not follow (capture_unbound).
//
// The table is made once and shared, so that a caller may ask for it wherever it needs it: it is not to be written to.
// It is made again when TypeAliases was appended to or replaced, not when one of its elements was written over.
// Safe to call from several goroutines.
func (p *Program) CanonType() TypeCanon {
	aliases := p.TypeAliases
	if t := p.canonType.Load(); t != nil && len(t.of) == len(aliases) && (len(aliases) == 0 || &t.of[0] == &aliases[0]) {
		return t.canon
	}
	m := make(map[string]string, len(aliases))
	for _, a := range aliases {
		m[string(a.Name)] = string(a.Target)
	}
	t := &aliasTable{of: aliases, canon: NewTypeCanon(m)}
	p.canonType.Store(t)
	return t.canon
}
