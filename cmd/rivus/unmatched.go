package main

import (
	"fmt"
	"io"
	"slices"
	"sort"
	"strings"

	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/model"
	"github.com/yagihash/rivus/internal/report"
	"github.com/yagihash/rivus/internal/sites"
)

// unmatchedShown is how many unmatched rules the stderr line spells out; summary.unmatched_rules has all of them.
const unmatchedShown = 10

const (
	roleSanitizer = "sanitizer"
	// rolePropagator is a row that says how values pass through a function (moves, numeric_moves, calls).
	rolePropagator = "propagator"
	// roleConfigRead is a function that an entry says `reads_config` of.
	roleConfigRead = "config_read"
)

// userRow is a source, sink, sanitizer or propagator row of a user's file, with the arguments it names.
type userRow struct {
	role, kind, symbol, typ, file string
	places                        []argPlace
	// wholePath: a use of this field sink is at a return, which meets an assignment only by the whole path, not by a field on its way.
	wholePath bool
	// placesOnly: the row is only asked about its places; that the program does not have the name is not said of it.
	placesOnly bool
	// implementations: the row is of `match: implementations`, so the declarations of what implements the method say its places too.
	implementations bool
	// saysSet: it is told here that the program has none of the set the row stands for. Not said by a row that only a rule
	// that names the function made, and once for a function (as that the program does not have the name).
	saysSet bool
	// broad are the sets of a marker or an extends: row, which names no function: symbol is the marker's glob, typ the base type.
	broad []model.BroadSet
}

// namesFunction says whether the symbol of the row is the name of a function, so that what is told of the row is told of
// the function. That of a field row is a field, which in Dart is written as a getter or a method of that name is.
func (r *userRow) namesFunction() bool { return r.kind != model.KindField }

// judgedRows are the rows of the user's files that name a function, a type or a field (and the functions that they say read configuration), the rows of one file that name the same as one
// (with the arguments of all of them). A propagator of a function that the file also has a row of another role for is only asked about its places:
// that the program does not have the name is told of once.
func judgedRows(sets []*model.RuleSet, user func(*model.RuleSet) bool) []*userRow {
	var rows []*userRow
	byName := map[[5]string]*userRow{}
	namesOnly := false
	row := func(role, kind, symbol, typ, file, match string, places []argPlace) *userRow {
		k := [5]string{role, kind, symbol, typ, file}
		r := byName[k]
		if r == nil {
			// what a row of an interface method stands for is what it is expanded to, so its name is not judged
			impls := match == model.MatchImplementations
			r = &userRow{role: role, kind: kind, symbol: symbol, typ: typ, file: file, placesOnly: namesOnly || impls, implementations: impls, saysSet: impls && !namesOnly}
			byName[k] = r
			rows = append(rows, r)
		}
		for _, p := range places {
			if !slices.Contains(r.places, p) {
				r.places = append(r.places, p)
			}
		}
		return r
	}
	add := func(rs *model.RuleSet, file string) {
		for _, s := range rs.Sources {
			if b := s.BroadSet(); b != (model.BroadSet{}) {
				r := row(sites.RoleSource, s.Kind, b.Marker, b.Extends, file, "", nil)
				r.placesOnly, r.saysSet = true, true
				r.broad = append(r.broad, b)
				continue
			}
			switch s.Kind {
			case model.KindField:
				row(sites.RoleSource, s.Kind, s.Field, "", file, "", nil)
			case model.KindParamType:
				if s.Type != "" {
					row(sites.RoleSource, s.Kind, "", s.Type, file, "", nil)
				}
			case model.KindCallResult, model.KindParam, model.KindCallbackParam:
				if s.Symbol == "" {
					continue
				}
				row(sites.RoleSource, s.Kind, s.Symbol, "", file, s.Match, sourcePlaces(s, rs.CountsSelfFirst(s.Symbol)))
			}
		}
		for _, s := range rs.Sinks {
			if s.FieldWrite || s.OnReturn {
				r := row(sites.RoleSink, model.KindField, s.Symbol, "", file, "", nil)
				r.wholePath = r.wholePath || s.OnReturn
			} else if s.Symbol != "" {
				row(sites.RoleSink, "", s.Symbol, "", file, s.Match, sinkPlaces(s, rs.CountsSelfFirst(s.Symbol)))
			}
		}
		for _, s := range rs.Sanitizers {
			if s.Symbol != "" {
				row(roleSanitizer, "", s.Symbol, "", file, s.Match, nil)
			}
		}
		for _, p := range rs.Propagators {
			if p.Symbol != "" {
				row(rolePropagator, "", p.Symbol, "", file, p.Match, propagatorPlaces(p, rs.CountsSelfFirst(p.Symbol)))
			}
		}
	}
	for _, rs := range sets {
		if !user(rs) {
			continue
		}
		add(rs, rs.Origin)
		if rs.ByExtends != nil {
			add(rs.ByExtends, rs.Origin)
		}
	}
	said := map[[2]string]bool{}
	for _, r := range rows {
		if r.role != rolePropagator && r.namesFunction() {
			said[[2]string{r.symbol, r.file}] = true
		}
	}
	for _, r := range rows {
		if r.role == rolePropagator && said[[2]string{r.symbol, r.file}] {
			r.placesOnly, r.saysSet = true, false
		}
	}
	// A function that a file says reads configuration is met as any row is. Where another row of the file already tells that
	// the program does not have the name, it is not said twice.
	for _, rs := range sets {
		if !user(rs) {
			continue
		}
		for _, c := range rs.ConfigReads {
			told := slices.ContainsFunc(rows, func(r *userRow) bool {
				return r.symbol == c.Symbol && r.file == rs.Origin && r.namesFunction() && !r.placesOnly
			})
			if !told {
				row(roleConfigRead, "", c.Symbol, "", rs.Origin, "", nil)
			}
		}
	}
	// after the rows of every file, so that a row that is a set's own stays one
	namesOnly = true
	for _, rs := range sets {
		if user(rs) && rs.ByNames != nil {
			add(rs.ByNames, rs.Origin)
		}
	}
	return rows
}

