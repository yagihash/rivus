package model

import (
	"slices"
	"testing"
)

// The rules of a rule file add up: the field and every field of its type, and the file cannot say that one wins.
func TestFieldSourcesOfRuleFiles(t *testing.T) {
	rs := built(t, "r.yaml", RuleSet{Name: "a/b", Sources: []Source{
		{Kind: KindField, Field: "a.T.*", Labels: []string{"user_input"}},
		{Kind: KindField, Field: "a.T.F", Labels: []string{"file_content"}},
	}})
	var got []string
	for _, s := range FieldSources(Merge(rs).Fields, "a.T.F") {
		got = append(got, s.Labels...)
	}
	if want := []string{"file_content", "user_input"}; !slices.Equal(got, want) {
		t.Errorf("labels = %q, want %q", got, want)
	}
}

// The rules made of model files win by name against each other only: a rule of a rule file still adds up.
func TestFieldSourcesBesideRuleFiles(t *testing.T) {
	old := Source{Kind: KindField, Labels: []string{"old"}}
	every := Source{Kind: KindField, Labels: []string{"every"}, BySpecificity: true}
	none := Source{Kind: KindField, BySpecificity: true}
	for _, c := range []struct {
		name       string
		field, all []Source
		want       []string
	}{
		{"a none beside a rule file's rule of every field", []Source{none}, []Source{old, every}, []string{"old"}},
		{"a rule file's rule of the field", []Source{old}, []Source{every}, []string{"old", "every"}},
		{"a none of every field beside a rule file's rule of the field", []Source{old}, []Source{none}, []string{"old"}},
	} {
		var got []string
		for _, s := range FieldSources(map[string][]Source{"a.T.F": c.field, "a.T.*": c.all}, "a.T.F") {
			got = append(got, s.Labels...)
		}
		if !slices.Equal(got, c.want) {
			t.Errorf("%s: %q, want %q", c.name, got, c.want)
		}
	}
}
