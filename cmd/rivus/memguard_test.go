package main

import (
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/yagihash/rivus/internal/testutil"
	"github.com/yagihash/rivus/internal/testutil/memguard"
)

// guardOverlay is the -overlay file of buildRivus, written by TestMain.
var guardOverlay string

// writeGuardOverlay writes to dir an overlay that adds to package main a file that starts the memory guard: most tests analyze in the rivus
// they run, not in the test process. The source tree, and so the rivus that is released, does not have it.
func writeGuardOverlay(dir string) (string, error) {
	const src = `package main

import "github.com/yagihash/rivus/internal/testutil/memguard"

func init() { memguard.Start() }
`
	file := filepath.Join(dir, "zz_memguard.go")
	if err := os.WriteFile(file, []byte(src), 0o644); err != nil {
		return "", err
	}
	pkg, err := os.Getwd()
	if err != nil {
		return "", err
	}
	overlay, err := json.Marshal(map[string]map[string]string{"Replace": {filepath.Join(pkg, "zz_memguard.go"): file}})
	if err != nil {
		return "", err
	}
	out := filepath.Join(dir, "overlay.json")
	return out, os.WriteFile(out, overlay, 0o644)
}

// buildRivus is the command that builds the rivus of the tests, with the memory guard, to out. It is run in the directory of this package.
func buildRivus(out string, flags ...string) *exec.Cmd {
	args := append([]string{"build", "-overlay", guardOverlay}, flags...)
	return exec.Command("go", append(args, "-o", out, ".")...)
}

func TestMemoryGuardStopsTheRivusOfTheTests(t *testing.T) {
	t.Parallel()
	if os.Getenv("RIVUS_BINARY") != "" {
		t.Skip("RIVUS_BINARY was not built by these tests")
	}
	cmd := exec.Command(binary, "analyze", "-rules", "rules.yaml", "-rules", "rules.rules.yaml", "./cases/hello")
	cmd.Dir = testutil.Testdata()
	cmd.Stdin = noInput()
	cmd.Env = append(os.Environ(), memguard.Env+"=1MiB")
	out, err := cmd.CombinedOutput()
	var ee *exec.ExitError
	if !errors.As(err, &ee) || ee.ExitCode() != memguard.ExitCode || !strings.Contains(string(out), "over the limit of 1 MiB") {
		t.Errorf("rivus was not stopped by the guard: %v\n%s", err, out)
	}
}
