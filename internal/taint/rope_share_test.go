package taint

import (
	"reflect"
	"testing"
)

func TestRopeTableMakesOneNodeOfEqualRopes(t *testing.T) {
	note := func(detail string) *Uncertainty { return &Uncertainty{Kind: KindDynamicDispatch, Detail: detail} }
	path := func(detail string) *rope {
		return cat(cat(leaf(newRec("f", "call", cpos{line: 1}, &ModelRef{Symbol: "m"}, []*Uncertainty{note(detail)})),
			leaf(newRec("g", "param", cpos{line: 2}, nil, nil))), leaf(newRec("g", "return", cpos{line: 3}, nil, nil)))
	}
	sum := func(r *rope) *Summary {
		return &Summary{Outputs: []Output{{Elems: []OutElem{{Steps: r, Lead: r.l.l}}}}, Sinks: []*SinkReach{{Steps: r}}}
	}
	var tab ropeTable
	a, same, other := sum(path("x")), sum(path("x")), sum(path("y"))
	for _, s := range []*Summary{a, same, other, a} {
		tab.share(s)
	}
	elem := func(s *Summary) OutElem { return s.Outputs[0].Elems[0] }
	if elem(a).Steps != elem(same).Steps || a.Sinks[0].Steps != same.Sinks[0].Steps || elem(a).Lead != elem(same).Lead {
		t.Error("equal ropes are not one node")
	}
	if elem(a).Steps == elem(other).Steps || elem(a).Lead == elem(other).Lead {
		t.Error("ropes whose notes differ are one node")
	}
	if elem(a).Steps.r != elem(other).Steps.r {
		t.Error("an equal part of different ropes is not one node")
	}
	for _, s := range []*Summary{a, same, other} {
		oe := elem(s)
		if oe.Lead != oe.Steps.l.l {
			t.Error("the lead is not the leftmost part of the steps any more")
		}
		if rest, lead := oe.stepsAfterLead(); lead != oe.Lead || rest.len() != 2 {
			t.Errorf("stepsAfterLead = %d steps, lead %v", rest.len(), lead != nil)
		}
	}
	got, _ := elem(same).Steps.flattenOmitted(10)
	want, _ := path("x").flattenOmitted(10)
	if !reflect.DeepEqual(got, want) {
		t.Errorf("steps after sharing = %v, want %v", got, want)
	}
}

// Every field of a record and of a note tells two ropes apart, so that a field added later is not merged away.
func TestRopeTableComparesEveryField(t *testing.T) {
	for _, c := range []struct {
		typ    reflect.Type
		fields []string
	}{
		{reflect.TypeFor[stepRec](), []string{"Func", "Desc", "pos", "Model", "rare", "kind"}},
		{reflect.TypeFor[stepRare](), []string{"notes", "flat"}},
		{reflect.TypeFor[Uncertainty](), []string{"Kind", "AttributableTo", "Detail", "Symbol", "Candidates", "CoarsenedSCC",
			"NarrowedFrom", "Basis", "Func", "Dependency", "Position", "Snippet", "StopsFlow", "Recv", "Operands", "pos", "saysCallee", "depCandidates", "depCallers", "global",
			"globalPath", "seq"}},
	} {
		var got []string
		for i := range c.typ.NumField() {
			got = append(got, c.typ.Field(i).Name)
		}
		if !reflect.DeepEqual(got, c.fields) {
			t.Errorf("%s has the fields %v: compare the new ones in rope_share.go and list them here", c.typ, got)
		}
	}
}
