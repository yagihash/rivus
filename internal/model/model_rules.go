package model

import (
	"fmt"
	"slices"
	"sort"
	"strconv"

	"github.com/yagihash/rivus/internal/ir"
)

// AliasArgs gives, for the functions that have a flow with alias, what their result is the same storage as: the receiver
// (SelRecv) or an argument (SelArg, with its Index), counted as every other flow counts them (the receiver is not an argN,
// except in a set with SelfFirst or a row on a function of Rust, where it is arg0 and `recv` means arg0 too). The place among the operands of a call is
// Selector.Operand.
//
// A function that two models give different arguments is an error, and the map has the first
// of them by the name of the symbol (the others are not lost with it: a rule that is wrong costs its own symbol only).
func (r *Rules) AliasArgs() (map[string]Selector, error) {
	out := map[string]Selector{}
	var err0 error
	// in the order of the symbols: the error is for the first symbol by name, the same in every run
	syms := make([]string, 0, len(r.Propagators))
	for sym := range r.Propagators {
		syms = append(syms, sym)
	}
	sort.Strings(syms)
	for _, sym := range syms {
		for _, p := range r.Propagators[sym] {
			for _, f := range p.Flows {
				if !f.Alias {
					continue
				}
				sel, err := ParseSource(f.From) // `arg0[arg1]` is the storage of arg0 too
				if err != nil {
					continue
				}
				at := Selector{Kind: SelArg} // `args` is its first
				switch {
				case sel.Kind == SelArg && !sel.All:
					at.Index = sel.Index
				case sel.Kind == SelRecv && !r.SelfFirst[sym]:
					at.Kind = SelRecv
				}
				// a function has one argument that its result is the same storage as: a second one (in another
				// model of the same symbol, from another rule set) would take the place of the first without a word
				// (two that name the same argument say the same: the rules of two interfaces that one type implements
				// are both copied to its method)
				if was, ok := out[sym]; ok {
					if was != at && err0 == nil {
						err0 = fmt.Errorf("%s: more than one model has an alias flow, and they name different arguments", sym)
					}
					continue
				}
				out[sym] = at
			}
		}
	}
	return out, err0
}

// AliasValueCells gives the symbols whose alias flow names the cell of the values of a map (`arg0[]`): the result is the same storage as
// that cell of the argument, not as the whole argument (the keys stay out of it). The analysis reads it from here, so that no symbol is
// decided by its name; an alias flow of any other cell is refused by validation.
func (r *Rules) AliasValueCells() map[string]bool {
	out := map[string]bool{}
	for sym, ps := range r.Propagators {
		for _, p := range ps {
			for _, f := range p.Flows {
				if !f.Alias {
					continue
				}
				if sel, err := ParseSource(f.From); err == nil && sel.Kind == SelArg && sel.Cell == "[]" && sel.KeyArg == 0 {
					out[sym] = true
				}
			}
		}
	}
	return out
}

// ElementResults gives, for the functions that have a move from the cell of the elements of an operand to the result
// (`recv[] -> result`), those operands: the result is an element of one of them. A move with alias, keep_shape, same_shape or
// channel says by itself what the result is, and so do the sets with SelfFirst (Rust: its references are alias and
// keep_shape): none of them is one of these.
func (r *Rules) ElementResults() map[string][]Selector {
	out := map[string][]Selector{}
	for sym, ps := range r.Propagators {
		if r.SelfFirst[sym] {
			continue
		}
		for _, p := range ps {
			for _, f := range p.Flows {
				if f.Alias || f.KeepShape || f.SameShape || f.SameShapeIfTarget || f.Channel {
					continue
				}
				from, err1 := ParseSource(f.From)
				to, err2 := ParseDest(f.To)
				if err1 != nil || err2 != nil || from.Cell != "[]" || from.KeyArg != 0 || from.Field != "" || from.All ||
					to.Kind != SelResult || to.Index != 0 || to.Cell != "" || to.Part != "" || to.Field != "" {
					continue
				}
				if from.Kind == SelRecv || from.Kind == SelArg {
					if s := (Selector{Kind: from.Kind, Index: from.Index}); !slices.Contains(out[sym], s) {
						out[sym] = append(out[sym], s)
					}
				}
			}
		}
	}
	return out
}

