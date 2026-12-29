package modelfile

import (
	"cmp"
	"slices"
	"strings"

	"github.com/yagihash/rivus/internal/model"
)

// Options are what the command line and the program say about the files of a run.
type Options struct {
	NotLoaded []string // bundled files of the packs that are not loaded: the library is not used, or its version refused
	// Excluded are the files that a flag leaves out. A flag that leaves out what rivus brings names bundled files only,
	// so that a user's file of the same name stays.
	Excluded           []FileID
	ReplacedBodies     []string // packages whose bodies a flag keeps from being read
	ReadDeclaredBodies bool     // a flag reads every body, whatever the files say
	// NoBundledSourcesSinks is set where a flag leaves out the sources and the sinks that are bundled: those that the
	// user's files add stay (RuleSet).
	NoBundledSourcesSinks bool
	// Partial is set where some bundled model files are not given at all. A bundled rule may name a function of one of
	// them, so a function that only bundled rules name and no row is about makes no sink.
	Partial bool
	// Mismatched are the entries whose `signature` the function of the program does not have. They are left out before
	// the files are put together, so that what an entry replaced is in use again. An `extend` of a row of which nothing
	// else is left applies by itself (Row.Alone).
	Mismatched map[Signed]bool
}

// Layered is the files of one run put together. Its order does not depend on the order in which the files were loaded.
type Layered struct {
	Files []LoadedFile
	Rows  []*Row
	Rules []*LayeredRule

	Added      []Change   // rows and rules of the user's that replace and cancel nothing
	Overridden []Override // bundled rows that a row of the user's replaced without cancelling them
	Cancelled  []Change   // what was taken out, once for each target
	Extended   []Change
	Redundant  []Redundant // what an `extend` adds that is there already
	Unused     []Unused    // entries of the user's, or parts of them, that did nothing
	// Signatures are the entries in use that write a `signature`, those of Options.Mismatched included.
	Signatures []SignatureRow

	bodies    map[bodyKey]BodySetting
	models    map[FileID]*Model    // the loaded model files
	ruleFiles map[FileID]*RuleFile // the loaded rule files
	// typeBodies are the types that the model files name in `bodies`, by language (indexTypeBodies).
	typeBodies map[string][]typeBody
	options    Options
	clashes    checker // between the items that the flags leave
	leftOut    leftOut
	// unmet are the `extend`s of rows whose library the program does not use, as rows of their own (RulesByExtends).
	unmet []*Row
	// outRows are the functions and types that rows of files that are out are about, true where a flag took one out.
	outRows map[string]bool
	named   map[string][]namedUse // namedUses of the rules in use, made once: lowering asks for them for every row
	// replaced is what the bodies settings replace, by language, for underReplaced (indexReplaced).
	replaced map[string]*model.Rules
}

// Why a file or an entry was not used.
const (
	NotLoadedTarget = "target-not-loaded"
	ExcludedByFlag  = "excluded-by-flag"
	NoBundledRow    = "no-bundled-row" // a `cancel` that only rows of the user's answer to
)

// FileID is which file of a run is meant. The name alone does not say it: a user's file may be named as a bundled one.
type FileID struct {
	Name    string
	Bundled bool
}

// compareFiles orders by name, and a bundled file before a user's of the same name.
func compareFiles(a, b FileID) int {
	switch c := strings.Compare(a.Name, b.Name); {
	case c != 0 || a.Bundled == b.Bundled:
		return c
	case a.Bundled:
		return -1
	}
	return 1
}

func (m *Model) id() FileID    { return FileID{m.File, m.Bundled} }
func (f *RuleFile) id() FileID { return FileID{f.File, f.Bundled} }

// LoadedFile is one file of the run.
type LoadedFile struct {
	FileID
	Out string // why nothing of it is used: "", NotLoadedTarget or ExcludedByFlag
}

// Ref is one item of a file.
type Ref struct {
	File FileID
	Line int
}

// ChangeTarget is what a change is about: a function, a type, a field or a marker of a language, or a rule (no language).
type ChangeTarget struct {
	Language, Name string
}

