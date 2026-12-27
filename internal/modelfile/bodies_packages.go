package modelfile

import (
	"maps"
	"slices"

	"github.com/yagihash/rivus/internal/model"
	"go.yaml.in/yaml/v4"
)

// by says whose the file is.
func (m *Model) by() string {
	if m.Bundled {
		return ByBundled
	}
	return ByUser
}

// WholeModule is the package of a replaced-bodies declaration (model.BodyReplaced) that names all of a module: a module of `library` is written
// by its own name, and the analysis names the Go packages under it and the Dart package `package:name`.
func WholeModule(language, module string) string {
	switch language {
	case "go":
		return module + model.Subpackages
	case "dart":
		return "package:" + module
	}
	return module
}

// ModuleOf is the module of the library that pkg, a package of model.BodyReplaced, belongs to: the longest one, as
// one module can be under another. The standard library is not one path, so it takes every package.
func (m *Model) ModuleOf(pkg string) (string, bool) {
	root := model.BodyReplaced{Package: pkg}.Root()
	found, ok := "", false
	for _, module := range m.Modules {
		if module != "std" && !(model.BodyReplaced{Package: WholeModule(m.Language, module)}).Covers(root) {
			continue
		}
		if len(module) > len(found) {
			found, ok = module, true
		}
	}
	return found, ok
}

// replacedIn is what `default: replaced_by_rows` of this file replaces of one of its modules: the packages listed that
// belong to it, or all of it when a listed tree holds the module itself, as a module under another is.
func (m *Model) replacedIn(module string) []string {
	if len(m.Bodies.Packages) == 0 {
		return []string{WholeModule(m.Language, module)}
	}
	var out []string
	for _, pkg := range m.Bodies.Packages {
		if in, _ := m.ModuleOf(pkg); in == module {
			out = append(out, pkg)
		} else if b := (model.BodyReplaced{Package: pkg}); b.Tree() && b.Covers(module) {
			return []string{WholeModule(m.Language, module)}
		}
	}
	return out
}

func (r *reader) bodiesPackages(v *yaml.Node, byDefault string, m *Model) []string {
	if v == nil {
		return nil
	}
	if byDefault != BodiesReplaced {
		r.errorf(CodeValue, v, "add `default: replaced_by_rows`, or leave `packages` out", "`packages` says what `default: replaced_by_rows` replaces, and the file does not say that")
		return nil
	}
	var out []string
	for _, n := range r.list(v, "packages", true) {
		s, ok := r.str(n, "packages", kindPackage)
		if !ok {
			continue
		}
		if err := model.CheckPackage(s); err != nil {
			r.errorf(CodeValue, n, "write a package, or a package followed by /...", "%s", err)
		} else if _, in := m.ModuleOf(s); !in {
			r.errorf(CodeValue, n, "name a package of `library`, or add its module there", "%q is not in the library of this file", s)
		} else if slices.Contains(out, s) {
			r.errorf(CodeValue, n, "write each name once", "%q is in `packages` twice", s)
		} else {
			out = append(out, s)
		}
	}
	return out
}

// replacedScope is one package that a file replaces.
type replacedScope struct {
	pkg string
	ref Ref
}

// replacedScopes is what is replaced of a module whose setting is replaced_by_rows: what the files of the side that
// holds, bundled or user, replace together. whole says that one of them replaces all of the module.
func (l *Layered) replacedScopes(language, module string) (scopes []replacedScope, whole bool) {
	by := l.bodies[bodyKey{language, true, module}].By
	for _, file := range slices.SortedFunc(maps.Keys(l.models), compareFiles) {
		m := l.models[file]
		if m.Language != language || m.by() != by || m.Bodies.Default != BodiesReplaced || !slices.Contains(m.Modules, module) {
			continue
		}
		whole = whole || len(m.Bodies.Packages) == 0
		for _, pkg := range m.replacedIn(module) {
			scopes = append(scopes, replacedScope{pkg, Ref{m.id(), m.Bodies.Line}})
		}
	}
	return scopes, whole
}
