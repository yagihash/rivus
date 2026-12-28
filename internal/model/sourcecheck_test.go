package model

import "testing"

// A value is checked at a place only where every rule that gives it the label says the same check.
func TestSharedCheck(t *testing.T) {
	check := Sanitizer{Drops: []string{"a"}, Adds: []string{"x"}, Neutralises: &[]string{"r"}}
	other := Sanitizer{Drops: []string{"a"}, Adds: []string{"y"}, Neutralises: &[]string{"r"}}
	with := func(c Sanitizer) Source { return Source{Labels: []string{"a"}, Checked: map[string]Sanitizer{"a": c}} }
	bare, elsewhere := Source{Labels: []string{"a"}}, Source{Labels: []string{"b"}}
	for name, c := range map[string]struct {
		srcs []Source
		want bool
	}{
		"one":                        {[]Source{with(check)}, true},
		"the same twice":             {[]Source{with(check), with(check)}, true},
		"another label beside it":    {[]Source{elsewhere, with(check)}, true},
		"one without, after":         {[]Source{with(check), bare}, false},
		"one without, before":        {[]Source{bare, with(check)}, false},
		"one with another check":     {[]Source{with(check), with(other)}, false},
		"no rule that gives a check": {[]Source{bare}, false},
		"no rule of the label":       {[]Source{elsewhere}, false},
	} {
		if _, got := SharedCheck(c.srcs, "a"); got != c.want {
			t.Errorf("%s: %t, want %t", name, got, c.want)
		}
	}
}