// Change is one thing that happened to a target, and the items that did it.
type Change struct {
	ChangeTarget
	By []Ref
}

// Override is a bundled row that is gone because the user wrote one. Dropped are the facts of the bundled rows that the
// row in use does not have: the user is warned of them.
type Override struct {
	ChangeTarget
	By, Replaced []Ref
	Dropped      []string
}

// Redundant is a fact that an `extend` adds and that is there without it.
type Redundant struct {
	ChangeTarget
	Ref  Ref
	Fact string
}

// Unused is an entry that did nothing, or a part of one.
type Unused struct {
	ChangeTarget
	Ref    Ref
	Extend bool   // the entry is an `extend`
	Pair   string // set when only what an `extend` adds to this pair did nothing, or "" for a whole entry
	Key    string // set when only what an `extend` says at this key of a row did nothing, or "" for a whole entry
	Why    string
}

// Row is what is in use for one function, type, field or marker. What it says is the union of its parts: the user's row or
// else the bundled ones, then every `extend`.
type Row struct {
	ChangeTarget
	Kind  RowKind
	Parts []RowPart
	// Alone is a row that is made of what `extend`s add and nothing else, because a flag left out the rows that they add
	// to. It is each file's own, as a row that the file writes is.
	Alone bool
	// unmoved are the checks of an Alone row as written, those that are left out for want of a move among them: a move
	// that is added to the row brings them back.
	unmoved []CheckUse
}

// RowKind is what the name of a row is the name of.
type RowKind int

const (
	RowFunction RowKind = iota
	RowType
	RowField
	RowMarker
)

// RowPart is one item that a Row is made of.
type RowPart struct {
	Ref
	Extend    bool
	Signature string
	// Implementations is FunctionRow.Implementations: an `extend` has none, and what it adds joins the row's.
	Implementations bool
	Effects
	Provenance Provenance
}

// LayeredRule is one rule in use, with what `extend` added to it.
type LayeredRule struct {
	ID          string
	From        []Ref // the rule, then every `extend`
	Pairs       []LayeredPair
	NotReported []string
	AlsoReport  []string
}

// LayeredPair is a pair of a rule. A source label is one of the pair's when one of the selections picks it.
type LayeredPair struct {
	Name   string
	From   []Selection
	UsedAs []RuleUse

	// said is who first said each use, by its canonical form; sourced is who said the sources, a user's part where one
	// added to them. Where a flag leaves out the bundled side of either, a user's part that says it is the one (add).
	said    map[string]RowPart
	sourced RowPart
}

// Hiding are the checks that keep the rule from reporting, written and reserved.
func (r *LayeredRule) Hiding() []Hiding { return HidingChecks(r.NotReported, r.AlsoReport) }

