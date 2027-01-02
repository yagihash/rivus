package main

import (
	"encoding/json"
	"os"

	"github.com/yagihash/rivus/internal/taint"
)

// funcSizesEnv names the file that gets {"functions": [taint.FuncSize, ...]} of the run. It is internal (no flag):
// the self-analysis keeps the file, and scripts/ci/self-check.sh compares it with the base's.
const funcSizesEnv = "RIVUS_INTERNAL_FUNC_SIZES"

func writeFuncSizes(path string, sizes []taint.FuncSize) error {
	b, err := json.Marshal(map[string]any{"functions": sizes})
	if err != nil {
		return err
	}
	return os.WriteFile(path, append(b, '\n'), 0o644)
}
