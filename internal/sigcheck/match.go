package sigcheck

import (
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"strconv"
)

type matcher struct {
	paths map[string]string
	// typeParams are the type parameters that the written signature can name
	typeParams map[string]*types.TypeParam
}

// matches says whether the written signature is the type of the function, the receiver left out.
func (s *Signature) matches(sig *types.Signature) bool {
	m := &matcher{paths: s.paths, typeParams: map[string]*types.TypeParam{}}
	// the type parameters of the receiver's type are named by the program, as in the symbol of the row
	for i := range sig.RecvTypeParams().Len() {
		tp := sig.RecvTypeParams().At(i)
		m.typeParams[tp.Obj().Name()] = tp
	}
	// those of the function itself are matched by their position
	var names []string
	var bounds []ast.Expr
	if s.fn.TypeParams != nil {
		for _, f := range s.fn.TypeParams.List {
			for _, n := range f.Names {
				names, bounds = append(names, n.Name), append(bounds, f.Type)
			}
		}
	}
	if len(names) != sig.TypeParams().Len() {
		return false
	}
	for i, n := range names {
		m.typeParams[n] = sig.TypeParams().At(i)
	}
	for i, b := range bounds {
		if !m.constraint(b, sig.TypeParams().At(i).Constraint()) {
			return false
		}
	}
	return m.signature(s.fn, sig)
}

// fields gives the type of each entry of a list: `(a, b int)` is two.
func fields(l *ast.FieldList) []ast.Expr {
	var out []ast.Expr
	if l == nil {
		return nil
	}
	for _, f := range l.List {
		for range max(1, len(f.Names)) {
			out = append(out, f.Type)
		}
	}
	return out
}

func (m *matcher) signature(ft *ast.FuncType, sig *types.Signature) bool {
	params, results := fields(ft.Params), fields(ft.Results)
	if len(params) != sig.Params().Len() || len(results) != sig.Results().Len() {
		return false
	}
	variadic := false
	for i, p := range params {
		t := sig.Params().At(i).Type()
		if e, ok := p.(*ast.Ellipsis); ok {
			slice, isSlice := types.Unalias(t).(*types.Slice)
			if i != len(params)-1 || !isSlice || !m.match(e.Elt, slice.Elem()) {
				return false
			}
			variadic = true
		} else if !m.match(p, t) {
			return false
		}
	}
	if variadic != sig.Variadic() {
		return false
	}
	for i, r := range results {
		if !m.match(r, sig.Results().At(i).Type()) {
			return false
		}
	}
	return true
}

func (m *matcher) match(e ast.Expr, t types.Type) bool {
	switch e := e.(type) {
	case *ast.ParenExpr:
		return m.match(e.X, t)
	case *ast.Ident:
		if tp, ok := m.typeParams[e.Name]; ok {
			return types.Unalias(t) == tp
		}
		obj, ok := types.Universe.Lookup(e.Name).(*types.TypeName)
		return ok && types.Identical(obj.Type(), t)
	case *ast.SelectorExpr:
		return m.named(e, nil, t)
	case *ast.IndexExpr:
		return m.named(e.X, []ast.Expr{e.Index}, t)
	case *ast.IndexListExpr:
		return m.named(e.X, e.Indices, t)
	}
	switch u := types.Unalias(t).(type) {
	case *types.Pointer:
		s, ok := e.(*ast.StarExpr)
		return ok && m.match(s.X, u.Elem())
	case *types.Slice:
		a, ok := e.(*ast.ArrayType)
		return ok && a.Len == nil && m.match(a.Elt, u.Elem())
	case *types.Array:
		a, ok := e.(*ast.ArrayType)
		if !ok {
			return false
		}
		lit, ok := a.Len.(*ast.BasicLit)
		if !ok || lit.Kind != token.INT {
			return false
		}
		n, exact := constant.Int64Val(constant.MakeFromLiteral(lit.Value, lit.Kind, 0))
		return exact && n == u.Len() && m.match(a.Elt, u.Elem())
	case *types.Map:
		x, ok := e.(*ast.MapType)
		return ok && m.match(x.Key, u.Key()) && m.match(x.Value, u.Elem())
	case *types.Chan:
		x, ok := e.(*ast.ChanType)
		if !ok {
			return false
		}
		dir := map[ast.ChanDir]types.ChanDir{ast.SEND: types.SendOnly, ast.RECV: types.RecvOnly, ast.SEND | ast.RECV: types.SendRecv}[x.Dir]
		return dir == u.Dir() && m.match(x.Value, u.Elem())
	case *types.Signature:
		f, ok := e.(*ast.FuncType)
		return ok && f.TypeParams == nil && m.signature(f, u)
	case *types.Interface:
		x, ok := e.(*ast.InterfaceType)
		return ok && m.iface(x, u)
	case *types.Struct:
		x, ok := e.(*ast.StructType)
		return ok && m.structure(x, u)
	}
	return false
}

