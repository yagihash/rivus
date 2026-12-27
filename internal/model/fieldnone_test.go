package model

import "testing"

// A summary keeps the mark of a forgotten type only when a field of its own is said to be no source.
func TestSaysFieldNone(t *testing.T) {
	none := Source{Kind: KindField, BySpecificity: true}
	labelled := Source{Kind: KindField, BySpecificity: true, Labels: []string{"http.request"}}
	for name, c := range map[string]struct {
		rows map[string][]Source
		want bool
	}{
		"no rows":                  {nil, false},
		"a labelled field":         {map[string][]Source{"p.T.F": {labelled}}, false},
		"a field said to be none":  {map[string][]Source{"p.T.F": {none}}, true},
		"beside a labelled row":    {map[string][]Source{"p.T.F": {labelled, none}}, true},
		"beside a labelled field":  {map[string][]Source{"p.T.F": {labelled}, "p.T.G": {none}}, true},
		"every field of the type":  {map[string][]Source{"p.T.*": {none}}, false},
		"a row that ranks nothing": {map[string][]Source{"p.T.F": {{Kind: KindField}}}, false},
	} {
		if got := SaysFieldNone(c.rows); got != c.want {
			t.Errorf("%s: %v, want %v", name, got, c.want)
		}
	}
}
