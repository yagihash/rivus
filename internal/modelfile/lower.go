package modelfile

import (
	"cmp"
	"fmt"
	"maps"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"unicode"

	"github.com/yagihash/rivus/internal/model"
)

// RuleSet is one layered file as the rule set that the analysis reads: model.Merge and what follows it take
// it as they take a rule file. Of a rule file it has only the sinks of the functions that rules name and no row is about
// (namedSinks). Of a model file it has what the file's own rows in use say, with what the extend rows of any file add to
// them (shareOf), so the files that are chosen can be turned one at a time.
//
// Where values come from, how they move, what checks them, which bodies are read, what the file was compared with, its
// facts (lower_facts.go) and the uses that a rule of the layered files is about (lower_sinks.go; UnruledUses has the
// others) are carried over. Left out: record_only and how the file was compared, which the analysis does not
// read, and signature, which the layering holds against the program (Options.Mismatched). Any other key or value that the rule set cannot say is an error with a line of a file.
//
// With `read_impls` the set marks the functions whose row in the file says how values pass (saysMoves), whether
// that row is the one in use or not: the mark holds where a user's row replaces it, follows a `cancel` or extends it.
func (l *Layered) RuleSet(file FileID) (*model.RuleSet, error) {
	m, rf := l.models[file], l.ruleFiles[file]
	if m == nil && rf == nil {
		return nil, fmt.Errorf("modelfile: %s is not a loaded file", printable(file.Name))
	}
	lw := &lowering{l: l, m: m}
	lw.refuseRules()
	var bundled bool
	if rf != nil {
		lw.rs.Name, bundled = cmp.Or(rf.Name, file.Name), rf.Bundled
		lw.namedSinks(file)
	} else {
		lw.rs.Name, bundled = m.Name, m.Bundled
		lw.rs.SelfFirst = m.Language == "rust"
		for _, row := range l.Rows {
			if row.Language != m.Language {
				continue
			}
			if s, ok := shareOf(row, file); ok {
				if s.shared {
					lw.judge(row)
				}
				from := lw.count()
				lw.row(s)
				// a share starts with the parts of its file: the line of the first one is where the file has the row
				lw.judgeNames(from, row.Kind, row.Name, s.Row.Parts[0].Ref)
			}
		}
		if m.ReadImpls {
			for _, e := range m.Entries {
				if f, ok := e.(*FunctionRow); ok && saysMoves(f.Effects) {
					lw.rs.ReadImplsOf = append(lw.rs.ReadImplsOf, f.Function)
				}
			}
		}
		lw.fileFacts()
		lw.bodies()
		lw.record()
	}
	if len(lw.errs) > 0 {
		slices.SortStableFunc(lw.errs, func(a, b *Error) int { return cmp.Or(cmp.Compare(a.File, b.File), cmp.Compare(a.Line, b.Line)) })
		return nil, lw.errs
	}
	origin := file.Name
	if bundled {
		origin = "builtin:" + file.Name
	}
	rs, err := model.Build(lw.rs, origin, bundled)
	if err != nil {
		return nil, lw.placed(file, err)
	}
	return rs, nil
}

type lowering struct {
	l    *Layered
	m    *Model
	rs   model.RuleSet
	errs Errors

	pairs map[ruledBy]accepted // the sources of the pairs that a use has asked for
	refs  map[named]Ref        // where the file has the names that model.Build may refuse
}

// no records a key that the rule set cannot say, once.
func (lw *lowering) no(at Ref, key, why string) {
	lw.refuse(Error{CodeNoCurrentForm, at.File.Name, at.Line, key + ": " + why, "take it out: the analysis cannot express it yet"})
}

// refuse records an error once.
func (lw *lowering) refuse(e Error) {
	if !slices.ContainsFunc(lw.errs, func(have *Error) bool { return *have == e }) {
		lw.errs = append(lw.errs, &e)
	}
}