// named matches `path.Name[args]`: the type itself, or an alias through which the program writes it.
func (m *matcher) named(e ast.Expr, args []ast.Expr, t types.Type) bool {
	sel, ok := e.(*ast.SelectorExpr)
	if !ok {
		return false
	}
	q, ok := sel.X.(*ast.Ident)
	if !ok {
		return false
	}
	path, name := m.paths[q.Name], sel.Sel.Name
	is := func(obj *types.TypeName, targs *types.TypeList) bool {
		if obj.Pkg() == nil || obj.Pkg().Path() != path || obj.Name() != name || targs.Len() != len(args) {
			return false
		}
		for i, a := range args {
			if !m.match(a, targs.At(i)) {
				return false
			}
		}
		return true
	}
	for {
		switch u := t.(type) {
		case *types.Alias:
			if is(u.Obj(), u.TypeArgs()) {
				return true
			}
			t = u.Rhs()
		case *types.Named:
			return is(u.Obj(), u.TypeArgs())
		case *types.Basic:
			return u.Kind() == types.UnsafePointer && path == "unsafe" && name == "Pointer" && len(args) == 0
		default:
			return false
		}
	}
}

// constraint matches the constraint of a type parameter, which can be written without `interface{}` (`~[]E`).
// `[T ~int]` and `[T interface{ ~int }]` are the same type, however the program writes it.
func (m *matcher) constraint(e ast.Expr, t types.Type) bool {
	iface, ok := types.Unalias(t).(*types.Interface)
	if ok && iface.NumExplicitMethods() == 0 && iface.NumEmbeddeds() == 1 {
		if _, written := e.(*ast.InterfaceType); !written && m.term(e, iface.EmbeddedType(0)) {
			return true
		}
	}
	return m.match(e, t)
}

// term matches what an interface embeds: a type, or a union (`~int | ~string`).
func (m *matcher) term(e ast.Expr, t types.Type) bool {
	var written []ast.Expr
	var split func(ast.Expr)
	split = func(e ast.Expr) {
		if b, ok := e.(*ast.BinaryExpr); ok && b.Op == token.OR {
			split(b.X)
			split(b.Y)
			return
		}
		written = append(written, e)
	}
	split(e)
	u, ok := t.(*types.Union)
	if !ok {
		return len(written) == 1 && m.match(written[0], t)
	}
	if len(written) != u.Len() {
		return false
	}
	for i, w := range written {
		tilde := false
		if x, ok := w.(*ast.UnaryExpr); ok && x.Op == token.TILDE {
			w, tilde = x.X, true
		}
		if tilde != u.Term(i).Tilde() || !m.match(w, u.Term(i).Type()) {
			return false
		}
	}
	return true
}

func (m *matcher) iface(x *ast.InterfaceType, u *types.Interface) bool {
	methods := map[string]*types.Signature{}
	for f := range u.ExplicitMethods() {
		methods[f.Name()] = f.Type().(*types.Signature)
	}
	var embedded []ast.Expr
	written := 0
	for _, f := range x.Methods.List {
		if len(f.Names) == 0 {
			embedded = append(embedded, f.Type)
			continue
		}
		written++
		sig, ok := methods[f.Names[0].Name]
		ft, isFunc := f.Type.(*ast.FuncType)
		if !ok || !isFunc || !m.signature(ft, sig) {
			return false
		}
	}
	if written != len(methods) || len(embedded) != u.NumEmbeddeds() {
		return false
	}
	for i, e := range embedded {
		if !m.term(e, u.EmbeddedType(i)) {
			return false
		}
	}
	return true
}

func (m *matcher) structure(x *ast.StructType, u *types.Struct) bool {
	i := 0
	for _, f := range x.Fields.List {
		tag := ""
		if f.Tag != nil {
			tag, _ = strconv.Unquote(f.Tag.Value)
		}
		for n := range max(1, len(f.Names)) {
			if i >= u.NumFields() {
				return false
			}
			v := u.Field(i)
			if v.Embedded() != (len(f.Names) == 0) || (len(f.Names) > 0 && v.Name() != f.Names[n].Name) || u.Tag(i) != tag || !m.match(f.Type, v.Type()) {
				return false
			}
			i++
		}
	}
	return i == u.NumFields()
}
