package main

import (
	"fmt"
	"path/filepath"
	"testing"

	"github.com/yagihash/rivus/internal/frontend/gossa"
	"github.com/yagihash/rivus/internal/model/builtin"
)

// The shipped rules are made by the first job of a batch that needs them, and by none after it. Not parallel: the count is
// of the process.
func TestBatchAssemblesShippedRulesOnce(t *testing.T) {
	resetGC(t)
	dir, _ := batchModule(t)
	session, err := gossa.NewSession(dir, []string{"./fx/..."}, gossa.Options{Deps: true})
	if err != nil {
		t.Fatal(err)
	}
	var first int
	for i := range 20 {
		j := batchJob{
			Args:   []string{"-no-project-rules", "-detail", "summary", "-rules", "builtin:go/gin", "-C", filepath.Join(dir, "fx", "c")},
			Output: filepath.Join(dir, fmt.Sprintf("%d.out.json", i)),
		}
		if r := runBatchJob(j, session); r.Exit != 0 || r.Error != "" {
			t.Fatalf("job %d: %+v", i, r)
		}
		if i == 0 {
			first = builtin.Assembled()
		} else if got := builtin.Assembled(); got != first {
			t.Fatalf("job %d made %d shipped rule sets", i, got-first)
		}
	}
	if first == 0 {
		t.Fatal("no shipped rule set was counted")
	}
}