// onlyKnown refuses the keys of v that are set and not among the fields that the lowering reads, so that a key that is
// added to the files is not left out in silence.
func (lw *lowering) onlyKnown(at Ref, v any, known ...string) {
	rv := reflect.ValueOf(v)
	for i := range rv.NumField() {
		if name := rv.Type().Field(i).Name; !rv.Field(i).IsZero() && !slices.Contains(known, name) {
			lw.no(at, keyName(name), "is not turned into rules")
		}
	}
}

// keyName is the key of a file for a field name: AddsCheck is adds_check.
func keyName(field string) string {
	var b strings.Builder
	for i, r := range field {
		if unicode.IsUpper(r) && i > 0 {
			b.WriteByte('_')
		}
		b.WriteRune(unicode.ToLower(r))
	}
	return b.String()
}

// origin is where the rules that a part of a row or of a rule says come from: the file that holds the part says it.
func (lw *lowering) origin(p RowPart) model.Provenance {
	if p.Provenance.Decision != "" {
		lw.no(p.Ref, "decision", "is for generated rows")
	}
	out := model.Provenance{Origin: model.OriginHuman, Rationale: p.Provenance.Rationale}
	if p.File.Bundled {
		out.Origin = model.OriginBuiltin
	}
	return out
}

// join is for the parts that add to a rule which another part made: what a user's file adds makes the rule the user's.
func (lw *lowering) join(into *model.Provenance, parts ...RowPart) {
	for _, p := range parts {
		if !p.File.Bundled {
			into.Origin = lw.origin(p).Origin
		}
	}
}

// preferUser is p where it is the first part, or a user's and have is not; else have.
func preferUser(have, p RowPart) RowPart {
	if have.File == (FileID{}) || have.File.Bundled && !p.File.Bundled {
		return p
	}
	return have
}

// said is one item of a row and the part that says it.
type said[T any] struct {
	v    T
	part RowPart
}

// gather takes the items of the parts, each once.
func gather[T any](parts []RowPart, of func(Effects) []T) []said[T] {
	seen := map[string]bool{}
	var out []said[T]
	for _, p := range parts {
		for _, v := range of(p.Effects) {
			if k := canonical(v); !seen[k] {
				seen[k] = true
				out = append(out, said[T]{v, p})
			}
		}
	}
	return out
}

// judge refuses what the parts of a row cannot say together. The analysis takes the sinks of a call, and the moves and
// checks of a function, whatever files they come from, so a row that several files have is judged whole; its rules are
// made of the shares.
func (lw *lowering) judge(row *Row) {
	whole := &lowering{l: lw.l, m: lw.m}
	whole.row(share{Row: *row, named: true})
	for _, e := range whole.errs {
		lw.refuse(*e)
	}
}

func (lw *lowering) row(s share) {
	row := &s.Row
	if lw.l.options.NoBundledSourcesSinks {
		row.Parts = withoutBundled(row.Parts)
	}
	var none *RowPart
	for i, p := range row.Parts {
		lw.onlyKnown(p.Ref, p.Effects, "ValueFrom", "ValueFromNone", "AddsCheck", "RemovesCheck", "UsedAs", "Moves", "Callbacks", "Calls", "NumericMoves", "Reorders", "SharedFields")
		lw.onlyKnown(p.Ref, p.Moves, "Line", "None", "Flows")
		if row.Kind == RowType {
			lw.typeKeys(p)
		}
		if p.ValueFromNone > 0 && row.Kind != RowField && row.Kind != RowFunction {
			lw.no(Ref{p.File, p.ValueFromNone}, "value_from", "`none` does not take a place out of the sources yet")
		}
		for range p.RemovesCheck {
			lw.no(p.Ref, "removes_check", "no rule takes a check off a value")
		}
		if p.Moves.None && none == nil {
			none = &row.Parts[i]
		}
	}
	if row.Kind == RowField {
		// Nothing but value_from and used_as is written of a field, and a rule that names a function of the same name is
		// not about it.
		lw.sinks(row, false)
		lw.fieldSources(row)
		return
	}
	if row.Kind == RowMarker {
		lw.markerSources(row)
		return
	}
	if row.Kind == RowType {
		lw.sinks(row, s.named)
		lw.typeSources(row)
		return
	}
	defer lw.matchImplementations(row)()
	lw.sinks(row, s.named)
	lw.sources(row)
	lw.callbacks(row)
	lw.moves(row, none)
	lw.rowKeys(row)
	lw.storedData(row)
	lw.numericMoves(row)
}