// SharedFields gives, for the functions whose model has shared_fields, the names of the result's fields that are the
// same memory (Propagator.SharedFields), by symbol.
func (r *Rules) SharedFields() map[string]map[string]bool {
	out := map[string]map[string]bool{}
	for sym, ps := range r.Propagators {
		for _, p := range ps {
			for _, f := range p.SharedFields {
				if out[sym] == nil {
					out[sym] = map[string]bool{}
				}
				out[sym][strconv.Itoa(f)] = true
			}
		}
	}
	return out
}

// CountsSelfFirst says whether the positions of a row on the symbol count the receiver as arg0 (Sink.SelfFirst): every row of
// a set with SelfFirst, and a row on a function of Rust of any set. The sinks of the functions that rules name are in
// the set of a rule file, which has no language of its own, so there the name of the function says it.
func (rs *RuleSet) CountsSelfFirst(symbol string) bool {
	return rs.SelfFirst || ir.LangOf(ir.FuncID(symbol)) == ir.LangRust
}

// sources, sinks and sanitizers are the rows of the set with how their positions are counted (CountsSelfFirst), as Merge and
// Expand index them. The rows of the set are not changed.
func (rs *RuleSet) sources() []Source {
	out := slices.Clone(rs.Sources)
	for i := range out {
		out[i].SelfFirst = rs.CountsSelfFirst(out[i].Symbol)
	}
	return out
}

func (rs *RuleSet) sinks() []Sink {
	out := slices.Clone(rs.Sinks)
	for i := range out {
		out[i].SelfFirst = rs.CountsSelfFirst(out[i].Symbol)
	}
	return out
}

func (rs *RuleSet) sanitizers() []Sanitizer {
	out := slices.Clone(rs.Sanitizers)
	for i := range out {
		out[i].SelfFirst = rs.CountsSelfFirst(out[i].Symbol)
	}
	return out
}

// Rules is the merged, indexed view of several rule sets.
type Rules struct {
	// names are what Written gives for the files of Sets.
	names FileNames

	Sets []*RuleSet

	CallSources map[string][]Source // by symbol
	ParamTypes  []Source            // param_type sources
	ParamFuncs  map[string][]Source // param sources, by function symbol
	// CallbackParams are the callback_param sources, by the symbol of the call that is given the function.
	CallbackParams map[string][]Source
	Fields         map[string][]Source // by "pkg.Type.Field"
	Sinks          map[string][]Sink
	// FieldSinks are the sinks that are assignments to a field (Sink.FieldWrite), by their Symbol. They are of no call,
	// so they are apart from Sinks.
	FieldSinks map[string][]Sink
	// ExitSinks are the sinks of the values that an assigned function holds when it returns (Sink.OnReturn), by their
	// Symbol. They are of no call either.
	ExitSinks  map[string][]Sink
	Sanitizers map[string][]Sanitizer
	// SourceChecks are the checks that sources say a value has from the start (Source.Checked). They are with no
	// function; whoever asks what checks there are reads them beside Sanitizers.
	SourceChecks []Sanitizer
	// URLPartsCheck is RuleSet.URLPartsCheck of the sets; it is in SourceChecks too.
	URLPartsCheck *Sanitizer
	// Derived are the labels that a sanitizer with neutralises gives to what it lets through, by name.
	Derived map[string]*DerivedLabel
	// Added are the labels that any sanitizer adds, with neutralises or without.
	Added       map[string]bool
	Propagators map[string][]Propagator
	// Calls are the symbols that have a row of calls in a propagator.
	Calls map[string]bool
	// ReadImpls are the symbols of the propagators of a set with read_impls, and those of RuleSet.ReadImplsOf.
	ReadImpls map[string]bool
	// SelfFirst are the symbols of the propagators of a set with SelfFirst, or of a row on a function of Rust.
	SelfFirst   map[string]bool
	ConfigReads map[string]bool
	// RunsRecv are the symbols of the library functions that run their receiver (runs: receiver).
	RunsRecv map[string]bool
	// RunsRust are the rows of runs that tell what a Rust function of std calls in the code of the program (type_impl, converts_error,
	// held_closures, given_closures), in the order of the rule sets and of the rows.
	RunsRust []RunsRow
	// Roles are the library functions that play a part in a family that an analysis follows (RoleRow), by symbol.
	Roles map[string]RoleRow
	// GlobalsHoldNothing are the package variables that hold nothing for the code that reads them (a rule that says
	// everything, in any set, takes the variable out).
	GlobalsHoldNothing map[string]bool

	// Expansions records what Expand did with match: implementations rules.
	Expansions []Expansion

	// Declared are the packages whose body the models replace, sorted (see BodyReplaced).
	Declared []Declaration
	// DeclaredTypes are the types whose methods the models replace, sorted (see BodyReplacedType).
	DeclaredTypes []TypeDeclaration
	// keptUnits are the units that have a function with a ReadsBody row (SkipsPackage).
	keptUnits map[string]bool
	// outranked are the rows with match: implementations that lost a fact, by their file (preferOwnRows).
	outranked map[setID][]OutrankedRow
	// Verified are the VerifiedVersion records of all the sets, by package.
	Verified []Verified
	declared *declaredSet
	// readAllBodies: see ReadAllBodies.
	readAllBodies bool
	// readUnmodeled: see ReadUnmodeled.
	readUnmodeled bool
	// leftOut: see NoteLeftOut.
	leftOut map[string]string
	// majorsDone: ExpandMajors has been run (a second run would add the rows again).
	majorsDone bool
}