// unmatchedRules lists the source, sink, sanitizer and propagator rules of the rule files that the user gave (-rules, the project's own) that the
// program does not meet: no function of it, call in it or type of a parameter or a local has the name the rule writes, and for a
// field no type of it declares, reads or writes a field of that name (a field that is only declared or written is met, as the type
// of a `type:` row is wherever the program has it; an extractor that lists no declarations, Rust's, has the reads and writes). Such a rule
// finds nothing, and nothing else says so: a name that is spelled as a library shows it (the public path of a Dart library that
// exports it, say) and the program names it where it is defined. What an `extend` of the user's adds to a row is asked too, whichever
// file has the row (model.RuleSet.ByExtends). The built-in rules are not asked: most of them have nothing to meet.
// A `moves: none` of a function of the project whose body is read is listed with BodyRead (bodyReadRows), and a
// `value_from: none` that takes no source away with NoSource (noSourceRows).
// A rule that names no function (a marker, extends:) is listed when its set has none (Kind param; Symbol is the marker's
// glob, Type the base type): no method that a marked interface method is implemented by, or no method of a subtype that
// takes a with_param_type and that exclude_methods leaves. One with `match: implementations` is
// not asked whether the program has the name, but whether it has a function of those the row stands for, as expansions
// counted them (model.Rules.Expand): none is listed (EmptySet), also when the interface method is called, which the row
// still takes. Its arguments are asked, of the calls of the interface method and of the declarations of what implements it. A `/v*` in a name
// stands for a major of a Go module (`/v2` and up; none is not one).
// The names are read through the aliases of the program, as the rules are (model.Rules.Fit). replaced are the names in
// the bodies of the project that were left out: a row that has only those to meet is marked as such.
// A row that meets a function is still listed, with At, for the arguments it names that no declaration and no call of the
// function has (argShape): such a place takes nothing, or for a name of Dart the whole call. facts is what the types say
// of the functions (typeFactsOf).
func unmatchedRules(src ir.Source, sets []*model.RuleSet, user func(*model.RuleSet) bool, replaced progNames, facts typeFacts, withoutNone *model.Rules, expansions []model.Expansion) []report.UnmatchedRule {
	rows := judgedRows(sets, user)
	if len(rows) == 0 || src == nil {
		return nil
	}
	canon := src.Header().CanonType()
	shapes := argShapes{}
	for _, r := range rows {
		if len(r.places) > 0 {
			for _, sym := range facts.namesOf(r, canon) {
				shapes[sym] = &argShape{callNames: map[string]bool{}, declNames: map[string]bool{}}
			}
		}
	}
	names := programNames(src, nil, shapes)
	decls := ir.Declarations{}
	for i := range src.Header().Types {
		decls[string(src.Header().Types[i].ID)] = &src.Header().Types[i]
	}
	empty := emptySets(expansions)
	filled := broadSets(expansions)
	var out []report.UnmatchedRule
	for _, r := range rows {
		met := func(r *userRow, n progNames) bool {
			if r.kind == model.KindField && r.role == sites.RoleSink && !r.wholePath {
				return !misnamed(r.symbol, decls, canon) && n.hasFieldOfPath(r.symbol, canon)
			}
			if r.kind == model.KindField {
				return n.hasField(r.symbol) || n.hasField(sites.CanonFieldKey(canon, r.symbol))
			}
			if r.typ != "" {
				// a type row takes a parameter of exactly its type, so type arguments that no parameter has take nothing
				if model.StripTypeArgs(r.typ) != r.typ {
					return n.hasParamType(r.typ) || n.hasParamType(canon.Canon(r.typ))
				}
				return n.hasType(r.typ) || n.hasType(canon.Canon(r.typ))
			}
			has := func(sym string) bool {
				return n.hasSymbol(sym) || r.kind == model.KindParam && n.hasWrapper(sym)
			}
			return has(r.symbol) || has(canon.CanonPath(r.symbol))
		}
		u := report.UnmatchedRule{Role: r.role, Kind: r.kind, Symbol: r.symbol, Type: r.typ, File: r.file}
		if !r.placesOnly && !met(r, names) {
			u.OnlyInReplacedBodies = met(r, replaced)
			bare := *r
			bare.symbol, bare.typ = model.StripTypeArgs(r.symbol), model.StripTypeArgs(r.typ)
			if (bare.symbol != r.symbol || bare.typ != r.typ) && met(&bare, names) {
				u.WithoutTypeArgs = bare.symbol + bare.typ
			}
			out = append(out, u)
			continue
		}
		if len(r.broad) > 0 {
			u.EmptySet = broadEmpty(r.broad, filled)
		} else if r.saysSet {
			u.EmptySet = empty[r.symbol]
		}
		u.At = missingPlaces(r, shapes, facts.namesOf(r, canon), facts.variadic)
		if len(u.At) > 0 || u.EmptySet != report.NotEmptySet {
			out = append(out, u)
		}
	}
	out = append(out, bodyReadRows(sets, user, names, canon)...)
	out = append(out, noSourceRows(src, noneRows(sets, user), withoutNone, names)...)
	sortUnmatched(out)
	return out
}

