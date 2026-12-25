package modelfile

import (
	"cmp"
	"slices"
	"strings"

	"github.com/yagihash/rivus/internal/model"
)

// underReplaced says whether the name is in a package, or is of a type, whose bodies are replaced. It declares them as a
// rule set does and asks the analysis, which decides what a declaration covers.
func (l *Layered) underReplaced(language, name string) bool {
	var declared model.RuleSet
	for k, s := range l.bodies {
		if k.language != language || !k.module || s.Value != BodiesReplaced {
			continue
		}
		scopes, _ := l.replacedScopes(language, k.name)
		for _, x := range scopes {
			declared.BodyReplaced = append(declared.BodyReplaced, model.BodyReplaced{Package: x.pkg})
		}
	}
	// the settings do not tell a type from a function, the files do
	for _, m := range l.models {
		for _, t := range m.Bodies.ReplacedByRows {
			if m.Language == language && t.Type != "" && l.bodies[bodyKey{language, false, t.Type}].Value == BodiesReplaced {
				declared.BodyReplacedTypes = append(declared.BodyReplacedTypes, model.BodyReplacedType{Type: t.Type})
			}
		}
	}
	return model.Merge(&declared).ReplacedBy(name, name) != ""
}

// bodies are the settings of the file that hold after layering. For the rows of a rule file a function's body is not
// followed at a call of it, so "read" matters only against a declaration that takes bodies away.
func (lw *lowering) bodies() {
	if lw.l.options.ReadDeclaredBodies {
		return
	}
	m := lw.m
	// wins is whether the entry of this file for a function or a type is the one that holds
	wins := func(name, value string, line int) bool {
		s, ok := lw.l.bodies[bodyKey{m.Language, false, name}]
		return ok && s.Value == value && s.Ref == Ref{m.id(), line}
	}
	reason := cmp.Or(m.Bodies.Reason, "bodies of "+m.File+" says replaced_by_rows")
	for _, module := range m.Modules {
		// every file of the side that holds declares what it lists itself: together they are what is replaced
		s := lw.l.bodies[bodyKey{m.Language, true, module}]
		if m.Bodies.Default != BodiesReplaced || s.Value != BodiesReplaced || s.By != m.by() {
			continue
		}
		if module == "std" {
			lw.no(Ref{m.id(), m.Bodies.Line}, "bodies.default", "the standard library is not one package path")
		} else {
			for _, pkg := range m.replacedIn(module) {
				lw.rs.BodyReplaced = append(lw.rs.BodyReplaced, model.BodyReplaced{Package: pkg, OwnCode: !m.Bundled, Reason: reason})
			}
		}
	}

	rowOf := func(symbol string) []int {
		var out []int
		for i, p := range lw.rs.Propagators {
			if p.Symbol == symbol {
				out = append(out, i)
			}
		}
		return out
	}
	var replaced []string
	for _, t := range m.Bodies.ReplacedByRows {
		at := Ref{m.id(), t.Line}
		switch {
		case !wins(t.Function+t.Type, BodiesReplaced, t.Line):
		case t.Type != "":
			lw.rs.BodyReplacedTypes = append(lw.rs.BodyReplacedTypes, model.BodyReplacedType{Type: t.Type, OwnCode: !m.Bundled, Reason: reason})
		case m.Bundled:
			lw.no(at, "bodies.replaced_by_rows", "only a user's file can replace the body of one function")
		case len(rowOf(t.Function)) == 0:
			lw.no(at, "bodies.replaced_by_rows", t.Function+" needs a row in this file with calls, or with moves that no check covers")
		default:
			replaced = append(replaced, t.Function)
		}
	}
	if len(replaced) > 0 {
		// the key is for the whole set, so every other row keeps its body, but for those in a module or of a type that
		// is replaced: reads_body would win over that
		lw.rs.ReplacesBodies = true
		for i := range lw.rs.Propagators {
			symbol := lw.rs.Propagators[i].Symbol
			lw.rs.Propagators[i].ReadsBody = !slices.Contains(replaced, symbol) && !lw.l.underReplaced(m.Language, symbol)
		}
	}

	for _, t := range m.Bodies.ReadAnyway {
		name := t.Function + t.Type
		rows := rowOf(t.Function)
		switch {
		case !m.Bundled && len(rows) > 0:
			for _, i := range rows {
				lw.rs.Propagators[i].ReadsBody = true
			}
		case lw.l.underReplaced(m.Language, name):
			lw.no(Ref{m.id(), t.Line}, "bodies.read_anyway", name+" is in a module or of a type that is replaced, and only a function that a user's file has a row with moves for can be kept")
		}
	}
}

// record is what the file was compared with, and the libraries that load it.
func (lw *lowering) record() {
	m := lw.m
	for _, c := range m.Checked {
		lw.rs.VerifiedVersions = append(lw.rs.VerifiedVersions, model.VerifiedVersion{Package: c.Package, Versions: c.Versions, CheckedWith: c.CheckedWith, Checked: c.On})
	}
	// a bundled file of a library is loaded where one of its modules is used, as a pack is; the standard library is always
	if m.Bundled && len(m.Modules) > 0 && !slices.Contains(m.Modules, "std") {
		lw.rs.Pack = &model.Pack{Name: m.Name[strings.LastIndexByte(m.Name, '/')+1:], Lang: m.Language, Dependencies: slices.Clone(m.Modules)}
	}
}
