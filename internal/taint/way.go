package taint

import "slices"

// NoteKinds are the kinds of the uncertainties on the way that is kept for the element, each once, in order. It tells a
// reader of the summaries what the way rests on (internal/probe); it decides nothing of the analysis.
func (e OutElem) NoteKinds() []string { return e.Steps.noteKinds() }

// NoteKinds is OutElem.NoteKinds for the way to a sink.
func (r *SinkReach) NoteKinds() []string { return r.Steps.noteKinds() }

func (r *rope) noteKinds() []string {
	var out []string
	r.eachRec(func(rec *stepRec) bool {
		for _, n := range rec.notes() {
			if !slices.Contains(out, n.Kind) {
				out = append(out, n.Kind)
			}
		}
		return true
	})
	slices.Sort(out)
	return out
}
