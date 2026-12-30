package taint

import "slices"

// flatCause says why an output element of a summary did not keep the shape of what it read (OutElem.KeepShape false): the
// application of such an element puts what it finds into the whole of the caller's cell (a flat hop), where one that kept it puts
// it at the same field. The cause is the first hop on the way back to the parameter that flatCauseOf did not take for a plain copy,
// and a flat hop carries the cause of the hop it read from. It is a diagnostic (stats.flat_outputs, the flat hops of a finding's
// path) and decides nothing, except flatWidened, which a join reads to keep the shape away (flattenWithMerged).
type flatCause uint8

const (
	flatNone flatCause = iota
	// flatNotParam: the element is not a part of a parameter (what a source made, or a global): there is no shape of the caller's to keep.
	flatNotParam
	// flatNoWhy: the element has no reason on record.
	flatNoWhy
	flatModel
	flatUnmodeled
	flatDynamic
	flatPointerAlias
	// flatClosure: a closure captured a parameter that is a function, where the capture does not keep the shape (not Go).
	flatClosure
	// flatGoOnly: a condition that holds in Go only (a conversion, the notes of the container elements) did not hold in this language.
	flatGoOnly
	flatOtherNote
	// flatOperation: an operation on values (a concatenation, an arithmetic or a comparison) made the element: it has no field to keep.
	flatOperation
	flatOtherStep
	flatPathLong
	// flatWidened: widen merged parts of a parameter into one element, which says "some part" and not which: what is found below
	// it has no place of its own in the output (flattenMerged).
	flatWidened
	flatCauseCount
)

var flatCauseNames = [flatCauseCount]string{"", "not_param", "no_why", "model", "unmodeled_call", "dynamic_call", "pointer_alias", "closure", "go_only_condition", "other_note", "operation", "other_step", "path_long", "widened"}

func (c flatCause) String() string { return flatCauseNames[c] }

// flatCauseOfNotes names the note that stopped a hop from being plain, or flatNone when the notes do not (Go: the notes of the
// container elements, and those of a dynamic call when the cell is small).
func flatCauseOfNotes(notes []*Uncertainty, goFn, dynamicOK, aliasTold bool) flatCause {
	for _, n := range notes {
		switch {
		case n.Kind == KindContainerImprecision:
			if !goFn {
				return flatGoOnly
			}
		case n.Kind == KindDynamicDispatch:
			if !goFn || !dynamicOK {
				return flatDynamic
			}
		case n.Kind == KindPointerAlias:
			if aliasTold {
				continue
			}
			return flatPointerAlias
		default:
			return flatOtherNote
		}
	}
	return flatNone
}

// countFlatOutput adds the output element oe to stats.flat_outputs when it did not keep the shape (only with -pass-stats).
func countFlatOutput(st *Stats, passStats bool, kind string, oe OutElem) {
	if !passStats || oe.KeepShape || (kind != OutResult && kind != OutParam) {
		return
	}
	if st.FlatOutputs == nil {
		st.FlatOutputs = map[string]int{}
	}
	st.FlatOutputs[oe.Flat.String()]++
}

// addFlatCause adds the cause of a step to the causes of a finding, once.
func addFlatCause(causes []string, c string) []string {
	if c == "" || slices.Contains(causes, c) {
		return causes
	}
	return append(causes, c)
}
