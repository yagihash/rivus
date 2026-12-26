package testutil

import (
	"fmt"
	"strings"
	"testing"
)

// verdict records how SkipOrFail ends a test.
type verdict struct {
	testing.TB
	skipped, failed string
}

func (v *verdict) Helper()                      {}
func (v *verdict) Skip(args ...any)             { v.skipped = fmt.Sprint(args...) }
func (v *verdict) Fatalf(f string, args ...any) { v.failed = fmt.Sprintf(f, args...); panic(v) }

// A missing extractor skips the test, and fails it where the run says that the extractor is required.
func TestSkipOrFail(t *testing.T) {
	for _, tc := range []struct {
		require string
		fails   bool
	}{{"", false}, {"0", false}, {"1", true}} {
		t.Setenv("RIVUS_REQUIRE_RUST", tc.require)
		v := &verdict{TB: t}
		func() {
			defer func() {
				if r := recover(); r != nil && r != any(v) {
					panic(r)
				}
			}()
			SkipOrFail(v, "RIVUS_RUST", "no other one either")
		}()
		got, other := v.skipped, v.failed
		if tc.fails {
			got, other = other, got
		}
		if other != "" || !strings.HasPrefix(got, "RIVUS_RUST is not set") || !strings.HasSuffix(got, "; no other one either") {
			t.Errorf("RIVUS_REQUIRE_RUST=%q: skipped %q, failed %q", tc.require, v.skipped, v.failed)
		}
	}
}
