package sites

import (
	"testing"

	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/model"
)

func TestUncoveredDropsTheSinkThatTheInterfaceSaysTheSameOf(t *testing.T) {
	own := []model.Sink{{Symbol: "I.m", Args: []int{0}, Category: "ssrf", Accepts: []string{"user_input"}}}
	same := model.Sink{Symbol: "C.m", Args: []int{0}, Category: "ssrf", Accepts: []string{"user_input"}}
	other := model.Sink{Symbol: "C.m", Args: []int{1}, Category: "ssrf", Accepts: []string{"user_input"}}
	got := uncovered(CallShape{}, []model.Sink{same, other}, own)
	if len(got) != 1 || got[0].Args[0] != 1 {
		t.Fatalf("uncovered = %+v, want only the sink of another position", got)
	}
	if got := uncovered(CallShape{}, []model.Sink{same}, nil); len(got) != 1 {
		t.Fatalf("with no sink on the interface the sink of the implementation stays: %+v", got)
	}
}

// when_arg_type is a pointer, and two rows give two pointers: the same condition is the same, whatever the pointers are
// (it was compared by the pointers, so that the sink of the implementation was never covered, and a call had two sites).
func TestUncoveredComparesTheConditionOfTheTypeByValue(t *testing.T) {
	cond := func() *model.ArgTypeCond { return &model.ArgTypeCond{Arg: 0, Types: []string{"net/http.Request"}} }
	own := []model.Sink{{Symbol: "I.m", Args: []int{0}, Category: "ssrf", WhenArgType: cond()}}
	same := model.Sink{Symbol: "C.m", Args: []int{0}, Category: "ssrf", WhenArgType: cond()}
	if got := uncovered(CallShape{}, []model.Sink{same}, own); len(got) != 0 {
		t.Fatalf("the same condition of two rows is not covered: %+v", got)
	}
	other := model.Sink{Symbol: "C.m", Args: []int{0}, Category: "ssrf", WhenArgType: &model.ArgTypeCond{Arg: 0, Types: []string{"os.File"}}}
	if got := uncovered(CallShape{}, []model.Sink{other}, own); len(got) != 1 {
		t.Fatalf("another condition stays: %+v", got)
	}
	if got := uncovered(CallShape{}, []model.Sink{{Symbol: "C.m", Args: []int{0}, Category: "ssrf"}}, own); len(got) != 1 {
		t.Fatalf("a sink with no condition is not the one with a condition: %+v", got)
	}
}

func TestResolveNamedFindsTheParameterByItsName(t *testing.T) {
	// a call of a method: the receiver, a positional argument, then the named ones by name
	in := ir.Instr{Op: ir.OpCall, Args: []ir.LocalID{0, 1, 2, 3}, ArgNames: []string{"", "", "kind", "limit"}}
	known := namedNames{"C.m": {"kind": true, "limit": true}}
	sink := func(names ...string) model.Sink { return model.Sink{Symbol: "C.m", Named: names, Category: "c"} }

	got, ok := resolveNamed(sink("limit", "kind"), in, 1, known, []string{"C.m"})
	if !ok || len(got.Args) != 2 || got.Args[0] != 2 || got.Args[1] != 1 || len(got.NamedUnresolved) != 0 {
		t.Fatalf("named: [limit, kind] = %+v, %v; want the positions 2 and 1 (the receiver is not counted)", got, ok)
	}
	if _, ok := resolveNamed(sink("other"), in, 1, namedNames{"C.m": {"kind": true, "other": true}}, []string{"C.m"}); ok {
		t.Fatal("a name that the call does not pass (another call has it) is no site")
	}
	got, ok = resolveNamed(sink("kind", "kidn"), in, 1, known, []string{"C.m"})
	if !ok || len(got.Args) != 0 || len(got.NamedUnresolved) != 1 || got.NamedUnresolved[0] != "kidn" {
		t.Fatalf("a name no call has = %+v, %v; want the sink read whole, with the name said", got, ok)
	}
	part := model.Sink{Symbol: "C.m", Category: "c", Parts: []model.SinkPart{{Named: "kind", Field: "url"}}}
	got, ok = resolveNamed(part, in, 1, known, []string{"C.m"})
	if !ok || len(got.Parts) != 1 || got.Parts[0].Arg == nil || *got.Parts[0].Arg != 1 || got.Parts[0].Field != "url" {
		t.Fatalf("a part by name = %+v, %v", got, ok)
	}
	if got, ok := resolveNamed(model.Sink{Symbol: "C.m", Args: []int{0}}, in, 1, known, nil); !ok || len(got.Args) != 1 {
		t.Fatalf("a sink without a name is as it was: %+v, %v", got, ok)
	}
}

