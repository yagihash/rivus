package modelfile

import (
	"fmt"
	"slices"
	"strings"
	"time"

	"go.yaml.in/yaml/v4"

	"github.com/yagihash/rivus/internal/model"
	"github.com/yagihash/rivus/internal/sigcheck"
)

// Model is one model file.
type Model struct {
	File     string
	Bundled  bool
	Name     string
	Language string   // go, dart or rust
	Modules  []string // library.module, or library.modules: using any one of them loads a bundled file
	// LibraryLine is the line of the key `library`, or 0.
	LibraryLine int
	// NameLine is the line of the key `model`.
	NameLine int
	Checked  []Checked
	Labels   map[Role][]Label // the user's own
	Bodies   Bodies
	// ReadImpls says that a check on a function of the file does not drop what the project's own implementation of it
	// returns: they are methods of traits (model.RuleSet.ReadImplsOf). Only bundled files of Rust say it.
	ReadImpls bool
	Entries   []Entry
	// Facts are those of `facts`, which only a bundled file has, and a *ConfigReadFact for each entry of a user's file that
	// says `reads_config`.
	Facts []Fact
}

// Checked is what a model file was compared with.
type Checked struct {
	Line        int
	Package     string
	Versions    string
	CheckedWith string
	How         string // compared_with_bodies or snippets
	On          string // YYYY-MM-DD
}

// Bodies says which function bodies are read.
type Bodies struct {
	Line           int
	Default        string // read, replaced_by_rows, or "" (not said)
	Reason         string
	ReasonLine     int      // of the key `reason`, or 0
	Packages       []string // what Default replaces of the library, as bodies.packages names it; none: all of it
	ReadAnyway     []Target
	ReplacedByRows []Target
}

// Target is a function or a type.
type Target struct {
	Line     int
	Function string // one of the two
	Type     string
}

// Entry is one item of `entries`: *FunctionRow, *TypeRow, *FieldRow, *MarkerRow, *ExtendRow or *CancelRow.
type Entry interface{ line() int }

// FunctionRow says what a function does with values.
type FunctionRow struct {
	Line      int
	Function  string
	Signature string
	// Implementations is `match: implementations`: Function is the method of an interface, and what the row says is
	// also said of every method that implements it in the modules of the project (those that a replace points to a
	// directory included; not the other dependencies).
	Implementations bool
	Effects
	Provenance
}

// TypeRow says where values come from by their type.
type TypeRow struct {
	Line      int
	Type      string
	ValueFrom []SourceUse
	Provenance
}

// FieldRow says that reading a field gives values from outside, or that assigning to it is a dangerous use.
type FieldRow struct {
	Line      int
	Field     string
	ValueFrom []SourceUse
	// ValueFromNone is the line of `value_from: none`, as in Effects.
	ValueFromNone int
	// UsedAs are the uses of what is assigned to the field (field_use.go).
	UsedAs []Use
	Provenance
}

// MarkerRow says that the parameters of the implementations of an interface give values from outside: the interfaces
// that have a method matching Marker (a glob of method names), and of each, its other methods.
type MarkerRow struct {
	Line      int
	Marker    string
	ValueFrom []SourceUse
	Provenance
}

// ExtendRow adds to the rows of a function, a type, a field or a marker that another file has.
type ExtendRow struct {
	Line   int
	Target string
	Add    Effects
	Provenance
}

// CancelRow takes the rows of a function, a type, a field or a marker out.
type CancelRow struct {
	Line   int
	Target string
	Provenance
}

func (e *FunctionRow) line() int { return e.Line }
func (e *TypeRow) line() int     { return e.Line }
func (e *FieldRow) line() int    { return e.Line }
func (e *MarkerRow) line() int   { return e.Line }
func (e *ExtendRow) line() int   { return e.Line }
func (e *CancelRow) line() int   { return e.Line }

// Effects is what a row says about its function.
type Effects struct {
	ValueFrom []SourceUse
	// ValueFromNone is the line of `value_from: none`, which says that the place is not a source; 0 where it is not
	// said. It cannot come with ValueFrom.
	ValueFromNone int
	AddsCheck     []CheckUse
	RemovesCheck  []CheckUse
	UsedAs        []Use
	Moves         Moves
	NumericMoves  []NumericFlow
	Reorders      bool  // the function moves the elements of the collections it is given (model.Propagator.Reorders)
	SharedFields  []int // results that are the same memory, by position (model.Propagator.SharedFields)
	Callbacks     []Callback
	Calls         []Call
}

// Moves are the flows of a function. None says that there are none (the function is pure): it cannot come with flows.
type Moves struct {
	Line  int
	None  bool
	Flows []Flow
}

// SourceUse is one item of `value_from`.
type SourceUse struct {
	Label string
	// AlreadyChecked are the checks that the value has from the start.
	AlreadyChecked []CheckedUse
	At             *Position // nil for a type row and a field row
	As             string    // of a type row: parameter or subtype_parameter; of a marker row and, where given, of a function row: parameter
	Store          *Store
	// Of parameter only: the other string parameters of a function that takes the row's type give values too;
	// SiblingsFunc is a pattern for the functions where they do ("" is every function).
	Siblings     bool
	SiblingsFunc string
	// Of subtype_parameter only: the row's type is the base type, and the values are the other parameters of
	// the methods of its subtypes that take a WithParamType.
	WithParamType  string
	ExcludeMethods []string // globs of method names that are left out
	// EmptyWhenReceived, of parameter only and of a type row: the fields that a value of the type usually does not
	// carry as it is handed to the code (model.Source.EmptyWhenReceived).
	EmptyWhenReceived []string
	MarkerCall        string // of subtype_parameter and a marker row: a function whose call says that there should be such methods
	line              int    // where the item is written
	atRecv            bool   // of a function row and an extend: `at` is written as the receiver
}

