package model

import (
	"fmt"
	"path"
	"sort"
	"strings"
)

// DefaultMaxImplementations is the default bound of match: implementations.
// It protects against a rule that expands over an interface implemented
// everywhere. In the code measured so far, the interfaces that taint rules
// are written for have at most about twenty implementations; fmt.Stringer
// had 165.
const DefaultMaxImplementations = 300

// SelfPlaceholder stands, in the method of a row of calls with on, for the name of the class that declares the method
// the call runs.
const SelfPlaceholder = "{Self}"

// OnResolver lists, for the rows of calls with on, the implementations of the methods of the interface that the operand
// on of a function is declared with (Go): the value given to such a parameter is not seen where the call is.
type OnResolver interface {
	OnImplementations(symbol, on string, match func(method string) bool) map[string][]string
}

// expandOn fills the OnImpls of the rows of calls with on. It writes into the rows of the sets, which the rules by
// symbol share, so it runs before any rule is copied.
func (r *Rules) expandOn(res OnResolver) {
	for _, rs := range r.Sets {
		for _, p := range rs.Propagators {
			for i := range p.Calls {
				c := &p.Calls[i]
				if c.On == "" {
					continue
				}
				before, after, self := strings.Cut(c.Method, SelfPlaceholder)
				c.OnImpls = res.OnImplementations(p.Symbol, c.On, func(name string) bool {
					if !self {
						return name == c.Method
					}
					return len(name) >= len(before)+len(after) && strings.HasPrefix(name, before) && strings.HasSuffix(name, after)
				})
			}
		}
	}
}

// SplitInterfaceMethod splits "(pkg.Type).Method" into "pkg.Type" and "Method". The method of a pointer is not one of
// an interface.
func SplitInterfaceMethod(symbol string) (typeStr, method string, ok bool) {
	if !strings.HasPrefix(symbol, "(") || strings.HasPrefix(symbol, "(*") {
		return "", "", false
	}
	end := strings.Index(symbol, ").")
	if end < 0 {
		return "", "", false
	}
	return symbol[1:end], symbol[end+2:], true
}

// Resolver finds the implementations of an interface method.
type Resolver interface {
	// Implementations returns the symbols of the concrete methods that
	// implement the interface method symbol, e.g. "(net/http.Handler).ServeHTTP".
	Implementations(symbol string) ([]string, error)
}

// MarkedMethod is an interface method found by a marker: the symbol, and the
// positions (receiver excluded) of the parameters that are messages.
type MarkedMethod struct {
	Symbol string
	Params []int
}

// MarkerResolver is a Resolver that can also list the methods of the
// interfaces that have a method named by a marker (a glob).
type MarkerResolver interface {
	MarkedMethods(marker string) []MarkedMethod
}

// SubtypeResolver lists the methods of the subtypes of a type that take a
// parameter of another type (the IR of a language with a class hierarchy).
type SubtypeResolver interface {
	SubtypeMethods(super, with string) []MarkedMethod
	CallsFunction(symbol string) bool
}

// CallResolver tells whether the code of the program calls a function.
type CallResolver interface {
	CallsFunction(symbol string) bool
}

// Expansion records what happened to one rule with match: implementations.
type Expansion struct {
	Symbol string `json:"symbol"`
	Role   string `json:"role"` // RoleSource, RoleSink, RoleSanitizer or RolePropagator
	// Count is the number of implementations found.
	Count int `json:"count"`
	Max   int `json:"max"`
	// Limited is true when the expansion was not done because Count > Max.
	// The rule then matches the interface method only, as with match: exact.
	Limited bool `json:"limited,omitempty"`
	// Note explains a rule that could not be expanded at all.
	Note string `json:"note,omitempty"`
	// Missing is true when a marker rule found nothing although the program
	// uses the library it is for: the generated code is probably absent.
	Missing bool `json:"missing,omitempty"`
	// Broad is the set of the marker or extends: rule that this expansion is of (zero: the rule names its function).
	Broad BroadSet `json:"-"`
}

