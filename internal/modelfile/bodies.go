package modelfile

import (
	"maps"
	"slices"

	"github.com/yagihash/rivus/internal/model"
)

// Whether the body of a function is read.
const (
	BodiesRead     = "read"
	BodiesReplaced = "replaced_by_rows"
)

// Who decided a BodySetting.
const (
	ByDefault = "default"
	ByBundled = "bundled"
	ByUser    = "user"
	ByFlag    = "flag"
)

// BodySetting says whether a body is read, and who said so.
type BodySetting struct {
	Value string // BodiesRead or BodiesReplaced
	By    string
	Ref   Ref // of a file's setting
}

// BodyQuery names one function or type. The fields that do not apply are empty.
type BodyQuery struct {
	Language, Module, Package, Function, Type string
}

// replaces says whether the file asks for a body not to be read.
func (b Bodies) replaces() bool { return b.Default == BodiesReplaced || len(b.ReplacedByRows) > 0 }

type bodyKey struct {
	language string
	module   bool // name is a module, and not a function or a type
	name     string
}

// layerBodies takes the settings of one file in. For one target the user's setting wins over a bundled one; two bundled
// files that differ read the body.
func (l *Layered) layerBodies(m *Model) {
	if l.models == nil {
		l.models = map[FileID]*Model{}
	}
	l.models[m.id()] = m
	by := m.by()
	set := func(k bodyKey, value string, line int) {
		old, ok := l.bodies[k]
		switch {
		case !ok, by == ByUser && old.By == ByBundled:
		case by == old.By && value == BodiesRead:
		default:
			return
		}
		l.bodies[k] = BodySetting{Value: value, By: by, Ref: Ref{m.id(), line}}
	}
	if m.Bodies.Default != "" {
		for _, module := range m.Modules {
			set(bodyKey{m.Language, true, module}, m.Bodies.Default, m.Bodies.Line)
		}
	}
	for _, t := range m.Bodies.ReadAnyway {
		set(bodyKey{m.Language, false, t.Function + t.Type}, BodiesRead, t.Line)
	}
	for _, t := range m.Bodies.ReplacedByRows {
		set(bodyKey{m.Language, false, t.Function + t.Type}, BodiesReplaced, t.Line)
	}
}

// typeBody is a type that a model file names in `bodies`, with the setting that holds for it.
type typeBody struct {
	typ     string
	setting BodySetting
}

// indexTypeBodies lists the types of typeSetting, in the order of the files. It is called once layerBodies has taken
// every file: the setting of a type is the one that holds after all of them. The settings do not tell a type from a
// function, the files do.
func (l *Layered) indexTypeBodies() {
	l.typeBodies = map[string][]typeBody{}
	for _, id := range slices.SortedFunc(maps.Keys(l.models), compareFiles) {
		m := l.models[id]
		for _, t := range slices.Concat(m.Bodies.ReadAnyway, m.Bodies.ReplacedByRows) {
			if t.Type != "" {
				setting := l.bodies[bodyKey{m.Language, false, t.Type}]
				l.typeBodies[m.Language] = append(l.typeBodies[m.Language], typeBody{t.Type, setting})
			}
		}
	}
}

// BodiesOf says whether the body of q is read. A flag wins over every file; among the files, what is said of the function
// or the type wins over what is said of its module. Where the files of a replaced module list packages, only a query
// whose Package they name is answered replaced.
func (l *Layered) BodiesOf(q BodyQuery) BodySetting {
	switch {
	case l.options.ReadDeclaredBodies:
		return BodySetting{Value: BodiesRead, By: ByFlag}
	case q.Package != "" && slices.Contains(l.options.ReplacedBodies, q.Package):
		return BodySetting{Value: BodiesReplaced, By: ByFlag}
	}
	if s, ok := l.bodies[bodyKey{q.Language, false, q.Function + q.Type}]; ok {
		return s
	}
	if s, ok := l.bodies[bodyKey{q.Language, true, q.Module}]; ok {
		if s.Value != BodiesReplaced {
			return s
		}
		scopes, whole := l.replacedScopes(q.Language, q.Module)
		if whole {
			return s
		}
		for _, x := range scopes {
			if (model.BodyReplaced{Package: x.pkg}).Covers(q.Package) {
				s.Ref = x.ref
				return s
			}
		}
	}
	return BodySetting{Value: BodiesRead, By: ByDefault}
}
