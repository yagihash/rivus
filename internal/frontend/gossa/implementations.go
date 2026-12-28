package gossa

import (
	"fmt"
	"go/types"
	"path"
	"slices"
	"sort"
	"strings"

	"golang.org/x/tools/go/ssa"

	"github.com/yagihash/rivus/internal/model"
)

// Implementations finds the methods that implement an interface method.
//
// The symbol has the form "(pkg/path.Interface).Method". The search covers
// the packages that were loaded from source: dependencies are boundaries
// and bring their own models. The result lists the symbols of the
// concrete methods, such as "(*example.com/m.Handler).ServeHTTP", named as
// a call is matched with a row (Symbol): a method of a generic type by its
// declaration, "(example.com/m.Box[T]).Get", for all of its instances. So a
// generic type with one instance that implements the interface has its method
// listed, and the calls of its other instances are matched too.
func (p *Program) Implementations(symbol string) ([]string, error) {
	funcs, err := p.implementingMethods(symbol)
	if err != nil {
		return nil, err
	}
	return sortedNames(funcs, rowSymbol), nil
}

// ImplementationIDs is Implementations by the IDs of the functions (FuncID): a method of a generic type once for each
// instance that implements the interface, such as "(example.com/m.Box[int]).Get".
func (p *Program) ImplementationIDs(symbol string) ([]string, error) {
	funcs, err := p.implementingMethods(symbol)
	if err != nil {
		return nil, err
	}
	return sortedNames(funcs, funcID), nil
}

// rowSymbol is the name of a method as Symbol gives it for a call. A method of an interface (one that a struct embeds)
// keeps its type arguments, as the call through the interface does.
func rowSymbol(fn *types.Func) string {
	if recv := fn.Signature().Recv(); recv != nil && types.IsInterface(recv.Type()) {
		return fn.FullName()
	}
	return fn.Origin().FullName()
}

// funcID is the ID of the function of a method, or "" for the declaration of a method of a generic type, which a call
// does not run: it runs an instance of it.
func funcID(fn *types.Func) string {
	if recv := fn.Signature().Recv(); recv != nil && fn.Origin() == fn {
		t := types.Unalias(recv.Type())
		if ptr, ok := t.(*types.Pointer); ok {
			t = types.Unalias(ptr.Elem())
		}
		if named, ok := t.(*types.Named); ok && named.TypeParams().Len() > 0 {
			return ""
		}
	}
	return fn.FullName()
}

// sortedNames are the names that name gives the methods, sorted, each once, without the empty ones.
func sortedNames(funcs []*types.Func, name func(*types.Func) string) []string {
	out := make([]string, 0, len(funcs))
	for _, fn := range funcs {
		if n := name(fn); n != "" {
			out = append(out, n)
		}
	}
	slices.Sort(out)
	return slices.Compact(out)
}

// implementingMethods are the methods that implement the interface method symbol.
func (p *Program) implementingMethods(symbol string) ([]*types.Func, error) {
	typeStr, method, ok := model.SplitInterfaceMethod(symbol)
	if !ok {
		return nil, fmt.Errorf("%q is not the symbol of an interface method, which looks like \"(pkg.Interface).Method\"", symbol)
	}
	var named types.Type
	if dot := strings.LastIndex(typeStr, "."); dot < 0 {
		// A type of the universe, such as error, has no package.
		obj, ok := types.Universe.Lookup(typeStr).(*types.TypeName)
		if !ok {
			return nil, fmt.Errorf("%q: %s is not a type", symbol, typeStr)
		}
		named = obj.Type()
	} else {
		pkgPath, name := typeStr[:dot], typeStr[dot+1:]
		pkg := p.SSA.ImportedPackage(pkgPath)
		if pkg == nil {
			return nil, fmt.Errorf("%q: the package %s is not loaded", symbol, pkgPath)
		}
		mem, ok := pkg.Members[name].(*ssa.Type)
		if !ok {
			return nil, fmt.Errorf("%q: %s.%s is not a type", symbol, pkgPath, name)
		}
		named = mem.Type()
	}
	iface, ok := named.Underlying().(*types.Interface)
	if !ok {
		return nil, fmt.Errorf("%q: %s is not an interface", symbol, typeStr)
	}
	var target *types.Func
	for i := 0; i < iface.NumMethods(); i++ {
		if m := iface.Method(i); m.Name() == method {
			target = m
		}
	}
	if target == nil {
		return nil, fmt.Errorf("%q: the interface has no method %s", symbol, method)
	}

	if generic, ok := named.(*types.Named); ok && generic.TypeParams().Len() > 0 {
		return p.genericImplementers(generic, method), nil
	}
	return p.implementers(iface, target), nil
}