// CheckedUse is one item of `already_checked`: a check that the value of a source has from the start, and who sees to
// it.
type CheckedUse struct {
	Label        string
	GuaranteedBy string
	line         int // where the item is written
}

// CheckUse is one item of `adds_check` or `removes_check`.
type CheckUse struct {
	Label            string
	At               Position
	Caveat           *Caveat
	OnlyOnValuesFrom []string
}

// Caveat is where a check is not enough. Confirm, what to look at to know that it is enough, may be left out.
type Caveat struct {
	WhenUsedAs    []string
	Says, Confirm string
}

// Use is one item of `used_as`.
type Use struct {
	Label    string
	At       Position
	OnlyWhen []Condition
	NotWhen  []Condition
	Store    *Store
	// OnReturn is `on: return`, of a field row: At is a place of the parameters of the function that is assigned to the
	// field, read when it returns (field_use.go).
	OnReturn bool
}

// Callback is one item of `callbacks`: the function at FunctionAt is called with the values of ValueFrom.
type Callback struct {
	FunctionAt Position
	ValueFrom  []SourceUse
}

// Store is which place of a datastore a value is written to or read from.
type Store struct {
	Name string
	// exactly one of the four
	Fixed            string
	TypeOfValue      string
	FromNames        string
	ConstantArgument *Position
	Prefix           bool // of ConstantArgument
}

// Condition is one item of `only_when` or `not_when`; which fields it has depends on Fact.
type Condition struct {
	Fact          string
	Of, On        *Position
	Types, Values []string
	Via, Set, Key string
	Seal          string
	IgnoreCase    bool
	MediaType     bool
}

// Provenance is where a row or a rule comes from.
type Provenance struct {
	Rationale string
	Decision  string
}

var languages = []string{"go", "dart", "rust"}

func (r *reader) model(o *object) *Model {
	m := &Model{File: r.file, Bundled: r.bundled, Labels: map[Role][]Label{}}
	m.Name, _ = o.needText("model", kindFree)
	m.NameLine = o.keyLine("model")
	m.Language = r.oneOf(o.need("language"), "language", kindWord, languages...)
	r.language = m.Language
	if v := o.get("library"); v != nil {
		m.LibraryLine = o.keyLine("library")
		if lib, ok := r.object(v, "library"); ok {
			m.Modules = r.modules(lib)
			lib.done()
		}
	}
	if v := r.sideKey(o, "checked", true); v != nil {
		for _, n := range r.list(v, "checked", true) {
			m.Checked = append(m.Checked, r.checked(n))
		}
	}
	if v := r.sideKey(o, "record_only", true); v != nil {
		r.object(v, "record_only") // kept for people; the analysis does not read what is in it
	}
	if v := r.sideKey(o, "read_impls", true); v != nil {
		m.ReadImpls = r.readImpls(v, m.Language)
	}
	if v := r.sideKey(o, "labels", false); v != nil {
		r.labels(v, m)
	}
	if v := o.get("bodies"); v != nil {
		m.Bodies = r.bodies(v, m)
	}
	if v := r.sideKey(o, "facts", true); v != nil {
		m.Facts = r.facts(v)
	}
	if v := o.need("entries"); v != nil {
		reads := map[string]bool{} // the functions that an entry has said `reads_config` of
		for _, n := range r.list(v, "entries", false) {
			e, read := r.entry(n, m.Language)
			if e != nil {
				m.Entries = append(m.Entries, e)
			}
			switch {
			case read == nil:
			case reads[read.Function]:
				r.errorf(CodeDuplicateRow, n, "keep one of the two", "two entries say `reads_config` of %q", read.Function)
			default:
				reads[read.Function] = true
				m.Facts = append(m.Facts, read)
			}
		}
	}
	o.done()
	r.checkDefaultHasLibrary(o, m)
	r.checkBundledBodies(m)
	return m
}

// readImpls is the value of `read_impls`, which only says something when it is true and the file is of Rust.
func (r *reader) readImpls(n *yaml.Node, language string) bool {
	switch {
	case !isTrue(n):
		r.errorf(CodeValue, n, "write `read_impls: true`, or take the key out", "`read_impls` only takes true")
	case language != "" && language != "rust": // "" has its own error
		r.errorf(CodeValue, n, "take it out", "`read_impls` is only for Rust")
	default:
		return true
	}
	return false
}

// modules reads the names of `library`: `module` is the short form of `modules` with one item. The standard library is
// only written the short way: it is always loaded, so it does not go with others.
func (r *reader) modules(lib *object) []string {
	one, many := lib.get("module"), lib.get("modules")
	// a Dart library is written by its name alone: WholeModule makes the package of it
	prefixed := func(n *yaml.Node, s string) bool {
		name, ok := strings.CutPrefix(s, "package:")
		if ok = ok && r.language == "dart"; ok {
			r.errorf(CodeValue, n, fmt.Sprintf("write %q", name), "%q is not the name of a library", s)
		}
		return ok
	}
	switch {
	case one != nil && many != nil:
		r.errorf(CodeKeyConflict, many, "keep `modules` and put the name of `module` in it", "library has both `module` and `modules`")
	case one != nil:
		if s, ok := r.str(one, "module", kindPackage); ok && !prefixed(one, s) {
			return []string{s}
		}
	case many != nil:
		var out []string
		for _, n := range r.list(many, "modules", true) {
			switch s, ok := r.str(n, "modules", kindPackage); {
			case !ok, prefixed(n, s):
			case s == "std":
				r.errorf(CodeValue, n, "write `module: std` alone", "`std` cannot be an item of `modules`")
			case slices.Contains(out, s):
				r.errorf(CodeValue, n, "write each name once", "%q is in `modules` twice", s)
			default:
				out = append(out, s)
			}
		}
		return out
	default:
		r.errorf(CodeMissingField, lib.node, "add `module:` or `modules:`", "library has no \"module\"")
	}
	return nil
}

