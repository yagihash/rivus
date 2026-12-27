package sigcheck

import (
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"strconv"
)

// A symbol can write the type arguments of a generic function or type, `(*path.Box[string]).Get`: they are read as types of
// the program and put in place of the type parameters of the declaration.

// typeArgs reads the type arguments of a symbol, without their brackets. It is false for a list that is empty or does not
// read as types, or that has a type that the program does not have or that typeOf does not build.
func (ix *Index) typeArgs(list string) ([]types.Type, bool) {
	s, err := Parse("func(" + list + ")")
	if err != nil || s.fn.TypeParams != nil || s.fn.Results != nil || len(s.fn.Params.List) == 0 {
		return nil, false
	}
	var out []types.Type
	for _, f := range s.fn.Params.List {
		t, ok := ix.typeOf(f.Type, s.paths)
		if !ok || len(f.Names) > 0 {
			return nil, false
		}
		out = append(out, t)
	}
	return out, true
}

// typeOf gives the type that an expression writes. A struct with fields and an interface with methods or terms are not
// built: an unexported name in one does not say which package it is of.
func (ix *Index) typeOf(e ast.Expr, paths map[string]string) (types.Type, bool) {
	of := func(e ast.Expr) (types.Type, bool) { return ix.typeOf(e, paths) }
	switch e := e.(type) {
	case *ast.ParenExpr:
		return of(e.X)
	case *ast.Ident:
		if tn, ok := types.Universe.Lookup(e.Name).(*types.TypeName); ok {
			return tn.Type(), true
		}
	case *ast.SelectorExpr:
		return ix.named(e, nil, paths)
	case *ast.IndexExpr:
		return ix.named(e.X, []ast.Expr{e.Index}, paths)
	case *ast.IndexListExpr:
		return ix.named(e.X, e.Indices, paths)
	case *ast.StarExpr:
		if t, ok := of(e.X); ok {
			return types.NewPointer(t), true
		}
	case *ast.ArrayType:
		t, ok := of(e.Elt)
		if !ok {
			return nil, false
		}
		if e.Len == nil {
			return types.NewSlice(t), true
		}
		if lit, isLit := e.Len.(*ast.BasicLit); isLit && lit.Kind == token.INT {
			if n, exact := constant.Int64Val(constant.MakeFromLiteral(lit.Value, lit.Kind, 0)); exact {
				return types.NewArray(t, n), true
			}
		}
	case *ast.MapType:
		k, ok := of(e.Key)
		v, ok2 := of(e.Value)
		if ok && ok2 {
			return types.NewMap(k, v), true
		}
	case *ast.ChanType:
		if t, ok := of(e.Value); ok {
			dir := map[ast.ChanDir]types.ChanDir{ast.SEND: types.SendOnly, ast.RECV: types.RecvOnly, ast.SEND | ast.RECV: types.SendRecv}[e.Dir]
			return types.NewChan(dir, t), true
		}
	case *ast.FuncType:
		variadic := false
		tuple := func(l *ast.FieldList) (*types.Tuple, bool) {
			var vars []*types.Var
			for i, x := range fields(l) {
				dots, isDots := x.(*ast.Ellipsis)
				if isDots {
					if l != e.Params || i != len(fields(l))-1 {
						return nil, false
					}
					x, variadic = dots.Elt, true
				}
				t, ok := of(x)
				if !ok {
					return nil, false
				}
				if isDots {
					t = types.NewSlice(t)
				}
				vars = append(vars, types.NewParam(token.NoPos, nil, "p"+strconv.Itoa(i), t))
			}
			return types.NewTuple(vars...), true
		}
		params, ok := tuple(e.Params)
		results, ok2 := tuple(e.Results)
		if ok && ok2 && e.TypeParams == nil {
			return types.NewSignatureType(nil, nil, nil, params, results, variadic), true
		}
	case *ast.InterfaceType:
		if len(e.Methods.List) == 0 {
			return types.NewInterfaceType(nil, nil).Complete(), true
		}
	case *ast.StructType:
		if len(e.Fields.List) == 0 {
			return types.NewStruct(nil, nil), true
		}
	}
	return nil, false
}

// named gives the type `path.Name[args]` of the program.
func (ix *Index) named(e ast.Expr, args []ast.Expr, paths map[string]string) (types.Type, bool) {
	sel, ok := e.(*ast.SelectorExpr)
	if !ok {
		return nil, false
	}
	q, ok := sel.X.(*ast.Ident)
	if !ok {
		return nil, false
	}
	var targs []types.Type
	for _, a := range args {
		t, ok := ix.typeOf(a, paths)
		if !ok {
			return nil, false
		}
		targs = append(targs, t)
	}
	if paths[q.Name] == "unsafe" && sel.Sel.Name == "Pointer" && len(targs) == 0 {
		return types.Typ[types.UnsafePointer], true
	}
	for _, p := range ix.packages[paths[q.Name]] {
		if tn, ok := p.Scope().Lookup(sel.Sel.Name).(*types.TypeName); ok {
			return instantiate(tn.Type(), targs)
		}
	}
	return nil, false
}

// instantiate puts the type arguments in a type or a signature. It is false when their number is not that of the type
// parameters, or when one does not satisfy its constraint.
func instantiate(t types.Type, targs []types.Type) (types.Type, bool) {
	n := 0
	switch g := t.(type) {
	case *types.Signature:
		n = g.TypeParams().Len()
	case interface{ TypeParams() *types.TypeParamList }: // a named type or an alias
		n = g.TypeParams().Len()
	}
	if n != len(targs) {
		return nil, false
	}
	if n == 0 {
		return t, true
	}
	out, err := types.Instantiate(nil, t, targs, true)
	return out, err == nil
}
