package taint

import "testing"

// keepSeqNotes on steps that it has already told apart gives the same steps: the reference notes are not written over with nil.
func TestKeepSeqNotesTwiceGivesTheSame(t *testing.T) {
	conc := &Uncertainty{Kind: KindConcurrency}
	other := &Uncertainty{Kind: KindPointerAlias}
	e := &Engine{opts: DefaultOptions()}
	steps := []Step{{Notes: []*Uncertainty{conc, other}}}
	once := e.keepSeqNotes(steps)
	if len(once[0].Notes) != 1 || once[0].Notes[0] != other || len(once[0].ReferenceNotes) != 1 || once[0].ReferenceNotes[0] != conc {
		t.Fatalf("first call: notes %v, reference notes %v", once[0].Notes, once[0].ReferenceNotes)
	}
	twice := e.keepSeqNotes(once)
	if len(twice[0].Notes) != 1 || twice[0].Notes[0] != other || len(twice[0].ReferenceNotes) != 1 || twice[0].ReferenceNotes[0] != conc {
		t.Errorf("second call: notes %v, reference notes %v", twice[0].Notes, twice[0].ReferenceNotes)
	}
}