func (r *reader) checked(n *yaml.Node) Checked {
	o, ok := r.object(n, "an item of checked")
	if !ok {
		return Checked{}
	}
	c := Checked{Line: n.Line}
	c.Package, _ = o.needText("package", kindFree)
	versions, vn := o.needText("versions", kindFree)
	with, wn := o.needText("checked_with", kindFree)
	c.How = r.oneOf(o.need("how"), "how", kindWord, "compared_with_bodies", "snippets")
	on, on2 := o.needText("on", kindFree)
	o.done()
	c.Versions, c.CheckedWith, c.On = versions, with, on
	if on2 != nil {
		// the day is judged as the one of a model.VerifiedVersion is, in a record that is right but for it
		day := model.VerifiedVersion{Package: "p", Versions: "1.0.0", Checked: on}
		if err := day.Validate(time.Now()); err != nil {
			r.errorf(CodeValue, on2, "write the day of the comparison as YYYY-MM-DD", "on: %s", strings.TrimPrefix(err.Error(), "checked: "))
		}
	}
	if vn != nil {
		// the range and the version are read as the ones of a model.VerifiedVersion are
		probe := model.VerifiedVersion{Package: "p", Versions: versions, Checked: "2000-01-01"}
		if err := probe.Validate(time.Now()); err != nil {
			r.errorf(CodeVersionRange, vn, "write a range such as `>=1.2.0 <2.0.0`, `^1.2` or `1.2.3`", "%s", err)
		} else if probe.CheckedWith = with; wn != nil {
			if err := probe.Validate(time.Now()); err != nil {
				r.errorf(CodeVersionRange, wn, "write one version inside the range", "%s", err)
			}
		}
	}
	return c
}

func (r *reader) labels(n *yaml.Node, m *Model) {
	o, ok := r.object(n, "labels")
	if !ok {
		return
	}
	for _, role := range []Role{RoleSource, RoleCheck, RoleUse} {
		for _, item := range r.list(o.get(role.String()), role.String(), true) {
			l, ok := r.object(item, "a label")
			if !ok {
				continue
			}
			name, nn := l.needText("name", kindLabel)
			means, _ := l.needText("means", kindFree)
			l.done()
			if nn == nil {
				continue
			}
			if !userLabelName(name) {
				r.errorf(CodeLabelName, nn, "write organization/area.thing, such as acme/check.sql_validated", "%q cannot name a label of yours", name)
				continue
			}
			m.Labels[role] = append(m.Labels[role], Label{Name: name, Means: means})
			r.refs = append(r.refs, labelRef{file: r.file, line: nn.Line, name: name, role: role, declares: true})
		}
	}
	o.done()
}

func (r *reader) bodies(n *yaml.Node, m *Model) Bodies {
	o, ok := r.object(n, "bodies")
	if !ok {
		return Bodies{}
	}
	b := Bodies{Line: n.Line}
	b.Default = r.oneOf(o.get("default"), "default", kindWord, "read", "replaced_by_rows")
	b.Reason = o.text("reason", kindFree)
	b.ReasonLine = o.keyLine("reason")
	b.Packages = r.bodiesPackages(o.get("packages"), b.Default, m)
	targets := func(key string) []Target {
		var out []Target
		for _, item := range r.list(o.get(key), key, false) {
			t, ok := r.object(item, "an item of "+key)
			if !ok {
				continue
			}
			x := Target{Line: item.Line, Function: t.text("function", kindSymbol), Type: t.text("type", kindType)}
			t.done()
			if (x.Function == "") == (x.Type == "") {
				r.errorf(CodeMissingField, item, "write `{function: ...}` or `{type: ...}`", "an item of %s names a function or a type, one of the two", key)
				continue
			}
			out = append(out, x)
		}
		return out
	}
	b.ReadAnyway = targets("read_anyway")
	b.ReplacedByRows = targets("replaced_by_rows")
	o.done()
	return b
}

// checkDefaultHasLibrary: `bodies.default` is said of the modules of `library`, so without that key it would say
// nothing. A `library` that is there and wrong has its own error.
func (r *reader) checkDefaultHasLibrary(o *object, m *Model) {
	if m.Bodies.Default == "" || o.vals["library"] != nil {
		return
	}
	r.errs = append(r.errs, &Error{Code: CodeMissingField, File: r.file, Line: m.Bodies.Line,
		What: "`bodies.default` is about the modules of `library`, and the file has no \"library\"",
		Fix:  "add `library: {module: ...}`, or take `default` out"})
}

// checkBundledBodies: a bundled file that keeps a body from being read has to have compared its rows with the bodies.
func (r *reader) checkBundledBodies(m *Model) {
	if !r.bundled || !m.Bodies.replaces() {
		return
	}
	if !slices.ContainsFunc(m.Checked, func(c Checked) bool { return c.How == "compared_with_bodies" }) {
		r.errs = append(r.errs, &Error{Code: CodeBundledReplaceUnchecked, File: r.file, Line: m.Bodies.Line,
			What: "the file keeps function bodies from being read and no item of checked says that its rows were compared with them",
			Fix:  "compare the rows with the bodies and add `checked` with `how: compared_with_bodies`, or read the bodies"})
	}
}