// matchImplementations is called before a function row is lowered, and what it returns after: every rule that the row
// made then stands for the implementations too (model.Rules.Expand), if the row says `match: implementations`. The
// analysis does not copy a callback source or a row of calls to them, so a row that has one is refused.
func (lw *lowering) matchImplementations(row *Row) func() {
	if !slices.ContainsFunc(row.Parts, func(p RowPart) bool { return p.Implementations }) {
		return func() {}
	}
	for _, p := range row.Parts {
		for _, k := range []struct {
			key  string
			said bool
		}{{"callbacks", len(p.Callbacks) > 0}, {"calls", len(p.Calls) > 0}} {
			if k.said {
				lw.no(p.Ref, k.key, "it does not reach the implementations of a row with `match: "+model.MatchImplementations+"`")
			}
		}
	}
	rs := &lw.rs
	sources, sinks, sanitizers, propagators := len(rs.Sources), len(rs.Sinks), len(rs.Sanitizers), len(rs.Propagators)
	return func() {
		for i := sources; i < len(rs.Sources); i++ {
			if rs.Sources[i].Kind != model.KindCallbackParam { // refused above
				rs.Sources[i].Match = model.MatchImplementations
				rs.Sources[i].BySpecificity = true // a row of an implementation itself wins (model/ownrows.go)
			}
		}
		for i := sinks; i < len(rs.Sinks); i++ {
			rs.Sinks[i].Match = model.MatchImplementations
		}
		for i := sanitizers; i < len(rs.Sanitizers); i++ {
			rs.Sanitizers[i].Match = model.MatchImplementations
		}
		for i := propagators; i < len(rs.Propagators); i++ {
			rs.Propagators[i].Match = model.MatchImplementations
		}
	}
}

// withoutBundled takes out of the bundled parts, before they are put together with the user's, what a flag that leaves
// out the bundled sources and sinks would otherwise take of the user's with them. The sources go: a rule that had both
// would be the user's, and would stay as a whole. Of the uses only those that a user's part says too go, so that gather,
// which takes each item once, takes the user's. The other uses are left out where the rules are known (sinksOf).
func withoutBundled(parts []RowPart) []RowPart {
	users := map[string]bool{}
	for _, p := range parts {
		if !p.File.Bundled {
			for _, u := range p.UsedAs {
				users[canonical(u)] = true
			}
		}
	}
	out := slices.Clone(parts)
	for i, p := range out {
		if p.File.Bundled {
			of := byKind(p.Effects)
			out[i].Effects = of[moveFacts]
			out[i].UsedAs = slices.DeleteFunc(slices.Clone(of[sinkFacts].UsedAs), func(u Use) bool { return users[canonical(u)] })
			out[i].ValueFromNone = of[sourceFacts].ValueFromNone
		}
	}
	return out
}

// typeKeys refuses what a type row cannot say. Only an `extend` brings it: one written for a function of the same name
// goes to the type too. value_from and used_as are read, and refused, where they are lowered.
func (lw *lowering) typeKeys(p RowPart) {
	rest := p.Effects
	rest.ValueFrom, rest.ValueFromNone, rest.UsedAs = nil, 0, nil
	v := reflect.ValueOf(rest)
	for i := range v.NumField() {
		if !v.Field(i).IsZero() {
			lw.no(p.Ref, keyName(v.Type().Field(i).Name), "a type cannot say it, and the name is a type")
		}
	}
}