// nameUnmatched puts the names of the files into the rows of unmatchedRules, which have those of the sets. They stay in
// order: the numbers of the user's files are in the order of their paths (layerer.compose).
func nameUnmatched(un []report.UnmatchedRule, rules *model.Rules) {
	for i := range un {
		un[i].File = rules.Written(un[i].File)
	}
}

// sortUnmatched sorts the rows by file, role and name.
func sortUnmatched(un []report.UnmatchedRule) {
	sort.SliceStable(un, func(i, j int) bool {
		a, b := un[i], un[j]
		if a.File != b.File {
			return a.File < b.File
		}
		if a.Role != b.Role {
			return a.Role < b.Role
		}
		return a.Symbol+a.Type < b.Symbol+b.Type
	})
}

// emptySets are the names of the rows of match: implementations that the program has no function for.
func emptySets(expansions []model.Expansion) map[string]report.EmptySet {
	out := map[string]report.EmptySet{}
	for _, e := range expansions {
		switch {
		case e.Broad != (model.BroadSet{}):
		case e.Note != "":
			out[e.Symbol] = report.NotExpanded
		case e.Count == 0:
			out[e.Symbol] = report.NoneFits
		}
	}
	return out
}

// broadSets are what expansions made of each marker and extends: set that has a function or that was said to be missing;
// a set that is not there has none (also when nothing was expanded, as for a marker in a program that is not Go).
func broadSets(expansions []model.Expansion) map[model.BroadSet]report.EmptySet {
	out := map[model.BroadSet]report.EmptySet{}
	for _, e := range expansions {
		switch {
		case e.Broad == (model.BroadSet{}):
		case e.Count > 0:
			out[e.Broad] = report.NotEmptySet
		// only what Expand could not make is said where the rules are fitted; what ExpandSubtypes could not is not said
		case e.Note != "" && e.Broad.Marker != "":
			if _, ok := out[e.Broad]; !ok {
				out[e.Broad] = report.NotExpanded
			}
		}
	}
	return out
}