// entryKinds are the keys that say what an item of `entries` is, and what each names.
var entryKinds = []struct {
	key   string
	names valueKind
}{
	{"function", kindSymbol}, {"type", kindType}, {"field", kindField}, {"marker", kindMethodGlob},
	{"extend", kindTarget}, {"cancel", kindTarget},
}

func entryKind(key string) valueKind {
	return entryKinds[slices.IndexFunc(entryKinds, func(k struct {
		key   string
		names valueKind
	}) bool {
		return k.key == key
	})].names
}

// entry reads one item of `entries`. `reads_config` of a function is not part of its row, and so does not replace the
// bundled row of the function: it is returned apart, as the fact that `facts` of a bundled file makes. The Entry is nil
// for an item that says nothing else.
func (r *reader) entry(n *yaml.Node, language string) (Entry, *ConfigReadFact) {
	o, ok := r.object(n, "an entry")
	if !ok {
		return nil, nil
	}
	var kinds []string
	for _, k := range entryKinds {
		if _, ok := o.vals[k.key]; ok {
			kinds = append(kinds, k.key)
		}
	}
	if _, ok := o.vals["function_pattern"]; ok {
		r.errorf(CodePositionUnimplemented, n, "write one row for each function, with `function:`", "functions named by a pattern (`function_pattern`) are not implemented yet")
		return nil, nil
	}
	if len(kinds) != 1 {
		r.errorf(CodeMissingField, n, "give each entry one of function, type, field, marker, extend or cancel", "an entry has %d of function, type, field, marker, extend and cancel", len(kinds))
		return nil, nil
	}
	if r.userOnly(o, kinds[0]) {
		return nil, nil
	}
	name, nn := o.needText(kinds[0], entryKind(kinds[0]))
	if nn == nil {
		return nil, nil
	}
	prov := r.provenance(o)
	var out Entry
	var read *ConfigReadFact
	switch kinds[0] {
	case "function":
		row := &FunctionRow{Line: n.Line, Function: name, Provenance: prov}
		if v := o.get("signature"); v != nil {
			if s, ok := r.str(v, "signature", kindSignature); ok {
				row.Signature = s
				r.signature(v, s, language)
			}
		}
		if v := o.get("match"); v != nil {
			row.Implementations = r.match(v, name, nn, language)
		}
		row.Effects = r.effects(o, sourceOfFunction)
		if o.get("reads_config") != nil {
			if read = r.readsConfig(o, name, nn); read != nil {
				read.Signature = row.Signature
				if !saysSomething(o) {
					read.Alone = n.Line
				}
			}
			if !saysSomething(o) {
				break // no row
			}
		} else if !saysSomething(o) {
			r.errorf(CodeMissingField, n, "add value_from, adds_check, removes_check, used_as, moves, numeric_moves, reorders, shared_fields, callbacks or calls (`moves: none` for a function that moves nothing)", "the row of %q says nothing about it", name)
		}
		out = row
	case "type":
		row := &TypeRow{Line: n.Line, Type: name, Provenance: prov}
		if v := o.need("value_from"); v != nil {
			row.ValueFrom = r.sourcesOnly(v, sourceOfType, "write `cancel: "+name+"` to take the row out")
		}
		out = row
	case "field":
		row := &FieldRow{Line: n.Line, Field: name, Provenance: prov}
		uses := o.get("used_as")
		if uses != nil {
			row.UsedAs = r.fieldUses(uses, nn, name, language)
		}
		var from *yaml.Node
		if uses == nil {
			from = o.need("value_from")
		} else {
			from = o.get("value_from")
		}
		if from != nil {
			row.ValueFrom, row.ValueFromNone = r.valueFrom(from, sourceOfField)
		}
		out = row
	case "marker":
		if !HasMarkers(language) {
			// The expansion finds nothing by a marker in the other languages, and says nothing of it.
			fix := "write each function in a row of its own, with `function:`"
			if hasSubtypes(language) {
				fix = "write `type:` with `as: subtype_parameter`"
			}
			r.errorf(CodeValue, nn, fix, "`marker` is only for Go")
		}
		row := &MarkerRow{Line: n.Line, Marker: name, Provenance: prov}
		if v := o.need("value_from"); v != nil {
			row.ValueFrom = r.sourcesOnly(v, sourceOfMarker, "write `cancel: "+name+"` to take the row out")
		}
		out = row
	case "extend":
		row := &ExtendRow{Line: n.Line, Target: name, Provenance: prov}
		if v := o.need("add"); v != nil {
			if a, ok := r.object(v, "add"); ok {
				reads := a.get("reads_config") != nil
				a.refuse("reads_config", "write it in an entry of its own: `function:` with `reads_config: true`", "`add` does not take `reads_config`")
				row.Add = r.effects(a, sourceOfExtend)
				a.done()
				if !reads && !saysSomething(a) {
					r.errorf(CodeEmptyList, v, "write what to add", "`add` adds nothing")
				}
			}
		}
		out = row
	case "cancel":
		out = &CancelRow{Line: n.Line, Target: name, Provenance: prov}
	}
	o.done()
	return out, read
}

// readsConfig reads `reads_config` of a function entry. A bundled file says it in `facts`.
func (r *reader) readsConfig(o *object, function string, nn *yaml.Node) *ConfigReadFact {
	if r.bundled {
		r.errorf(CodeUserOnly, o.get("reads_config"), "write it in `facts`", "`reads_config` of an entry is only for a user's files")
		return nil
	}
	r.holds(o, "reads_config")
	if v := o.get("match"); v != nil {
		r.errorf(CodeKeyConflict, v, "take `match` out, or write `reads_config` in an entry of its own, which is about this function alone",
			"`reads_config` is not said of the implementations: it cannot go with `match`")
	}
	r.checkMajorWildcard(nn, function, "function")
	return &ConfigReadFact{Line: o.keyLine("reads_config"), Function: function}
}

