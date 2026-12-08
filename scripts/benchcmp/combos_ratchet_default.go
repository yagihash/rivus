package main

import (
	"errors"
	"fmt"
	"slices"
	"sort"
)

// The side of the default flags of the ratchet of the combos: the flow rows of type string of the combos, measured without -numeric-taint (benchcmp
// combos -default-flags -calls=false, in the job bench-flow-default), go into the field flow_default of a context of combos-baseline.json. They are
// judged as the flow rows of the side of -numeric-taint are (silent_miss, false_positive, match, and match_caveat that must equal the measurement), by
// `benchcmp combos-ratchet -default-flags`. The calls are not measured with the default flags (they are measured with the flags of the calls), so
// this side has no calls and no extra.

// sideFlowDefault names the side of the default flags in the lines of the check: "go/call flow_default".
const sideFlowDefault = "flow_default"

const combosDefaultUpdateHint = "to take the new numbers as the baseline: benchcmp combos-ratchet -default-flags -counts combos.json -update (then commit scripts/bench/combos-baseline.json)"

// flowSide is the flow counts of a context on one side (def: the default flags), with the name of the side.
func (c ComboContextBaseline) flowSide(def bool) (*Baseline, string) {
	if def {
		return c.FlowDefault, sideFlowDefault
	}
	return c.Flow, "flow"
}

// has says whether the language has a context with a count of the side (def: flow_default; else flow or calls).
func (b ComboLangBaseline) has(def bool) bool {
	for _, c := range b.Contexts {
		if def && c.FlowDefault != nil || !def && (c.Flow != nil || c.Calls != nil) {
			return true
		}
	}
	return false
}

// allCounts is every side of the file (the check against the base reads them all).
func (f CombosRatchetFile) allCounts() countSet {
	out := f.counts(nil, false)
	for k, v := range f.counts(nil, true) {
		out[k] = v
	}
	return out
}

// readDefaultComboCounts reads a combos.json of the default flags: no calls (-calls=false) and no -numeric-taint in rivus_flags. A language with no flow
// row (no row of type string in its combos) is in NoRows.
func readDefaultComboCounts(j comboJSON) (comboMeasured, error) {
	if j.Calls != nil {
		return comboMeasured{}, errors.New("combos.json has calls: -default-flags reads the measurement of the default flags (benchcmp combos -default-flags -calls=false)")
	}
	if slices.Contains(j.RivusFlags, "-numeric-taint") {
		return comboMeasured{}, errors.New("combos.json was measured with -numeric-taint: -default-flags reads the measurement of the default flags")
	}
	out := comboMeasured{File: CombosRatchetFile{}, NoTruth: j.NoTruth, Rows: map[string]int{}, Default: true}
	for _, l := range j.Languages {
		fc := j.Flow[l]
		if fc == nil || fc.Rows == 0 {
			out.NoRows = append(out.NoRows, l)
			continue
		}
		b := ComboLangBaseline{Contexts: map[string]ComboContextBaseline{}}
		for ctx, c := range fc.Contexts {
			if c.Rows == 0 {
				continue
			}
			b.Contexts[ctx] = ComboContextBaseline{FlowDefault: &Baseline{SilentMiss: c.Classes[SilentMiss.String()], FalsePositive: c.Classes[FalsePositive.String()],
				Match: c.Classes[Match.String()], MatchCaveat: c.Classes[MatchCaveat.String()]}}
		}
		if len(b.Contexts) == 0 {
			return comboMeasured{}, fmt.Errorf("combos.json: %s has %d flow rows, but no context", l, fc.Rows)
		}
		out.File[l] = b
		out.Rows[l] = fc.Rows
	}
	sort.Strings(out.NoRows)
	return out, nil
}

// mergeComboUpdate writes the measured counts into the baseline (-update): the side that was measured is rewritten whole for every language that was
// measured (for the default flags, also for a language of NoRows, whose side flow_default goes), and the other side is kept. A context left with no side
// is removed, and so is a language left with no context.
func mergeComboUpdate(merged CombosRatchetFile, now comboMeasured) {
	drop := func(l string) {
		b, ok := merged[l]
		if !ok {
			return
		}
		ctxs := map[string]ComboContextBaseline{}
		for ctx, c := range b.Contexts {
			if now.Default {
				c.FlowDefault = nil
			} else {
				c.Flow, c.Calls = nil, nil
			}
			if c.Flow != nil || c.Calls != nil || c.FlowDefault != nil {
				ctxs[ctx] = c
			}
		}
		b.Contexts = ctxs
		if !now.Default {
			b.Extra = 0
		}
		merged[l] = b
	}
	for _, l := range now.NoRows {
		drop(l)
	}
	for l, m := range now.File {
		drop(l)
		b, ok := merged[l]
		if !ok || b.Contexts == nil {
			b.Contexts = map[string]ComboContextBaseline{}
		}
		if !now.Default {
			b.Extra = m.Extra
		}
		for ctx, c := range m.Contexts {
			x := b.Contexts[ctx]
			if now.Default {
				x.FlowDefault = c.FlowDefault
			} else {
				x.Flow, x.Calls = c.Flow, c.Calls
			}
			b.Contexts[ctx] = x
		}
		merged[l] = b
	}
	for l, b := range merged {
		if len(b.Contexts) == 0 {
			delete(merged, l)
		}
	}
}
