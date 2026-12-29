package sigcheck

import (
	"go/types"
	"maps"
	"slices"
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
	// Undecided: the function is there, and its type cannot be held against the row's (Reason says why).
	Undecided
)

func (r Result) String() string {
	switch r {
	case Match:
		return "match"
	case Mismatch:
		return "mismatch"
	case Undecided:
		return "undecided"
	}
	return "not found"
}

// Why a Check is Undecided.
const (
	// TypeArguments: the type arguments that the symbol writes cannot be put in the declaration.
	TypeArguments = "type_arguments"
	// TypeErrors: the type of the function has a type that the program did not resolve.
	TypeErrors = "type_errors"
)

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
	r, _ := ix.Judge(symbol, signature)
	return r
}

// Judge is Check, with why the result is Undecided ("" for another result).
func (ix *Index) Judge(symbol, signature string) (Result, string) {
	sigs, declared := ix.functions(symbol)
	switch {
	case !declared || signature == "" && len(sigs) == 0:
		return NotFound, ""
	case signature == "":
		return Match, ""
	}
	s, err := Parse(signature)
	if err != nil {
		return Mismatch, ""
	}
	if len(sigs) == 0 {
		return Undecided, TypeArguments
	}
	for _, sig := range sigs {
		if s.matches(sig) {
			return Match, ""
		}
	}
	for _, sig := range sigs {
		if strings.Contains(types.TypeString(sig, nil), "invalid type") {
			return Undecided, TypeErrors
		}
	}
	return Mismatch, ""
}

// Types are the types of the functions that symbol names, as go/types writes them (the receiver left out), each once.
func (ix *Index) Types(symbol string) []string {
	sigs, _ := ix.functions(symbol)
	var out []string
	for _, sig := range sigs {
		if t := types.TypeString(sig, nil); !slices.Contains(out, t) {
			out = append(out, t)
		}
	}
	slices.Sort(out)
	return out
}

// Paths are the import paths of the indexed packages, in order.
func (ix *Index) Paths() []string { return slices.Sorted(maps.Keys(ix.packages)) }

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
		// a method of an alias has the receiver of the type behind it in its FullName, and a row names it by the alias too
		// (model.Rules.Canonicalize)
		aliased := false
		if tn, ok := p.Scope().Lookup(typ).(*types.TypeName); ok && tn.IsAlias() {
			aliased = true
		}
		// type arguments written on an alias are put in the alias before the method is read
		switch full := f.FullName(); {
		case full == symbol || bareReceiver(full) == symbol || aliased && !generic:
			sigs, declared = append(sigs, f.Signature()), true
		case generic && (aliased || bareReceiver(full) == bareReceiver(symbol)):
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
