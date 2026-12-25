package sigcheck

import (
	"go/types"
	"strings"
)

// Result is what a program says of a row that names a function.
type Result int

const (
	// NotFound: the program has no function of that name. A package that the program does not load has none.
	NotFound Result = iota
	// Match: the function is there, and its type is the one the row writes (a row that writes none matches by name).
	Match
	// Mismatch: the function is there with another type.
	Mismatch
)

func (r Result) String() string {
	switch r {
	case Match:
		return "match"
	case Mismatch:
		return "mismatch"
	}
	return "not found"
}

// Index finds the functions of a program by their symbols.
type Index struct {
	// a path can have more than one package: the test variants
	packages map[string][]*types.Package
}

// NewIndex indexes the packages and all that they import. It needs their types only, so it can be made before SSA
// is built.
func NewIndex(roots []*types.Package) *Index {
	ix := &Index{packages: map[string][]*types.Package{}}
	seen := map[*types.Package]bool{}
	var visit func(p *types.Package)
	visit = func(p *types.Package) {
		if p == nil || seen[p] {
			return
		}
		seen[p] = true
		ix.packages[p.Path()] = append(ix.packages[p.Path()], p)
		for _, q := range p.Imports() {
			visit(q)
		}
	}
	for _, p := range roots {
		visit(p)
	}
	return ix
}

// Check holds the signature that a row writes for symbol (a go/types FullName) against the program. An empty
// signature asks only for the name. One that does not read as a type matches nothing.
func (ix *Index) Check(symbol, signature string) Result {
	fns := ix.functions(symbol)
	if len(fns) == 0 {
		return NotFound
	}
	if signature == "" {
		return Match
	}
	s, err := Parse(signature)
	if err != nil {
		return Mismatch
	}
	for _, f := range fns {
		if s.matches(f.Signature()) {
			return Match
		}
	}
	return Mismatch
}

// functions gives the functions whose FullName is symbol: `path.Name`, `(path.T).Name` or `(*path.T).Name`. A method of a
// generic type is also found without the type parameters of its receiver.
func (ix *Index) functions(symbol string) []*types.Func {
	owner, typ, name := symbol, "", ""
	if rest, ok := strings.CutPrefix(symbol, "("); ok {
		at := strings.LastIndex(rest, ").")
		if at < 0 {
			return nil
		}
		owner, name = strings.TrimPrefix(rest[:at], "*"), rest[at+2:]
		owner, _, _ = strings.Cut(owner, "[") // the type parameters of a generic type
	}
	at := strings.LastIndex(owner, ".")
	if at < 0 {
		return nil
	}
	path, last := owner[:at], owner[at+1:]
	if name == "" {
		name = last
	} else {
		typ = last
	}
	var out []*types.Func
	for _, p := range ix.packages[path] {
		var obj types.Object
		if typ == "" {
			obj = p.Scope().Lookup(name)
		} else if tn, ok := p.Scope().Lookup(typ).(*types.TypeName); ok {
			t := tn.Type()
			if !types.IsInterface(t) {
				t = types.NewPointer(t)
			}
			obj, _, _ = types.LookupFieldOrMethod(t, false, p, name)
		}
		// the FullName tells the receivers apart, and leaves out a method that another type declares
		if f, ok := obj.(*types.Func); ok && (f.FullName() == symbol || bareReceiver(f.FullName()) == symbol) {
			out = append(out, f)
		}
	}
	return out
}

// bareReceiver is the FullName of a method without the type parameters of its receiver: `(*path.T).Name` for
// `(*path.T[V]).Name`. A name without them is given as it is.
func bareReceiver(name string) string {
	from, to := strings.Index(name, "["), strings.LastIndex(name, "]")
	if from < 0 || to < from {
		return name
	}
	return name[:from] + name[to+1:]
}
