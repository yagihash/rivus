package taint

import (
	"testing"

	"github.com/yagihash/rivus/internal/model"
	"github.com/yagihash/rivus/internal/sites"
)

// What a function that is not read had is followed only in a program that has a sink reading a part of a value: the
// bundled rows that need it are in every run's rules, and a program that calls none of them must not pay for them. A
// sink inside a dependency counts when those are collected.
func TestFollowsWhatWasHadOnlyWhereASinkReadsAPart(t *testing.T) {
	rules := &model.Rules{
		Sinks:       map[string][]model.Sink{"mk": {{Category: "ssrf", Args: []int{0}}}, "send": {{Category: "ssrf", Field: "URL"}}},
		Propagators: map[string][]model.Propagator{"mk": {{Flows: []model.Flow{{From: "arg0", To: "result.URL"}}}}},
	}
	listed := func(id, field string) *sites.Result {
		s := &sites.Site{ID: id, Category: "ssrf", Sink: []model.Sink{{Category: "ssrf", Field: field}}}
		return &sites.Result{Sites: []*sites.Site{s}, ByID: map[string]*sites.Site{id: s}}
	}
	for _, c := range []struct {
		name     string
		own, dep *sites.Result
		want     bool
	}{
		{"a sink of the whole value", listed("a", ""), nil, false},
		{"a sink of a part", listed("a", "URL"), nil, true},
		{"a sink of a part in a dependency", listed("a", ""), listed("b", "URL"), true},
		{"a sink of the whole value in a dependency", listed("a", ""), listed("b", ""), false},
	} {
		opts := DefaultOptions()
		if c.dep != nil {
			opts.DependencySinks = &DependencySinks{Sites: c.dep, Limit: DefaultDependencySinkLimit}
		}
		e := New(nil, nil, c.own, rules, opts)
		if got := e.made != nil; got != c.want {
			t.Errorf("%s: the calls that make an object are followed %t, want %t", c.name, got, c.want)
		}
		if !c.want && e.receivedEmpty != nil {
			t.Errorf("%s: what the received values had is followed", c.name)
		}
	}
}
