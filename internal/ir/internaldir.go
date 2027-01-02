package ir

import (
	"slices"
	"strings"
)

// UnderInternal says whether the Go package is under an internal/ directory of the module: only packages of the same tree
// can import it.
func UnderInternal(module, pkg string) bool {
	rest, ok := strings.CutPrefix(pkg, module+"/")
	return ok && slices.Contains(strings.Split(rest, "/"), "internal")
}
