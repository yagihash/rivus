package packs

import (
	"sort"
	"strings"

	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/model"
)

// Unit is a unit of code that the program uses, by language: a Go package (its import path), a Dart package (its name, without
// `package:`), a Rust crate (as the code names it).
type Unit struct {
	Lang string
	Name string
}

// UsedUnits are the units of the program that was read which are used and are not the project's own, sorted. A unit is used when
//   - a function of it that the extractor read is in the program (a dependency's body that was read: the framework that calls
//     the library is in it, and so is a driver that is only imported for what its init does),
//   - a function that was read calls into it (the callee is named also when its body was not read: -no-deps, -dep-depth, a
//     declared package), or
//   - a type of it is the type of a parameter, a result, a local, an allocation or a global of a function that was read (a
//     param_type source needs no call).
//
// The units of the functions that are not a dependency's are the project's own and are left out (Dart and Rust; a Go package is
// of the project when its module is the main one, which Libraries sees: a module that a replace points to by a directory is read as
// the project's code and is a library all the same). The decision does not look
// at the manifests: they say what a project asks for, and this is what the program that rivus reads has.
func UsedUnits(src ir.Source) []Unit {
	canon := src.Header().CanonType()
	own := map[Unit]bool{}
	used := map[Unit]bool{}
	add := func(set map[Unit]bool, name string) {
		if name == "" {
			return
		}
		if u, ok := unitOfName(canon.CanonPath(name)); ok {
			set[u] = true
		}
	}
	types := map[string]bool{}
	addType := func(t string) {
		if t == "" || types[t] {
			return
		}
		types[t] = true
		forTypeNames(t, func(n string) { add(used, n) })
	}
	n := src.Len()
	for i := 0; i < n; i++ {
		h := src.Head(i)
		if h.Gone {
			continue
		}
		if h.Dep {
			add(used, string(h.ID))
		} else {
			add(own, string(h.ID))
		}
	}
	for _, g := range src.Header().Globals {
		add(used, g.Name)
		addType(string(g.Type))
	}
	for i := 0; i < n; i++ {
		h := src.Head(i)
		if h.Gone {
			continue
		}
		f, err := src.Func(ir.Ref{ID: h.ID, Seq: i})
		if err != nil || f == nil {
			continue
		}
		for _, p := range f.Params {
			addType(string(p.Type))
		}
		for _, r := range f.Results {
			addType(string(r))
		}
		for _, l := range f.Locals {
			addType(string(l.Type))
		}
		for bi := range f.Blocks {
			ins := f.Blocks[bi].Instrs
			for k := range ins {
				in := &ins[k]
				if c := in.Callee; c != nil {
					add(used, string(c.Func))
					add(used, c.Symbol)
				}
				if in.Type != "" {
					addType(string(in.Type))
				}
				if in.Global != "" {
					add(used, in.Global)
				}
			}
		}
	}
	var out []Unit
	for u := range used {
		if !own[u] || u.Lang == model.LangGo {
			out = append(out, u)
		}
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Lang != out[j].Lang {
			return out[i].Lang < out[j].Lang
		}
		return out[i].Name < out[j].Name
	})
	return out
}

// unitOfName is the unit that a name (a function ID, a symbol, a type or a global) belongs to. The shape of the name says the language:
// `package:` is Dart, a `::` is Rust, the rest is Go (a Go name that is no package of a module is left out later, when the
// packages are matched with the modules).
func unitOfName(name string) (Unit, bool) {
	switch {
	case strings.HasPrefix(name, "package:"):
		u := strings.TrimPrefix(model.UnitOf(name), "package:")
		return Unit{model.LangDart, u}, u != ""
	case strings.HasPrefix(name, "file:"):
		return Unit{}, false
	case strings.Contains(name, "::"):
		u := model.UnitOf(name)
		return Unit{model.LangRust, u}, u != "" && !strings.ContainsAny(u, " <>&*()")
	}
	u := model.UnitOf(name)
	return Unit{model.LangGo, u}, u != ""
}

// forTypeNames calls f with each name that a type is made of (`map[string]*a.B` has string and a.B).
func forTypeNames(t string, f func(string)) {
	start := -1
	for i := 0; i <= len(t); i++ {
		delim := i == len(t)
		if !delim {
			switch t[i] {
			case ' ', '*', '[', ']', '(', ')', '{', '}', '<', '>', ',', '&', ';', '?', '\'', '"', '=', '+':
				delim = true
			}
		}
		switch {
		case delim && start >= 0:
			f(t[start:i])
			start = -1
		case !delim && start < 0:
			start = i
		}
	}
}
