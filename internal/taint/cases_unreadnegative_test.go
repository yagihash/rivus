package taint

import (
	"path/filepath"
	"testing"

	"github.com/yagihash/rivus/internal/testutil"
)

// A summary names what a function that is not read had by the index of an element, which is below zero for one that is no
// parameter: the caller notes it for its own data (testdata/go/cases/unreadnegative).
func TestUnreadHadOfRecovered(t *testing.T) {
	dir := filepath.Join(testutil.Testdata(), "cases", "unreadnegative")
	checkCaseRules(t, "unreadnegative", testutil.Layered(t, nil, filepath.Join(testutil.Testdata(), "rules.yaml"),
		filepath.Join(testutil.Testdata(), "rules.rules.yaml"), filepath.Join(dir, "rules.yaml")))
}