// match reads the `match` of a function row. It is for user's files: the layering does not carry it from one bundled
// file to the others that have the row, nor say that a user's row has taken it away. The analysis looks for implementations only in Go, by the method of an
// interface as written, and elsewhere the key would do nothing without a word.
func (r *reader) match(v *yaml.Node, name string, nn *yaml.Node, language string) bool {
	s, ok := r.str(v, "match", kindWord)
	if !ok {
		return false
	}
	_, _, method := model.SplitInterfaceMethod(name)
	switch {
	case r.bundled:
		r.errorf(CodeValue, v, "take `match` out", "a bundled file has no `match`")
	case s != model.MatchImplementations:
		r.errorf(CodeValue, v, "write `match: "+model.MatchImplementations+"`, or take `match` out", "match %q is not known", s)
	case language != "go":
		r.errorf(CodeValue, v, "name each implementation in a row of its own", "`match` is only for Go")
	case !method:
		r.errorf(CodeValue, nn, "write the method of an interface, such as `(pkg.Interface).Method`, or take `match` out", "%q is not the method of an interface", name)
	case model.HasMajorWildcard(name):
		r.errorf(CodeValue, nn, "write the symbol with the major of the module", "`match: %s` does not take /v* in %q", s, name)
	default:
		return true
	}
	return false
}

func saysSomething(o *object) bool {
	for _, k := range []string{"value_from", "adds_check", "removes_check", "used_as", "moves", "numeric_moves", "callbacks", "calls"} {
		if _, ok := o.vals[k]; ok {
			return true
		}
	}
	if _, ok := o.vals["shared_fields"]; ok {
		return true
	}
	v, ok := o.vals["reorders"]
	return ok && !strings.EqualFold(v.Value, "false") // false is what a row without the key says
}

func (r *reader) provenance(o *object) Provenance {
	// Who wrote a row or a rule cannot be checked, so no key says it: the file that holds it does (lowering.origin).
	for _, k := range []string{"origin", "decided_at", "model_version"} {
		fix := "take it out"
		if r.bundled && r.language != "" { // only a bundled model file has `checked`
			fix += "; if you checked it, say how in `checked`"
		}
		o.refuse(k, fix, "`%s` is not a key of this format", k)
	}
	p := Provenance{Rationale: o.text("rationale", kindFree)}
	if v := r.sideKey(o, "decision", true); v != nil {
		p.Decision, _ = r.str(v, "decision", kindFree)
	}
	return p
}

func (r *reader) effects(o *object, form sourceForm) Effects {
	var e Effects
	if v := o.get("value_from"); v != nil {
		e.ValueFrom, e.ValueFromNone = r.valueFrom(v, form)
	}
	e.AddsCheck = r.checkUses(o.get("adds_check"), "adds_check")
	e.RemovesCheck = r.checkUses(o.get("removes_check"), "removes_check")
	if v := o.get("used_as"); v != nil {
		for _, n := range r.list(v, "used_as", true) {
			if u, ok := r.use(n); ok {
				e.UsedAs = append(e.UsedAs, u)
			}
		}
	}
	if v := o.get("moves"); v != nil {
		e.Moves = r.moves(v)
	}
	if v := o.get("numeric_moves"); v != nil {
		e.NumericMoves = r.numericMoves(v)
	}
	e.Reorders = o.flag("reorders")
	if v := o.get("shared_fields"); v != nil {
		e.SharedFields = r.sharedFields(v)
	}
	if v := o.get("callbacks"); v != nil {
		for _, n := range r.list(v, "callbacks", true) {
			c, ok := r.object(n, "a callback")
			if !ok {
				continue
			}
			var cb Callback
			if p := r.position(c.need("function_at"), "function_at", slotFunctionAt); p != nil {
				cb.FunctionAt = *p
			}
			if v := c.need("value_from"); v != nil {
				cb.ValueFrom = r.callbackSources(v)
			}
			c.done()
			e.Callbacks = append(e.Callbacks, cb)
		}
	}
	if v := o.get("calls"); v != nil {
		e.Calls = r.calls(v, e.Moves.Flows)
	}
	return e
}

// position reads a position for a slot; nil when n is nil or wrong.
func (r *reader) position(n *yaml.Node, what string, at slot) *Position {
	if n == nil {
		return nil
	}
	s, ok := r.str(n, what, kindPosition)
	if !ok {
		return nil
	}
	written := s
	// a value that a callback receives is at a position of the callback, which has no self
	if r.language == "rust" && at != slotCallbackArg {
		written = ReceiverAsArg0(s)
	}
	p, code, why := parsePosition(written, at)
	if code != "" {
		fix := "see the positions that this key takes"
		if code == CodePositionUnimplemented {
			fix = "name the whole position (argN, recv, result) or leave the row out"
		}
		r.errorf(code, n, fix, "%s %q: %s", what, s, why)
		return nil
	}
	if p.Base == BaseThrow && r.language == "rust" {
		r.errorf(CodePosition, n, "take the flow out", "%s %q: Rust has no exception that a flow can write", what, s)
		return nil
	}
	// the other sections read a variadic argument in every language, as they always did
	if at == slotTypeOf && p.Base == BaseVarargs && r.language != "go" {
		r.errorf(CodePosition, n, "name an argument (argN)", "%s %q: only Go has variadic arguments", what, s)
		return nil
	}
	return &p
}

// sourceForm is what an item of value_from says of where the value is.
type sourceForm int

