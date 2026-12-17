package taint

// flatCause says why an output element of a summary did not keep the shape of what it read (OutElem.KeepShape false): the
// application of such an element puts what it finds into the whole of the caller's cell (a flat hop), where one that kept it puts
// it at the same field. The cause is the first hop on the way back to the parameter that copiedOnly did not take for a plain copy,
// and a flat hop carries the cause of the hop it read from. It is a diagnostic (stats.flat_outputs, the flat hops of a finding's
// path): it decides nothing.
type flatCause uint8

const (
	flatNone flatCause = iota
	// flatNoWhy: the element has no reason on record, or is not an element of a parameter.
	flatNoWhy
	flatModel
	flatUnmodeled
	flatDynamic
	flatPointerAlias
	flatClosure
	// flatGoOnly: a condition that holds in Go only (a conversion, the notes of the container elements) did not hold in this language.
	flatGoOnly
	flatOtherNote
	flatOtherStep
	flatPathLong
	flatCauseCount
)

var flatCauseNames = [flatCauseCount]string{"", "no_why", "model", "unmodeled_call", "dynamic_call", "pointer_alias", "closure", "go_only_condition", "other_note", "other_step", "path_long"}

func (c flatCause) String() string { return flatCauseNames[c] }

// flatCauseOfNotes names the note that stopped a hop from being plain, or flatNone when the notes do not (Go: the notes of the
// container elements, and those of a dynamic call when the cell is small).
func flatCauseOfNotes(notes []*Uncertainty, goFn, dynamicOK bool) flatCause {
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
			return flatPointerAlias
		default:
			return flatOtherNote
		}
	}
	return flatNone
}
