package modelfile

import (
	"cmp"
	"maps"
	"slices"
	"strings"

	"github.com/yagihash/rivus/internal/model"
)

// underReplaced says whether the name is in a package, or is of a type, whose bodies are replaced, as the analysis
// decides what a declaration covers (indexReplaced).
func (l *Layered) underReplaced(language, name string) bool {
	r := l.replaced[language]
	return r != nil && r.ReplacedBy(name, name) != ""
}

// indexReplaced declares, for each language, the packages and types whose bodies are replaced, as a rule set does, so
// that underReplaced asks the analysis. It is called once layerBodies has taken every file.
func (l *Layered) indexReplaced() {
	declared := map[string]*model.RuleSet{}
	of := func(language string) *model.RuleSet {
		if declared[language] == nil {
			declared[language] = &model.RuleSet{}
		}
		return declared[language]
	}
	// in one order, so that the order of loading does not show in the layering
	modules := slices.SortedFunc(maps.Keys(l.bodies), func(a, b bodyKey) int {
		return cmp.Or(strings.Compare(a.language, b.language), strings.Compare(a.name, b.name))
	})
	for _, k := range modules {
		if !k.module || l.bodies[k].Value != BodiesReplaced {
			continue
		}
		scopes, _ := l.replacedScopes(k.language, k.name)
		for _, x := range scopes {
			of(k.language).BodyReplaced = append(of(k.language).BodyReplaced, model.BodyReplaced{Package: x.pkg})
		}
	}
	// the settings do not tell a type from a function, the files do
	for _, id := range slices.SortedFunc(maps.Keys(l.models), compareFiles) {
		m := l.models[id]
		for _, t := range m.Bodies.ReplacedByRows {
			if t.Type != "" && l.bodies[bodyKey{m.Language, false, t.Type}].Value == BodiesReplaced {
				of(m.Language).BodyReplacedTypes = append(of(m.Language).BodyReplacedTypes, model.BodyReplacedType{Type: t.Type})
			}
		}
	}
	l.replaced = map[string]*model.Rules{}
	for language, rs := range declared {
		l.replaced[language] = model.Merge(rs)
	}
}

// Outermost drops the declarations that a tree of the same list, with the same reason and OwnCode, covers. They replace
// nothing more, and each would be counted as leaving out the functions under it once again.
func Outermost(in []model.BodyReplaced) []model.BodyReplaced {
	var out []model.BodyReplaced
	for _, b := range in {
		if !slices.ContainsFunc(in, func(o model.BodyReplaced) bool {
			return o.Package != b.Package && o.Tree() && o.Covers(b.Root()) && o.OwnCode == b.OwnCode && o.Reason == b.Reason
		}) {
			out = append(out, b)
		}
	}
	return out
}

