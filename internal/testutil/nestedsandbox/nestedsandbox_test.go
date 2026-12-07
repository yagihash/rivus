package nestedsandbox

import (
	"testing"
)

// fakeT records what Skip did to it, without stopping the test that runs it.
type fakeT struct {
	testing.TB
	skipped, failed bool
}

func (f *fakeT) Helper()                        {}
func (f *fakeT) Skipf(string, ...any)           { f.skipped = true }
func (f *fakeT) Fatalf(string, ...any)          { f.failed = true }
func (f *fakeT) Logf(format string, a ...any)   {}
func (f *fakeT) Errorf(format string, a ...any) { f.failed = true }

func TestSkip(t *testing.T) {
	for _, c := range []struct {
		env, ci         string
		skipped, failed bool
	}{
		{"", "", false, false},
		{"", "true", false, false},
		{"1", "", true, false},
		{"0", "", false, false},
		{"1", "true", false, true},
		{"0", "true", false, true},
	} {
		t.Setenv(Env, c.env)
		t.Setenv("CI", c.ci)
		f := &fakeT{}
		Skip(f)
		if f.skipped != c.skipped || f.failed != c.failed {
			t.Errorf("%s=%q CI=%q: skipped=%v failed=%v, want skipped=%v failed=%v", Env, c.env, c.ci, f.skipped, f.failed, c.skipped, c.failed)
		}
	}
}