// sourceValue is what an item of value_from gives: a label, and the check that its value has from the start, nil where
// it says none.
type sourceValue struct {
	label      string
	check      *model.Sanitizer
	guarantees []model.Guarantee // the items that say the check
}

// sourceValue reads an item of value_from: its label is "" where it has none.
func (lw *lowering) sourceValue(s said[SourceUse]) sourceValue {
	lw.onlyKnown(s.part.Ref, s.v, "Label", "At", "As", "Store", "Siblings", "SiblingsFunc", "WithParamType", "ExcludeMethods", "MarkerCall", "EmptyWhenReceived", "AlreadyChecked", "line", "atRecv")
	if s.v.Store != nil {
		lw.no(s.part.Ref, "value_from.store", "data stores are not tracked by place")
		return sourceValue{}
	}
	name, ok := currentName(RoleSource, s.v.Label)
	if !ok {
		lw.no(s.part.Ref, "value_from.label", fmt.Sprintf("%q has no name in the analysis", s.v.Label))
		return sourceValue{}
	}
	check := lw.alreadyChecked(s)
	var said []model.Guarantee
	if check != nil {
		said = lw.guarantees(s)
	}
	return sourceValue{name, check, said}
}

// alreadyChecked is the check that the items of already_checked make together, as the items of adds_check on one move
// make one; nil where there are none.
func (lw *lowering) alreadyChecked(s said[SourceUse]) *model.Sanitizer {
	const key = "value_from.already_checked"
	if len(s.v.AlreadyChecked) == 0 {
		return nil
	}
	c := modelCheck{part: s.part}
	for _, u := range s.v.AlreadyChecked {
		if !lw.addCheck(&c, u.Label, s.part.Ref, key+".label") {
			return nil
		}
	}
	san := lw.checkSanitizer(c, key)
	return &san
}

// guarantees are the items of already_checked as they are written, once the check they make is known to be one.
func (lw *lowering) guarantees(s said[SourceUse]) []model.Guarantee {
	var out []model.Guarantee
	for _, u := range s.v.AlreadyChecked {
		check := u.Label
		if check != forEveryRule {
			check, _ = currentName(RoleCheck, check) // alreadyChecked has refused a label without one
		}
		out = append(out, model.Guarantee{Check: check, GuaranteedBy: u.GuaranteedBy, File: s.part.File.Name, Line: u.line, Bundled: s.part.File.Bundled})
	}
	return model.JoinGuarantees(nil, out)
}

// labelSet are the labels of one source rule, and of each the check that every item that gave it says, nil where the
// items do not say the same one: an item that does not say it is not outvoted by one that does.
type labelSet struct {
	labels []string
	checks map[string]*model.Sanitizer
	said   map[string][]model.Guarantee
}

func (l *labelSet) add(v sourceValue) {
	old, seen := l.checks[v.label]
	if l.checks == nil {
		l.checks = map[string]*model.Sanitizer{}
	}
	if seen && (old == nil || v.check == nil || !model.SameCheck(*old, *v.check)) {
		v.check = nil
	}
	l.checks[v.label] = v.check
	// kept also where no check comes of them, so that they are said to have checked nothing
	if len(v.guarantees) > 0 {
		if l.said == nil {
			l.said = map[string][]model.Guarantee{}
		}
		l.said[v.label] = model.JoinGuarantees(l.said[v.label], v.guarantees)
	}
	l.labels = sortedSet(append(l.labels, v.label))
}

// on writes the labels and their checks on a rule.
func (l labelSet) on(src *model.Source) {
	src.Labels, src.Checked, src.Guarantees = l.labels, nil, nil
	for label, c := range l.checks {
		if c == nil {
			continue
		}
		if src.Checked == nil {
			src.Checked = map[string]model.Sanitizer{}
		}
		src.Checked[label] = *c
	}
	src.Guarantees = maps.Clone(l.said)
}

