package valuecalls

import "testing"

func TestWithoutTypeArgs(t *testing.T) {
	for _, c := range []struct {
		in, want string
		had      bool
	}{
		{"pkg.F$1", "pkg.F$1", false},
		{"pkg.F[int]$1", "pkg.F$1", true},
		{"pkg.F[map[string][]int, T]$1", "pkg.F$1", true},
		{"(*pkg.T[int]).M$2", "(*pkg.T).M$2", true},
	} {
		got, had := withoutTypeArgs(c.in)
		if got != c.want || had != c.had {
			t.Errorf("withoutTypeArgs(%q) = %q, %v; want %q, %v", c.in, got, had, c.want, c.had)
		}
	}
}
