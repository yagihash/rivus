package model

import (
	"fmt"
	"strconv"
	"strings"
	"unicode"
)

func (p Provenance) validate(what string) error {
	if len(p.Decision) > 0 && p.Origin != OriginGenerated {
		return fmt.Errorf("%s: decision is for the rows of origin generated (got origin %q)", what, p.Origin)
	}
	switch p.Origin {
	case OriginBuiltin, OriginHuman:
		return nil
	case OriginGenerated:
		if err := p.Decision.validate(what); err != nil {
			return err
		}
		return nil
	case OriginLLM:
		var missing []string
		if p.DecidedAt == "" {
			missing = append(missing, "decided_at")
		}
		if p.Rationale == "" {
			missing = append(missing, "rationale")
		}
		if p.ModelVersion == "" {
			missing = append(missing, "model_version")
		}
		if len(missing) > 0 {
			return fmt.Errorf("%s: a rule decided by an LLM needs %s", what, strings.Join(missing, ", "))
		}
		return nil
	}
	return fmt.Errorf("%s: unknown origin %q (want %s, %s, %s or %s)", what, p.Origin, OriginBuiltin, OriginHuman, OriginLLM, OriginGenerated)
}

// checkFields refuses the fields that the kind of a source does not read.
func (s *Source) checkFields(what string) error {
	var bad []string
	has := func(name string, set bool) {
		if set {
			bad = append(bad, name)
		}
	}
	if s.Kind != KindCallbackParam {
		has("operand", s.Operand != nil)
		has("from", s.From != nil)
		has("to", s.To != nil)
	}
	if s.Kind != KindField && s.Kind != KindParam && s.Kind != KindParamType {
		has("by_specificity", s.BySpecificity)
	}
	if s.Kind != KindParam || !s.BySpecificity {
		has("args_count_recv", s.ArgsCountRecv)
	}
	if s.Kind != KindParamType {
		has("siblings", s.Siblings)
	}
	if s.Kind != KindParamType || !s.Siblings {
		has("siblings_func", !s.SiblingsFunc.IsZero())
	}
	switch s.Kind {
	case KindCallbackParam:
		has("type", s.Type != "")
		has("field", s.Field != "")
		has("params", len(s.Params) > 0)
		has("recv", s.Recv)
		has("out", len(s.Out) > 0)
		has("marker", s.Marker != "")
		has("extends", s.Extends != "")
		has("with_param_type", s.WithParamType != "")
		has("exclude_methods", len(s.ExcludeMethods) > 0)
		has("marker_call", s.MarkerCall != "")
		has("match", s.Match != "")
	case KindCallResult:
		has("type", s.Type != "")
		has("field", s.Field != "")
		has("params", len(s.Params) > 0)
		has("marker", s.Marker != "")
		has("extends", s.Extends != "")
		has("with_param_type", s.WithParamType != "")
		has("exclude_methods", len(s.ExcludeMethods) > 0)
		has("marker_call", s.MarkerCall != "")
	case KindParamType, KindField:
		has("symbol", s.Symbol != "")
		has("params", len(s.Params) > 0)
		has("recv", s.Recv)
		has("out", len(s.Out) > 0)
		has("marker", s.Marker != "")
		has("extends", s.Extends != "")
		has("with_param_type", s.WithParamType != "")
		has("exclude_methods", len(s.ExcludeMethods) > 0)
		has("marker_call", s.MarkerCall != "")
		// only a call_result and a param are expanded to their implementations
		has("match: implementations", s.Match == MatchImplementations)
		if s.Kind == KindParamType {
			has("field", s.Field != "")
		} else {
			has("type", s.Type != "")
		}
	case KindParam:
		has("out", len(s.Out) > 0)
		has("type", s.Type != "")
		has("field", s.Field != "")
	}
	if len(bad) > 0 {
		return fmt.Errorf("%s: kind %s does not use %s", what, s.Kind, strings.Join(bad, ", "))
	}
	return nil
}

