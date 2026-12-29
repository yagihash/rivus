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
	"strings"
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

// shipped is every file that rivus ships of a scope, the packs' too, read and layered once: a rule may name a function of
// a pack, so none of them can be read without the others.
var layerings sync.Map // Scope to func() (Layering, error)

func shipped(s Scope) (Layering, error) {
	once, ok := layerings.Load(s)
	if !ok {
		once, _ = layerings.LoadOrStore(s, sync.OnceValues(func() (Layering, error) { return s.Layer(nil, modelfile.Options{}) }))
	}
	return once.(func() (Layering, error))()
}

// Layering is the shipped files of a scope, layered with the files of a user.
type Layering struct {
	l     *modelfile.Layered
	scope Scope
}

// Layer layers the files that rivus ships with the user's, as the options of the run say. The error is about the user's
// files: what rivus ships reads alone.
func Layer(user []modelfile.File, o modelfile.Options) (Layering, error) { return All.Layer(user, o) }

// Layer is the function Layer with the shipped files of the scope.
func (s Scope) Layer(user []modelfile.File, o modelfile.Options) (Layering, error) {
	e, err := embedded()
	if err != nil {
		return Layering{}, err
	}
	return s.LayerPacks(s.parsed(e.packs), user, o)
}

// LayerPacks is Layer with these model files of packs in place of the embedded ones. The rule file is the shipped one, and
// no rule file of a pack is layered. Only the user's files are read here: the shipped ones are read once in a process.
func LayerPacks(packs []*modelfile.Parsed, user []modelfile.File, o modelfile.Options) (Layering, error) {
	return All.LayerPacks(packs, user, o)
}

// LayerPacks is the function LayerPacks with the shipped model files of the scope. A user's file that is about a language
// outside of it (Cover) may be read as something else.
func (s Scope) LayerPacks(packs []*modelfile.Parsed, user []modelfile.File, o modelfile.Options) (Layering, error) {
	e, err := embedded()
	if err != nil {
		return Layering{}, err
	}
	all := slices.Concat(s.parsed(e.models), packs, s.parsed(e.rules))
	for _, f := range user {
		all = append(all, modelfile.Parse(f))
	}
	set, err := modelfile.Assemble(all)
	if err != nil {
		return Layering{}, err
	}
	o.Partial = s != All
	l, err := set.Layer(o)
	return Layering{l, s}, err
}

// shippedFile is one file that rivus ships, parsed when it is first asked for. lang is empty for the rule file.
type shippedFile struct {
	name, lang string
	data       []byte
	parsed     func() *modelfile.Parsed
}

type shippedFiles struct{ models, packs, rules []shippedFile }

var embedded = sync.OnceValues(func() (shippedFiles, error) {
	var out shippedFiles
	for _, d := range []struct {
		fsys fs.FS
		dir  string
		into *[]shippedFile
	}{{files, modelsDir, &out.models}, {packmodels.Files, ".", &out.packs}, {files, rulesDir, &out.rules}} {
		in, err := filesOf(d.fsys, d.dir)
		if err != nil {
			return shippedFiles{}, err
		}
		for _, f := range in {
			lang := ""
			if d.dir != rulesDir {
				lang = LanguageOf(f.Name)
			}
			*d.into = append(*d.into, shippedFile{f.Name, lang, f.Data, sync.OnceValue(func() *modelfile.Parsed { return modelfile.Parse(f) })})
		}
	}
	return out, nil
})

// parsed are the files of in that are of the scope, parsed. Every layering of the process holds these.
func (s Scope) parsed(in []shippedFile) []*modelfile.Parsed {
	var out []*modelfile.Parsed
	for _, f := range in {
		if f.lang == "" || s.Has(f.lang) {
			out = append(out, f.parsed())
		}
	}
	return out
}

// Shipped are all the files that rivus ships, parsed. They are shared by the whole process: they are not to be changed.
func Shipped() ([]*modelfile.Parsed, error) {
	e, err := embedded()
	return slices.Concat(All.parsed(e.models), All.parsed(e.packs), All.parsed(e.rules)), err
}