// Layer puts the files of a Set together. The set has to be one that Load accepted. Load looks at every item, so the
// items that the flags leave can still clash, for want of the `cancel` or the row that kept two apart: the error is then
// an Errors. A `cancel` whose target a flag took away is not an error but unused, and so is what a rule's `extend` adds to
// a rule or pair that is gone that way. An `extend` of a model row that a flag left out applies by itself (Row.Alone).
func (s *Set) Layer(o Options) (*Layered, error) {
	l := &Layered{options: o, bodies: map[bodyKey]BodySetting{}, ruleFiles: map[FileID]*RuleFile{},
		leftOut: leftOut{}, outRows: map[string]bool{}}
	models := slices.SortedFunc(slices.Values(s.Models), func(a, b *Model) int { return compareFiles(a.id(), b.id()) })
	rules := slices.SortedFunc(slices.Values(s.Rules), func(a, b *RuleFile) int { return compareFiles(a.id(), b.id()) })
	out := func(file FileID) string {
		why := ""
		switch {
		case slices.Contains(o.Excluded, file):
			why = ExcludedByFlag
		case file.Bundled && slices.Contains(o.NotLoaded, file.Name):
			why = NotLoadedTarget
		}
		l.Files = append(l.Files, LoadedFile{FileID: file, Out: why})
		return why
	}
	var rows []entry[Entry]
	for _, m := range models {
		why := out(m.id())
		if why == "" {
			l.layerBodies(m)
			for _, f := range m.Facts {
				if c, ok := f.(*ConfigReadFact); ok && c.Alone > 0 {
					l.signed(Ref{m.id(), c.Alone}, m.Language, c.Function, c.Signature)
				}
			}
		}
		for _, e := range m.Entries {
			x := entry[Entry]{e: e, file: m.id(), language: m.Language, out: why}
			rows = append(rows, x)
		}
	}
	var ruleEntries []entry[RuleEntry]
	for _, f := range rules {
		l.ruleFiles[f.id()] = f
		why := out(f.id())
		for _, e := range f.Rules {
			x := entry[RuleEntry]{e: e, file: f.id(), out: why}
			ruleEntries = append(ruleEntries, x)
		}
	}
	l.indexTypeBodies()
	l.indexReplaced()
	slices.SortFunc(l.Files, func(a, b LoadedFile) int { return compareFiles(a.FileID, b.FileID) })
	l.layerRows(rows)
	l.layerRules(ruleEntries)
	// done with what only words the errors: it would follow the order of a map
	l.clashes.note, l.leftOut = "", nil
	if errs := l.clashes.errs; len(errs) > 0 {
		slices.SortFunc(errs, func(a, b *Error) int {
			return cmp.Or(strings.Compare(a.File, b.File), cmp.Compare(a.Line, b.Line), strings.Compare(a.What, b.What))
		})
		return nil, errs
	}
	l.sort()
	l.named = l.namedUses()
	return l, nil
}

// entry is one item of a file, with what the layering needs to know of the file.
type entry[E interface{ line() int }] struct {
	e        E
	file     FileID
	language string
	out      string // why it is not used, or ""
}

func (x *entry[E]) ref() Ref { return Ref{x.file, x.e.line()} }

// group is everything that the files say about one target: the rows (or rules) of each side, the cancels and extends.
type group[E interface{ line() int }] struct {
	bundled, user, cancels, extends []entry[E]
	outBundled                      string // why bundled items of the target are not used
	outUser                         bool
	mismatched                      bool // a row was left out for its signature (Options.Mismatched)
}

func (g *group[E]) add(x entry[E], kind string) {
	if x.out != "" {
		switch {
		case kind != "row":
			// reported as unused by the caller
		case x.file.Bundled:
			if g.outBundled != ExcludedByFlag {
				g.outBundled = x.out
			}
		default:
			g.outUser = true
		}
		return
	}
	switch {
	case kind == "cancel":
		g.cancels = append(g.cancels, x)
	case kind == "extend":
		g.extends = append(g.extends, x)
	case x.file.Bundled:
		g.bundled = append(g.bundled, x)
	default:
		g.user = append(g.user, x)
	}
}

// base are the items in use before any `extend`: cancel takes the bundled ones out, and the user's replace them.
func (g *group[E]) base() []entry[E] {
	switch {
	case len(g.user) > 0:
		return g.user
	case len(g.cancels) > 0:
		return nil
	}
	return g.bundled
}

// alone is whether the `extend`s stand by themselves: a flag left out what they add to, or the signature of a row did. A
// bundled file whose library the program does not use leaves them unused instead.
func (g *group[E]) alone() bool {
	return len(g.base()) == 0 && len(g.extends) > 0 && (g.mismatched || len(g.cancels) == 0 && g.outBundled == ExcludedByFlag)
}

// why says why an entry whose target has nothing in use did nothing.
func why[E interface{ line() int }](gs ...*group[E]) string {
	for _, g := range gs {
		if g.outBundled == ExcludedByFlag || g.outUser {
			return ExcludedByFlag
		}
	}
	return NotLoadedTarget
}