func (rs *RuleSet) validate() error {
	if err := rs.validateReplacesBodies(); err != nil {
		return err
	}
	if err := rs.validateBodyReplaced(); err != nil {
		return err
	}
	if err := rs.validateBodyReplacedTypes(); err != nil {
		return err
	}
	if err := rs.validateVerified(); err != nil {
		return err
	}
	if err := rs.validatePack(); err != nil {
		return err
	}
	if err := rs.validateRejected(); err != nil {
		return err
	}
	if err := rs.validateDeferred(); err != nil {
		return err
	}
	if err := rs.validateAdoptRules(); err != nil {
		return err
	}
	checkMatch := func(m, sym, what string) error {
		switch m {
		case "", MatchExact:
			return nil
		case MatchImplementations:
			// the implementations are found for the symbol as it is written, and /v* is not a package that is loaded: the rows for the majors of
			// the module are written one by one
			if HasMajorWildcard(sym) {
				return fmt.Errorf("%s: match: implementations does not take /v* in the symbol %q (write the symbol with the major of the module)", what, sym)
			}
			return nil
		}
		return fmt.Errorf("%s: unknown match %q", what, m)
	}
	for i := range rs.Sources {
		s := &rs.Sources[i]
		if s.Kind == "" {
			s.Kind = KindCallResult
		}
		what := fmt.Sprintf("sources[%d]", i)
		if err := s.Provenance.validate(what); err != nil {
			return err
		}
		if err := checkMatch(s.Match, s.Symbol, what); err != nil {
			return err
		}
		if len(s.Labels) == 0 && !(s.BySpecificity && (s.Kind == KindField || s.Kind == KindParam)) {
			return fmt.Errorf("%s: labels is required", what)
		}
		if err := checkLabelNames(s.Labels, what+": labels"); err != nil {
			return err
		}
		// a field that the kind does not read is a rule that does not do what it says: refused, not ignored
		if err := s.checkFields(what); err != nil {
			return err
		}
		switch s.Kind {
		case KindCallResult:
			if s.Symbol == "" {
				return fmt.Errorf("%s: symbol is required for kind %s", what, s.Kind)
			}
			if err := checkSymbol(s.Symbol, what); err != nil {
				return err
			}
			for _, o := range s.Out {
				if o < 0 {
					return fmt.Errorf("%s: out: %d is not an argument position", what, o)
				}
			}
		case KindCallbackParam:
			if s.Symbol == "" {
				return fmt.Errorf("%s: symbol is required for kind %s", what, s.Kind)
			}
			if err := checkSymbol(s.Symbol, what); err != nil {
				return err
			}
			if s.Operand == nil || *s.Operand < 0 {
				return fmt.Errorf("%s: operand is required for kind %s, a position of the call (0 is the first, the receiver is not counted)", what, s.Kind)
			}
			if s.From != nil && *s.From < 0 {
				return fmt.Errorf("%s: from: %d is not a parameter position", what, *s.From)
			}
			if s.To != nil && (*s.To < 0 || (s.From != nil && *s.To < *s.From)) {
				return fmt.Errorf("%s: to: %d is not a parameter position at or after from", what, *s.To)
			}
		case KindParamType:
			if s.Type == "" {
				return fmt.Errorf("%s: type is required for kind %s", what, s.Kind)
			}
			if err := CheckMajorWildcard(s.Type, what+": type"); err != nil {
				return err
			}
		case KindField:
			if s.Field == "" {
				return fmt.Errorf("%s: field is required for kind %s", what, s.Kind)
			}
			if err := CheckMajorWildcard(s.Field, what+": field"); err != nil {
				return err
			}
		case KindParam:
			if s.Extends != "" {
				if s.Symbol != "" || s.Marker != "" || s.WithParamType == "" {
					return fmt.Errorf("%s: extends goes with with_param_type, and no symbol or marker", what)
				}
				break
			}
			if s.Marker != "" {
				if s.Symbol != "" || s.Match != MatchImplementations {
					return fmt.Errorf("%s: marker goes with match: implementations and no symbol", what)
				}
				break
			}
			if s.Symbol == "" {
				return fmt.Errorf("%s: symbol is required for kind %s", what, s.Kind)
			}
			if err := checkSymbol(s.Symbol, what); err != nil {
				return err
			}
			if len(s.Params) == 0 && !s.Recv && !(s.BySpecificity && len(s.Labels) == 0) {
				return fmt.Errorf("%s: kind %s needs params or recv", what, s.Kind)
			}
			for _, o := range s.Params {
				if o < 0 {
					return fmt.Errorf("%s: params: %d is not a parameter position", what, o)
				}
			}
		default:
			return fmt.Errorf("%s: unknown kind %q", what, s.Kind)
		}
	}
	for i, s := range rs.Sinks {
		what := fmt.Sprintf("sinks[%d]", i)
		if err := s.Provenance.validate(what); err != nil {
			return err
		}
		if s.Symbol == "" {
			return fmt.Errorf("%s: symbol is required", what)
		}
		if err := checkSymbol(s.Symbol, what); err != nil {
			return err
		}
		if err := checkMatch(s.Match, s.Symbol, what); err != nil {
			return err
		}
		for _, a := range s.Args {
			if a < 0 {
				return fmt.Errorf("%s: args: %d is not an argument position (the receiver is recv: true)", what, a)
			}
		}
		for _, n := range s.Named {
			if err := checkParamName(n, what+": named"); err != nil {
				return err
			}
		}
		if !s.Varargs.Empty() && s.Field != "" {
			return fmt.Errorf("%s: field is for one position of args or recv, not with varargs (say the part in parts)", what)
		}
		if err := validateSinkParts(&s, what); err != nil {
			return err
		}
		if c := s.WhenArgType; c != nil {
			if c.Arg < 0 {
				return fmt.Errorf("%s: when_arg_type: arg %d is not an argument position (the receiver is recv: true)", what, c.Arg)
			}
			if c.Recv && c.Arg != 0 {
				return fmt.Errorf("%s: when_arg_type: recv: true is the condition on the receiver, and arg %d is not read", what, c.Arg)
			}
			if len(c.Types) == 0 {
				return fmt.Errorf("%s: when_arg_type needs types: without them the condition never holds and the sink never applies", what)
			}
		}
		if c := s.UnlessArgEntry; c != nil {
			if (c.Arg == nil) == (c.Named == "") {
				return fmt.Errorf("%s: unless_arg_entry: say the argument by arg (a position) or by named, one of the two", what)
			}
			if c.Arg != nil && *c.Arg < 0 {
				return fmt.Errorf("%s: unless_arg_entry: arg %d is not an argument position", what, *c.Arg)
			}
			if c.Named != "" {
				if err := checkParamName(c.Named, what+": unless_arg_entry: named"); err != nil {
					return err
				}
			}
			if c.Key == "" {
				return fmt.Errorf("%s: unless_arg_entry needs key", what)
			}
			if len(c.Values) == 0 {
				return fmt.Errorf("%s: unless_arg_entry needs values: without them the condition never holds", what)
			}
			for _, v := range c.Values {
				if v == "" || v == "*" {
					return fmt.Errorf("%s: unless_arg_entry: values: %q matches nothing useful (a suffix is *text)", what, v)
				}
				if c.MediaType && v != strings.ToLower(v) {
					return fmt.Errorf("%s: unless_arg_entry: values: %q is compared in lower case (media_type), write it so", what, v)
				}
			}
		}
		if c := s.UnlessArgValue; c != nil {
			if c.Arg < 0 {
				return fmt.Errorf("%s: unless_arg_value: arg %d is not an argument position", what, c.Arg)
			}
			if err := checkValueList(c.Values, c.MediaType, what+": unless_arg_value"); err != nil {
				return err
			}
		}
		if c := s.UnlessHeaderSet; c != nil {
			if c.Recv == (c.Arg != nil) {
				return fmt.Errorf("%s: unless_header_set: say the object by recv: true or by arg (a position), one of the two", what)
			}
			if c.Arg != nil && *c.Arg < 0 {
				return fmt.Errorf("%s: unless_header_set: arg %d is not an argument position", what, *c.Arg)
			}
			if c.Via == "" || c.Set == "" || c.Key == "" {
				return fmt.Errorf("%s: unless_header_set needs via, set and key", what)
			}
			if err := checkValueList(c.Values, c.MediaType, what+": unless_header_set"); err != nil {
				return err
			}
		}
	}
	for i, s := range rs.Sanitizers {
		what := fmt.Sprintf("sanitizers[%d]", i)
		if err := s.Provenance.validate(what); err != nil {
			return err
		}
		if s.Symbol == "" {
			return fmt.Errorf("%s: symbol is required", what)
		}
		if err := checkSymbol(s.Symbol, what); err != nil {
			return err
		}
		if len(s.Drops) == 0 {
			return fmt.Errorf("%s: drops is required", what)
		}
		if err := checkLabelNames(s.Drops, what+": drops"); err != nil {
			return err
		}
		if err := checkLabelNames(s.Adds, what+": adds"); err != nil {
			return err
		}
		if s.Neutralises != nil {
			if len(s.Adds) == 0 {
				return fmt.Errorf("%s: neutralises needs adds (the label that the value has after the sanitizer, which a sink of another category accepts)", what)
			}
			for _, d := range s.Drops {
				if d == "*" {
					return fmt.Errorf("%s: neutralises cannot be written with drops: [\"*\"] (name the labels that are dropped)", what)
				}
			}
			for _, c := range *s.Neutralises {
				if c == "" {
					return fmt.Errorf("%s: neutralises has an empty category", what)
				}
			}
		}
		if err := checkMatch(s.Match, s.Symbol, what); err != nil {
			return err
		}
		if s.Match == MatchImplementations && !s.AllowSanitizerExpansion {
			return fmt.Errorf("%s: match: implementations on a sanitizer needs allow_sanitizer_expansion: true "+
				"(a sanitizer that matches too much hides real flows)", what)
		}
		if err := validateFlows(s.Flows, what); err != nil {
			return err
		}
	}
	for i, c := range rs.ConfigReads {
		if err := c.Provenance.validate(fmt.Sprintf("config_reads[%d]", i)); err != nil {
			return err
		}
		if c.Symbol == "" {
			return fmt.Errorf("config_reads[%d]: symbol is required", i)
		}
		if err := checkSymbol(c.Symbol, fmt.Sprintf("config_reads[%d]", i)); err != nil {
			return err
		}
	}
	for i, c := range rs.Roles {
		what := fmt.Sprintf("roles[%d]", i)
		if err := c.Provenance.validate(what); err != nil {
			return err
		}
		if c.Symbol == "" {
			return fmt.Errorf("%s: symbol is required", what)
		}
		if err := checkSymbol(c.Symbol, what); err != nil {
			return err
		}
		if err := validateRole(c, what); err != nil {
			return err
		}
	}
	for i, c := range rs.Runs {
		what := fmt.Sprintf("runs[%d]", i)
		if err := c.Provenance.validate(what); err != nil {
			return err
		}
		if c.Symbol == "" {
			return fmt.Errorf("%s: symbol is required", what)
		}
		if err := checkSymbol(c.Symbol, what); err != nil {
			return err
		}
		if err := validateRuns(c, what); err != nil {
			return err
		}
	}
	aliased := map[string]bool{}
	for i, g := range rs.Globals {
		what := fmt.Sprintf("globals[%d]", i)
		if err := g.Provenance.validate(what); err != nil {
			return err
		}
		if g.Symbol == "" {
			return fmt.Errorf("%s: symbol is required", what)
		}
		if err := checkSymbol(g.Symbol, what); err != nil {
			return err
		}
		if g.Holds != HoldsNothing && g.Holds != HoldsEverything {
			return fmt.Errorf("%s: holds is %q (want %s or %s)", what, g.Holds, HoldsNothing, HoldsEverything)
		}
	}
	for i, p := range rs.Propagators {
		what := fmt.Sprintf("propagators[%d]", i)
		if err := p.Provenance.validate(what); err != nil {
			return err
		}
		if p.Symbol == "" {
			return fmt.Errorf("%s: symbol is required", what)
		}
		if err := checkSymbol(p.Symbol, what); err != nil {
			return err
		}
		if len(p.Flows) == 0 && !p.Pure && len(p.Calls) == 0 {
			return fmt.Errorf("%s: flows is required (or pure: true when nothing flows, or calls)", what)
		}
		if err := p.validateCalls(what); err != nil {
			return err
		}
		if len(p.Flows) > 0 && p.Pure {
			return fmt.Errorf("%s: pure: true and flows contradict each other", what)
		}
		if p.FlowsUnlessBody && (len(p.NumericFlows) > 0 || len(p.Calls) > 0) {
			return fmt.Errorf("%s: flows_unless_body leaves a callee whose body is read to that body alone, so it cannot have numeric_flows or calls (they would be applied there)", what)
		}
		// pure, reorders and boundary are applied to a callee whose body is read too (the engine reads them before flows_unless_body),
		// so a row that says them with flows_unless_body would contradict it. The cut of a model that is not a built-in one is only
		// recorded for the call (suppressedByCut) and changes nothing that flows, so it is not refused here.
		if p.FlowsUnlessBody && (p.Pure || p.Reorders || p.Boundary != "") {
			return fmt.Errorf("%s: flows_unless_body leaves a callee whose body is read to that body alone, so it cannot have pure, reorders or boundary (they would be applied there)", what)
		}
		if len(p.SharedFields) > 0 {
			if err := ValidateSharedFields(p.SharedFields, what); err != nil {
				return err
			}
		}
		if p.Boundary != "" && p.Boundary != BoundaryStoredData {
			return fmt.Errorf("%s: unknown boundary %q (stored_data)", what, p.Boundary)
		}
		if err := checkMatch(p.Match, p.Symbol, what); err != nil {
			return err
		}
		if err := validateFlows(p.Flows, what); err != nil {
			return err
		}
		if err := validateFlows(p.NumericFlows, what+".numeric_flows"); err != nil {
			return err
		}
		for _, f := range p.Flows {
			if f.Alias {
				if aliased[p.Symbol] {
					return fmt.Errorf("%s: %s has another model with an alias flow: a function has one", what, p.Symbol)
				}
				aliased[p.Symbol] = true
			}
		}
	}
	return nil
}