// broadEmpty is whether a row has a function in one of its sets; a row has several when its items pick methods in
// different ways.
func broadEmpty(sets []model.BroadSet, filled map[model.BroadSet]report.EmptySet) report.EmptySet {
	out := report.NoneFits
	for _, b := range sets {
		if e, ok := filled[b]; ok {
			if e == report.NotEmptySet {
				return e
			}
			out = e
		}
	}
	return out
}

// bodyReadRows lists the rows of the user that say only that nothing moves (`moves: none`, with no `calls` and no
// `numeric_moves`) of a function of the project whose body is read. In a direct call the analysis joins what a row says
// with what the body does (internal/taint, callBody), so such a row takes no flow of the body away. A row that moves or
// calls something adds it, and takes effect. The body of a dependency's function, and of a function that
// `bodies.replaced_by_rows` names (it is out of the program), is not joined with the row. A function has one row in the
// user's files, with what their `extend`s add (another is refused), so each row is asked by itself.
func bodyReadRows(sets []*model.RuleSet, user func(*model.RuleSet) bool, names progNames, canon ir.TypeCanon) []report.UnmatchedRule {
	var out []report.UnmatchedRule
	for _, rs := range sets {
		if !user(rs) {
			continue
		}
		for _, p := range rs.Propagators {
			if p.Pure && len(p.Calls) == 0 && len(p.NumericFlows) == 0 && p.Match == "" &&
				(names.hasBody(p.Symbol) || names.hasBody(canon.CanonPath(p.Symbol))) {
				out = append(out, report.UnmatchedRule{Role: rolePropagator, Symbol: p.Symbol, File: rs.Origin, BodyRead: true})
			}
		}
	}
	return out
}

// missingPlaces are the arguments of the row that none of its names (typeFacts.namesOf) has.
func missingPlaces(r *userRow, shapes argShapes, names []string, variadic map[string]bool) []string {
	var found []*argShape
	var isVariadic *bool
	for _, sym := range names {
		if s := shapes[sym]; s != nil && s.found {
			found = append(found, s)
		}
		if v, ok := variadic[sym]; ok {
			isVariadic = &v
		}
	}
	if len(found) == 0 {
		return nil
	}
	var out []string
	for _, p := range r.places {
		at := p.String()
		if !slices.Contains(out, at) && !slices.ContainsFunc(found, func(s *argShape) bool { return s.has(p, isVariadic) }) {
			out = append(out, at)
		}
	}
	sort.Strings(out)
	return out
}

// progNames are what a program calls, takes as a value, defines and holds in the types of its parameters and locals, and the fields it has.
type progNames struct {
	syms  map[string]bool
	types map[string]bool
	// fields are the keys of the field rules (sites.InstrFieldKey), and "Type.*" for each type that has one.
	fields map[string]bool
	// bodies are the symbols of the functions of the project (not of a dependency) whose body is in the program.
	bodies map[string]bool
	// paramTypes are the whole types of the parameters (and of the calls that have one), as a type row is compared with them.
	paramTypes map[string]bool
	// wrappers are the symbols of the wrappers of the project (instanceWrapper), which a parameter source is looked up by
	// with no call (sites.ParamSources reads the symbol of each function).
	wrappers map[string]bool
}