// BroadSet is what a param rule that names no function stands for: the methods of the interfaces with a marked method, or
// those of the subtypes of a type. Rules with the same BroadSet find the same functions.
type BroadSet struct {
	Marker string
	// of extends:, with the with_param_type and exclude_methods of the rule
	Extends, WithParamType, Exclude string
}

// BroadSet is the set that the rule stands for, zero for a rule that names what it is about.
func (s Source) BroadSet() BroadSet {
	switch {
	case s.Kind != KindParam:
	case s.Marker != "":
		return BroadSet{Marker: s.Marker}
	case s.Extends != "":
		return BroadSet{Extends: s.Extends, WithParamType: s.WithParamType, Exclude: strings.Join(s.ExcludeMethods, "\x00")}
	}
	return BroadSet{}
}

// Expand replaces every rule with match: implementations by rules for the
// implementations of the interface method. A rule whose expansion would
// exceed its limit is not expanded at all: a partial expansion would hide
// which part was left out. The outcome of every such rule is returned.
func (r *Rules) Expand(res Resolver, defaultMax int) []Expansion {
	if defaultMax <= 0 {
		defaultMax = DefaultMaxImplementations
	}
	if or, ok := res.(OnResolver); ok {
		r.expandOn(or)
	}
	var out []Expansion
	expand := func(role, symbol string, max int, broad BroadSet, add func(concrete string)) {
		if max <= 0 {
			max = defaultMax
		}
		e := Expansion{Symbol: symbol, Role: role, Max: max, Broad: broad}
		syms, err := res.Implementations(symbol)
		switch {
		case err != nil:
			e.Note = err.Error()
		case len(syms) > max:
			e.Count, e.Limited = len(syms), true
		default:
			e.Count = len(syms)
			for _, c := range syms {
				add(c)
			}
		}
		out = append(out, e)
	}
	for _, rs := range r.Sets {
		for _, s := range rs.sources() {
			if s.Marker != "" && s.Kind == KindParam {
				mr, ok := res.(MarkerResolver)
				if !ok {
					continue
				}
				marked := mr.MarkedMethods(s.Marker)
				if cr, ok := res.(CallResolver); ok && len(marked) == 0 && s.MarkerCall != "" && cr.CallsFunction(s.MarkerCall) {
					out = append(out, Expansion{Symbol: s.Marker, Role: RoleSource, Missing: true, Broad: s.BroadSet(),
						Note: fmt.Sprintf("the program calls %s, but no interface has a method matching %q: the code generated from the service definitions (protoc) has to exist before the analysis (a service generated without the marker is declared in the rules of the project)", s.MarkerCall, s.Marker)})
				}
				for _, m := range marked {
					m, s := m, s
					expand(RoleSource, m.Symbol, s.MaxImplementations, s.BroadSet(), func(c string) {
						cp := s
						cp.Symbol, cp.Match, cp.Marker, cp.Params = c, MatchExact, "", m.Params
						cp.copied = copiedFromBroad
						r.ParamFuncs[c] = append(r.ParamFuncs[c], cp)
					})
				}
				continue
			}
			if s.Match == MatchImplementations && (s.Kind == KindCallResult || s.Kind == KindParam) {
				s := s
				expand(RoleSource, s.Symbol, s.MaxImplementations, BroadSet{}, func(c string) {
					cp := s
					cp.Symbol, cp.Match, cp.copied = c, MatchExact, copiedByMatch
					cp.of = rowFrom{rs, s.Symbol}
					if s.Kind == KindParam {
						r.ParamFuncs[c] = append(r.ParamFuncs[c], cp)
					} else {
						r.CallSources[c] = append(r.CallSources[c], cp)
					}
				})
			}
		}
		for _, s := range rs.sinks() {
			if s.Match == MatchImplementations {
				s := s
				expand(RoleSink, s.Symbol, s.MaxImplementations, BroadSet{}, func(c string) {
					cp := s
					cp.Symbol, cp.Match, cp.of = c, MatchExact, rowFrom{rs, s.Symbol}
					r.Sinks[c] = append(r.Sinks[c], cp)
				})
			}
		}
		for _, s := range rs.sanitizers() {
			if s.Match == MatchImplementations {
				s := s
				expand(RoleSanitizer, s.Symbol, s.MaxImplementations, BroadSet{}, func(c string) {
					cp := s
					cp.Symbol, cp.Match, cp.of = c, MatchExact, rowFrom{rs, s.Symbol}
					r.Sanitizers[c] = append(r.Sanitizers[c], cp)
				})
			}
		}
		for _, p := range rs.Propagators {
			if p.Match == MatchImplementations {
				p := p
				expand(RolePropagator, p.Symbol, p.MaxImplementations, BroadSet{}, func(c string) {
					cp := p
					cp.Symbol, cp.Match, cp.of = c, MatchExact, rowFrom{rs, p.Symbol}
					r.Propagators[c] = append(r.Propagators[c], cp)
				})
			}
		}
	}
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].Symbol != out[j].Symbol {
			return out[i].Symbol < out[j].Symbol
		}
		return out[i].Role < out[j].Role
	})
	r.Expansions = out
	return out
}