// Merge indexes the rule sets. Order does not matter; entries for the same
// symbol accumulate.
func Merge(sets ...*RuleSet) *Rules { return MergeNamed(FileNames{}, sets...) }

// newRules are rules with no set in them yet.
func newRules() *Rules {
	return &Rules{
		CallSources:    map[string][]Source{},
		Fields:         map[string][]Source{},
		ParamFuncs:     map[string][]Source{},
		CallbackParams: map[string][]Source{},
		Sinks:          map[string][]Sink{},
		FieldSinks:     map[string][]Sink{},
		ExitSinks:      map[string][]Sink{},
		Sanitizers:     map[string][]Sanitizer{},
		Derived:        map[string]*DerivedLabel{},
		Added:          map[string]bool{},
		Propagators:    map[string][]Propagator{},
		Calls:          map[string]bool{},
		ReadImpls:      map[string]bool{},
		SelfFirst:      map[string]bool{},
		ConfigReads:    map[string]bool{},
		RunsRecv:       map[string]bool{},
		Roles:          map[string]RoleRow{},

		GlobalsHoldNothing: map[string]bool{},
	}
}

// addSets indexes the rule sets into the empty r, for Merge. Rules are not added to later: which rows win can depend on all the
// sets, so who learns of more sets merges all of them again.
func (r *Rules) addSets(sets ...*RuleSet) {
	r.Sets = append(r.Sets, sets...)
	// the package variables that a rule of some set says hold everything
	everything := map[string]bool{}
	for _, rs := range sets {
		for _, g := range rs.Globals {
			if g.Holds == HoldsNothing {
				r.GlobalsHoldNothing[g.Symbol] = true
			} else {
				everything[g.Symbol] = true
			}
		}
		if c := rs.URLPartsCheck; c != nil {
			r.URLPartsCheck = c
			r.SourceChecks = append(r.SourceChecks, *c)
			r.addDerived(*c)
		}
		for _, s := range rs.sources() {
			s.of.set = rs
			r.addSourceChecks(s)
			switch s.Kind {
			case KindCallResult:
				r.CallSources[s.Symbol] = append(r.CallSources[s.Symbol], s)
			case KindParamType:
				r.ParamTypes = append(r.ParamTypes, s)
			case KindParam:
				if s.Marker != "" || s.Extends != "" {
					break // expanded over what the program has (Expand, ExpandSubtypes)
				}
				r.ParamFuncs[s.Symbol] = append(r.ParamFuncs[s.Symbol], s)
			case KindField:
				r.Fields[s.Field] = append(r.Fields[s.Field], s)
			case KindCallbackParam:
				r.CallbackParams[s.Symbol] = append(r.CallbackParams[s.Symbol], s)
			}
		}
		for _, s := range rs.sinks() {
			s.of.set = rs
			if s.FieldWrite {
				r.FieldSinks[s.Symbol] = append(r.FieldSinks[s.Symbol], s)
				continue
			}
			if s.OnReturn {
				r.ExitSinks[s.Symbol] = append(r.ExitSinks[s.Symbol], s)
				continue
			}
			r.Sinks[s.Symbol] = append(r.Sinks[s.Symbol], s)
		}
		for _, s := range rs.sanitizers() {
			s.of.set = rs
			r.Sanitizers[s.Symbol] = append(r.Sanitizers[s.Symbol], s)
			r.addDerived(s)
		}
		rs.markReplacing()
		for _, sym := range rs.ReadImplsOf {
			r.ReadImpls[sym] = true
		}
		for _, p := range rs.Propagators {
			p.readImpls, p.selfFirst = rs.ReadImpls, rs.CountsSelfFirst(p.Symbol)
			p.of.set = rs
			r.Propagators[p.Symbol] = append(r.Propagators[p.Symbol], p)
			if len(p.Calls) > 0 {
				r.Calls[p.Symbol] = true
			}
			if p.readImpls {
				r.ReadImpls[p.Symbol] = true
			}
			if p.selfFirst {
				r.SelfFirst[p.Symbol] = true
			}
		}
		for _, c := range rs.ConfigReads {
			r.ConfigReads[c.Symbol] = true
		}
		r.addRoles(rs.Roles)
		for _, c := range rs.Runs {
			switch c.Runs {
			case RunsReceiver:
				r.RunsRecv[c.Symbol] = true
			case RunsTypeImpl, RunsConvertsError, RunsHeldClosures, RunsGivenClosures:
				r.RunsRust = append(r.RunsRust, c)
			}
		}
	}
	for sym := range everything {
		delete(r.GlobalsHoldNothing, sym)
	}
	r.Verified = mergeVerified(r.names, r.Sets)
	r.Declared = mergeDeclarations(r.names, r.Sets)
	r.declared = indexDeclared(r.Declared)
	r.DeclaredTypes = mergeTypeDeclarations(r.names, r.Sets)
	r.keptUnits = keptUnits(r.Propagators)
}

