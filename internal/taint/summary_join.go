package taint

import (
	"math"
	"slices"
	"sort"

	"github.com/yagihash/rivus/internal/sg"
)

// joinSummaries merges a new summary into the previous one of the same
// function. The analysis is monotone in the summaries of the callees, so the
// join normally changes nothing; its job is to make termination certain when
// widening or mutual recursion would otherwise make a summary flip back and
// forth: what a caller reads with the result only grows (but for what
// dropRepeats leaves out: out_trimmed), and the set of possible elements is
// finite. The number of elements can go down: of the union of old and cur,
// those that one that stays stands for are dropped (dropRepeats, absorbWhole),
// and an output of more than maxOutElems has parts merged (widen). Without the
// drop, a widened output joined with one that is not has the merged elements
// and their parts, is widened again, and the elements go up and down for ever.
func joinSummaries(old, cur *Summary) *Summary {
	if old == nil {
		return cur
	}
	type okey struct {
		kind  string
		index int
		glob  *sg.Value
		path  string
	}
	elems := map[okey]map[Elem]OutElem{}
	var keys []okey
	wasWidened := map[okey]bool{} // an output that was widened in old or in cur stays widened
	wasTrimmed := map[okey]bool{}
	addAll := func(sum *Summary) {
		for _, o := range sum.Outputs {
			k := okey{o.Kind, o.Index, o.Global, o.Path}
			if o.Widened {
				wasWidened[k] = true
			}
			if o.Trimmed {
				wasTrimmed[k] = true
			}
			m := elems[k]
			if m == nil {
				m = map[Elem]OutElem{}
				elems[k] = m
				keys = append(keys, k)
			}
			for _, oe := range o.Elems {
				have, ok := m[oe.E]
				if ok {
					// the names of both stay, whichever of the two is kept
					oe.CutNames = unionNames(have.CutNames, oe.CutNames)
					have.CutNames = oe.CutNames
					// and so does what their marks have in common. Only the mark is stored here: the cases below decide the rest.
					oe.mark = have.mark.meet(oe.mark)
					have.mark = oe.mark
					kept := m[oe.E]
					kept.mark = oe.mark
					m[oe.E] = kept
				}
				if ok && flattenWithMerged(&have, &oe) {
					m[oe.E] = have
				}
				switch {
				case !ok:
					m[oe.E] = oe
				case !sameGuards(have.Guards, oe.Guards):
					// Seen under different conditions: under none in particular.
					if oe.Steps.len() < have.Steps.len() {
						have.Steps, have.Lead = oe.Steps, oe.Lead
					}
					have.Guards, _ = orGuards(have.Guards, oe.Guards)
					m[oe.E] = have
				case oe.Steps.len() < have.Steps.len():
					m[oe.E] = oe
				}
			}
		}
	}
	addAll(old)
	addAll(cur)
	sort.Slice(keys, func(i, j int) bool {
		a, b := keys[i], keys[j]
		if a.kind != b.kind {
			return a.kind < b.kind
		}
		if a.index != b.index {
			return a.index < b.index
		}
		ga, gb := "", ""
		if a.glob != nil {
			ga = a.glob.Name
		}
		if b.glob != nil {
			gb = b.glob.Name
		}
		if ga != gb {
			return ga < gb
		}
		return a.path < b.path
	})
	out := &Summary{Func: cur.Func, Descends: old.Descends || cur.Descends, mergeMark: cur.mergeMark}
	for _, k := range keys {
		list := make([]OutElem, 0, len(elems[k]))
		for _, oe := range elems[k] {
			list = append(list, oe)
		}
		sort.Slice(list, func(i, j int) bool { return lessElem(list[i].E, list[j].E) })
		list, trimmed := dropRepeats(list, wasTrimmed[k] || out.Descends)
		trimmed = trimmed || wasTrimmed[k]
		w, merged, _ := widen(absorbWhole(list), false, false, out.mergeMark)
		merged = merged || wasWidened[k]
		if merged {
			out.WidenedOutputs++
		}
		out.Outputs = append(out.Outputs, Output{Kind: k.kind, Index: k.index, Global: k.glob, Path: k.path, Elems: w, Widened: merged, Trimmed: trimmed})
	}
	sinks := map[sinkKey]*SinkReach{}
	for _, sum := range []*Summary{old, cur} {
		for _, sr := range sum.Sinks {
			k := sinkKeyOf(sr.Elem, sr.Site, sr.Field, sr.Unsure, sr.Writer, sr.Guards)
			if have, ok := sinks[k]; !ok {
				sinks[k] = sr
			} else {
				sinks[k] = mergeSinkReach(have, sr)
			}
		}
	}
	skeys := make([]sinkKey, 0, len(sinks))
	for k := range sinks {
		skeys = append(skeys, k)
	}
	sort.Slice(skeys, func(i, j int) bool { return lessSinkKey(skeys[i], skeys[j]) })
	for _, k := range skeys {
		out.Sinks = append(out.Sinks, sinks[k])
	}
	seen := map[int]bool{}
	for _, sum := range []*Summary{old, cur} {
		for _, i := range sum.Opaque {
			if !seen[i] {
				seen[i] = true
				out.Opaque = append(out.Opaque, i)
			}
		}
	}
	sort.Ints(out.Opaque)
	had := map[int]bool{}
	for _, sum := range []*Summary{old, cur} {
		for _, i := range sum.Had {
			had[i] = true
		}
	}
	out.Had = sortedKeys(had)
	limited := map[int]bool{}
	for _, sum := range []*Summary{old, cur} {
		for _, i := range sum.LimitedParams {
			if !limited[i] {
				limited[i] = true
				out.LimitedParams = append(out.LimitedParams, i)
			}
		}
	}
	sort.Ints(out.LimitedParams)
	reordered := map[int]bool{}
	for _, sum := range []*Summary{old, cur} {
		for _, i := range sum.ReorderedParams {
			if !reordered[i] {
				reordered[i] = true
				out.ReorderedParams = append(out.ReorderedParams, i)
			}
		}
	}
	sort.Ints(out.ReorderedParams)
	unresolved := map[int]bool{}
	for _, sum := range []*Summary{old, cur} {
		for _, i := range sum.UnresolvedParams {
			if !unresolved[i] {
				unresolved[i] = true
				out.UnresolvedParams = append(out.UnresolvedParams, i)
			}
		}
	}
	sort.Ints(out.UnresolvedParams)
	out.Unsure = unionSorted(old.Unsure, cur.Unsure)
	funcCalls := map[int]bool{}
	for _, sum := range []*Summary{old, cur} {
		for _, i := range sum.FuncCallParams {
			if !funcCalls[i] {
				funcCalls[i] = true
				out.FuncCallParams = append(out.FuncCallParams, i)
			}
		}
	}
	sort.Ints(out.FuncCallParams)
	keyParams := map[int]bool{}
	for _, sum := range []*Summary{old, cur} {
		for _, i := range sum.KeyParams {
			if !keyParams[i] {
				keyParams[i] = true
				out.KeyParams = append(out.KeyParams, i)
			}
		}
	}
	sort.Ints(out.KeyParams)
	out.BranchParams = slices.Concat(old.BranchParams, cur.BranchParams)
	slices.Sort(out.BranchParams)
	out.BranchParams = slices.Compact(out.BranchParams)
	out.NilParams = slices.Concat(old.NilParams, cur.NilParams)
	slices.Sort(out.NilParams)
	out.NilParams = slices.Compact(out.NilParams)
	aliases := map[AliasOut]bool{}
	for _, sum := range []*Summary{old, cur} {
		for _, a := range sum.Aliases {
			if !aliases[a] {
				aliases[a] = true
				out.Aliases = append(out.Aliases, a)
			}
		}
	}
	// (both lists are within aliasDepth already: only the count is left to bound)
	var many bool
	all := slices.Clone(out.Aliases)
	out.Aliases, _, many = boundAliases(out.Aliases, math.MaxInt)
	out.AliasesCut = many || old.AliasesCut || cur.AliasesCut
	// once it may be something else, it stays so
	out.ResultIsParam = old.ResultIsParam && cur.ResultIsParam && !resultLost(all, out.Aliases)
	out.AliasesDeep = old.AliasesDeep || cur.AliasesDeep
	out.Unfollowed = distinctAliases(append(slices.Clone(old.Unfollowed), cur.Unfollowed...))
	stopped := map[int]string{}
	for _, sum := range []*Summary{old, cur} {
		for _, c := range sum.CharStopped {
			if f, ok := stopped[c.Param]; !ok || c.Func < f {
				stopped[c.Param] = c.Func
			}
		}
	}
	for p, f := range stopped {
		out.CharStopped = append(out.CharStopped, CharStop{p, f})
	}
	sort.Slice(out.CharStopped, func(i, j int) bool { return out.CharStopped[i].Param < out.CharStopped[j].Param })
	numStopped := map[int]string{}
	for _, sum := range []*Summary{old, cur} {
		out.SinkInside = out.SinkInside || sum.SinkInside
		for _, c := range sum.NumberStopped {
			if f, ok := numStopped[c.Param]; !ok || c.Func < f {
				numStopped[c.Param] = c.Func
			}
		}
	}
	for p, f := range numStopped {
		out.NumberStopped = append(out.NumberStopped, CharStop{p, f})
	}
	sort.Slice(out.NumberStopped, func(i, j int) bool { return out.NumberStopped[i].Param < out.NumberStopped[j].Param })
	out.Sig = out.signature()
	return out
}