// String summarises an expansion for messages.
func (e Expansion) String() string {
	switch {
	case e.Note != "":
		return fmt.Sprintf("%s %s: not expanded (%s)", e.Role, e.Symbol, e.Note)
	case e.Limited:
		return fmt.Sprintf("%s %s: %d implementations exceed the limit %d, not expanded", e.Role, e.Symbol, e.Count, e.Max)
	}
	return fmt.Sprintf("%s %s: expanded to %d implementations", e.Role, e.Symbol, e.Count)
}

// ExpandSubtypes makes the rules with extends: rules for the methods found in
// the program. When the program calls marker_call and nothing is found, the
// generated code is probably missing, and the outcome says so.
func (r *Rules) ExpandSubtypes(res SubtypeResolver) []Expansion {
	var out []Expansion
	for _, rs := range r.Sets {
		for _, s := range rs.Sources {
			if s.Extends == "" || s.Kind != KindParam {
				continue
			}
			found := res.SubtypeMethods(s.Extends, s.WithParamType)
			kept := 0
			for _, m := range found {
				if !excludedMethod(m.Symbol, s.ExcludeMethods) {
					kept++
				}
			}
			if kept == 0 && s.MarkerCall != "" && res.CallsFunction(s.MarkerCall) {
				out = append(out, Expansion{Symbol: s.Extends, Role: RoleSource, Missing: true, Broad: s.BroadSet(),
					Note: fmt.Sprintf("the program calls %s, but no subtype of %s has a method that takes a %s: the code generated from the service definitions (protoc) has to exist before the analysis (a service whose handlers are written otherwise is declared in the rules of the project)", s.MarkerCall, s.Extends, s.WithParamType)})
			}
			for _, m := range found {
				if excludedMethod(m.Symbol, s.ExcludeMethods) {
					continue
				}
				cp := s
				cp.Symbol, cp.Extends, cp.WithParamType, cp.Params = m.Symbol, "", "", m.Params
				cp.Match, cp.copied = MatchExact, copiedFromBroad
				r.ParamFuncs[m.Symbol] = append(r.ParamFuncs[m.Symbol], cp)
			}
			out = append(out, Expansion{Symbol: s.Extends, Role: RoleSource, Count: kept, Broad: s.BroadSet()})
		}
	}
	return out
}

// excludedMethod reports whether the method of the symbol ("uri#Class.name")
// is named by one of the globs.
func excludedMethod(symbol string, globs []string) bool {
	name := symbol
	if i := strings.LastIndex(symbol, "."); i >= 0 {
		name = symbol[i+1:]
	}
	for _, g := range globs {
		if ok, _ := path.Match(g, name); ok {
			return true
		}
	}
	return false
}
