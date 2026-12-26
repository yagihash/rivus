// Package builtin embeds the built-in model files and the rule file, and reads everything that rivus ships.
package builtin

import (
	"crypto/sha256"
	"embed"
	"encoding/hex"
	"fmt"
	"io/fs"
	"path"
	"slices"
	"sync"

	"github.com/yagihash/rivus/internal/model"
	"github.com/yagihash/rivus/internal/modelfile"
	packmodels "github.com/yagihash/rivus/internal/packs/models"
)

//go:embed models/*.yaml rules/*.yaml
var files embed.FS

// The directories of files.
const (
	modelsDir = "models"
	rulesDir  = "rules"
)

// shipped is every file that rivus ships, the packs' too, read and layered once: a rule may name a function of a pack,
// so none of them can be read without the others.
var shipped = sync.OnceValues(func() (*modelfile.Layered, error) {
	var all []modelfile.File
	for _, in := range []struct {
		fsys fs.FS
		dir  string
	}{{files, modelsDir}, {packmodels.Files, "."}, {files, rulesDir}} {
		names, err := fs.Glob(in.fsys, path.Join(in.dir, "*.yaml"))
		if err != nil {
			return nil, err
		}
		for _, n := range names {
			data, err := fs.ReadFile(in.fsys, n)
			if err != nil {
				return nil, err
			}
			// the base name is what an origin shows: builtin:<name>
			all = append(all, modelfile.File{Name: path.Base(n), Data: data, Bundled: true})
		}
	}
	set, err := modelfile.Load(all)
	if err != nil {
		return nil, err
	}
	return set.Layer(modelfile.Options{})
})

// version is what follows the name of a shipped rule set where it is shown (`rivus/go/stdlib@1`): the name that a
// file says has none.
const version = "@1"

// RuleSet is the rule set of the shipped file of that name. Every call makes its own, so the caller may change it.
func RuleSet(name string) (*model.RuleSet, error) {
	l, err := shipped()
	if err != nil {
		return nil, err
	}
	rs, err := l.RuleSet(modelfile.FileID{Name: name, Bundled: true})
	if err != nil {
		return nil, err
	}
	rs.Name += version
	return rs, nil
}

// Load is the rule sets that every run has: the built-in model files in file name order, then the rule file.
func Load() ([]*model.RuleSet, error) {
	names, err := builtinFiles()
	if err != nil {
		return nil, err
	}
	out := make([]*model.RuleSet, 0, len(names))
	for _, n := range names {
		rs, err := RuleSet(path.Base(n))
		if err != nil {
			return nil, fmt.Errorf("built-in rules are invalid: %w", err)
		}
		out = append(out, rs)
	}
	return out, nil
}

// builtinFiles are the paths in files of the built-in model files, then of the rule files.
func builtinFiles() ([]string, error) {
	var out []string
	for _, dir := range []string{modelsDir, rulesDir} {
		names, err := fs.Glob(files, path.Join(dir, "*.yaml"))
		if err != nil {
			return nil, err
		}
		slices.Sort(names)
		out = append(out, names...)
	}
	return out, nil
}

// Hash is the SHA-256 of the built-in model and rule files (their names and contents):
// what a saved result needs to know to tell that the built-in rules changed.
func Hash() (string, error) {
	names, err := builtinFiles()
	if err != nil {
		return "", err
	}
	h := sha256.New()
	for _, n := range names {
		b, err := files.ReadFile(n)
		if err != nil {
			return "", err
		}
		fmt.Fprintf(h, "%s\x00%d\x00", n, len(b))
		h.Write(b)
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}