// record lists what happened to a target, once for all its groups: a name of a function and of a type has a group of
// each. The groups have the same cancels and extends, and the extends apply to those that have something in use.
func record[E interface{ line() int }](l *Layered, t ChangeTarget, gs ...*group[E]) {
	refs := func(xs []entry[E]) []Ref {
		var out []Ref
		for _, x := range xs {
			out = append(out, x.ref())
		}
		return out
	}
	var bundled, inUse, out bool
	var added []Ref // the user's rows of the groups that replace nothing
	for _, g := range gs {
		bundled = bundled || len(g.bundled) > 0
		inUse = inUse || len(g.base()) > 0 || t.Language != "" && g.alone() // not a rule, which is not a row of parts
		out = out || g.outBundled != "" || g.outUser
		if len(g.bundled) == 0 {
			added = append(added, refs(g.user)...)
		}
	}
	cancels, extends := gs[0].cancels, gs[0].extends
	if len(cancels) > 0 {
		switch {
		case bundled:
			l.Cancelled = append(l.Cancelled, Change{t, refs(cancels)})
		default:
			reason := NoBundledRow
			if out {
				reason = why(gs...)
			}
			for _, x := range cancels {
				l.Unused = append(l.Unused, Unused{ChangeTarget: t, Ref: x.ref(), Why: reason})
			}
		}
	}
	// With a `cancel` that took a bundled row out, the user's rows do not count as added.
	if len(added) > 0 && (len(cancels) == 0 || !bundled) {
		l.Added = append(l.Added, Change{t, added})
	}
	if !inUse {
		for _, x := range extends {
			l.Unused = append(l.Unused, Unused{ChangeTarget: t, Ref: x.ref(), Extend: true, Why: why(gs...)})
		}
		return
	}
	if len(extends) > 0 {
		l.Extended = append(l.Extended, Change{t, refs(extends)})
	}
}

// reaches is whether an `extend` or `cancel` of a name goes to its row of the kind k, where first is the first kind that
// has the name (function, type, field, marker). A function row and a type row of one name are one target: both get it.
func reaches(first, k RowKind) bool { return k == first || first == RowFunction && k == RowType }

func (l *Layered) layerRows(entries []entry[Entry]) {
	type named [RowMarker + 1]*group[Entry] // the groups of a name, by kind
	groups := map[ChangeTarget]*named{}
	of := func(t ChangeTarget) *named {
		if groups[t] == nil {
			groups[t] = &named{}
		}
		return groups[t]
	}
	at := func(t ChangeTarget, k RowKind) *group[Entry] {
		if of(t)[k] == nil {
			of(t)[k] = &group[Entry]{}
		}
		return of(t)[k]
	}
	for _, x := range entries {
		switch e := x.e.(type) {
		case *FunctionRow:
			g := at(ChangeTarget{x.language, e.Function}, RowFunction)
			if x.out == "" && l.signed(x.ref(), x.language, e.Function, e.Signature) {
				g.mismatched = true
				continue
			}
			g.add(x, "row")
		case *TypeRow:
			at(ChangeTarget{x.language, e.Type}, RowType).add(x, "row")
		case *FieldRow:
			at(ChangeTarget{x.language, e.Field}, RowField).add(x, "row")
		case *MarkerRow:
			at(ChangeTarget{x.language, e.Marker}, RowMarker).add(x, "row")
		}
	}
	// `extend` and `cancel` name a function, a type, a field or a marker (the string as written, not as a pattern): they
	// go to the rows that `reaches` says.
	for _, x := range entries {
		kind, name := "", ""
		switch e := x.e.(type) {
		case *ExtendRow:
			kind, name = "extend", e.Target
		case *CancelRow:
			kind, name = "cancel", e.Target
		default:
			switch x.e.(type) {
			case *FunctionRow, *TypeRow: // the rows that make sinks
				if x.out != "" {
					name := rowTarget(x).Name
					l.outRows[name] = l.outRows[name] || x.out == ExcludedByFlag
				}
			}
			l.leftOut.add(rowTarget(x), "row", x.out, x.ref())
			if x.out != "" && !x.file.Bundled {
				l.Unused = append(l.Unused, Unused{ChangeTarget: rowTarget(x), Ref: x.ref(), Why: x.out})
			}
			continue
		}
		t := ChangeTarget{x.language, name}
		l.leftOut.add(t, kind, x.out, x.ref())
		if x.out != "" {
			if !x.file.Bundled {
				l.Unused = append(l.Unused, Unused{ChangeTarget: t, Ref: x.ref(), Why: x.out})
			}
			continue
		}
		first := RowKind(slices.IndexFunc(of(t)[:], func(g *group[Entry]) bool { return g != nil }))
		if first < 0 {
			first = RowFunction // no row has the name: an empty group, for record to list the entry
			at(t, first)
		}
		for k, g := range of(t) {
			if g != nil && reaches(first, RowKind(k)) {
				g.add(x, kind)
			}
		}
	}
	for t, n := range groups {
		// The groups that `extend` and `cancel` reach are recorded together, and each other one by itself.
		var reached []*group[Entry]
		first := RowKind(slices.IndexFunc(n[:], func(g *group[Entry]) bool { return g != nil }))
		for k, g := range n {
			switch {
			case g == nil:
			case reaches(first, RowKind(k)):
				reached = append(reached, g)
			default:
				record(l, t, g)
			}
		}
		record(l, t, reached...)
		l.clashes.note = l.leftOut.note(t)
		for k, g := range n {
			if g != nil {
				l.layerRow(t, RowKind(k), g)
			}
		}
	}
}

