package main

import (
	"testing"

	"github.com/yagihash/rivus/internal/testutil"
)

// skipOrFail is testutil.SkipOrFail.
func skipOrFail(t *testing.T, name string, why ...string) {
	t.Helper()
	testutil.SkipOrFail(t, name, why...)
}
