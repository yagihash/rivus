package taint

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/yagihash/rivus/internal/testutil"
)

// BenchmarkApplySummary times a run of the engine on generated modules whose work is the application of summaries
// (applySummary), each with its weight in another place; generating and loading are not timed. Run it with:
//
//	go test -run '^$' -bench ApplySummary -cpuprofile cpu.out ./internal/taint
func BenchmarkApplySummary(b *testing.B) {
	for _, s := range []struct {
		name, shape string
		size        []string
	}{
		{"callchain", "callchain", []string{"-calls", "2000"}},               // a long chain of calls
		{"closures", "visitor", []string{"-walkers", "12"}},                  // many closures passed to one function, by functions that call each other
		{"widestruct", "stagefield", []string{"-fields", "8", "-ops", "20"}}, // structs of many fields through a chain of middleware
		{"sentinel", "sentinel", []string{"-sentinels", "5"}},                // the object of a package variable stored into many places
	} {
		b.Run(s.name, func(b *testing.B) {
			dir := filepath.Join(b.TempDir(), "m")
			args := []string{"run", "../testutil/goscalegen", "-out", dir, "-funcs", "1", "-pkgs", "1", "-shapes", s.shape}
			out, err := exec.Command("go", append(args, s.size...)...).CombinedOutput()
			if err != nil {
				b.Fatalf("goscalegen: %v\n%s", err, out)
			}
			var files []string
			for _, f := range []string{"rules.yaml", "rules.rules.yaml"} {
				if _, err := os.Stat(filepath.Join(dir, f)); err != nil {
					b.Fatal(err)
				}
				files = append(files, filepath.Join(dir, f))
			}
			rules := testutil.Layered(b, nil, files...)
			l := loadIR(b, dir, "./...")
			st := l.sites(rules)
			for b.Loop() {
				b.StopTimer()
				e := l.engine(st, rules, DefaultOptions())
				b.StartTimer()
				res := e.Run()
				if len(res.Findings) == 0 || !res.Stats.Converged {
					b.Fatalf("findings=%d converged=%v: the run measured is not the whole analysis", len(res.Findings), res.Stats.Converged)
				}
			}
		})
	}
}