// layerRow puts the row of one group in use, if the group has anything.
func (l *Layered) layerRow(t ChangeTarget, kind RowKind, g *group[Entry]) {
	base := g.base()
	if len(base) == 0 && !g.alone() {
		if len(g.cancels) == 0 && g.outBundled == NotLoadedTarget && len(g.extends) > 0 {
			row := &Row{ChangeTarget: t, Kind: kind}
			for _, x := range g.extends {
				row.Parts = append(row.Parts, rowPart(x))
			}
			l.unmet = append(l.unmet, row)
		}
		return
	}
	row := &Row{ChangeTarget: t, Kind: kind, Alone: g.alone()}
	have := map[string]bool{}
	for _, x := range base {
		p := rowPart(x)
		for _, f := range facts(l.staying(p)) {
			have[f.key] = true
		}
		row.Parts = append(row.Parts, p)
	}
	all := map[string]bool{}
	for _, p := range row.Parts {
		for _, f := range facts(p.Effects) {
			all[f.key] = true
		}
	}
	for _, x := range g.extends {
		p := rowPart(x)
		for _, f := range facts(p.Effects) {
			if have[f.key] {
				l.Redundant = append(l.Redundant, Redundant{t, p.Ref, f.text})
			}
			all[f.key] = true
		}
		row.Parts = append(row.Parts, p)
	}
	if row.Alone && kind == RowFunction {
		l.leaveOutUnmoved(row)
	}
	l.checkMoves(row)
	l.checkSources(row)
	l.Rows = append(l.Rows, row)
	if len(g.user) > 0 && len(g.cancels) == 0 && len(g.bundled) > 0 {
		o := Override{ChangeTarget: t}
		for _, x := range g.user {
			o.By = append(o.By, x.ref())
		}
		for _, x := range g.bundled {
			o.Replaced = append(o.Replaced, x.ref())
			for _, f := range facts(rowPart(x).Effects) {
				if !all[f.key] {
					all[f.key] = true // listed once
					o.Dropped = append(o.Dropped, f.text)
				}
			}
		}
		l.Overridden = append(l.Overridden, o)
	}
}

// checkMoves finds a row that says both `moves: none` and flows.
func (l *Layered) checkMoves(row *Row) {
	none, flows := false, false
	for _, p := range row.Parts {
		none, flows = none || p.Moves.None, flows || len(p.Moves.Flows) > 0
		if none && flows {
			l.clashes.movesConflict(p.File.Name, p.Moves.Line)
			return
		}
	}
}

// checkSources finds a row that says both `value_from: none` and sources.
func (l *Layered) checkSources(row *Row) {
	var said sourcesSaid
	for _, p := range row.Parts {
		if line := said.add(p.Effects); line > 0 {
			l.clashes.valueFromConflict(p.File.Name, line)
			return
		}
	}
}

