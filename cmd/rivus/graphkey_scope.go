package main

import (
	"path/filepath"
	"strings"

	"github.com/yagihash/rivus/internal/frontend/gossa"
	"github.com/yagihash/rivus/internal/graphdb"
)

// treeScope is where the listing of the tree (the manifest of the key) looks, or nil for the whole tree.
//
// The manifest is there so that a file that is new, which the load could now read, is a change. A Go load reads the
// packages its patterns name and what they import, and nothing else of the tree: a file that is new in a directory it
// does not read (the tree of another language in the same module, say) cannot change what it read. So for a Go-only
// load the listing is the trees the patterns name, and the directories of the files the load read (a file that is new
// beside them, in the package or in an embedded directory, is a change), and the files that are directly in the root
// (go.mod, go.work). The other languages read every file of their tree (the extractor does not say which ones), so with one
// of them the tree is listed whole, and so it is when a pattern is not a path under the directory (an import path, "std").
func (k *keyCtx) treeScope(langs []string, inputs []graphdb.Entry) []graphdb.Scope {
	if len(langs) != 1 || langs[0] != langGo {
		return nil
	}
	patterns := k.patterns
	if len(patterns) == 0 {
		patterns = []string{"./..."}
	}
	var scope []graphdb.Scope
	for _, p := range patterns {
		d, ok := patternDir(p)
		if !ok {
			return nil
		}
		scope = append(scope, graphdb.Scope{Dir: filepath.Join(k.dir, d), Deep: true})
	}
	seen := map[string]bool{}
	for _, e := range inputs {
		if d := filepath.Dir(e.Abs); !seen[d] {
			seen[d] = true
			scope = append(scope, graphdb.Scope{Dir: d})
		}
	}
	// an embedded directory is embedded whole, the subdirectories that are new too
	for _, r := range k.embedRoots() {
		d, all := strings.CutPrefix(r, gossa.EmbedAll)
		scope = append(scope, graphdb.Scope{Dir: d, Deep: true, SkipHidden: !all})
	}
	return scope
}

// embedRoots are the entries of gossa.Inputs.EmbedRoots: those of the load, or those the file recorded when the key is checked.
func (k *keyCtx) embedRoots() []string {
	if k.stored != nil {
		return k.stored.EmbedRoots
	}
	if k.l != nil && k.l.gossa != nil {
		return k.l.gossa.Inputs.EmbedRoots
	}
	return nil
}

// patternDir is the directory a package pattern of the form ./dir/... (or ./dir, or ...) names, relative to the load
// directory; ok is false for a pattern that is not one (an import path, a path outside the directory, a flag).
func patternDir(p string) (string, bool) {
	if p == "..." {
		return ".", true
	}
	p = strings.TrimSuffix(p, "/...")
	if p == "." || p == "" {
		return ".", true
	}
	if !strings.HasPrefix(p, "./") || strings.Contains(p, "...") {
		return "", false
	}
	d := filepath.Clean(filepath.FromSlash(p))
	if d == ".." || strings.HasPrefix(d, ".."+string(filepath.Separator)) || filepath.IsAbs(d) {
		return "", false
	}
	return d, true
}