// key is equal for two sets that make the same rule, written by the same items.
func (l labelSet) key() string {
	var src model.Source
	l.on(&src)
	// fmt writes a map by the order of its keys
	return strings.Join(src.Labels, ",") + " " + src.CheckedText() + fmt.Sprint(src.Guarantees)
}

func valueFrom(e Effects) []SourceUse { return e.ValueFrom }

func (lw *lowering) typeSources(row *Row) {
	var types, subtypes []*model.Source // one rule for each way of picking the parameters or the methods
	byWay := map[string]*model.Source{}
	of := map[*model.Source]*labelSet{}
	for _, s := range gather(row.Parts, valueFrom) {
		v := lw.sourceValue(s)
		switch {
		case v.label == "":
		case s.v.At != nil:
			lw.no(s.part.Ref, "value_from.at", "a type gives values as parameters, not at a position")
		case s.v.As == "parameter":
			way := canonical([]any{s.v.As, s.v.Siblings, s.v.SiblingsFunc, s.v.EmptyWhenReceived})
			src := byWay[way]
			if src == nil {
				src = &model.Source{Provenance: lw.origin(s.part), Kind: model.KindParamType, Type: row.Name, Siblings: s.v.Siblings, BySpecificity: true}
				if len(s.v.EmptyWhenReceived) > 0 {
					src.EmptyWhenReceived = sortedSet(slices.Clone(s.v.EmptyWhenReceived))
					src.EmptyAt = s.part.File.Name + ":" + strconv.Itoa(s.v.line)
				}
				if s.v.SiblingsFunc != "" {
					src.SiblingsFunc = model.NewSymbolPattern(s.v.SiblingsFunc)
				}
				byWay[way], of[src] = src, &labelSet{}
				types = append(types, src)
			}
			of[src].add(v)
		case s.v.As == "subtype_parameter":
			way := canonical([]any{s.v.As, s.v.WithParamType, s.v.ExcludeMethods, s.v.MarkerCall})
			src := byWay[way]
			if src == nil {
				src = &model.Source{Provenance: lw.origin(s.part), Kind: model.KindParam, Extends: row.Name, BySpecificity: true,
					WithParamType: s.v.WithParamType, ExcludeMethods: s.v.ExcludeMethods, MarkerCall: s.v.MarkerCall}
				byWay[way], of[src] = src, &labelSet{}
				subtypes = append(subtypes, src)
			}
			of[src].add(v)
		default:
			lw.no(s.part.Ref, "value_from.as", "a type gives values only as a parameter")
		}
	}
	for _, src := range append(types, subtypes...) {
		of[src].on(src)
		lw.rs.Sources = append(lw.rs.Sources, *src)
	}
}

// fieldSources makes the rule of a field row. It is BySpecificity: the row of a field wins over the row of every field of
// its type, and a row that says `value_from: none` is a rule without labels.
func (lw *lowering) fieldSources(row *Row) {
	var labels labelSet
	var parts []RowPart
	for _, s := range gather(row.Parts, valueFrom) {
		v := lw.sourceValue(s)
		if v.label == "" {
			continue
		}
		labels.add(v)
		parts = append(parts, s.part)
	}
	none := slices.IndexFunc(row.Parts, func(p RowPart) bool { return p.ValueFromNone > 0 })
	if len(labels.labels) == 0 {
		if none < 0 {
			return
		}
		parts = row.Parts[none : none+1]
	}
	src := model.Source{Provenance: lw.origin(parts[0]), Kind: model.KindField, Field: row.Name,
		BySpecificity: true}
	labels.on(&src)
	lw.join(&src.Provenance, parts...)
	lw.rs.Sources = append(lw.rs.Sources, src)
}