func rowTarget(x entry[Entry]) ChangeTarget {
	switch e := x.e.(type) {
	case *FunctionRow:
		return ChangeTarget{x.language, e.Function}
	case *TypeRow:
		return ChangeTarget{x.language, e.Type}
	case *FieldRow:
		return ChangeTarget{x.language, e.Field}
	case *MarkerRow:
		return ChangeTarget{x.language, e.Marker}
	}
	return ChangeTarget{Language: x.language}
}

func rowPart(x entry[Entry]) RowPart {
	p := RowPart{Ref: x.ref()}
	switch e := x.e.(type) {
	case *FunctionRow:
		p.Signature, p.Implementations, p.Effects, p.Provenance = e.Signature, e.Implementations, e.Effects, e.Provenance
	case *TypeRow:
		p.ValueFrom, p.Provenance = e.ValueFrom, e.Provenance
	case *FieldRow:
		p.ValueFrom, p.ValueFromNone, p.UsedAs, p.Provenance = e.ValueFrom, e.ValueFromNone, e.UsedAs, e.Provenance
	case *MarkerRow:
		p.ValueFrom, p.Provenance = e.ValueFrom, e.Provenance
	case *ExtendRow:
		p.Extend, p.Effects, p.Provenance = true, e.Add, e.Provenance
	}
	return p
}

func (l *Layered) layerRules(entries []entry[RuleEntry]) {
	labels := l.sourceLabels() // of the model files in use, which layerBodies has taken
	groups := map[string]*group[RuleEntry]{}
	for _, x := range entries {
		id, kind := "", ""
		switch e := x.e.(type) {
		case *Rule:
			id, kind = e.ID, "row"
		case *ExtendRule:
			id, kind = e.Target, "extend"
		case *CancelRule:
			id, kind = e.Target, "cancel"
		}
		l.leftOut.add(ChangeTarget{Name: id}, kind, x.out, x.ref())
		if x.out != "" && !x.file.Bundled {
			l.Unused = append(l.Unused, Unused{ChangeTarget: ChangeTarget{Name: id}, Ref: x.ref(), Why: x.out})
		}
		if groups[id] == nil {
			groups[id] = &group[RuleEntry]{}
		}
		groups[id].add(x, kind)
	}
	for id, g := range groups {
		t := ChangeTarget{Name: id}
		l.clashes.note = l.leftOut.note(t)
		if len(g.user) > 0 && len(g.bundled) > 0 && len(g.cancels) == 0 {
			l.clashes.duplicateRule(g.user[0].file.Name, g.user[0].e.line(), id)
			continue
		}
		l.dropLostPairs(t, g)
		record(l, t, g)
		base := g.base()
		if len(base) == 0 {
			continue
		}
		// Load lets one rule of an id be in use.
		rule := base[0].e.(*Rule)
		out := &LayeredRule{ID: id, From: []Ref{base[0].ref()}}
		for _, p := range rule.Pairs {
			pair := LayeredPair{Name: p.Name}
			pair.add(p, rulePart(base[0], rule.Provenance), labels, l)
			out.Pairs = append(out.Pairs, pair)
		}
		out.NotReported = appendNew(nil, rule.NotReported...)
		out.AlsoReport = appendNew(nil, rule.AlsoReport...)
		for _, x := range g.extends {
			e := x.e.(*ExtendRule)
			out.From = append(out.From, x.ref())
			// where a flag takes the bundled rule's side of a thing, the user's `extend` that says it too is what
			// gives it (LayeredPair.add), and it repeats nothing
			overBundled := base[0].file.Bundled && !x.file.Bundled
			redundant := func(fact string) { l.Redundant = append(l.Redundant, Redundant{t, x.ref(), fact}) }
			for _, p := range e.ToPair {
				// dropLostPairs has left only the pairs that the rule has.
				i := slices.IndexFunc(out.Pairs, func(q LayeredPair) bool { return q.Name == p.Name })
				j := slices.IndexFunc(rule.Pairs, func(q Pair) bool { return q.Name == p.Name })
				sourcesStay := !overBundled || !l.options.NoBundledSourcesSinks
				for _, label := range p.From.Labels {
					if sourcesStay && slices.Contains(rule.Pairs[j].From.Labels, label) {
						redundant("value_from " + label)
					}
				}
				// An `any_except` is one selection, not a fact for each name; the order of the names says nothing.
				set := func(names []string) []string { return slices.Compact(slices.Sorted(slices.Values(names))) }
				if not := set(p.From.AnyExcept); sourcesStay && len(not) > 0 && slices.Equal(not, set(rule.Pairs[j].From.AnyExcept)) {
					redundant("value_from any_except " + strings.Join(not, ", "))
				}
				for _, u := range p.UsedAs {
					if overBundled && l.takesUse(u.Function) {
						continue
					}
					if slices.ContainsFunc(rule.Pairs[j].UsedAs, func(v RuleUse) bool { return canonical(u) == canonical(v) }) {
						redundant("used_as " + u.Label + u.Function)
					}
				}
				out.Pairs[i].add(p, rulePart(x, e.Provenance), labels, l)
			}
			for _, p := range e.Pairs {
				if slices.ContainsFunc(out.Pairs, func(q LayeredPair) bool { return q.Name == p.Name }) {
					l.clashes.duplicatePair(x.file.Name, p.Line, id, p.Name)
					continue
				}
				pair := LayeredPair{Name: p.Name}
				pair.add(p, rulePart(x, e.Provenance), labels, l)
				out.Pairs = append(out.Pairs, pair)
			}
			for _, c := range e.NotReported {
				if slices.Contains(rule.NotReported, c) {
					redundant("not_reported_when_checked " + c)
				}
			}
			for _, c := range e.AlsoReport {
				if slices.Contains(rule.AlsoReport, c) {
					redundant("also_report_when_checked " + c)
				}
			}
			out.NotReported = appendNew(out.NotReported, e.NotReported...)
			out.AlsoReport = appendNew(out.AlsoReport, e.AlsoReport...)
		}
		l.Rules = append(l.Rules, out)
	}
}