// MarkedMethods lists the methods of the interfaces of the loaded packages that
// have a method matching the marker (a glob, "mustEmbedUnimplemented*" for the
// code of protoc-gen-go-grpc), with the positions of the parameters that are
// messages (a pointer to a struct): the context and the streams are
// interfaces, and are not. The methods that have no such parameter, and the
// marker itself, are left out.
func (p *Program) MarkedMethods(marker string) []model.MarkedMethod {
	var out []model.MarkedMethod
	for _, op := range p.OwnPkgs {
		names := make([]string, 0, len(op.Members))
		for n := range op.Members {
			names = append(names, n)
		}
		sort.Strings(names)
		for _, n := range names {
			tm, ok := op.Members[n].(*ssa.Type)
			if !ok {
				continue
			}
			iface, ok := tm.Type().Underlying().(*types.Interface)
			if !ok {
				continue
			}
			marked := false
			for i := 0; i < iface.NumMethods(); i++ {
				if ok, _ := path.Match(marker, iface.Method(i).Name()); ok {
					marked = true
				}
			}
			if !marked {
				continue
			}
			for i := 0; i < iface.NumMethods(); i++ {
				m := iface.Method(i)
				if ok, _ := path.Match(marker, m.Name()); ok || !m.Exported() {
					continue
				}
				sig := m.Type().(*types.Signature)
				var params []int
				for j := 0; j < sig.Params().Len(); j++ {
					if ptr, ok := sig.Params().At(j).Type().(*types.Pointer); ok {
						if _, ok := ptr.Elem().Underlying().(*types.Struct); ok {
							params = append(params, j)
						}
					}
				}
				if len(params) == 0 {
					continue
				}
				out = append(out, model.MarkedMethod{Symbol: "(" + op.Pkg.Path() + "." + n + ")." + m.Name(), Params: params})
			}
		}
	}
	return out
}

// PackagePaths are the import paths of every package of the program: the loaded packages and what they import, the standard
// library included. The rows of the models that name a module by its major (`/v*`) are made for the majors that are here
// (model.Rules.ExpandMajors).
func (p *Program) PackagePaths() []string {
	if p == nil || p.SSA == nil {
		return nil
	}
	var out []string
	for _, pkg := range p.SSA.AllPackages() {
		out = append(out, pkg.Pkg.Path())
	}
	return out
}

// TypesPackages are the packages of PackagePaths with their types (model.GoProgram).
func (p *Program) TypesPackages() []*types.Package {
	if p == nil || p.SSA == nil {
		return nil
	}
	var out []*types.Package
	for _, pkg := range p.SSA.AllPackages() {
		out = append(out, pkg.Pkg)
	}
	return out
}

// OnImplementations implements model.OnResolver: for the methods for which match is true of the interface that is the
// declared type of the operand on (recv or argN) of the function symbol, the implementations of each.
func (p *Program) OnImplementations(symbol, on string, match func(string) bool) map[string][]string {
	sig := p.signatureOf(symbol)
	if sig == nil {
		return nil
	}
	sel, err := model.ParseSelector(on)
	if err != nil {
		return nil
	}
	var t types.Type
	switch {
	case sel.Kind == model.SelRecv && sig.Recv() != nil:
		t = sig.Recv().Type()
	case sel.Kind == model.SelArg && !sel.All && sel.Index < sig.Params().Len():
		t = sig.Params().At(sel.Index).Type()
	default:
		return nil
	}
	iface, ok := t.Underlying().(*types.Interface)
	if !ok {
		return nil
	}
	out := map[string][]string{}
	for i := 0; i < iface.NumMethods(); i++ {
		if m := iface.Method(i); match(m.Name()) {
			if impls := sortedNames(p.implementers(iface, m), funcID); len(impls) > 0 {
				out[m.Name()] = impls
			}
		}
	}
	return out
}

// signatureOf is the signature of the function or method of a symbol ("pkg.Func", "(pkg.Type).Method",
// "(*pkg.Type).Method") of a loaded package, or nil.
func (p *Program) signatureOf(symbol string) *types.Signature {
	typeStr, method := "", symbol
	pointer := false
	if rest, ok := strings.CutPrefix(symbol, "("); ok {
		rest, pointer = strings.CutPrefix(rest, "*")
		end := strings.Index(rest, ").")
		if end < 0 {
			return nil
		}
		typeStr, method = rest[:end], rest[end+2:]
	}
	full := typeStr
	if full == "" {
		full = symbol
	}
	dot := strings.LastIndex(full, ".")
	if dot < 0 {
		return nil
	}
	pkg := p.SSA.ImportedPackage(full[:dot])
	if pkg == nil {
		return nil
	}
	obj := pkg.Pkg.Scope().Lookup(full[dot+1:])
	if typeStr != "" {
		tn, ok := obj.(*types.TypeName)
		if !ok {
			return nil
		}
		t := tn.Type()
		if pointer {
			t = types.NewPointer(t)
		}
		sel := types.NewMethodSet(t).Lookup(pkg.Pkg, method)
		if sel == nil {
			return nil
		}
		obj = sel.Obj()
	}
	fn, ok := obj.(*types.Func)
	if !ok {
		return nil
	}
	sig, _ := fn.Type().(*types.Signature)
	return sig
}

// implementers are the concrete methods of the packages of the code under analysis that implement the method target
// of iface.
func (p *Program) implementers(iface *types.Interface, target *types.Func) []*types.Func {
	return p.methodsOfTypes(target.Name(), true, func(cand types.Type) *types.Func {
		if !types.Implements(cand, iface) {
			return nil
		}
		sel := types.NewMethodSet(cand).Lookup(target.Pkg(), target.Name())
		if sel == nil {
			return nil
		}
		fn, _ := sel.Obj().(*types.Func)
		return fn
	})
}