// markerSources makes one rule for each marker_call of the items.
func (lw *lowering) markerSources(row *Row) {
	var rules []*model.Source
	byCall := map[string]*model.Source{}
	of := map[*model.Source]*labelSet{}
	for _, s := range gather(row.Parts, valueFrom) {
		v := lw.sourceValue(s)
		if v.label == "" {
			continue
		}
		src := byCall[s.v.MarkerCall]
		if src == nil {
			src = &model.Source{Provenance: lw.origin(s.part), Kind: model.KindParam, Match: model.MatchImplementations,
				Marker: row.Name, MarkerCall: s.v.MarkerCall, BySpecificity: true}
			byCall[s.v.MarkerCall], of[src] = src, &labelSet{}
			rules = append(rules, src)
		}
		lw.join(&src.Provenance, s.part)
		of[src].add(v)
	}
	for _, src := range rules {
		of[src].on(src)
		lw.rs.Sources = append(lw.rs.Sources, *src)
	}
}

// labelled is the labels that a place of a function gets.
type labelled struct {
	labelSet
	parts []RowPart // that say them
}

func (lw *lowering) add(at map[int]*labelled, i int, v sourceValue, p RowPart) {
	if at[i] == nil {
		at[i] = &labelled{}
	}
	at[i].parts = append(at[i].parts, p)
	at[i].add(v)
}

// sources are the value_from of a function: what a call gives, at its result or at the arguments it writes to, and, for an
// item with `as: parameter`, where the function receives a value (paramSources). A rule that names arguments leaves the
// results out, so a function cannot give both.
func (lw *lowering) sources(row *Row) {
	const result, recv = -1, -2
	at, params := map[int]*labelled{}, map[int]*labelled{}
	for _, s := range gather(row.Parts, valueFrom) {
		if marksStoredData(s.v) {
			continue // storedData has it
		}
		v := lw.sourceValue(s)
		if v.label == "" {
			continue
		}
		p := s.v.At
		if s.v.As == "parameter" {
			switch {
			case p != nil && p.Base == BaseArg && len(p.Steps) == 0:
				lw.add(params, p.Index, v, s.part)
			case p != nil && p.Base == BaseRecv && len(p.Steps) == 0:
				lw.add(params, recv, v, s.part)
			default:
				lw.no(s.part.Ref, "value_from.at", "a function receives values at one argument (argN) or at its receiver (recv)")
			}
			continue
		}
		switch {
		case p != nil && (p.Base == BaseResult && p.Index <= 0 || p.Base == BaseResults) && len(p.Steps) == 0:
			lw.add(at, result, v, s.part)
		case p != nil && p.Base == BaseArg && len(p.Steps) == 0:
			lw.add(at, p.Index, v, s.part)
		default:
			lw.no(s.part.Ref, "value_from.at", "a function gives values at its results (result, result0) or at one argument (argN)")
		}
	}
	received := params[recv]
	delete(params, recv)
	defer lw.paramSources(row, params, received)
	if r := at[result]; r != nil {
		if len(at) > 1 {
			lw.no(r.parts[0].Ref, "value_from.at", "a function cannot give values both at a result and at an argument")
			return
		}
		src := model.Source{Provenance: lw.origin(r.parts[0]), Kind: model.KindCallResult, Symbol: row.Name, BySpecificity: true}
		r.on(&src)
		lw.join(&src.Provenance, r.parts...)
		lw.rs.Sources = append(lw.rs.Sources, src)
		return
	}
	// one rule for the arguments that get the same labels
	rules := map[string]int{}
	for _, i := range slices.Sorted(maps.Keys(at)) {
		k := at[i].key()
		if n, ok := rules[k]; ok {
			lw.rs.Sources[n].Out = append(lw.rs.Sources[n].Out, i)
			lw.join(&lw.rs.Sources[n].Provenance, at[i].parts...)
			continue
		}
		rules[k] = len(lw.rs.Sources)
		src := model.Source{Provenance: lw.origin(at[i].parts[0]), Kind: model.KindCallResult, Symbol: row.Name, Out: []int{i},
			BySpecificity: true}
		at[i].on(&src)
		lw.join(&src.Provenance, at[i].parts...)
		lw.rs.Sources = append(lw.rs.Sources, src)
	}
}

