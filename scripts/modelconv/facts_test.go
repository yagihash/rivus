package main

import (
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/yagihash/rivus/internal/model"
	"github.com/yagihash/rivus/internal/modelfile"
)

// factRows is what a set says in the sections of factKeys, without where each row comes from.
func factRows(rs *model.RuleSet) model.RuleSet {
	out := model.RuleSet{
		ConfigReads: slices.Clone(rs.ConfigReads), Globals: slices.Clone(rs.Globals),
		Roles: slices.Clone(rs.Roles), Runs: slices.Clone(rs.Runs),
	}
	for i := range out.ConfigReads {
		out.ConfigReads[i].Provenance = model.Provenance{}
	}
	for i := range out.Globals {
		out.Globals[i].Provenance = model.Provenance{}
	}
	for i := range out.Roles {
		out.Roles[i].Provenance = model.Provenance{}
	}
	for i := range out.Runs {
		out.Runs[i].Provenance = model.Provenance{}
	}
	return out
}

// The rows of those sections are read from the model files as the embedded files say them. The merged rules do not show
// every key of a row (the arguments of runs), and a section that is neither converted nor counted shows in no other
// comparison.
func TestEmbeddedFactRowsAreRead(t *testing.T) {
	embedded, _, read := readBack(t)
	for i, rs := range embedded {
		if want, got := factRows(rs), factRows(read[i]); !reflect.DeepEqual(want, got) {
			t.Errorf("%s: facts read:\nwant %+v\n got %+v", rs.Origin, want, got)
		}
	}
}

// Each section has two rows or more, and one function has a row in every section that names functions, beside its
// sources, sinks and flows.
func TestFactSectionsTogether(t *testing.T) {
	const both, other = "dart:async#StreamController.new", "dart:async#StreamController.add"
	// the roles of the merged rules keep where they come from
	p := model.Provenance{Origin: model.OriginBuiltin}
	rs := &model.RuleSet{Name: "rivus/dart/made@1", Origin: "builtin:dart-made.yaml",
		Sources:     []model.Source{{Kind: model.KindCallResult, Symbol: both, Labels: []string{"user_input"}}},
		Sinks:       []model.Sink{{Symbol: both, Category: "sql_injection", Args: []int{0}}},
		Propagators: []model.Propagator{{Symbol: both, Flows: []model.Flow{{From: "arg0", To: "result"}}}},
		ConfigReads: []model.ConfigRead{{Symbol: both}, {Symbol: other}},
		Globals: []model.GlobalRule{
			{Symbol: "dart:io#stderr", Holds: model.HoldsNothing},
			{Symbol: "dart:io#stdout", Holds: model.HoldsEverything},
		},
		Roles: []model.RoleRow{
			{Provenance: p, Symbol: both, Role: model.RoleControllerNew, SyncArg: "sync", OrderArgs: []string{"onListen", "onCancel"}},
			{Provenance: p, Symbol: other, Role: model.RoleControllerAdd},
		},
		Runs: []model.RunsRow{
			{Symbol: both, Runs: model.RunsReceiver},
			{Symbol: both, Runs: model.RunsMethods, At: "arg0", Methods: []string{"close"}},
			{Symbol: other, Runs: model.RunsOperands, At: "arg1", Format: "arg0"},
		},
	}
	all, read := convertAndRead(t, []*model.RuleSet{rs})
	if len(all[0].left) > 0 {
		t.Fatalf("not converted: %v", all[0].left)
	}
	if want, got := factRows(rs), factRows(read[0]); !reflect.DeepEqual(want, got) {
		t.Errorf("facts read:\nwant %+v\n got %+v", want, got)
	}
	w, g := merged(t, []*model.RuleSet{all[0].done}), merged(t, read)
	for k := range w {
		if !reflect.DeepEqual(w[k], g[k]) {
			diff(t, k, w[k], g[k])
		}
	}
}

// A row that says why it is there, or that was generated, cannot be said by an item, which has no place for that: it is
// counted, and the rows beside it are converted.
func TestFactWithProvenanceIsCounted(t *testing.T) {
	why := model.Provenance{Rationale: "asked for"}
	generated := model.Provenance{Origin: model.OriginGenerated, Decision: model.DecisionIDs{"d"}}
	rs := &model.RuleSet{Name: "rivus/dart/made@1", Origin: "builtin:dart-made.yaml",
		ConfigReads: []model.ConfigRead{{Provenance: why, Symbol: "a.Why"}, {Symbol: "a.Kept"}},
		Globals:     []model.GlobalRule{{Provenance: why, Symbol: "a.V", Holds: model.HoldsNothing}},
		Roles:       []model.RoleRow{{Provenance: why, Symbol: "a.Add", Role: model.RoleControllerAdd}},
		Runs:        []model.RunsRow{{Provenance: generated, Symbol: "a.Run", Runs: model.RunsReceiver}},
	}
	all, read := convertAndRead(t, []*model.RuleSet{rs})
	if want := (counts{"rationale": 3, "decision": 1, "origin generated": 1}); !reflect.DeepEqual(all[0].left, want) {
		t.Errorf("not converted: got %v, want %v", all[0].left, want)
	}
	if want, got := (model.RuleSet{ConfigReads: []model.ConfigRead{{Symbol: "a.Kept"}}}), factRows(read[0]); !reflect.DeepEqual(want, got) {
		t.Errorf("facts read:\nwant %+v\n got %+v", want, got)
	}
}

// read_impls is not converted: the set that says it counts it, and its rows are converted as those of one that does not.
func TestReadImplsIsCounted(t *testing.T) {
	for _, on := range []bool{true, false} {
		rs := &model.RuleSet{Name: "rivus/rust/made@1", Origin: "builtin:rust-made.yaml", ReadImpls: on,
			ConfigReads: []model.ConfigRead{{Symbol: "std::env::var"}},
		}
		want := counts{}
		if on {
			want["read_impls"] = 1
		}
		all, read := convertAndRead(t, []*model.RuleSet{rs})
		if !reflect.DeepEqual(all[0].left, want) {
			t.Errorf("read_impls %v: not converted %v, want %v", on, all[0].left, want)
		}
		if len(read[0].ConfigReads) != 1 {
			t.Errorf("read_impls %v: config reads %+v", on, read[0].ConfigReads)
		}
	}
}

// A function has one item of each sort, and of each way of running code: two rows of one way are not joined or dropped,
// the reader refuses the file that says both.
func TestTwoFactsOfOneSortAreRefused(t *testing.T) {
	for _, n := range []int{1, 2} {
		c, err := convert(&model.RuleSet{Name: "rivus/go/made@1", Origin: "builtin:go-made.yaml",
			Runs: []model.RunsRow{
				{Symbol: "a.F", Runs: model.RunsMethods, At: "arg0", Methods: []string{"Len"}},
				{Symbol: "a.F", Runs: model.RunsMethods, At: "arg1", Methods: []string{"Less"}},
			}[:n],
		})
		if err != nil {
			t.Fatal(err)
		}
		_, err = modelfile.Load([]modelfile.File{{Name: c.name, Data: c.data, Bundled: true}})
		if refused := err != nil && strings.Contains(err.Error(), string(modelfile.CodeDuplicateRow)); refused != (n == 2) {
			t.Errorf("%d rows: %v", n, err)
		}
	}
}
