package model

import (
	"reflect"
	"testing"
)

type canonStub map[string]string

func (m canonStub) Canon(s string) string {
	if t, ok := m[s]; ok {
		return t
	}
	return s
}

func (m canonStub) CanonPath(s string) string {
	for _, pub := range []string{"web::Query::get", "web::Query"} {
		if len(s) >= len(pub) && s[:len(pub)] == pub {
			return m[pub] + s[len(pub):]
		}
	}
	return s
}

// A rule that names the public path meets the program that names the definition: the keys of the rules, the symbols they hold and the
// types of the param_type sources are renamed, and what has no alias stays.
func TestRulesCanonicalizeRenamesWhatTheRulesName(t *testing.T) {
	r := Merge(&RuleSet{
		Sources: []Source{
			{Kind: KindParamType, Type: "web::Query", Labels: []string{"user_input"}},
			{Kind: KindCallResult, Symbol: "other::read", Labels: []string{"user_input"}},
		},
		Sinks: []Sink{{Symbol: "web::Query::get", Category: "x"}},
	})
	r.Canonicalize(canonStub{"web::Query": "web::query::Query", "web::Query::get": "web::query::Query::get"})
	if got := r.ParamTypes[0].Type; got != "web::query::Query" {
		t.Errorf("param type = %q", got)
	}
	if _, ok := r.Sinks["web::query::Query::get"]; !ok || len(r.Sinks) != 1 {
		t.Errorf("sink keys = %v", reflect.ValueOf(r.Sinks).MapKeys())
	}
	if r.Sinks["web::query::Query::get"][0].Symbol != "web::query::Query::get" {
		t.Errorf("the symbol that the sink holds is not renamed")
	}
	if _, ok := r.CallSources["other::read"]; !ok {
		t.Errorf("a name with no alias is renamed")
	}
}

// A package variable that a rule says holds nothing, named by the public path, is the variable of the program.
func TestRulesCanonicalizeRenamesGlobals(t *testing.T) {
	r := Merge(&RuleSet{Globals: []GlobalRule{{Symbol: "web::Query::LIMIT", Holds: HoldsNothing}}})
	r.Canonicalize(canonStub{"web::Query": "web::query::Query"})
	if !r.HoldsNothing("web::query::Query::LIMIT") || r.HoldsNothing("web::Query::LIMIT") {
		t.Errorf("globals = %v", r.GlobalsHoldNothing)
	}
}