// bodies are the settings of the file that hold after layering. For the rows of a rule file a function's body is not
// followed at a call of it, so "read" matters only against a declaration that takes bodies away.
func (lw *lowering) bodies() {
	lw.flowsUnlessBody()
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
	// a module of the library under another one has declared its own tree a second time
	lw.rs.BodyReplaced = Outermost(lw.rs.BodyReplaced)
	// only what stays replaces anything: a name that a tree covers is not judged
	for _, b := range lw.rs.BodyReplaced {
		if err := model.CheckPackage(b.Package); err != nil {
			lw.bad(Ref{m.id(), m.LibraryLine}, "write the name of the package", "library: %s", err)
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
			lw.has(model.ItemType, t.Type, at)
			if err := model.CheckType(t.Type); err != nil {
				lw.bad(at, "write the name of one type", "bodies.replaced_by_rows: %s", err)
			}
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
		// is replaced: ReadsBody would win over that
		lw.rs.ReplacesBodies = true
		for i := range lw.rs.Propagators {
			symbol := lw.rs.Propagators[i].Symbol
			// Which of the implementations are replaced cannot be told by the name of the method of the interface, and the
			// copies would take what is kept here: the file says it.
			if lw.rs.Propagators[i].Match == model.MatchImplementations && !slices.Contains(replaced, symbol) &&
				!slices.ContainsFunc(m.Bodies.ReadAnyway, func(t Target) bool { return t.Function == symbol }) {
				lw.no(Ref{m.id(), m.Bodies.Line}, "bodies.replaced_by_rows", "beside a function that it replaces, "+symbol+
					", a row with `match`, has to be named here or in read_anyway, or be in another model file")
			}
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

// flowsUnlessBody marks the rows of a function that `read_anyway` names, itself or by its type: the moves of such a row
// stand for the function only where its body is not read. A user's row takes the place of the bundled one, so only a
// user's `read_anyway` is about it: a bundled setting is passed over for a user's row. A check would be applied to a body that is read too, so the two are refused. It is
// about what the row means, so it holds whatever the flags say of the bodies.
func (lw *lowering) flowsUnlessBody() {
	read := func(symbol string) (Ref, bool) { return lw.l.readSetting(lw.m.Language, symbol, lw.m.Bundled) }
	for _, san := range lw.rs.Sanitizers {
		if at, ok := read(san.Symbol); ok {
			lw.no(at, "bodies.read_anyway", san.Symbol+" has a check, which would be applied where the body is read too")
		}
	}
	for i := range lw.rs.Propagators {
		p := &lw.rs.Propagators[i]
		at, ok := read(p.Symbol)
		if !ok {
			continue
		}
		p.FlowsUnlessBody = true
		if err := p.CheckFlowsUnlessBody(); err != nil {
			lw.no(at, "bodies.read_anyway", p.Symbol+": "+err.Error())
		}
	}
}

// readSetting is the `read_anyway` that holds for the function in a row of a bundled or of a user's file, or false
// where its body is not said to be read.
func (l *Layered) readSetting(language, symbol string, bundledRow bool) (Ref, bool) {
	s, ok := l.bodies[bodyKey{language, false, symbol}]
	if !ok || !bundledRow && s.By != ByUser { // what is said of a function wins over what is said of its type
		s, ok = l.typeSetting(language, symbol)
	}
	return s.Ref, ok && s.Value == BodiesRead && (bundledRow || s.By == ByUser)
}

// typeSetting is the setting of the type that the symbol is a method of, as model.TypeCovers decides it. Where two
// names of one type are said, they add up as the settings of one name do (layerBodies).
func (l *Layered) typeSetting(language, symbol string) (out BodySetting, found bool) {
	for _, t := range l.typeBodies[language] {
		if !model.TypeCovers(t.typ, symbol) {
			continue
		}
		s := t.setting
		if !found || s.By == ByUser && out.By != ByUser || s.By == out.By && s.Value == BodiesRead {
			out, found = s, true
		}
	}
	return out, found
}

// record is what the file was compared with, and the libraries that load it.
func (lw *lowering) record() {
	m := lw.m
	for _, c := range m.Checked {
		v := model.VerifiedVersion{Package: c.Package, Versions: c.Versions, CheckedWith: c.CheckedWith, Checked: c.On}
		lw.judgeRecord(c, v)
		lw.rs.VerifiedVersions = append(lw.rs.VerifiedVersions, v)
	}
	// a bundled file of a library is loaded where one of its modules is used, as a pack is; the standard library is always
	if m.Bundled && ofLibraries(m) {
		lw.rs.Pack = &model.Pack{Name: m.Name[strings.LastIndexByte(m.Name, '/')+1:], Lang: m.Language, Dependencies: slices.Clone(m.Modules)}
		lw.judgePack(lw.rs.Pack)
	}
}

// ofLibraries says that the file is loaded where one of its libraries is used: it is not of the standard library.
func ofLibraries(m *Model) bool { return len(m.Modules) > 0 && !slices.Contains(m.Modules, "std") }

// standard says that the part is written in a standard library model of rivus (model.Flow.Standard).
func (lw *lowering) standard(p RowPart) bool {
	m := lw.l.models[p.File]
	return p.File.Bundled && m != nil && !ofLibraries(m)
}
