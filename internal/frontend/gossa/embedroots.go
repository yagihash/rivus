package gossa

import (
	"os"
	"path/filepath"
	"sort"
	"strings"

	"golang.org/x/tools/go/packages"
)

// EmbedAll marks an EmbedRoots entry whose pattern has the all: prefix: the files and directories that begin with "." or
// "_" are embedded too. The rest of the entry is the directory, which is absolute, so the mark is not part of a path.
const EmbedAll = "all:"

// embedRoots are the directories that a //go:embed pattern of the loaded packages names (or matches), absolute, with
// EmbedAll before those of an all: pattern. What the embed reads is the whole tree under each: a file that is new in a
// subdirectory of it is embedded by the next build, so a key that lists the files of the load has to look at the trees,
// not only at the directories of the files that were embedded.
//
// The packages of the module cache are left out: their files do not change, and go.mod and go.sum name their versions.
// A pattern that cannot be followed gives the directory of its package with EmbedAll: the key then changes more often
// than the build, and nothing that is embedded is left out.
func embedRoots(pkgs []*packages.Package) []string {
	seen := map[string]bool{} // the directory, and whether an all: pattern matches it
	packages.Visit(pkgs, nil, func(pkg *packages.Package) {
		if inModuleCache(pkg.Module) {
			return
		}
		for _, pat := range pkg.EmbedPatterns {
			// go list joins the directory to the pattern as it is written, with its all: prefix
			rel, ok := strings.CutPrefix(pat, pkg.Dir+string(filepath.Separator))
			if !ok || pkg.Dir == "" {
				seen[filepath.Dir(pat)] = true // the fallbacks list all of the tree
				continue
			}
			rel, all := strings.CutPrefix(rel, EmbedAll)
			// the directory is a name, not a pattern (the go command quotes it too)
			matches, err := filepath.Glob(globQuote(pkg.Dir) + string(filepath.Separator) + rel)
			if err != nil {
				seen[pkg.Dir] = true
				continue
			}
			for _, m := range matches {
				switch fi, err := os.Stat(m); {
				case err != nil:
					seen[pkg.Dir] = true
				case fi.IsDir():
					seen[m] = seen[m] || all
				}
			}
		}
	})
	out := make([]string, 0, len(seen))
	for d, all := range seen {
		if all {
			d = EmbedAll + d
		}
		out = append(out, d)
	}
	sort.Strings(out)
	return out
}

// inModuleCache is whether m is a module that is read from the module cache: it has a version (a replacement that is a
// directory has none) and a directory (a vendored module has none), and it is not the project's.
func inModuleCache(m *packages.Module) bool {
	if m == nil || ProjectModule(m) {
		return false
	}
	if m.Replace != nil {
		m = m.Replace
	}
	return m.Version != "" && m.Dir != ""
}

// globQuote makes a path match only itself in filepath.Glob.
func globQuote(path string) string {
	if filepath.Separator == '\\' {
		return path // Glob has no escape there
	}
	return strings.NewReplacer(`\`, `\\`, `*`, `\*`, `?`, `\?`, `[`, `\[`).Replace(path)
}
