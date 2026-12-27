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
var shipped = sync.OnceValues(func() (Layering, error) { return Layer(nil, modelfile.Options{}) })

// Layering is the shipped files, layered with the files of a user.
type Layering struct{ l *modelfile.Layered }

// Layer layers the files that rivus ships with the user's, as the options of the run say. The error is about the user's
// files: what rivus ships reads alone.
func Layer(user []modelfile.File, o modelfile.Options) (Layering, error) {
	all, err := shippedFiles()
	if err != nil {
		return Layering{}, err
	}
	set, err := modelfile.Load(append(all, user...))
	if err != nil {
		return Layering{}, err
	}
	l, err := set.Layer(o)
	return Layering{l}, err
}

// shippedFiles are the files that rivus ships, the packs' too.
func shippedFiles() ([]modelfile.File, error) {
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
	return all, nil
}

// StandardModels are the model files that every run has.
func StandardModels() ([]modelfile.FileID, error) {
	names, err := fs.Glob(files, path.Join(modelsDir, "*.yaml"))
	if err != nil {
		return nil, err
	}
	out := make([]modelfile.FileID, 0, len(names))
	for _, n := range names {
		out = append(out, modelfile.FileID{Name: path.Base(n), Bundled: true})
	}
	return out, nil
}

// version is what follows the name of a shipped rule set where it is shown (`rivus/go/stdlib@1`): the name that a
// file says has none.
const version = "@1"

// FunctionRow is the row in use for a function, made of the shipped files and the user's; nil where no file has one.
func (y Layering) FunctionRow(language, name string) *modelfile.Row {
	i := slices.IndexFunc(y.l.Rows, func(r *modelfile.Row) bool {
		return r.Kind == modelfile.RowFunction && r.Language == language && r.Name == name
	})
	if i < 0 {
		return nil
	}
	return y.l.Rows[i]
}

// RuleSet is the rule set of the shipped file of that name. Every call makes its own, so the caller may change it.
func RuleSet(name string) (*model.RuleSet, error) {
	y, err := shipped()
	if err != nil {
		return nil, err
	}
	return y.RuleSet(name)
}

// RuleSet is the rule set of the shipped file of that name, with what the user's files make of it.
func (y Layering) RuleSet(name string) (*model.RuleSet, error) {
	rs, err := y.l.RuleSet(modelfile.FileID{Name: name, Bundled: true})
	if err != nil {
		return nil, err
	}
	rs.Name += version
	return rs, nil
}

// UserRuleSet is the rule set of the user's file of that name.
func (y Layering) UserRuleSet(name string) (*model.RuleSet, error) {
	return y.l.RuleSet(modelfile.FileID{Name: name})
}

// Removals are what the user's file of that name takes out of what rivus ships.
func (y Layering) Removals(name string) model.Removals {
	return y.l.Removals(modelfile.FileID{Name: name})
}

// Load is the rule sets that every run has: the built-in model files in file name order, then the rule file.
func Load() ([]*model.RuleSet, error) {
	y, err := shipped()
	if err != nil {
		return nil, err
	}
	out, err := y.Load()
	if err != nil {
		return nil, fmt.Errorf("built-in rules are invalid: %w", err)
	}
	return out, nil
}

// Load is Load of this layering.
func (y Layering) Load() ([]*model.RuleSet, error) {
	names, err := builtinFiles()
	if err != nil {
		return nil, err
	}
	out := make([]*model.RuleSet, 0, len(names))
	for _, n := range names {
		rs, err := y.RuleSet(path.Base(n))
		if err != nil {
			return nil, err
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