// dropLostPairs takes out of the extends what they add to a pair which the rule in use does not have: a flag left out
// the rule that has it. The rest of such an extend applies; one with nothing left is taken out.
func (l *Layered) dropLostPairs(t ChangeTarget, g *group[RuleEntry]) {
	base := g.base()
	if len(base) == 0 {
		return // no rule: record lists every extend
	}
	rule := base[0].e.(*Rule)
	var extends []entry[RuleEntry]
	for _, x := range g.extends {
		e := *x.e.(*ExtendRule) // a copy: the Set is not changed
		e.ToPair = nil
		for _, p := range x.e.(*ExtendRule).ToPair {
			switch {
			case slices.ContainsFunc(rule.Pairs, func(q Pair) bool { return q.Name == p.Name }):
				e.ToPair = append(e.ToPair, p)
			case !x.file.Bundled:
				l.Unused = append(l.Unused, Unused{ChangeTarget: t, Ref: x.ref(), Extend: true, Pair: p.Name, Why: why(g)})
			}
		}
		if len(e.ToPair)+len(e.Pairs)+len(e.NotReported)+len(e.AlsoReport) > 0 {
			x.e = &e
			extends = append(extends, x)
		}
	}
	g.extends = extends
}

// takesUse says whether a flag takes the bundled side of a use of a rule: the bundled sinks, or the rows of the
// function it names. function is "" for a use by a label.
func (l *Layered) takesUse(function string) bool {
	return l.options.NoBundledSourcesSinks || l.outRows[function]
}

// staying is what a part of a row's base says that a flag does not take: of a bundled part, the sources and sinks go
// where a flag leaves those out.
func (l *Layered) staying(p RowPart) Effects {
	if !l.options.NoBundledSourcesSinks || !p.File.Bundled {
		return p.Effects
	}
	e := withoutBundled([]RowPart{p})[0].Effects
	e.UsedAs = nil
	return e
}

