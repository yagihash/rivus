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
	sigs, declared := ix.functions(symbol)
	if !declared || signature == "" && len(sigs) == 0 {
		return NotFound
	}
	if signature == "" {
		return Match
	}
	s, err := Parse(signature)
	if err != nil {
		return Mismatch
	}
	for _, sig := range sigs {
		if s.matches(sig) {
			return Match
		}
	}
	return Mismatch
}

// functions gives the types of the functions that symbol names: `path.Name`, `(path.T).Name` or `(*path.T).Name`, the
// FullName of go/types. A method of a generic type is also found without the type parameters of its receiver. Type
// arguments (`path.Name[int]`, `(*path.T[string]).Name`) are put in the declaration. declared is true when the program
// declares the function; there is no type then if the arguments cannot be put in it.
func (ix *Index) functions(symbol string) (sigs []*types.Signature, declared bool) {
	owner, typ, name, list := symbol, "", "", ""
	if rest, ok := strings.CutPrefix(symbol, "("); ok {
		at := strings.LastIndex(rest, ").")
		if at < 0 {
			return nil, false
		}
		owner, name = strings.TrimPrefix(rest[:at], "*"), rest[at+2:]
	}
	owner, list, generic := strings.Cut(owner, "[")
	if generic {
		if list, generic = strings.CutSuffix(list, "]"); !generic {
			return nil, false
		}
	}
	at := strings.LastIndex(owner, ".")
	if at < 0 {
		return nil, false
	}
	path, last := owner[:at], owner[at+1:]
	if name == "" {
		name = last
	} else {
		typ = last
	}
	for _, p := range ix.packages[path] {
		f, t := lookup(p, typ, name, nil)
		if f == nil {
			continue
		}
		// the FullName tells the receivers apart, and leaves out a method that another type declares
		switch full := f.FullName(); {
		case full == symbol || bareReceiver(full) == symbol:
			sigs, declared = append(sigs, f.Signature()), true
		case generic && bareReceiver(full) == bareReceiver(symbol):
			declared = true
			targs, ok := ix.typeArgs(list)
			if !ok {
				continue
			}
			if typ == "" {
				if sig, ok := instantiate(f.Signature(), targs); ok {
					sigs = append(sigs, sig.(*types.Signature))
				}
			} else if inst, ok := instantiate(t, targs); ok {
				if m, _ := lookup(p, typ, name, inst); m != nil {
					sigs = append(sigs, m.Signature())
				}
			}
		}
	}
	return sigs, declared
}

// lookup finds the function name of the package, or the method name of its type typ, and gives that type too. An instance
// of the type, when given, is looked in instead.
func lookup(p *types.Package, typ, name string, instance types.Type) (*types.Func, types.Type) {
	if typ == "" {
		f, _ := p.Scope().Lookup(name).(*types.Func)
		return f, nil
	}
	tn, ok := p.Scope().Lookup(typ).(*types.TypeName)
	if !ok {
		return nil, nil
	}
	t := tn.Type()
	if instance != nil {
		t = instance
	}
	recv := t
	if !types.IsInterface(recv) {
		recv = types.NewPointer(recv)
	}
	obj, _, _ := types.LookupFieldOrMethod(recv, false, p, name)
	f, _ := obj.(*types.Func)
	return f, t
}

// bareReceiver is a FullName without its type parameters or arguments: `(*path.T).Name` for `(*path.T[V]).Name`. A name
// without them is given as it is.
func bareReceiver(name string) string {
	from, to := strings.Index(name, "["), strings.LastIndex(name, "]")
	if from < 0 || to < from {
		return name
	}
	return name[:from] + name[to+1:]
}

// Variadic reports whether a function that symbol names takes a variadic argument. declared is false when the types of
// the program do not have the function, and nothing is known then.
func (ix *Index) Variadic(symbol string) (variadic, declared bool) {
	sigs, _ := ix.functions(symbol)
	for _, s := range sigs {
		variadic = variadic || s.Variadic()
	}
	return variadic, len(sigs) > 0
}