// HoldsNothing reports whether the package variable holds nothing for the code that reads it.
func (r *Rules) HoldsNothing(symbol string) bool { return r != nil && r.GlobalsHoldNothing[symbol] }

// RunsReceiver reports whether the library function runs its receiver: the generator that the receiver is has the edge
// of the call (a row of runs: receiver).
func (r *Rules) RunsReceiver(symbol string) bool { return r != nil && r.RunsRecv[symbol] }

// RunsRustRows are the rows of runs for Rust functions of std (nil rules: none).
func (r *Rules) RunsRustRows() []RunsRow {
	if r == nil {
		return nil
	}
	return r.RunsRust
}

// ReadsImpls reports whether the code of the project's own implementations of the
// method is read as well as the model applied (read_impls).
func (r *Rules) ReadsImpls(symbol string) bool { return r.ReadImpls[symbol] }

// CallRowAt is a row of calls of a model: the propagator that has it, and its place in the propagator.
type CallRowAt struct {
	Prop  *Propagator
	Index int
}

// Row is the row.
func (c CallRowAt) Row() CallRow { return c.Prop.Calls[c.Index] }

// CallRowsOf are the rows of calls of the models of the symbol, in the order of the models.
func (r *Rules) CallRowsOf(symbol string) []CallRowAt {
	if r == nil || symbol == "" || !r.Calls[symbol] {
		return nil
	}
	var out []CallRowAt
	for i := range r.Propagators[symbol] {
		p := &r.Propagators[symbol][i]
		for j := range p.Calls {
			out = append(out, CallRowAt{p, j})
		}
	}
	return out
}

// HasModel reports whether the symbol has a sanitizer or propagator model,
// which replaces the analysis of the body of a function of a dependency (a function of the project is read as well).
func (r *Rules) HasModel(symbol string) bool {
	return len(r.Sanitizers[symbol]) > 0 || len(r.Propagators[symbol]) > 0
}

// KeepsBody reports whether a row of the symbol is kept by read_anyway (FlowsUnlessBody): the body is read where there
// is one, that of a dependency included.
func (r *Rules) KeepsBody(symbol string) bool {
	return slices.ContainsFunc(r.Propagators[symbol], func(p Propagator) bool { return p.FlowsUnlessBody })
}

// Symbols returns every symbol mentioned by a rule, sorted. It is used to
// report which rules matched nothing.
func (r *Rules) Symbols() []string {
	set := map[string]bool{}
	for s := range r.CallSources {
		set[s] = true
	}
	for s := range r.Sinks {
		set[s] = true
	}
	for s := range r.Sanitizers {
		set[s] = true
	}
	for s := range r.Propagators {
		set[s] = true
	}
	out := make([]string, 0, len(set))
	for s := range set {
		out = append(out, s)
	}
	sort.Strings(out)
	return out
}
