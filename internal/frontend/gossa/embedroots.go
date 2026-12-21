package gossa

import (
	"os"
	"path/filepath"
	"sort"
	"strings"

	"golang.org/x/tools/go/packages"
)

// embedRoots are the directories that a //go:embed pattern of the loaded packages names (or matches), absolute. What the
// embed reads is the whole tree under each: a file that is new in a subdirectory of it is embedded by the next build,
// so a key that lists the files of the load has to look at the trees, not only at the directories of the files that
// were embedded.
func embedRoots(pkgs []*packages.Package) []string {
	seen := map[string]bool{}
	packages.Visit(pkgs, nil, func(pkg *packages.Package) {
		for _, pat := range pkg.EmbedPatterns {
			// go list joins the directory to the pattern as it is written, with its all: prefix
			dir, base := filepath.Split(pat)
			pat = dir + strings.TrimPrefix(base, "all:")
			matches, err := filepath.Glob(pat)
			if err != nil {
				continue
			}
			for _, m := range matches {
				if fi, err := os.Stat(m); err == nil && fi.IsDir() {
					seen[m] = true
				}
			}
		}
	})
	out := make([]string, 0, len(seen))
	for d := range seen {
		out = append(out, d)
	}
	sort.Strings(out)
	return out
}
