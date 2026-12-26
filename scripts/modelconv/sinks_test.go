package main

import (
	"maps"
	"reflect"
	"slices"
	"testing"

	"github.com/yagihash/rivus/internal/model"
)

// sinksRead are the sinks that rivus reads from the conversion of the sets, without where they come from.
func sinksRead(t *testing.T, sets ...*model.RuleSet) (left counts, sinks []model.Sink) {
	t.Helper()
	all, read := convertAndRead(t, sets)
	left = counts{}
	for i, rs := range read {
		left.add(all[i].left)
		for _, s := range rs.Sinks {
			s.Provenance = model.Provenance{}
			sinks = append(sinks, s)
		}
	}
	return left, sorted(sinks)
}

// Each shape that the bundled sinks have is the same sink after the conversion, and a sink without accepts takes every
// value while one with user_input takes that only.
func TestSinkShapes(t *testing.T) {
	input := []string{"user_input"}
	sink := func(symbol, category string, accepts []string, s model.Sink) model.Sink {
		s.Symbol, s.Category, s.Accepts = symbol, category, accepts
		return s
	}
	goSet := &model.RuleSet{Name: "rivus/go/made@1", Origin: "builtin:go-made.yaml",
		Sources:     []model.Source{{Kind: model.KindCallResult, Symbol: "a.Both", Labels: []string{"user_input"}}},
		Propagators: []model.Propagator{{Symbol: "a.Both", Flows: []model.Flow{{From: "arg0", To: "result"}}}},
		Sinks: []model.Sink{
			sink("a.Any", "sql_injection", nil, model.Sink{Args: []int{1}}),
			sink("a.Input", "xss", input, model.Sink{Args: []int{1}}),
			sink("a.Every", "command_injection", nil, model.Sink{}),
			sink("a.Field", "sql_injection", nil, model.Sink{Args: []int{1}, Field: "SQL"}),
			sink("a.Recv", "sql_injection", nil, model.Sink{Recv: true, Field: "Config.Q"}),
			sink("a.Parts", "resource_name", nil, model.Sink{Parts: []model.SinkPart{{Arg: new(0), Field: "[].value.content.wrapped.yield.return"}}}),
			sink("a.Both", "ssrf", nil, model.Sink{Args: []int{0}}),
			sink("a.Both", "path_traversal", nil, model.Sink{Args: []int{1}}),
			sink("a.Twice", "resource_name", nil, model.Sink{Args: []int{0, 1}}),
			sink("a.Twice", "resource_name", nil, model.Sink{Args: []int{2}, Field: "Ref"}),
		},
	}
	dartSet := &model.RuleSet{Name: "rivus/dart/made@1", Origin: "builtin:dart-made.yaml",
		Sinks: []model.Sink{
			sink("package:a/a.dart#any", "sql_injection", nil, model.Sink{Args: []int{0}, Field: "query"}),
			sink("package:a/a.dart#input", "sql_injection", input, model.Sink{Args: []int{0}}),
			sink("package:a/a.dart#named", "xss", input, model.Sink{Named: []string{"body"}}),
			sink("package:a/a.dart#mixed", "open_redirect", input, model.Sink{Args: []int{0}, Named: []string{"location"}}),
			sink("package:a/a.dart#plain", "resource_name", nil, model.Sink{Named: []string{"id"}}),
		},
	}
	left, got := sinksRead(t, goSet, dartSet)
	if len(left) > 0 {
		t.Errorf("not converted: %v", left)
	}
	want := slices.Concat(goSet.Sinks[:8], dartSet.Sinks)
	// the short form of a part is read as a part
	for i, s := range want {
		if s.Field != "" {
			want[i].Parts, want[i].Field, want[i].Args, want[i].Recv = s.PartList(), "", nil, false
		}
	}
	// the rows of one function and category are one sink
	want = append(want, sink("a.Twice", "resource_name", nil, model.Sink{Args: []int{0, 1}, Parts: []model.SinkPart{{Arg: new(2), Field: "Ref"}}}))
	if want = sorted(want); !reflect.DeepEqual(got, want) {
		t.Errorf("got  %+v\nwant %+v", got, want)
	}
}

// A sink that a use and a rule cannot say is counted by each key that stops it and left out, and the sinks beside it are
// converted.
func TestSinkNotConverted(t *testing.T) {
	row := func(symbol, category string, s model.Sink) model.Sink {
		s.Symbol, s.Category = symbol, category
		return s
	}
	input := []string{"user_input"}
	goSet := &model.RuleSet{Name: "rivus/go/made@1", Origin: "builtin:go-made.yaml",
		Sinks: []model.Sink{
			row("a.Kept", "sql_injection", model.Sink{Args: []int{0}}),
			// a use with conditions cannot be at a place that the second pair of the rule names
			row("a.Conditions", "sql_injection", model.Sink{Args: []int{1}, UnlessArgValue: &model.ArgValueCond{Values: []string{"x"}}}),
			row("a.Recv", "sql_injection", model.Sink{Recv: true}),
			row("a.Field", "sql_injection", model.Sink{Args: []int{0, 1}, Field: "Q"}),
			row("a.Varargs", "sql_injection", model.Sink{Varargs: model.VarargSet{All: true}}),
			row("a.Match", "sql_injection", model.Sink{Match: "implementations", MaxImplementations: 3}),
			row("a.Category", "made_up", model.Sink{}),
			row("a.Content", "sql_injection", model.Sink{Accepts: []string{"file_content"}}),
			row("a.Resource", "resource_name", model.Sink{Accepts: input}),
			row("a.Markup", "xss", model.Sink{}),
		},
	}
	rustSet := &model.RuleSet{Name: "rivus/rust/made@1", Origin: "builtin:rust-made.yaml",
		Sinks: []model.Sink{
			row("a::B::c", "sql_injection", model.Sink{Accepts: input, Recv: true, Field: "q"}),
			row("a::B::d", "xss", model.Sink{Accepts: input, Recv: true, Field: "q", WhenArgType: &model.ArgTypeCond{Recv: true, Types: []string{"a::W"}}}),
			row("a::B::e", "xss", model.Sink{Accepts: input, Args: []int{0}, UnlessHeaderSet: &model.HeaderSetCond{Recv: true, Via: "a::H", Set: "a::S", Key: "k", Values: []string{"v"}}}),
		},
	}
	left, got := sinksRead(t, goSet, rustSet)
	want := counts{"conditions without accepts": 1, "recv": 4, "field": 1,
		"varargs": 1, "match": 1, "max_implementations": 1, "category made_up": 1, "accepts of sql_injection": 1,
		"accepts of resource_name": 1, "accepts of xss": 1}
	if !maps.Equal(left, want) {
		t.Errorf("not converted:\n got %v\nwant %v", left, want)
	}
	if len(got) != 1 || got[0].Symbol != "a.Kept" {
		t.Errorf("sinks read: %+v", got)
	}
}