const (
	sourceOfFunction sourceForm = iota // `at`, and `as` for a parameter
	sourceOfType                       // `as`
	sourceOfField                      // nothing: the value is what is read
	sourceOfMarker                     // `as: parameter`, and `marker_call`
	// `add` of `extend`: `at` where the target is a function or a type, none where it is a field and `as` where it is a
	// marker, which only the files together say (checker.extendsSources).
	sourceOfExtend
)

// valueFrom reads `value_from` where `none` can be written instead of the list: the items, or the line of `none`.
func (r *reader) valueFrom(v *yaml.Node, form sourceForm) ([]SourceUse, int) {
	if isNone(v) {
		return nil, v.Line
	}
	if v.ShortTag() == "!!null" || v.Kind == yaml.SequenceNode && len(v.Content) == 0 {
		code := CodeValue
		if v.Kind == yaml.SequenceNode {
			code = CodeEmptyList
		}
		r.errorf(code, v, "write `value_from: none` for a place that is not a source, or a list of sources", "%q is empty", "value_from")
		return nil, 0
	}
	return r.sourceUses(v, form), 0
}

// parameterKeys is what is wrong with `at` against `as` in an item of a function's value_from, code "" where nothing is:
// `as: parameter` is about an argument or the receiver that the function receives, and only such an item names the
// receiver.
func parameterKeys(u SourceUse) (code Code, fix, what string) {
	switch {
	case u.At == nil:
	case u.As == "parameter" && (u.At.Base == BaseResult || u.At.Base == BaseResults):
		return CodeKeyConflict, "take `as` out, or write `at: argN` or `at: recv`", "`as: parameter` is not about a result"
	case u.As == "" && u.atRecv:
		return CodeMissingField, "add `as: parameter`", "an item of value_from at `recv` has no `as`"
	}
	return "", "", ""
}

// HasMarkers reports whether a model file of the language can have a `marker` row.
func HasMarkers(language string) bool { return language == "go" }

// writtenAtRecv reports whether `at` is written as the receiver: in a model file of Rust it is read as arg0.
func writtenAtRecv(at *yaml.Node) bool { return at != nil && ReceiverAsArg0(at.Value) != at.Value }

// sourcesOnly reads `value_from` of a row that cannot say `none`; fix is what to write instead.
func (r *reader) sourcesOnly(v *yaml.Node, form sourceForm, fix string) []SourceUse {
	if isNone(v) {
		r.errorf(CodeValue, v, fix, "`value_from: none` cannot be written here")
		return nil
	}
	return r.sourceUses(v, form)
}

func isNone(n *yaml.Node) bool { return n.Kind == yaml.ScalarNode && n.Value == "none" }

// sourceItems is the items of a list of `value_from`, without a `none` among them, which is an error.
func (r *reader) sourceItems(v *yaml.Node) []*yaml.Node {
	var out []*yaml.Node
	for _, n := range r.list(v, "value_from", true) {
		if isNone(n) {
			r.errorf(CodeValueFromConflict, n, "take `none` out of the list", "`none` is in a list of sources")
			continue
		}
		out = append(out, n)
	}
	return out
}

func (r *reader) sourceUses(v *yaml.Node, form sourceForm) []SourceUse {
	var out []SourceUse
	for _, n := range r.sourceItems(v) {
		o, ok := r.object(n, "an item of value_from")
		if !ok {
			continue
		}
		u := SourceUse{line: n.Line}
		u.Label = r.labelAt(o, RoleSource, false)
		switch form {
		case sourceOfFunction:
			at := o.need("at")
			u.At = r.position(at, "at", slotSourceAt)
			if v := o.get("as"); v != nil {
				u.As = r.oneOf(v, "as", kindSourceAs, "parameter")
			}
			u.atRecv = writtenAtRecv(at)
			if code, fix, what := parameterKeys(u); code != "" {
				r.errorf(code, n, fix, "%s", what)
			}
		case sourceOfType:
			u.As = r.oneOf(o.need("as"), "as", kindSourceAs, "parameter", "subtype_parameter")
			r.subtypeKeys(o, &u)
			r.siblingKeys(o, &u)
			r.emptyWhenReceived(o, &u)
		case sourceOfMarker:
			u.As = r.oneOf(o.need("as"), "as", kindSourceAs, "parameter")
			u.MarkerCall = r.markerCall(o)
		case sourceOfExtend:
			u.As = o.text("as", kindSourceAs)
			u.MarkerCall = r.markerCall(o)
			if v := o.get("at"); v != nil {
				// a wrong `at` has its error and counts as written
				if u.At = r.position(v, "at", slotSourceAt); u.At == nil {
					u.At = &Position{}
				}
				u.atRecv = writtenAtRecv(v)
			}
		}
		u.Store = r.store(o, u.Label, storedRead)
		u.AlreadyChecked = r.alreadyChecked(o)
		o.done()
		out = append(out, u)
	}
	return out
}

// siblingKeys reads `siblings`, which goes with `as: parameter`, and `siblings_func`, which goes with `siblings: true`.
func (r *reader) siblingKeys(o *object, u *SourceUse) {
	u.Siblings = o.flag("siblings")
	u.SiblingsFunc = o.text("siblings_func", kindPattern)
	if v := o.get("siblings"); v != nil && u.As == "subtype_parameter" {
		r.errorf(CodeKeyConflict, v, "take it out, or write `as: parameter`", "%q goes only with `as: parameter`", "siblings")
	}
	if v := o.get("siblings_func"); v != nil && !u.Siblings {
		r.errorf(CodeKeyConflict, v, "take it out, or write `siblings: true` beside `as: parameter`", "%q goes only with `siblings: true`", "siblings_func")
	}
}