// validateCalls checks the rows of calls, and that a row that returns something has a way to carry it
// when the function that is called cannot be told: with and ret, or flows that say it.
func (p *Propagator) validateCalls(what string) error {
	for i, c := range p.Calls {
		w := fmt.Sprintf("%s.calls[%d]", what, i)
		pos := func(field, text string, results bool) (Selector, error) {
			sel, err := ParseSelector(text)
			if err != nil || sel.All || (sel.Kind == SelResult && !results) {
				hint := ""
				if text == "none" {
					switch {
					case strings.HasPrefix(field, "with["):
						hint = "; to pass nothing write {param: N, from: none}"
					case field == "ret":
						hint = "; leave ret out when the result is dropped"
					case field == "throw":
						hint = "; leave throw out and it is thrown out of the caller"
					}
				}
				return sel, fmt.Errorf("%s.%s: %q is not a position (recv or argN%s)%s", w, field, text, map[bool]string{true: ", resultN", false: ""}[results], hint)
			}
			return sel, nil
		}
		if (c.Fn == "") == (c.Method == "") {
			return fmt.Errorf("%s: exactly one of fn (the argument that is called) and method (the method of the receiver's trait that is called) is required", w)
		}
		if c.On != "" {
			if c.Method == "" {
				return fmt.Errorf("%s.on: it says the operand whose method is called, so it is written with method", w)
			}
			if _, err := pos("on", c.On, false); err != nil {
				return err
			}
			// as with match: implementations, what an interface method is implemented by is looked up for the symbol as written
			if HasMajorWildcard(p.Symbol) {
				return fmt.Errorf("%s.on: a row with on does not take /v* in the symbol %q (write the symbol with the major of the module)", w, p.Symbol)
			}
		}
		if strings.Contains(c.Method, SelfPlaceholder) && c.On == "" {
			return fmt.Errorf("%s.method: %s is for a row with on", w, SelfPlaceholder)
		}
		if c.SelfStripSuffix != "" && !strings.Contains(c.Method, SelfPlaceholder) {
			return fmt.Errorf("%s.self_strip_suffix: it is for a method with %s", w, SelfPlaceholder)
		}
		if c.Method != "" {
			for _, r := range strings.ReplaceAll(c.Method, SelfPlaceholder, "") {
				if !(r == '_' || (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9')) {
					return fmt.Errorf("%s.method: %q is not a method name", w, c.Method)
				}
			}
			if c.Ret != "" || c.Throw != "" || len(c.Writes) > 0 || c.Mode != "" {
				return fmt.Errorf("%s: a row with a method calls it as a call is: ret, throw, writes and mode are not for it", w)
			}
		} else if _, err := pos("fn", c.Fn, false); err != nil {
			return err
		}
		for j, x := range c.With {
			if x == "" {
				continue
			}
			// a cell of what an operand holds (`recv[]`: the values of a map) fills a parameter of a callback that a row of fn calls
			if sel, err := ParseSource(x); err == nil && sel.Cell != "" {
				if c.Method != "" {
					return fmt.Errorf("%s.with[%d]: %q: a row with a method takes whole operands, not a cell", w, j, x)
				}
				if _, err := pos(fmt.Sprintf("with[%d]", j), strings.TrimSuffix(x, sel.Cell), false); err != nil {
					return err
				}
				continue
			}
			if _, err := pos(fmt.Sprintf("with[%d]", j), x, false); err != nil {
				return err
			}
		}
		if c.Ret != "" {
			// a cell of a collection (`recv[]`: what a map holds as values) is a place that a result is written to
			if sel, err := ParseDest(c.Ret); err == nil && sel.Cell != "" {
				if sel.Content || sel.Kind == SelResult {
					return fmt.Errorf("%s.ret: %q is not a position", w, c.Ret)
				}
				// the collection is a position like any other: the same check as for a ret that is not a cell (recv or argN)
				if _, err := pos("ret", strings.TrimSuffix(c.Ret, sel.Cell), false); err != nil {
					return err
				}
			} else if _, err := pos("ret", c.Ret, true); err != nil {
				return err
			}
		}
		if c.Throw != "" {
			if _, err := pos("throw", c.Throw, true); err != nil {
				return err
			}
		}
		for k, x := range c.Writes {
			if k < 0 {
				return fmt.Errorf("%s.writes: %d is not a parameter position", w, k)
			}
			if _, err := pos(fmt.Sprintf("writes[%d]", k), x, true); err != nil {
				return err
			}
		}
		switch c.CheckedBy {
		case "", CallsCheckedByCell:
		default:
			return fmt.Errorf("%s.checked_by: %q (want cell, or nothing)", w, c.CheckedBy)
		}
		if c.CheckedBy != p.Calls[0].CheckedBy {
			return fmt.Errorf("%s.checked_by: the rows of one function say the same (the first row says %q)", w, p.Calls[0].CheckedBy)
		}
		if c.Params != nil && *c.Params < 0 {
			return fmt.Errorf("%s.params: %d (the number of parameters of the callback: 0 or more)", w, *c.Params)
		}
		switch c.Mode {
		case "", CallModeCall, CallModeGo, CallModeDefer:
		default:
			return fmt.Errorf("%s.mode: %q (want call, go or defer)", w, c.Mode)
		}
		// a row that returns something is a flow when its function cannot be told: it has to have one,
		// from the row or written (an approximation that errs towards finding). A callback that runs on its own
		// has none (its return is read only when the function is known: DerivedFlows)
		background := c.Mode == CallModeGo || c.Mode == CallModeDefer
		if c.Ret != "" && !background && len(p.DerivedFlows(i)) == 0 && len(p.Flows) == 0 {
			return fmt.Errorf("%s: ret needs with (what goes in comes out when the function is not known), or flows that say where the result comes from", w)
		}
	}
	return nil
}

// checkSymbol rejects a symbol with a space around it: it is a mistake that no call has the symbol of, and the
// rule would silently not apply.
func checkSymbol(sym, what string) error {
	if sym != strings.TrimSpace(sym) {
		return fmt.Errorf("%s: symbol %q has a space around it", what, sym)
	}
	return CheckMajorWildcard(sym, what)
}

func validateFlows(flows []Flow, what string) error {
	aliases := 0
	for i, f := range flows {
		if f.Alias {
			if aliases++; aliases > 1 {
				return fmt.Errorf("%s.flows[%d]: a model has at most one flow with alias (the result is the same storage as one argument)", what, i)
			}
		}
		src, err := ParseSource(f.From)
		if err != nil {
			return fmt.Errorf("%s.flows[%d].from: %w", what, i, err)
		}
		// `arg0[]` is the cell of the values of a map: a model whose alias flow starts from it hands out a shared view of the
		// values, not of the keys; the other cells have no alias of their own
		if f.Alias && src.Cell != "" && src.Cell != "[]" && src.KeyArg == 0 {
			return fmt.Errorf("%s.flows[%d]: alias needs the whole argument, not a cell of it", what, i)
		}
		to, err := ParseDest(f.To)
		if err != nil {
			return fmt.Errorf("%s.flows[%d].to: %w", what, i, err)
		}
		if (src.Kind == SelVararg || to.Kind == SelVararg) && (f.KeepShape || f.Alias || f.SameShape || f.SameShapeIfTarget || f.Channel) {
			return fmt.Errorf("%s.flows[%d]: varargs and varargN go with a plain flow, not with keep_shape, same_shape, same_shape_if_target, alias or channel", what, i)
		}
		if f.Alias && src.Kind == SelRecv && src.KeyArg != 0 {
			return fmt.Errorf("%s.flows[%d]: alias needs the whole argument, not a part of the receiver", what, i)
		}
		if (f.KeepShape || f.Alias) && to.Field != "" {
			return fmt.Errorf("%s.flows[%d]: keep_shape and alias go with the whole result, not a field of it", what, i)
		}
		if (f.KeepShape || f.Alias || f.SameShape || f.Channel) && (to.Part != "" || src.Part != "") {
			return fmt.Errorf("%s.flows[%d]: a named part goes with a plain flow, not with keep_shape, same_shape, alias or channel", what, i)
		}
		if f.Bare && (f.KeepShape || f.Alias || f.SameShape || f.SameShapeIfTarget || f.Channel || src.Part != "") {
			return fmt.Errorf("%s.flows[%d]: bare goes with a plain flow, not with keep_shape, same_shape, same_shape_if_target, alias, channel or a named part of the source", what, i)
		}
		if f.ErrorOperands != "" {
			if f.ErrorOperands != ErrorOperandsBare && f.ErrorOperands != ErrorOperandsParts {
				return fmt.Errorf("%s.flows[%d]: error_operands is %q or %q, not %q", what, i, ErrorOperandsBare, ErrorOperandsParts, f.ErrorOperands)
			}
			if src.Kind != SelArg || !src.All || f.Bare || f.KeepShape || f.Alias || f.SameShape || f.SameShapeIfTarget || f.Channel {
				return fmt.Errorf("%s.flows[%d]: error_operands goes with a plain flow from args", what, i)
			}
			if f.ErrorOperands == ErrorOperandsParts && to.Part == "" {
				return fmt.Errorf("%s.flows[%d]: error_operands %q goes with a named part of the destination", what, i, ErrorOperandsParts)
			}
		}
		if f.SameShape && (f.KeepShape || f.Alias || f.Channel || to.Field != "" || to.Cell != "" || to.Content || (to.Kind != SelResult && to.Kind != SelArg && to.Kind != SelRecv)) {
			return fmt.Errorf("%s.flows[%d]: same_shape goes with the whole result or the whole of an argument, and not with keep_shape, alias or channel", what, i)
		}
		if f.SameShapeIfTarget && (f.SameShape || f.KeepShape || f.Alias || f.Channel || to.Kind != SelArg || to.Field != "" || to.Cell != "" || to.Content) {
			return fmt.Errorf("%s.flows[%d]: same_shape_if_target goes with the whole of an argument, and not with same_shape, keep_shape, alias or channel", what, i)
		}
		if f.ThroughPointer && !f.KeepShape {
			return fmt.Errorf("%s.flows[%d]: through_pointer goes with keep_shape", what, i)
		}
		// applyFlows reads through the pointer only while it keeps the shape into a result, and then into one: with another
		// destination the key is not read, and results would get what the pointer refers to in the first result alone
		if f.ThroughPointer && (to.Kind != SelResult || to.All) {
			return fmt.Errorf("%s.flows[%d]: through_pointer goes with one result (to: result or resultN), not %q: what the pointer refers to is read into one result only (an argument or the receiver does not get it, and of results only the first would)", what, i, f.To)
		}
		if f.KeepShape && to.Cell != "" {
			return fmt.Errorf("%s.flows[%d]: keep_shape goes with the whole destination, not a cell of it", what, i)
		}
		if f.Alias {
			if to.Kind != SelResult || to.All || to.Cell != "" {
				return fmt.Errorf("%s.flows[%d]: alias goes with to: result", what, i)
			}
			from, _ := ParseSource(f.From)
			if from.Kind == SelResult {
				return fmt.Errorf("%s.flows[%d]: alias needs an argument to be the same storage as", what, i)
			}
		}
	}
	return nil
}

// Validate checks what only the merged rules can show: what the rule sets do not see of one another.
func (r *Rules) Validate() error {
	_, err := r.AliasArgs()
	return err
}

// checkLabelNames refuses a label name with `&`: it joins the labels of sanitizers that a value passed one after the other
// (`a&b`), and a name that has one could not be told from such a label.
func checkLabelNames(names []string, what string) error {
	for _, n := range names {
		if strings.Contains(n, "&") {
			return fmt.Errorf("%s: the label %q has `&`, which joins the labels of stacked sanitizers", what, n)
		}
	}
	return nil
}

// validateSinkParts checks the parts of a sink and its short form.
func validateSinkParts(s *Sink, what string) error {
	if s.Field != "" {
		if len(s.Parts) > 0 {
			return fmt.Errorf("%s: field is the short form of one part: it cannot come with parts", what)
		}
		if !(len(s.Args)+len(s.Named) == 1 && !s.Recv) && !(len(s.Args)+len(s.Named) == 0 && s.Recv) {
			return fmt.Errorf("%s: field names the part of one position: give one position (args: [n], named: [name], or recv: true), or write parts", what)
		}
		return checkFieldPath(s.Field, what+": field")
	}
	for i, p := range s.Parts {
		w := fmt.Sprintf("%s: parts[%d]", what, i)
		switch {
		case p.Recv && (p.Arg != nil || p.Named != ""):
			return fmt.Errorf("%s: arg, named and recv: true are one or the other", w)
		case p.Arg != nil && p.Named != "":
			return fmt.Errorf("%s: arg and named are one or the other", w)
		case p.Named != "":
			if err := checkParamName(p.Named, w+": named"); err != nil {
				return err
			}
		case !p.Recv && p.Arg == nil:
			return fmt.Errorf("%s: arg (an argument position), named (the name of a named parameter) or recv: true is required", w)
		case p.Arg != nil && *p.Arg < 0:
			return fmt.Errorf("%s: arg: %d is not an argument position (the receiver is recv: true)", w, *p.Arg)
		}
		if p.Field == "" {
			return fmt.Errorf("%s: field is required (a position whole is args or recv)", w)
		}
		if err := checkFieldPath(p.Field, w+": field"); err != nil {
			return err
		}
	}
	return nil
}

// checkParamName checks the name of a named parameter: an identifier of the language.
func checkParamName(n, what string) error {
	if n == "" {
		return fmt.Errorf("%s: the name is empty", what)
	}
	for i, r := range n {
		if r == '_' || r == '$' || unicode.IsLetter(r) || i > 0 && unicode.IsDigit(r) {
			continue
		}
		return fmt.Errorf("%s: %q is not the name of a parameter", what, n)
	}
	return nil
}

// FieldNames splits the field of a part into the names of the fields (and "[]" for an element).
func FieldNames(field string) []string { return strings.Split(field, ".") }

func checkFieldPath(field, what string) error {
	for _, n := range FieldNames(field) {
		if n == "" || n == "*" || strings.ContainsAny(n, "/ \t") {
			return fmt.Errorf("%s: %q is not a path of field names (names separated by dots; \"[]\" for an element; the steps of a pointer are not written)", what, field)
		}
	}
	return nil
}

// validateRuns checks the shape of a runs row: which of at, format and methods its kind takes.
func validateRuns(c RunsRow, what string) error {
	argIndex := func(field, v string) error {
		n, ok := strings.CutPrefix(v, "arg")
		if !ok {
			return fmt.Errorf("%s: %s is %q (want argN)", what, field, v)
		}
		if i, err := strconv.Atoi(n); err != nil || i < 0 {
			return fmt.Errorf("%s: %s is %q (want argN)", what, field, v)
		}
		return nil
	}
	switch c.Runs {
	case RunsReceiver, RunsOperands, RunsChain, RunsMethods, RunsTypeImpl, RunsConvertsError, RunsHeldClosures, RunsGivenClosures:
	default:
		return fmt.Errorf("%s: runs is %q (want %s, %s, %s, %s, %s, %s, %s or %s)", what, c.Runs, RunsReceiver, RunsOperands, RunsChain, RunsMethods,
			RunsTypeImpl, RunsConvertsError, RunsHeldClosures, RunsGivenClosures)
	}
	if c.Runs != RunsTypeImpl && c.Runs != RunsConvertsError && (c.Trait != "" || c.Method != "") {
		return fmt.Errorf("%s: runs: %s takes no trait or method", what, c.Runs)
	}
	switch c.Runs {
	case RunsTypeImpl, RunsConvertsError, RunsHeldClosures, RunsGivenClosures:
		return validateRustRuns(c, what)
	case RunsReceiver:
		if c.At != "" || c.Format != "" || len(c.Methods) > 0 {
			return fmt.Errorf("%s: runs: %s takes no at, format or methods", what, RunsReceiver)
		}
		return nil
	}
	if err := argIndex("at", c.At); err != nil {
		return err
	}
	if c.Runs == RunsOperands {
		if len(c.Methods) > 0 {
			return fmt.Errorf("%s: runs: %s takes no methods (the verbs say which)", what, RunsOperands)
		}
		if c.Format != "" {
			return argIndex("format", c.Format)
		}
		return nil
	}
	if c.Format != "" {
		return fmt.Errorf("%s: runs: %s takes no format", what, c.Runs)
	}
	if len(c.Methods) == 0 {
		return fmt.Errorf("%s: runs: %s needs methods", what, c.Runs)
	}
	return nil
}

// validateRustRuns checks the Rust kinds of a runs row: none takes at or format; type_impl and converts_error name the impl they ask for,
// and every kind but type_impl names the methods of the trait that run it.
func validateRustRuns(c RunsRow, what string) error {
	if c.At != "" || c.Format != "" {
		return fmt.Errorf("%s: runs: %s takes no at or format", what, c.Runs)
	}
	asksImpl := c.Runs == RunsTypeImpl || c.Runs == RunsConvertsError
	if asksImpl && (c.Trait == "" || c.Method == "") {
		return fmt.Errorf("%s: runs: %s needs trait and method", what, c.Runs)
	}
	if c.Runs == RunsTypeImpl {
		if len(c.Methods) > 0 {
			return fmt.Errorf("%s: runs: %s takes no methods", what, c.Runs)
		}
		return nil
	}
	if len(c.Methods) == 0 {
		return fmt.Errorf("%s: runs: %s needs methods", what, c.Runs)
	}
	return nil
}

// rejectBuiltinOnlyRuns is an error for a rule file that comes from outside and has a runs row of a kind that only rivus' own
// rules use: the Go extractor reads operands, chain and methods rows from the embedded rivus/go/runs set alone, so in a user's file
// such a row would pass the check and never be read.
func (rs *RuleSet) rejectBuiltinOnlyRuns() error {
	for i, c := range rs.Runs {
		switch c.Runs {
		case RunsOperands, RunsChain, RunsMethods:
			return fmt.Errorf("runs[%d] (%q): runs: %s is for the rules that rivus embeds (the Go extractor reads it from the built-in rivus/go/runs only); a rule file can use receiver, type_impl, converts_error, held_closures and given_closures", i, c.Symbol, c.Runs)
		}
	}
	return nil
}

// ValidateSharedFields checks the fields of a shared_fields (Propagator.SharedFields): two or more different numbers from 0.
func ValidateSharedFields(fields []int, what string) error {
	if len(fields) < 2 {
		return fmt.Errorf("%s: shared_fields names the fields that are one memory: it needs two or more", what)
	}
	seen := map[int]bool{}
	for _, f := range fields {
		if f < 0 || seen[f] {
			return fmt.Errorf("%s: shared_fields has %d: a field is a number from 0, named once", what, f)
		}
		seen[f] = true
	}
	return nil
}