// With keep, only the functions that it takes are read, and not the types and the fields that the program lists apart from them. shapes is
// filled with what is read of the arguments of its names (nil: none).
func programNames(src ir.Source, keep func(ir.Head) bool, shapes argShapes) progNames {
	n := progNames{syms: map[string]bool{}, types: map[string]bool{}, fields: map[string]bool{}, bodies: map[string]bool{}, paramTypes: map[string]bool{}, wrappers: map[string]bool{}}
	canon := src.Header().CanonType()
	addType := func(t ir.TypeID) {
		for _, tok := range typeTokens(string(t)) {
			n.types[tok] = true
		}
	}
	for i, l := 0, src.Len(); i < l; i++ {
		h := src.Head(i)
		if h.Gone || keep != nil && !keep(h) {
			continue
		}
		ref := ir.Ref{ID: h.ID, Seq: i}
		f := ir.Must(src, ref)
		if f.Symbol != "" {
			if !instanceWrapper(f) {
				n.addSymbol(f.Symbol)
			} else if !h.Dep {
				n.wrappers[f.Symbol] = true
			}
			if !h.Dep && !ir.IsMethodWrapper(h.ID) && len(f.Blocks) > 0 {
				for _, s := range symbolNames(f.Symbol) {
					n.bodies[s] = true
				}
			}
		}
		n.addID(f.ID)
		shapes.declared(f)
		// a function that is only passed as a value has no call of its name, and a row of it takes effect where the value is called
		ir.Targets(f, func(id ir.FuncID) {
			if id != "" {
				n.addID(id)
			}
		})
		for _, p := range f.Params {
			addType(p.Type)
			n.addParamType(canon, p.Type)
		}
		for _, lo := range f.Locals {
			addType(lo.Type)
		}
		for bi := range f.Blocks {
			for ii := range f.Blocks[bi].Instrs {
				in := &f.Blocks[bi].Instrs[ii]
				n.addField(sites.InstrFieldKey(canon, f, in))
				if in.Op == ir.OpCall {
					n.addParamType(canon, in.Type)
				}
				if in.Op == ir.OpCall && in.Callee != nil {
					if in.Callee.Symbol != "" {
						n.addSymbol(in.Callee.Symbol)
					}
					// a call that may reach a function has its rows looked up by the function's symbol
					for _, id := range in.Callee.Candidates {
						if c, ok := ir.HeadOf(src, id); ok {
							n.addSymbol(c.Symbol)
						}
					}
					for _, c := range in.Callee.ValueCands {
						n.addSymbol(c.Symbol)
					}
					shapes.called(f, in)
				}
			}
		}
	}
	if keep == nil {
		for _, t := range src.Header().Types {
			addType(t.ID)
			key := sites.TypeKey(canon.Canon(string(t.ID)))
			for _, fd := range t.Fields {
				if key != "" {
					n.addField(key + "." + fd.Name)
				}
			}
		}
	}
	return n
}

// symbolNames are the names that a row can meet a symbol by: the symbol, and for a method of an instance of a generic Go
// type or interface the name without the type arguments, which a row names every instance by.
func symbolNames(sym string) []string {
	if strings.HasPrefix(sym, "(") {
		if s := model.StripTypeArgs(sym); s != sym {
			return []string{sym, s}
		}
	}
	return []string{sym}
}

func (n progNames) addSymbol(sym string) {
	for _, s := range symbolNames(sym) {
		n.syms[s] = true
	}
}

// instanceWrapper reports whether f is a function that go/ssa makes around a method of an instance of a generic type of
// Go (the method with a pointer receiver for one of a value, a method value): unlike the method, its symbol has the type
// arguments of the instance. A row is looked up by it where a call reaches the wrapper, and a parameter source also
// without one.
func instanceWrapper(f *ir.Func) bool {
	sym := model.StripTypeArgs(f.Symbol)
	return ir.LangOf(f.ID) == ir.LangGo && sym != f.Symbol && sym != model.StripTypeArgs(string(f.ID))
}

// addID adds the name that a row meets the function of an ID by. An instance of a generic function or method of Go has
// its type arguments in its ID, and the analysis does not look its rows up by them (model.ClosureName, the symbol of the
// origin), so a row that writes them is not met by the ID.
func (n progNames) addID(id ir.FuncID) {
	name := string(id)
	if ir.LangOf(id) == ir.LangGo {
		name = model.StripTypeArgs(name)
	}
	n.addSymbol(name)
}

func (n progNames) addParamType(canon ir.TypeCanon, t ir.TypeID) {
	if t != "" {
		n.paramTypes[string(t)] = true
		n.paramTypes[canon.Canon(string(t))] = true
	}
}

// hasParamType: the program has a parameter of exactly this type; a `/v*` of it is a major of the module.
func (n progNames) hasParamType(t string) bool { return hasName(n.paramTypes, t) }

// hasWrapper: a wrapper of the project has this symbol; a `/v*` of it is a major of the module.
func (n progNames) hasWrapper(sym string) bool { return hasName(n.wrappers, sym) }

func (n progNames) addField(key string) {
	if key == "" {
		return
	}
	n.fields[key] = true
	n.fields[key[:strings.LastIndexByte(key, '.')]+".*"] = true
}