// emptyWhenReceived reads `empty_when_received`, which goes with `as: parameter` in Go: names of fields separated by dots.
func (r *reader) emptyWhenReceived(o *object, u *SourceUse) {
	const key = "empty_when_received"
	v := o.get(key)
	if v == nil {
		return
	}
	switch {
	case r.language != "go":
		r.errorf(CodeKeyConflict, v, "take it out", "%q is for Go only", key)
	case u.As == "subtype_parameter":
		r.errorf(CodeKeyConflict, v, "take it out, or write `as: parameter`", "%q goes only with `as: parameter`", key)
	}
	for _, n := range r.list(v, key, true) {
		s, ok := r.str(n, key, kindFieldPath)
		if ok {
			u.EmptyWhenReceived = append(u.EmptyWhenReceived, s)
		}
	}
}

// subtypeKeys reads the keys that go with `as: subtype_parameter` and no other.
func (r *reader) subtypeKeys(o *object, u *SourceUse) {
	if u.As == "parameter" {
		for _, key := range []string{"with_param_type", "exclude_methods", "marker_call"} {
			if v := o.get(key); v != nil {
				fix := "take it out"
				if hasSubtypes(r.language) {
					fix += ", or write `as: subtype_parameter`"
				}
				r.errorf(CodeKeyConflict, v, fix, "%q goes only with `as: subtype_parameter`", key)
			}
		}
		return
	}
	// With no readable `as`, the keys are still read, so that they are not reported as unknown.
	if u.As == "subtype_parameter" {
		u.WithParamType, _ = o.needText("with_param_type", kindType)
	} else {
		u.WithParamType = o.text("with_param_type", kindType)
	}
	for _, n := range r.list(o.get("exclude_methods"), "exclude_methods", true) {
		if s, ok := r.str(n, "exclude_methods", kindMethodGlob); ok {
			u.ExcludeMethods = append(u.ExcludeMethods, s)
		}
	}
	u.MarkerCall = r.markerCall(o)
}

// markerCall reads `marker_call`, the symbol that a call in the code is compared with as it is written.
func (r *reader) markerCall(o *object) string {
	return o.text("marker_call", kindCalledSymbol)
}

func (r *reader) callbackSources(v *yaml.Node) []SourceUse {
	if isNone(v) {
		r.errorf(CodeValue, v, "take the item of `callbacks` out", "`value_from: none` cannot be written in `callbacks`")
		return nil
	}
	var out []SourceUse
	for _, n := range r.sourceItems(v) {
		o, ok := r.object(n, "an item of value_from")
		if !ok {
			continue
		}
		u := SourceUse{Label: r.labelAt(o, RoleSource, false), At: r.position(o.need("at"), "at", slotCallbackArg)}
		u.Store = r.store(o, u.Label, storedRead)
		u.AlreadyChecked = r.alreadyChecked(o)
		o.done()
		out = append(out, u)
	}
	return out
}

// labelAt reads the `label` of an item and notes that it is used in a role.
func (r *reader) labelAt(o *object, role Role, prefix bool) string {
	name, n := o.needText("label", kindLabel)
	if n != nil {
		r.ref(n, name, role, prefix)
	}
	return name
}

func (r *reader) checkUses(v *yaml.Node, key string) []CheckUse {
	var out []CheckUse
	for _, n := range r.list(v, key, true) {
		o, ok := r.object(n, "an item of "+key)
		if !ok {
			continue
		}
		u := CheckUse{Label: r.labelAt(o, RoleCheck, false)}
		if p := r.position(o.need("at"), "at", slotCheckAt); p != nil {
			u.At = *p
		}
		if v := o.get("caveat"); v != nil {
			if c, ok := r.object(v, "caveat"); ok {
				u.Caveat = &Caveat{}
				if w := c.need("when_used_as"); w != nil {
					for _, item := range r.list(w, "when_used_as", true) {
						if s, ok := r.str(item, "when_used_as", kindLabel); ok {
							r.ref(item, s, RoleUse, true)
							u.Caveat.WhenUsedAs = append(u.Caveat.WhenUsedAs, s)
						}
					}
				}
				u.Caveat.Says, _ = c.needText("says", kindFree)
				u.Caveat.Confirm = c.text("confirm", kindFree)
				c.done()
			}
		}
		for _, item := range r.list(o.get("only_on_values_from"), "only_on_values_from", true) {
			if s, ok := r.str(item, "only_on_values_from", kindLabel); ok {
				r.ref(item, s, RoleSource, true)
				u.OnlyOnValuesFrom = append(u.OnlyOnValuesFrom, s)
			}
		}
		o.done()
		out = append(out, u)
	}
	return out
}

func (r *reader) use(n *yaml.Node) (Use, bool) {
	o, ok := r.object(n, "an item of used_as")
	if !ok {
		return Use{}, false
	}
	u := Use{Label: r.labelAt(o, RoleUse, false)}
	if p := r.position(o.need("at"), "at", slotUseAt); p != nil {
		u.At = *p
	}
	for _, c := range r.list(o.get("only_when"), "only_when", true) {
		u.OnlyWhen = append(u.OnlyWhen, r.condition(c))
	}
	for _, c := range r.list(o.get("not_when"), "not_when", true) {
		u.NotWhen = append(u.NotWhen, r.condition(c))
	}
	u.Store = r.store(o, u.Label, "store.write")
	o.done()
	return u, true
}