func TestByCategoryKeepsTheOrderAndTheRowsOfACategoryTogether(t *testing.T) {
	got := byCategory(CallShape{}, []model.Sink{{Category: "a", Args: []int{0}}, {Category: "b", Args: []int{1}}, {Category: "a", Args: []int{1}}})
	if len(got) != 2 || len(got[0]) != 2 || got[0][0].Category != "a" || got[1][0].Category != "b" {
		t.Fatalf("byCategory = %+v", got)
	}
	// the same positions under another category: one sink, as it was
	got = byCategory(CallShape{}, []model.Sink{{Category: "a", Args: []int{1}}, {Category: "b", Args: []int{1}}})
	if len(got) != 1 || len(got[0]) != 2 || got[0][0].Category != "a" {
		t.Fatalf("the same positions are one site: %+v", got)
	}
}

// Rows with and without self_first and equal positions read one operand on a direct call and two through a trait.
func TestRowsThatCountFromAnotherArg0AreNotTheSameSink(t *testing.T) {
	self := model.Sink{Args: []int{0}, Category: "a", SelfFirst: true}
	plain := model.Sink{Args: []int{0}, Category: "a"}
	other := model.Sink{Args: []int{0}, Category: "b"}
	for name, tc := range map[string]struct {
		call            CallShape
		uncovered, site int
	}{
		"direct": {CallShape{}, 0, 1},
		"trait":  {CallShape{Dynamic: true, HasRecv: true}, 1, 2},
	} {
		if got := uncovered(tc.call, []model.Sink{plain}, []model.Sink{self}); len(got) != tc.uncovered {
			t.Errorf("%s: uncovered = %+v, want %d rows", name, got, tc.uncovered)
		}
		if got := byCategory(tc.call, []model.Sink{self, other}); len(got) != tc.site {
			t.Errorf("%s: byCategory = %+v, want %d sites", name, got, tc.site)
		}
	}
}

func TestFieldKeyOf(t *testing.T) {
	for _, c := range []struct{ typ, field, want string }{
		{"net/http.Request", "Body", "net/http.Request.Body"},
		{"*net/http.Request", "Body", "net/http.Request.Body"},
		{"octocrab::models::issues::Issue", "body", "octocrab::models::issues::Issue.body"},
		{"&octocrab::models::issues::Issue", "body", "octocrab::models::issues::Issue.body"},
		{"&mut octocrab::models::issues::Issue", "body", "octocrab::models::issues::Issue.body"},
		{"octocrab::Page<octocrab::models::issues::Issue>", "items", "octocrab::Page.items"},
		{"(octocrab::A, octocrab::B)", "0", ""},
		{"std::string::String", "", ""},
	} {
		if got := fieldKeyOf(c.typ, c.field); got != c.want {
			t.Errorf("fieldKeyOf(%q, %q) = %q, want %q", c.typ, c.field, got, c.want)
		}
	}
}

// Two sinks whose names no call has both read the whole call. They are one site only while that gives no category a
// source that its rule does not take.
func TestByCategoryOfNamesThatNoCallHas(t *testing.T) {
	whole := func(category, name string, accepts ...string) model.Sink {
		s, ok := resolveNamed(model.Sink{Category: category, Named: []string{name}, Accepts: accepts}, ir.Instr{}, 0, namedNames{}, []string{"a.F"})
		if !ok || len(s.NamedUnresolved) != 1 {
			t.Fatalf("resolveNamed(%s) = %+v, %v", name, s, ok)
		}
		return s
	}
	for _, c := range []struct {
		name  string
		a, b  model.Sink
		sites int
	}{
		{"two names, different sources", whole("a", "x", "one"), whole("b", "y", "one", "two"), 2},
		{"two names, the same sources", whole("a", "x", "one"), whole("b", "y", "one"), 1},
		{"one name, different sources", whole("a", "x", "one"), whole("b", "x", "two"), 1},
		{"positions, different sources", model.Sink{Category: "a", Args: []int{0}, Accepts: []string{"one"}}, model.Sink{Category: "b", Args: []int{0}}, 1},
	} {
		if got := byCategory(CallShape{}, []model.Sink{c.a, c.b}); len(got) != c.sites {
			t.Errorf("%s: byCategory = %+v, want %d", c.name, got, c.sites)
		}
	}
}
