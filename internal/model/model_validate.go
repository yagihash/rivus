package model

import (
	"fmt"
	"strconv"
	"strings"
)

// validate is Build's check. What one item of a model file or a rule file says by itself is judged where it is read
// (internal/modelfile), which makes no row of another shape and no value it would refuse. Here are the checks that look at
// more than one item (the rows of one function come from several items and files), and those of the values that the reader
// does not judge: a /v* of a symbol, a type or a field of a row, and the declarations, the records and the pack of a set.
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
	for i := range rs.Sources {
		s := &rs.Sources[i]
		if s.Kind == "" {
			s.Kind = KindCallResult
		}
		what := fmt.Sprintf("sources[%d]", i)
		if err := CheckMajorWildcard(s.Symbol, what); err != nil {
			return err
		}
		if err := CheckMajorWildcard(s.Type, what+": type"); err != nil {
			return err
		}
		if err := CheckMajorWildcard(s.Field, what+": field"); err != nil {
			return err
		}
	}
	for i, s := range rs.Sinks {
		if err := CheckMajorWildcard(s.Symbol, fmt.Sprintf("sinks[%d]", i)); err != nil {
			return err
		}
	}
	for i, s := range rs.Sanitizers {
		what := fmt.Sprintf("sanitizers[%d]", i)
		if err := CheckMajorWildcard(s.Symbol, what); err != nil {
			return err
		}
		if j := secondAlias(s.Flows); j >= 0 {
			return refuseAt(Refusal{Kind: RefusedSecondAlias}, what, "flows", j)
		}
	}
	aliased := map[string]bool{}
	for i, p := range rs.Propagators {
		what := fmt.Sprintf("propagators[%d]", i)
		if err := CheckMajorWildcard(p.Symbol, what); err != nil {
			return err
		}
		for j := range p.Calls {
			if r, ok := p.checkedByDiffers(j); ok {
				return refuseAt(r, what, "calls", j)
			}
			if r, ok := p.retWithoutFlow(j); ok {
				return refuseAt(r, what, "calls", j)
			}
		}
		if j := secondAlias(p.Flows); j >= 0 {
			return refuseAt(Refusal{Kind: RefusedSecondAlias}, what, "flows", j)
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

// refuseAt is the refusal of the item at index of list, in the row what.
func refuseAt(r Refusal, what, list string, index int) error {
	r.Row, r.List, r.Index = what, list, index
	return &r
}

// secondAlias is the index of the second flow with alias of one list, or -1.
func secondAlias(flows []Flow) int {
	aliases := 0
	for i, f := range flows {
		if f.Alias {
			if aliases++; aliases > 1 {
				return i
			}
		}
	}
	return -1
}

// checkedByDiffers refuses the row i of calls where it does not say the checked_by of the first.
func (p *Propagator) checkedByDiffers(i int) (Refusal, bool) {
	first := p.Calls[0].CheckedBy
	return Refusal{Kind: RefusedCheckedByDiffers, Key: KeyCheckedBy, Value: first}, p.Calls[i].CheckedBy != first
}

// retWithoutFlow refuses the row i of calls where it returns something that nothing carries: a row that returns something
// is a flow when its function cannot be told, so it has to have one, from the row or written (an approximation that errs
// towards finding). A callback that runs on its own has none (its return is read only when the function is known:
// DerivedFlows).
func (p *Propagator) retWithoutFlow(i int) (Refusal, bool) {
	c := p.Calls[i]
	background := c.Mode == CallModeGo || c.Mode == CallModeDefer
	return Refusal{Kind: RefusedRetWithoutFlow}, c.Ret != "" && !background && len(p.DerivedFlows(i)) == 0 && len(p.Flows) == 0
}

// validateCalls checks the rows of calls, and that a row that returns something has a way to carry it
// when the function that is called cannot be told: with and ret, or flows that say it.
func (p *Propagator) validateCalls(what string) error {
	for i, c := range p.Calls {
		refuse := func(r Refusal) error { return refuseAt(r, what, "calls", i) }
		pos := func(key RowKey, item int, text string, results bool) (Selector, error) {
			sel, err := ParseSelector(text)
			if err != nil || sel.All || (sel.Kind == SelResult && !results) {
				return sel, refuse(Refusal{Kind: RefusedPosition, Key: key, Item: item, Value: text, Results: results})
			}
			return sel, nil
		}
		if (c.Fn == "") == (c.Method == "") {
			return refuse(Refusal{Kind: RefusedFnAndMethod})
		}
		if c.Method != "" {
			for _, r := range c.Method {
				if !IdentifierRune(r, false) {
					return refuse(Refusal{Kind: RefusedMethodName, Key: KeyMethod, Value: c.Method})
				}
			}
			if c.Ret != "" || c.Mode != "" {
				return refuse(Refusal{Kind: RefusedMethodRetOrMode})
			}
		} else if _, err := pos(KeyFn, 0, c.Fn, false); err != nil {
			return err
		}
		for j, x := range c.With {
			if x == "" {
				continue
			}
			// a cell of what an operand holds (`recv[]`: the values of a map) fills a parameter of a callback that a row of fn calls
			if sel, err := ParseSource(x); err == nil && sel.Cell != "" {
				if c.Method != "" {
					return refuse(Refusal{Kind: RefusedMethodCell, Key: KeyWith, Item: j, Value: x})
				}
				if _, err := pos(KeyWith, j, strings.TrimSuffix(x, sel.Cell), false); err != nil {
					return err
				}
				continue
			}
			if _, err := pos(KeyWith, j, x, false); err != nil {
				return err
			}
		}
		if c.Ret != "" {
			// a cell of a collection (`recv[]`: what a map holds as values) is a place that a result is written to
			if sel, err := ParseDest(c.Ret); err == nil && sel.Cell != "" {
				if sel.Content || sel.Kind == SelResult {
					return refuse(Refusal{Kind: RefusedRetCell, Key: KeyRet, Value: c.Ret})
				}
				// the collection is a position like any other: the same check as for a ret that is not a cell (recv or argN)
				if _, err := pos(KeyRet, 0, strings.TrimSuffix(c.Ret, sel.Cell), false); err != nil {
					return err
				}
			} else if _, err := pos(KeyRet, 0, c.Ret, true); err != nil {
				return err
			}
		}
		switch c.CheckedBy {
		case "", CallsCheckedByCell:
		default:
			return refuse(Refusal{Kind: RefusedCheckedBy, Key: KeyCheckedBy, Value: c.CheckedBy})
		}
		if r, ok := p.checkedByDiffers(i); ok {
			return refuse(r)
		}
		if c.Params != nil && *c.Params < 0 {
			return refuse(Refusal{Kind: RefusedParams, Key: KeyParams, Value: strconv.Itoa(*c.Params)})
		}
		switch c.Mode {
		case "", CallModeCall, CallModeGo, CallModeDefer:
		default:
			return refuse(Refusal{Kind: RefusedMode, Key: KeyMode, Value: c.Mode})
		}
		if r, ok := p.retWithoutFlow(i); ok {
			return refuse(r)
		}
	}
	return nil
}

func validateFlows(flows []Flow, what string) error {
	second := secondAlias(flows)
	for i, f := range flows {
		refuse := func(r Refusal) error { return refuseAt(r, what, "flows", i) }
		if i == second {
			return refuse(Refusal{Kind: RefusedSecondAlias})
		}
		src, err := ParseSource(f.From)
		if err != nil {
			return refuse(Refusal{Kind: RefusedSource, Key: KeyFrom, Err: err})
		}
		// `arg0[]` is the cell of the values of a map: a model whose alias flow starts from it hands out a shared view of the
		// values, not of the keys; the other cells have no alias of their own
		if f.Alias && src.Cell != "" && src.Cell != "[]" && src.KeyArg == 0 {
			return refuse(Refusal{Kind: RefusedAliasFromCell})
		}
		to, err := ParseDest(f.To)
		if err != nil {
			return refuse(Refusal{Kind: RefusedDest, Key: KeyTo, Err: err})
		}
		if (src.Kind == SelVararg || to.Kind == SelVararg) && (f.KeepShape || f.Alias || f.SameShape || f.SameShapeIfTarget || f.Channel) {
			return refuse(Refusal{Kind: RefusedVarargKeys})
		}
		if f.Alias && src.Kind == SelRecv && src.KeyArg != 0 {
			return refuse(Refusal{Kind: RefusedAliasFromReceiverPart})
		}
		if (f.KeepShape || f.Alias || f.Channel) && to.Field != "" {
			return refuse(Refusal{Kind: RefusedShapeToField})
		}
		if (f.KeepShape || f.Alias || f.SameShape || f.Channel) && (to.Part != "" || src.Part != "") {
			return refuse(Refusal{Kind: RefusedShapeOfPart})
		}
		if src.Field != "" && (f.KeepShape || f.Alias || f.SameShape || f.SameShapeIfTarget || f.Channel || f.Bare || f.ThroughPointer || f.ErrorOperands != "") {
			return refuse(Refusal{Kind: RefusedSourceFieldKeys})
		}
		if f.Bare && (f.KeepShape || f.Alias || f.SameShape || f.SameShapeIfTarget || f.Channel || src.Part != "") {
			return refuse(Refusal{Kind: RefusedBareKeys})
		}
		if f.ErrorOperands != "" {
			if f.ErrorOperands != ErrorOperandsBare && f.ErrorOperands != ErrorOperandsParts {
				return refuse(Refusal{Kind: RefusedErrorOperands, Value: f.ErrorOperands})
			}
			if src.Kind != SelArg || !src.All || f.Bare || f.KeepShape || f.Alias || f.SameShape || f.SameShapeIfTarget || f.Channel {
				return refuse(Refusal{Kind: RefusedErrorOperandsSource})
			}
			if f.ErrorOperands == ErrorOperandsParts && to.Part == "" {
				return refuse(Refusal{Kind: RefusedErrorOperandsWithoutPart})
			}
		}
		if f.SameShape && (f.KeepShape || f.Alias || f.Channel || to.Field != "" || to.Cell != "" || to.Content || (to.Kind != SelResult && to.Kind != SelArg && to.Kind != SelRecv)) {
			return refuse(Refusal{Kind: RefusedSameShape})
		}
		if f.SameShapeIfTarget && (f.SameShape || f.KeepShape || f.Alias || f.Channel || to.Kind != SelArg || to.Field != "" || to.Cell != "" || to.Content) {
			return refuse(Refusal{Kind: RefusedSameShapeIfTarget})
		}
		if f.IntoHeld && (f.KeepShape || f.Alias || f.SameShape || f.SameShapeIfTarget || f.Channel ||
			to.Kind != SelArg || to.All || to.Cell != "" || to.Content || to.Part != "" || to.Field != "") {
			return refuse(Refusal{Kind: RefusedIntoHeld})
		}
		if f.ThroughPointer && !f.KeepShape {
			return refuse(Refusal{Kind: RefusedThroughPointerAlone})
		}
		// applyFlows reads through the pointer only while it keeps the shape into a result, and then into one: with another
		// destination the key is not read, and results would get what the pointer refers to in the first result alone
		if f.ThroughPointer && (to.Kind != SelResult || to.All) {
			return refuse(Refusal{Kind: RefusedThroughPointerDest, Value: f.To})
		}
		if f.KeepShape && to.Cell != "" {
			return refuse(Refusal{Kind: RefusedKeepShapeToCell})
		}
		if f.Alias {
			if to.Kind != SelResult || to.All || to.Cell != "" {
				return refuse(Refusal{Kind: RefusedAliasDest})
			}
			from, _ := ParseSource(f.From)
			if from.Kind == SelResult {
				return refuse(Refusal{Kind: RefusedAliasFromResult})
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

// FieldNames splits the field of a part into the names of the fields (and "[]" for an element).
func FieldNames(field string) []string { return strings.Split(field, ".") }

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