// store reads the `store` that only the labels of a datastore may have. store.write needs it; store.read without it is a
// read from a store that is not said (lower_store.go).
func (r *reader) store(o *object, label, storeLabel string) *Store {
	if label != storeLabel {
		return nil // a `store` here is an unknown key
	}
	v := o.get("store")
	if storeLabel != storedRead {
		v = o.need("store")
	}
	if v == nil {
		return nil
	}
	s, ok := r.object(v, "store")
	if !ok {
		return nil
	}
	st := &Store{}
	st.Name, _ = s.needText("name", kindFree)
	kv := s.need("key")
	s.done()
	if kv == nil {
		return st
	}
	k, ok := r.object(kv, "key")
	if !ok {
		return st
	}
	st.Fixed = k.text("fixed", kindFree)
	st.TypeOfValue = k.text("type_of_value", kindFree)
	st.FromNames = k.text("from_names", kindFree)
	if a := k.get("constant_argument"); a != nil {
		st.ConstantArgument = r.position(a, "constant_argument", slotConditionOn)
		st.Prefix = k.flag("prefix")
	}
	k.done()
	said := 0
	for _, key := range []string{"fixed", "type_of_value", "from_names", "constant_argument"} {
		if _, ok := k.vals[key]; ok {
			said++
		}
	}
	if said != 1 {
		r.errorf(CodeMissingField, kv, "write one of fixed, type_of_value, from_names or constant_argument", "key says %d ways to take the key", said)
	}
	return st
}

// conditionFields are the fields of each fact: those it needs, then those it may have.
var conditionFields = map[string]struct{ need, may []string }{
	"argument_type_is":      {need: []string{"of", "types"}},
	"earlier_header_is":     {need: []string{"on", "via", "set", "key", "values"}, may: []string{"seal", "ignore_case", "media_type"}},
	"argument_constant_is":  {need: []string{"of", "values"}, may: []string{"media_type"}},
	"argument_map_entry_is": {need: []string{"of", "key", "values"}, may: []string{"ignore_case", "media_type"}},
}

func (r *reader) condition(n *yaml.Node) Condition {
	o, ok := r.object(n, "a condition")
	if !ok {
		return Condition{}
	}
	fact, fn := o.needText("fact", kindWord)
	c := Condition{Fact: fact}
	fields, known := conditionFields[fact]
	if !known {
		if fn != nil {
			r.errorf(CodeUnknownCondition, fn, "write one of argument_type_is, earlier_header_is, argument_constant_is, argument_map_entry_is", "there is no fact %q", fact)
		}
		return c
	}
	all := append(append([]string{}, fields.need...), fields.may...)
	for _, k := range o.keys {
		if k.Value != "fact" && !slices.Contains(all, k.Value) {
			r.errorf(CodeConditionField, k, fact+" takes "+strings.Join(all, ", "), "%s has no field %q", fact, k.Value)
		}
	}
	for _, f := range all {
		v := o.vals[f]
		if v == nil {
			if slices.Contains(fields.need, f) {
				r.errorf(CodeConditionField, n, "add `"+f+":`", "%s needs %q", fact, f)
			}
			continue
		}
		switch f {
		case "of":
			at := slotConditionOn
			if fact == "argument_type_is" {
				at = slotTypeOf
			}
			c.Of = r.position(v, f, at)
		case "on":
			c.On = r.position(v, f, slotConditionOn)
		case "types", "values":
			if v.Kind == yaml.SequenceNode && len(v.Content) == 0 {
				r.errorf(CodeConditionField, v, "write at least one", "%q of %s is empty", f, fact)
				continue
			}
			if f == "types" {
				c.Types = r.strings(v, f, kindConditionType)
			} else {
				c.Values = r.strings(v, f, kindConditionValue)
			}
		case "via":
			c.Via, _ = r.str(v, f, kindConditionText)
		case "set":
			c.Set, _ = r.str(v, f, kindConditionText)
		case "key":
			c.Key, _ = r.str(v, f, kindConditionText)
		case "seal":
			c.Seal, _ = r.str(v, f, kindConditionText)
		case "ignore_case":
			c.IgnoreCase = o.flag(f)
		case "media_type":
			c.MediaType = o.flag(f)
		}
	}
	for _, v := range c.Values {
		if c.MediaType && v != strings.ToLower(v) {
			r.errorf(CodeValue, n, "write a media type in lower case", "%q cannot be a value of %s", v, fact)
		}
	}
	return c
}

// signature checks that a signature reads as a type. A Go one is parsed; the others only need their brackets to pair.
func (r *reader) signature(n *yaml.Node, s, language string) {
	ok := true
	if language == "go" {
		_, err := sigcheck.Parse(s)
		ok = err == nil
	} else {
		ok = balanced(s)
	}
	if !ok {
		r.errorf(CodeSignatureSyntax, n, SignatureFix(language), "signature %q does not read as a type", s)
	}
}

// SignatureFix says how to write the signature of an entry of the language.
func SignatureFix(language string) string {
	example := "func(string) (int, error)"
	switch language {
	case "dart":
		example = "String Function(int)"
	case "rust":
		example = "fn(&str) -> usize"
	}
	return "write it as a function type, such as `" + example + "`"
}

func balanced(s string) bool {
	var open []rune
	pair := map[rune]rune{')': '(', ']': '[', '}': '{', '>': '<'}
	for i, c := range s {
		switch c {
		case '(', '[', '{', '<':
			open = append(open, c)
		case ')', ']', '}', '>':
			if c == '>' && i > 0 && (s[i-1] == '-' || s[i-1] == '=') {
				continue // an arrow
			}
			if len(open) == 0 || open[len(open)-1] != pair[c] {
				return false
			}
			open = open[:len(open)-1]
		}
	}
	return len(open) == 0 && strings.Contains(s, "(")
}