// rulePart is what a use or a source of a pair keeps of the entry that says it.
func rulePart(x entry[RuleEntry], p Provenance) RowPart {
	return RowPart{Ref: x.ref(), Provenance: p}
}

// add takes what p, which by says, takes into the pair, each thing once. Where a flag leaves out the bundled side of a
// thing that a user says too, it is the user's, whether or not a bundled part said it first, as in a row
// (withoutBundled). The sources are left out by the flag for the bundled sources and sinks alone; a use also by a flag
// that takes out rows of the function it names, without which a bundled use asks for nothing (namedUse.asks).
func (q *LayeredPair) add(p Pair, by RowPart, labels []Label, l *Layered) {
	user := !by.File.Bundled
	if len(p.From.Labels)+len(p.From.AnyExcept) > 0 {
		against := q.From
		if user && l.options.NoBundledSourcesSinks {
			against = nil
		}
		if addsSources(against, p.From, labels) {
			q.sourced = preferUser(q.sourced, by)
		}
		have := func(s Selection) bool { return canonical(s) == canonical(p.From) }
		if !slices.ContainsFunc(q.From, have) {
			q.From = append(q.From, p.From)
		}
	}
	for _, u := range p.UsedAs {
		key := canonical(u)
		added := !slices.ContainsFunc(q.UsedAs, func(v RuleUse) bool { return canonical(v) == key })
		if added {
			q.UsedAs = append(q.UsedAs, u)
		}
		// (a use by a label names no function, so no rows of it are out)
		if added || user && l.takesUse(u.Function) {
			if q.said == nil {
				q.said = map[string]RowPart{}
			}
			q.said[key] = preferUser(q.said[key], by)
		}
	}
}

func appendNew(s []string, more ...string) []string {
	for _, m := range more {
		if !slices.Contains(s, m) {
			s = append(s, m)
		}
	}
	return s
}

// sort puts the lists that came out of maps in one order.
func (l *Layered) sort() {
	byTarget := func(a, b ChangeTarget) int {
		return cmp.Or(strings.Compare(a.Language, b.Language), strings.Compare(a.Name, b.Name))
	}
	byRef := func(a, b Ref) int { return cmp.Or(compareFiles(a.File, b.File), cmp.Compare(a.Line, b.Line)) }
	slices.SortFunc(l.Rows, func(a, b *Row) int {
		return cmp.Or(byTarget(a.ChangeTarget, b.ChangeTarget), byRef(a.Parts[0].Ref, b.Parts[0].Ref))
	})
	slices.SortFunc(l.Rules, func(a, b *LayeredRule) int { return strings.Compare(a.ID, b.ID) })
	change := func(a, b Change) int { return byTarget(a.ChangeTarget, b.ChangeTarget) }
	slices.SortFunc(l.Added, change)
	slices.SortFunc(l.Cancelled, change)
	slices.SortFunc(l.Extended, change)
	slices.SortStableFunc(l.Overridden, func(a, b Override) int { return byTarget(a.ChangeTarget, b.ChangeTarget) })
	slices.SortStableFunc(l.Redundant, func(a, b Redundant) int {
		return cmp.Or(byTarget(a.ChangeTarget, b.ChangeTarget), byRef(a.Ref, b.Ref), strings.Compare(a.Fact, b.Fact))
	})
	slices.SortFunc(l.Unused, func(a, b Unused) int {
		return cmp.Or(byRef(a.Ref, b.Ref), byTarget(a.ChangeTarget, b.ChangeTarget), strings.Compare(a.Pair, b.Pair),
			strings.Compare(a.Key, b.Key))
	})
}

// addsSources says whether the selection takes a source label that none of those of a pair picks. It goes by what they
// take of the labels, not by how they are written: a pattern or an `any_except` may take more or less than it seems to.
func addsSources(have []Selection, s Selection, labels []Label) bool {
	return slices.ContainsFunc(labels, func(label Label) bool {
		_, named := currentName(RoleSource, label.Name) // else no sink takes it
		return named && picks([]Selection{s}, label.Name) && !picks(have, label.Name)
	})
}