// callbacks are the values that a function calls its argument with: one rule for each argument of the callback, and
// one for each range of arguments that does not end (argN..., and args, which is the range from the first).
func (lw *lowering) callbacks(row *Row) {
	type place struct {
		operand, from int
		open          bool // every argument from from on, else that one alone
	}
	at := map[place]*labelled{}
	var order []place
	for _, c := range gather(row.Parts, func(e Effects) []Callback { return e.Callbacks }) {
		lw.onlyKnown(c.part.Ref, c.v, "FunctionAt", "ValueFrom")
		f := c.v.FunctionAt
		if f.Base != BaseArg || len(f.Steps) > 0 {
			lw.no(c.part.Ref, "callbacks.function_at", "the function is one argument (argN)")
			continue
		}
		for _, u := range c.v.ValueFrom {
			v := lw.sourceValue(said[SourceUse]{u, c.part})
			if v.label == "" {
				continue
			}
			k := place{operand: f.Index}
			switch {
			case u.At != nil && u.At.Base == BaseArg && len(u.At.Steps) == 0:
				k.from = u.At.Index
			case u.At != nil && u.At.Base == BaseArgsFrom:
				k.from, k.open = u.At.Index, true
			case u.At != nil && u.At.Base == BaseArgs && len(u.At.Steps) == 0:
				k.open = true
			default:
				lw.no(c.part.Ref, "callbacks.value_from.at", "the callback gets values at argN, argN... or args")
				continue
			}
			if at[k] == nil {
				at[k] = &labelled{}
				order = append(order, k)
			}
			at[k].parts = append(at[k].parts, c.part)
			at[k].add(v)
		}
	}
	for _, k := range order {
		src := model.Source{Provenance: lw.origin(at[k].parts[0]), Kind: model.KindCallbackParam, Symbol: row.Name, Operand: &k.operand}
		at[k].on(&src)
		// a range from the first argument says no From, as args does
		if !k.open {
			src.From, src.To = &k.from, &k.from
		} else if k.from > 0 {
			src.From = &k.from
		}
		lw.join(&src.Provenance, at[k].parts...)
		lw.rs.Sources = append(lw.rs.Sources, src)
	}
}

// paramSources makes the rules of the parameters that a function receives, as its items with `as: parameter` name them:
// arguments (args) and the receiver (recv, nil where it is not named). They are BySpecificity, so that they win over the
// broad rules (model.Source.Overridden), and `value_from: none` is a rule without labels, which names every parameter.
func (lw *lowering) paramSources(row *Row, args map[int]*labelled, recv *labelled) {
	param := func(p RowPart, labels labelSet) model.Source {
		src := model.Source{Provenance: lw.origin(p), Kind: model.KindParam, Symbol: row.Name,
			BySpecificity: true, ArgsCountRecv: lw.rs.SelfFirst}
		labels.on(&src)
		return src
	}
	if i := slices.IndexFunc(row.Parts, func(p RowPart) bool { return p.ValueFromNone > 0 }); i >= 0 {
		lw.rs.Sources = append(lw.rs.Sources, param(row.Parts[i], labelSet{}))
		return
	}
	if recv != nil {
		src := param(recv.parts[0], recv.labelSet)
		lw.join(&src.Provenance, recv.parts...)
		src.Recv = true
		lw.rs.Sources = append(lw.rs.Sources, src)
	}
	// one rule for the arguments that get the same labels
	rules := map[string]int{}
	for _, i := range slices.Sorted(maps.Keys(args)) {
		k := args[i].key()
		if n, ok := rules[k]; ok {
			lw.rs.Sources[n].Params = append(lw.rs.Sources[n].Params, i)
			lw.join(&lw.rs.Sources[n].Provenance, args[i].parts...)
			continue
		}
		rules[k] = len(lw.rs.Sources)
		src := param(args[i].parts[0], args[i].labelSet)
		lw.join(&src.Provenance, args[i].parts...)
		src.Params = []int{i}
		lw.rs.Sources = append(lw.rs.Sources, src)
	}
}