// hasFieldOfPath: the program has a field on the way of a field sink's path ("pkg.Type.F.G"): where the type ends is not
// written, so each head of the path that ends before a "." is asked.
func (n progNames) hasFieldOfPath(path string, canon ir.TypeCanon) bool {
	for i := range len(path) + 1 {
		if i < len(path) && path[i] != '.' {
			continue
		}
		if head := path[:i]; strings.Contains(head, ".") && (n.hasField(head) || n.hasField(sites.CanonFieldKey(canon, head))) {
			return true
		}
	}
	return false
}

// misnamed: the type at the head of a field sink's path is listed, and the names below it are not the ones that the
// listed types declare (ir.Declarations.Undeclared), so no assignment can be at the place however the program looks.
// Where no listed type is at the head, the types do not tell.
func misnamed(path string, decls ir.Declarations, canon ir.TypeCanon) bool {
	found := false
	for id := range decls {
		i, ok := sites.TypeHead(path, sites.TypeKey(canon.Canon(id)), canon)
		if !ok {
			continue
		}
		if _, _, bad := decls.Undeclared(canon, ir.TypeID(id), strings.Split(path[i+1:], ".")); !bad {
			return false // the path is right for one of the types that it names (`/v*`)
		}
		found = true
	}
	return found
}

// hasField: the program has the field of this key; a `/v*` of it is a major of the module.
func (n progNames) hasField(key string) bool { return hasName(n.fields, key) }

func hasName(set map[string]bool, name string) bool {
	if !strings.Contains(name, model.MajorWildcard) {
		return set[name]
	}
	return anyMatches(name, set)
}

// hasSymbol: the program has a function or a call of this name; a `/v*` of the name is a major of the module.
func (n progNames) hasSymbol(sym string) bool { return hasName(n.syms, sym) }

// hasBody: the body of a function of the project of this name is read; a `/v*` of the name is a major of the module.
func (n progNames) hasBody(sym string) bool { return hasName(n.bodies, sym) }

// hasType: the type, without the pointers, slices and type arguments around it, is one that the program has.
func (n progNames) hasType(t string) bool {
	for _, tok := range typeTokens(t) {
		if strings.Contains(tok, model.MajorWildcard) {
			if anyMatches(tok, n.types) {
				return true
			}
		} else if n.types[tok] {
			return true
		}
	}
	return false
}

// anyMatches: a name of the set is what the pattern names. `/v*` is the major of a Go module as the analysis reads it
// (model.MatchMajor: `/v` and the digits of a major of 2 or more), so a row that the analysis would not apply to a name is not
// counted as met by it: a module without a major in its path (or of v0, v1) does not meet `/v*`.
func anyMatches(pattern string, set map[string]bool) bool {
	for name := range set {
		if model.MatchMajor(pattern, name) {
			return true
		}
	}
	return false
}

// typeTokens are the names in a type written as a string (`*net/http.Request`, `Map<String, pkg#Req>`).
// The `*` of a `/v*` is part of the name, not a pointer.
func typeTokens(t string) []string {
	const hold = "\x00"
	toks := strings.FieldsFunc(strings.ReplaceAll(t, model.MajorWildcard, "/v"+hold), func(r rune) bool {
		switch r {
		case '*', '&', '[', ']', '(', ')', ',', ' ', '{', '}', ';', '<', '>', '?':
			return true
		}
		return false
	})
	for i := range toks {
		toks[i] = strings.ReplaceAll(toks[i], "/v"+hold, model.MajorWildcard)
	}
	return toks
}

