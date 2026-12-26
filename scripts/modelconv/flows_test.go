package main

import (
	"reflect"
	"testing"

	"github.com/yagihash/rivus/internal/model"
)

func madeSet(language string, rows ...model.Propagator) *model.RuleSet {
	for i := range rows {
		rows[i].Provenance = model.Provenance{Origin: model.OriginBuiltin}
	}
	return &model.RuleSet{Name: "rivus/" + language + "/made@1", Origin: "builtin:" + language + "-made.yaml", Propagators: rows}
}

// Each key of a row of flows, alone and beside the others, means the same after the conversion.
func TestFlowKeysMeanTheSame(t *testing.T) {
	flows := []model.Flow{{From: "arg0", To: "result0"}}
	numeric := []model.Flow{{From: "arg1", To: "result1", Approximate: "a guess"}}
	call := []model.CallRow{{Fn: "arg1"}}
	const note = "safe in a string only"
	noted := model.Flow{From: "args", To: "result", ContextDependent: note}
	for name, rows := range map[string][]model.Propagator{
		"numeric alone beside pure": {{Symbol: "a.F", Pure: true, NumericFlows: numeric}},
		"numeric with flows":        {{Symbol: "a.F", Flows: flows, NumericFlows: numeric}},
		"unless body":               {{Symbol: "a.F", Flows: flows, FlowsUnlessBody: true}},
		"reorders, pure":            {{Symbol: "a.F", Pure: true, Reorders: true}},
		"reorders, calls":           {{Symbol: "a.F", Flows: flows, Reorders: true, Calls: call}},
		"shared fields, pure":       {{Symbol: "a.F", Pure: true, SharedFields: []int{0, 1}}},
		"boundary, flows":           {{Symbol: "a.F", Flows: flows, Boundary: model.BoundaryStoredData}},
		"boundary, pure":            {{Symbol: "a.F", Pure: true, Boundary: model.BoundaryStoredData}},
		"every small key with numeric": {{Symbol: "a.F", Flows: flows, NumericFlows: numeric, Reorders: true,
			SharedFields: []int{0, 1}, Boundary: model.BoundaryStoredData}},
		"two rows, a flow then pure": {{Symbol: "a.F", Flows: flows, Reorders: true}, {Symbol: "a.F", Pure: true, NumericFlows: numeric}},
		"caveat alone":               {{Symbol: "html/template.JSEscaper", Flows: []model.Flow{noted}}},
		"caveat beside other keys": {{Symbol: "html/template.JSEscaper", Reorders: true, NumericFlows: numeric,
			Flows: []model.Flow{noted, {From: "arg0", To: "arg1"}}}},
	} {
		t.Run(name, func(t *testing.T) {
			rs := madeSet("go", rows...)
			all, read := convertAndRead(t, []*model.RuleSet{rs})
			want := counts{}
			if rows[0].Calls != nil {
				want["calls"] = 1
			}
			if !reflect.DeepEqual(all[0].left, want) {
				t.Fatalf("not converted: %v", all[0].left)
			}
			done := all[0].done
			if len(done.Propagators)+len(done.Sanitizers) < len(rows) {
				t.Fatalf("converted: %+v %+v", done.Propagators, done.Sanitizers)
			}
			for _, e := range provenanceDiffs([]*model.RuleSet{done}, read) {
				t.Error(e)
			}
			w, g := merged(t, []*model.RuleSet{done}), merged(t, read)
			for k := range w {
				if !reflect.DeepEqual(w[k], g[k]) {
					diff(t, k, w[k], g[k])
				}
			}
		})
	}
}

// A row that a model file cannot say is counted by its key and left out as a whole.
func TestFlowsThatCannotBeSaid(t *testing.T) {
	flows := []model.Flow{{From: "arg0", To: "result"}}
	call := []model.CallRow{{Fn: "arg0"}}
	noted := func(to string) model.Flow { return model.Flow{From: "arg0", To: to, ContextDependent: "note"} }
	const escaper = "html/template.JSEscaper"
	for name, c := range map[string]struct {
		rows []model.Propagator
		want counts
	}{
		"calls alone with keys": {[]model.Propagator{{Symbol: "a.F", Calls: call, Reorders: true, Boundary: model.BoundaryStoredData}},
			counts{"reorders": 1, "boundary": 1}},
		"a flow from content": {[]model.Propagator{{Symbol: "a.F", Flows: []model.Flow{{From: "recv.content", To: "result"}}}},
			counts{"flows from .content": 1}},
		"a numeric flow from content": {[]model.Propagator{{Symbol: "a.F", Flows: flows, NumericFlows: []model.Flow{{From: "recv.content", To: "result"}}}},
			counts{"flows from .content": 1}},
		"unknown numeric key": {[]model.Propagator{{Symbol: "a.F", Flows: flows, NumericFlows: []model.Flow{{From: "arg0", To: "result", Bare: true}}}},
			counts{"numeric_flows with bare": 1}},
		"caveat of an unknown function": {[]model.Propagator{{Symbol: "a.F", Flows: []model.Flow{noted("result")}}},
			counts{"context_dependent": 1}},
		"caveat on one of two flows to a place": {[]model.Propagator{{Symbol: escaper, Flows: []model.Flow{noted("result"), {From: "arg1", To: "result"}}}},
			counts{"context_dependent": 1}},
		"caveat on a part": {[]model.Propagator{{Symbol: escaper, Flows: []model.Flow{noted("result.content"), {From: "arg1", To: "result"}}}},
			counts{"context_dependent": 1}},
		"caveat and keep_shape": {[]model.Propagator{{Symbol: escaper, Flows: []model.Flow{{From: "arg0", To: "result", KeepShape: true, ContextDependent: "note"}}}},
			counts{"context_dependent": 1}},
		"caveat and a numeric flow to its place": {[]model.Propagator{{Symbol: escaper, Flows: []model.Flow{noted("result")}, NumericFlows: flows}},
			counts{"context_dependent": 1}},
		"caveat on every flow and reorders": {[]model.Propagator{{Symbol: escaper, Flows: []model.Flow{noted("result")}, Reorders: true}},
			counts{"context_dependent": 1}},
		"unless body on one of two rows": {[]model.Propagator{{Symbol: "a.F", Flows: flows, FlowsUnlessBody: true}, {Symbol: "a.F", Flows: flows}},
			counts{"flows_unless_body": 1}},
	} {
		t.Run(name, func(t *testing.T) {
			// a row that can be said stands beside, so that the file is not empty
			rs := madeSet("go", append(c.rows, model.Propagator{Symbol: "a.Kept", Flows: flows})...)
			all, _ := convertAndRead(t, []*model.RuleSet{rs})
			if !reflect.DeepEqual(all[0].left, c.want) {
				t.Errorf("not converted: got %v, want %v", all[0].left, c.want)
			}
		})
	}
}
