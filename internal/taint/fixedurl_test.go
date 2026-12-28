package taint

import (
	"path/filepath"
	"testing"

	"github.com/yagihash/rivus/internal/testutil"
)

// Where the constant beginning of a string fixes the host of the URL made from it, the flow reaches the path and the query
// of the URL and not its host (testdata/go/cases/fixedurl).
func TestFixedURLHost(t *testing.T) {
	checkCaseRules(t, "fixedurl", testutil.Layered(t, nil, filepath.Join(testutil.Testdata(), "rules.yaml"),
		filepath.Join(testutil.Testdata(), "rules.rules.yaml"), filepath.Join(testutil.Testdata(), "cases", "fixedurl", "rules.yaml")))
}