// noteUnmatchedRules says on stderr that rules of the user's files met nothing in the program, apart from the ones that
// had something to meet only in a body that was left out, that say `moves: none` of a body that is read, or whose
// `value_from: none` takes no source away. The result is not changed.
func noteUnmatchedRules(w io.Writer, un []report.UnmatchedRule) {
	var typed, nothing, fields, replaced, places, read, unsourced, empty []report.UnmatchedRule
	for _, u := range un {
		if u.NoSource {
			unsourced = append(unsourced, u)
		} else if u.BodyRead {
			read = append(read, u)
		} else if len(u.At) > 0 {
			places = append(places, u)
		} else if u.EmptySet == report.NoneFits {
			empty = append(empty, u)
		} else if u.EmptySet == report.NotExpanded {
			continue // said where the rules were fitted
		} else if u.WithoutTypeArgs != "" {
			typed = append(typed, u)
		} else if u.OnlyInReplacedBodies {
			replaced = append(replaced, u)
		} else if u.Kind == model.KindField {
			fields = append(fields, u)
		} else {
			nothing = append(nothing, u)
		}
	}
	if len(nothing) > 0 {
		fmt.Fprintf(w, "rivus: %d row(s) of your model or rule files met nothing in the program (no function, call or type has that name; a library's public path is not the name the program uses when the extractor does not say it): %s. They are in summary.unmatched_rules\n", len(nothing), listedRules(nothing))
	}
	if len(typed) > 0 {
		fmt.Fprintf(w, "rivus: %d row(s) of your model or rule files write type arguments, and the program has nothing by that name, though it has the name without them: write it without type arguments: %s. They are in summary.unmatched_rules\n", len(typed), listedRules(typed))
	}
	if len(empty) > 0 {
		fmt.Fprintf(w, "rivus: %d row(s) of your model or rule files stand for a set of functions, and no function of the program's own code fits them (a `match: implementations` row still takes the calls of the interface method itself): %s. They are in summary.unmatched_rules\n", len(empty), listedRules(empty))
	}
	if len(fields) > 0 {
		fmt.Fprintf(w, "rivus: %d field row(s) of your model or rule files met no field of the program (the type or its field is not in it: no declaration, read or write of that field of that type that the extractor lists): %s. They are in summary.unmatched_rules\n", len(fields), listedRules(fields))
	}
	if len(places) > 0 {
		fmt.Fprintf(w, "rivus: %d row(s) of your model or rule files name an argument that no declaration or call of the function in the program has, so it is not the one that was meant: %s. They are in summary.unmatched_rules (at)\n", len(places), listedRules(places))
	}
	if len(replaced) > 0 {
		fmt.Fprintf(w, "rivus: %d row(s) of your model or rule files had something to meet only in the bodies that were left out, so they are not applied there: %s. They are in summary.unmatched_rules (only_in_replaced_bodies)\n", len(replaced), listedRules(replaced))
	}
	if len(read) > 0 {
		fmt.Fprintf(w, "rivus: %d row(s) of your model or rule files say `moves: none` of a function of the project whose body is read, so in a direct call the flows of the body remain (the rest of such a row, as used_as, is in effect). To have the rows be all there is, list the function in replaced_by_rows of bodies: %s. They are in summary.unmatched_rules (body_read)\n", len(read), listedRules(read))
	}
	if len(unsourced) > 0 {
		fmt.Fprintf(w, "rivus: %d row(s) of your model or rule files say `value_from: none` of a function and took no source away: no row makes a source of what a call of it gives or of its arguments. A result that comes from the value of the receiver or of an argument is still followed, and this row does not remove it: %s. They are in summary.unmatched_rules (no_source)\n", len(unsourced), listedRules(unsourced))
	}
}

// roleWord is what stderr calls a role. The value of `role` in the JSON is the role itself; a row of a check or of how
// values move is called on stderr by what a model file says it with.
func roleWord(role string) string {
	switch role {
	case roleSanitizer:
		return "check"
	case rolePropagator:
		return "moves"
	}
	return role
}

// listedRules spells out the first unmatchedShown rules of un.
func listedRules(un []report.UnmatchedRule) string {
	var parts []string
	for i, u := range un {
		if i == unmatchedShown {
			parts = append(parts, fmt.Sprintf("... %d more", len(un)-unmatchedShown))
			break
		}
		name := u.Symbol
		if name == "" {
			name = "type " + u.Type
		}
		if len(u.At) > 0 {
			name += " " + strings.Join(u.At, ", ")
			// the row has one line: what else is wrong with it is said there
			if u.EmptySet == report.NoneFits {
				name += ", and no function of the program's own code fits it"
			}
		}
		parts = append(parts, fmt.Sprintf("%s %s (%s)", roleWord(u.Role), name, u.File))
	}
	// the name of a rule file is not checked when it is loaded, and a project chooses those of its own
	return sanitizeForTerminal([]byte(strings.Join(parts, "; ")))
}

// userRuleSet: the rule set is a file that the user gave with -rules, or one that the project brings. The built-in sets, the
// packs and the sets that rivus makes from flags or a query are not.
func userRuleSet(rs *model.RuleSet) bool {
	return rs.From == model.FromUser || rs.From == model.FromProject
}