// PackFile is the parsed model file of the shipped pack of that name.
func PackFile(name string) (*modelfile.Parsed, error) {
	e, err := embedded()
	if err != nil {
		return nil, err
	}
	i := slices.IndexFunc(e.packs, func(f shippedFile) bool { return f.name == name })
	if i < 0 {
		return nil, fmt.Errorf("no shipped pack file %s", name)
	}
	return e.packs[i].parsed(), nil
}

// filesOf are the `*.yaml` files that rivus ships in a directory.
func filesOf(fsys fs.FS, dir string) ([]modelfile.File, error) {
	names, err := fs.Glob(fsys, path.Join(dir, "*.yaml"))
	if err != nil {
		return nil, err
	}
	var out []modelfile.File
	for _, n := range names {
		data, err := fs.ReadFile(fsys, n)
		if err != nil {
			return nil, err
		}
		// the base name is what an origin shows: builtin:<name>
		out = append(out, modelfile.File{Name: path.Base(n), Data: data, Bundled: true})
	}
	return out, nil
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

// Cancelled says whether a `cancel` of the user's took a shipped row of that name out.
func (y Layering) Cancelled(language, name string) bool {
	return slices.ContainsFunc(y.l.Cancelled, func(c modelfile.Change) bool {
		return c.Language == language && c.Name == name
	})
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

// RulesByExtends are what the `extend`s of the user's file of that name add (modelfile.Layered.RulesByExtends).
func (y Layering) RulesByExtends(name string) *model.RuleSet {
	return y.l.RulesByExtends(modelfile.FileID{Name: name})
}

// RulesByNames are the sinks that the rules of the user's file of that name name by their function
// (modelfile.Layered.RulesByNames).
func (y Layering) RulesByNames(name string) *model.RuleSet {
	return y.l.RulesByNames(modelfile.FileID{Name: name})
}

// Unreceived are the uses of the user's file of that name that no rule takes (modelfile.Layered.Unreceived).
func (y Layering) Unreceived(name string) []model.UnreceivedLabel {
	return y.l.Unreceived(modelfile.FileID{Name: name})
}

// Idle are the lines of the user's file of that name that change nothing (modelfile.Layered.Idle).
func (y Layering) Idle(name string) []model.IdleLine {
	return y.l.Idle(modelfile.FileID{Name: name})
}

// Removals are what the user's file of that name takes out of what rivus ships.
func (y Layering) Removals(name string) model.Removals {
	return y.l.Removals(modelfile.FileID{Name: name})
}

// Signatures are the entries that write a `signature` (modelfile.Layered.Signatures).
func (y Layering) Signatures() []modelfile.SignatureRow { return y.l.Signatures }

// Load is the rule sets that every run has: the built-in model files in file name order, then the rule file. They are the
// caller's to change.
func Load() ([]*model.RuleSet, error) { return All.Load() }

// Load is the function Load, where a model file outside of the scope is a set that has its name alone: a run lists every
// built-in set in its report, and nothing of another language's set applies to its code.
func (s Scope) Load() ([]*model.RuleSet, error) {
	out, err := load(s, s.RuleSet)
	if err != nil {
		return nil, fmt.Errorf("built-in rules are invalid: %w", err)
	}
	return out, nil
}

// Load is Load of this layering.
func (y Layering) Load() ([]*model.RuleSet, error) { return load(y.scope, y.RuleSet) }

func load(s Scope, ruleSet func(name string) (*model.RuleSet, error)) ([]*model.RuleSet, error) {
	names, err := builtinFiles()
	if err != nil {
		return nil, err
	}
	out := make([]*model.RuleSet, 0, len(names))
	for _, n := range names {
		var rs *model.RuleSet
		if dir, base := path.Split(n); dir == modelsDir+"/" && !s.Has(LanguageOf(base)) {
			rs, err = nameOnly(base)
		} else {
			rs, err = ruleSet(base)
		}
		if err != nil {
			return nil, err
		}
		out = append(out, rs)
	}
	return out, nil
}

// nameOnly is the set of a shipped model file that was not read: the name that the file gives itself
// (rivus/<language>/<rest of the file name>) and nothing else.
func nameOnly(file string) (*model.RuleSet, error) {
	lang, rest, _ := strings.Cut(strings.TrimSuffix(file, ".yaml"), "-")
	return model.Build(model.RuleSet{Name: "rivus/" + lang + "/" + rest + version}, "builtin:"+file, true)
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
