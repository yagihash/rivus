package main

import (
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/yagihash/rivus/internal/graphdb"
)

// preHash hashes the tree of a Dart or Rust project while the extractor reads it. Those extractors run in another process and
// do not say which files they read, so the key takes every file of the tree; the hash is begun when the analysis is, and is
// there to be taken when the key is made, which is after it. A file written after the hash began is written after since (the start of the
// run), and the check of the key (HashFiles' guard) looks at the time of every file again when it takes the hash, so that a file
// that changed while it was read is an error here too, as it is when the hash is made at the end.
type preHash struct {
	done chan struct{}
	root string
	recs map[string]graphdb.FileRec // by the name of the entry
}

// startPreHash begins the hash of the tree of dir (as the key lists it), when the languages are only ones that read the whole tree. nil: the key
// is made as it always was.
func (o *analyzeOpts) startPreHash(dir, graphPath string) *preHash {
	if o.irFile != "" {
		return nil
	}
	langs, err := o.languages()
	if err != nil || !(has(langs, langDart) || has(langs, langRust)) || has(langs, langGo) {
		return nil
	}
	if real, err := filepath.EvalSymlinks(dir); err == nil {
		dir = real
	}
	p := &preHash{done: make(chan struct{}), root: dir}
	go func() {
		defer close(p.done)
		exclude := map[string]bool{}
		if graphPath != "" {
			exclude[graphPath] = true
		}
		tree, err := graphdb.ListTree([]string{dir}, exclude)
		if err != nil {
			return
		}
		recs, err := graphdb.HashFiles(tree, time.Time{})
		if err != nil {
			return
		}
		p.recs = make(map[string]graphdb.FileRec, len(recs))
		for _, r := range recs {
			p.recs[r.Path] = r
		}
	}()
	return p
}

// take answers the entries that the hash begun earlier has, and the others (which are hashed now). A file that was written since is an error, as in HashFiles.
func (p *preHash) take(entries []graphdb.Entry, since time.Time) (have []graphdb.FileRec, rest []graphdb.Entry, err error) {
	if p == nil {
		return nil, entries, nil
	}
	<-p.done
	for _, e := range entries {
		r, ok := p.recs[e.Path]
		if !ok || e.Kind != "tree" || r.SHA256 == "unreadable" || !p.holds(e.Abs) {
			rest = append(rest, e)
			continue
		}
		fi, lerr := os.Lstat(e.Abs)
		if lerr != nil || !fi.Mode().IsRegular() {
			rest = append(rest, e)
			continue
		}
		if !since.IsZero() && !fi.ModTime().Before(since) {
			return nil, nil, &changedWhileRead{e.Path}
		}
		have = append(have, r)
	}
	return have, rest, nil
}

// holds says whether abs is a file of the tree that was hashed, whatever name the entry carries: the names of the entries are
// relative to the root they were listed from, and a root that is not the one hashed (the roots changed) must not be given the
// hash of another file of the same name.
func (p *preHash) holds(abs string) bool {
	if real, err := filepath.EvalSymlinks(abs); err == nil {
		abs = real
	}
	return strings.HasPrefix(abs, p.root+string(filepath.Separator))
}

type changedWhileRead struct{ path string }

func (c *changedWhileRead) Error() string {
	return c.path + " changed while it was being read: run it again once the files are at rest"
}
