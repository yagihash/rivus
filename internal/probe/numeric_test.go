package probe

import (
	"slices"
	"strings"
	"testing"
)

// Each function is compared without and with the flows of numbers: every entry it gives, and no other.
func TestNumericVerdicts(t *testing.T) {
	cases := []struct {
		name           string
		plain, numeric []string
	}{
		{"(*Queue).Len", []string{"recv>: match"}, []string{"recv>result0: not in the row (numeric)"}},
		{"(*Queue).Count", []string{"recv>: match"}, []string{"recv>result0: match"}},
		{"TypeName", []string{"arg0>: number argument"}, []string{"arg0>result0: not in the row (numeric)"}},
		{"Refuse", []string{"arg0>result0: cannot confirm"},
			[]string{"arg0>result0: not in the body (numeric)", "arg0>result1: not in the row (numeric)"}},
		{"Version", []string{"arg0>: match"}, []string{"arg0>: match"}},
		{"Parsed", []string{"arg0>: cannot confirm"}, []string{"arg0>result0: not in the row (numeric)"}},
		// passed to a call that is not read
		{"Save", []string{"arg0>: cannot confirm", "arg1>: cannot confirm"}, []string{"arg0>: cannot confirm", "arg1>: cannot confirm"}},
		// a sink that only a number reaches
		{"Kill", []string{"arg0>: number argument"},
			[]string{"arg0>result0: not in the row (numeric)", "arg0>sink:command_injection: not in the row (numeric)"}},
		// a flow that the summary names without the flag too, from a number
		{"Spelled", []string{"arg0>result0: number argument"}, []string{"arg0>result0: not in the row (numeric)"}},
		{"Same", []string{"arg0>result0: number argument"}, []string{"arg0>result0: not in the row (numeric)"}},
		// a character is followed without the flag too: its flow is not one of numbers
		{"Letter", []string{"arg0>result0: not in the row"}, []string{"arg0>result0: not in the row"}},
		{"Octet", []string{"arg0>result0: not in the row"}, []string{"arg0>result0: not in the row"}},
		// a number that a bundled row gives nothing: with the flag it is not denied either
		{"Counted", []string{"arg0>: cannot confirm"}, []string{"arg0>result0: cannot confirm"}},
		{"Waits", []string{"arg0>: cannot confirm"}, []string{"arg0>: cannot confirm"}},
		// a flow that flows says too is not one of numbers
		{"Zero", []string{"arg0>result0: not in the body"}, []string{"arg0>result0: not in the body"}},
		// a flow that only numeric_moves says is still listed without the flag, as one that cannot be confirmed
		{"Dropped", []string{"arg0>result0: cannot confirm"}, []string{"arg0>result0: not in the body (numeric)"}},
		// a flow of text is not marked
		{"Join", []string{"arg0>result0: match", "arg1>result0: not in the row"},
			[]string{"arg0>result0: match", "arg1>result0: not in the row"}},
	}
	for _, numeric := range []bool{false, true} {
		r := probeLib(t, Config{Packages: []string{"example.com/lib"}, Numeric: numeric})
		got := map[string][]string{}
		for _, f := range r.Funcs {
			name := strings.Replace(f.Symbol, "example.com/lib.", "", 1)
			for i, line := range lines(f) {
				if f.Entries[i].Numeric {
					line += " (numeric)"
				}
				got[name] = append(got[name], line)
			}
		}
		for _, c := range cases {
			want := c.plain
			if numeric {
				want = c.numeric
			}
			if !slices.Equal(got[c.name], want) {
				t.Errorf("numeric=%v %s: %q, want %q", numeric, c.name, got[c.name], want)
			}
		}
	}
}
