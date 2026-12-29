package packs

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io/fs"
	"slices"
	"sort"
	"strings"
	"sync"

	"github.com/yagihash/rivus/internal/model"
	"github.com/yagihash/rivus/internal/model/builtin"
	"github.com/yagihash/rivus/internal/modelfile"
	packmodels "github.com/yagihash/rivus/internal/packs/models"
)

// Pack is a pack: what it is chosen by, and the rule set that a run which chose it uses.
type Pack struct {
	profile profile
	rules   ruleSetFunc
	model   *modelfile.Parsed
}

// File is the name of the model file of the pack.
func (p *Pack) File() string { return p.model.File().Name }

// Model is the model file of the pack, for a layering that reads the packs of a list with the user's files.
func (p *Pack) Model() *modelfile.Parsed { return p.model }

// Named reports whether name, a value of a flag with or without `builtin:`, means the pack: by lang/name or by name.
func (p *Pack) Named(name string) bool {
	want := strings.TrimPrefix(name, Prefix)
	return want == p.Ref() || want == p.profile.name
}

// Ref is how the pack is named in a flag after `builtin:`: lang/name.
func (p *Pack) Ref() string { return p.profile.ref }

// RuleSet is the rules of the pack. Of a shipped pack every call returns a copy, which the caller may change; a pack of
// LoadFS holds one set and returns it.
func (p *Pack) RuleSet() (*model.RuleSet, error) { return p.rules() }

type ruleSetFunc = func() (*model.RuleSet, error)

// Load is the packs that rivus ships, in the order of their names. They are read once in a process; the rules of a pack are
// made when they are first asked for (RuleSet).
func Load() ([]*Pack, error) { return LoadScope(builtin.All) }

// LoadScope is the packs of Load whose languages are in the scope, read without the files of the others.
func LoadScope(s builtin.Scope) ([]*Pack, error) {
	once, ok := scoped.Load(s)
	if !ok {
		once, _ = scoped.LoadOrStore(s, sync.OnceValues(func() ([]*Pack, error) {
			names, err := yamlNames(packmodels.Files)
			if err != nil {
				return nil, err
			}
			names = slices.DeleteFunc(names, func(n string) bool { return !s.Has(builtin.LanguageOf(n)) })
			return packsOf(names, shippedPack(s))
		}))
	}
	all, err := once.(func() ([]*Pack, error))()
	return slices.Clone(all), err
}

var scoped sync.Map // builtin.Scope to func() ([]*Pack, error)

// shippedPack is what packsOf reads of one shipped pack: the header of its file, or its rules where the header cannot say
// what choosing it needs.
func shippedPack(s builtin.Scope) func(name string) (*model.RuleSet, ruleSetFunc, *modelfile.Parsed, error) {
	return func(name string) (*model.RuleSet, ruleSetFunc, *modelfile.Parsed, error) {
		rules := func() (*model.RuleSet, error) { return s.RuleSet(name) }
		header, ok, err := s.Header(name)
		if err != nil {
			return nil, nil, nil, err
		}
		if !ok {
			if header, err = rules(); err != nil {
				return nil, nil, nil, err
			}
		}
		file, err := builtin.PackFile(name)
		return header, rules, file, err
	}
}

// LoadFS reads the `*.yaml` files at the top of fsys as packs: model files, and the rule files that say what their rows
// are used as. A model file without a `library`, or two packs of the same language and name, are errors, as is a rule
// that names a function which no row of a model file is about: no pack would hold its sink.
func LoadFS(fsys fs.FS) ([]*Pack, error) {
	names, err := yamlNames(fsys)
	if err != nil {
		return nil, err
	}
	var files []*modelfile.Parsed
	byName := map[string]*modelfile.Parsed{}
	for _, n := range names {
		data, err := fs.ReadFile(fsys, n)
		if err != nil {
			return nil, err
		}
		byName[n] = modelfile.Parse(modelfile.File{Name: n, Data: data, Bundled: true})
		files = append(files, byName[n])
	}
	set, err := modelfile.Assemble(files)
	if err != nil {
		return nil, fmt.Errorf("a built-in pack is invalid: %w", err)
	}
	layered, err := set.Layer(modelfile.Options{})
	if err != nil {
		return nil, fmt.Errorf("a built-in pack is invalid: %w", err)
	}
	ruleSet := func(n string) (*model.RuleSet, error) {
		return layered.RuleSet(modelfile.FileID{Name: n, Bundled: true})
	}
	for _, f := range set.Rules {
		rs, err := ruleSet(f.File)
		if err != nil {
			return nil, fmt.Errorf("a built-in pack is invalid: %w", err)
		}
		if len(rs.Sinks) > 0 {
			return nil, fmt.Errorf("a built-in pack is invalid: %s names %s, which no row is about", f.File, rs.Sinks[0].Symbol)
		}
		names = slices.DeleteFunc(names, func(n string) bool { return n == f.File })
	}
	// every file is lowered here: what is wrong with one is an error of the load
	return packsOf(names, func(n string) (*model.RuleSet, ruleSetFunc, *modelfile.Parsed, error) {
		rs, err := ruleSet(n)
		if err != nil {
			return nil, nil, nil, err
		}
		return rs, func() (*model.RuleSet, error) { return rs, nil }, byName[n], nil
	})
}

// packsOf makes the packs of the files of names. read gives what the profile of a pack is made of, its rules and its file.
func packsOf(names []string, read func(name string) (*model.RuleSet, ruleSetFunc, *modelfile.Parsed, error)) ([]*Pack, error) {
	var out []*Pack
	seen := map[string]string{}
	for _, n := range names {
		rs, rules, file, err := read(n)
		if err != nil {
			return nil, fmt.Errorf("a built-in pack is invalid: %w", err)
		}
		if rs.Pack == nil {
			return nil, fmt.Errorf("a built-in pack is invalid: %s has no library", n)
		}
		pack := &Pack{profile: profileOf(rs), rules: rules, model: file}
		if prev, dup := seen[pack.Ref()]; dup {
			return nil, fmt.Errorf("a built-in pack is invalid: %s and %s are both the pack %s", prev, n, pack.Ref())
		}
		seen[pack.Ref()] = n
		if err := checkReplacement(&pack.profile); err != nil {
			return nil, fmt.Errorf("a built-in pack is invalid: %s: %w", n, err)
		}
		out = append(out, pack)
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].Ref() < out[j].Ref() })
	return out, nil
}

func yamlNames(fsys fs.FS) ([]string, error) {
	entries, err := fs.ReadDir(fsys, ".")
	if err != nil {
		return nil, err
	}
	var names []string
	for _, e := range entries {
		if !e.IsDir() && strings.HasSuffix(e.Name(), ".yaml") {
			names = append(names, e.Name())
		}
	}
	sort.Strings(names)
	return names, nil
}

// Hash is the SHA-256 of the model files of the packs (their names and contents): what a saved result needs to know to tell that the packs changed.
func Hash() (string, error) {
	names, err := yamlNames(packmodels.Files)
	if err != nil {
		return "", err
	}
	h := sha256.New()
	for _, n := range names {
		b, err := fs.ReadFile(packmodels.Files, n)
		if err != nil {
			return "", err
		}
		fmt.Fprintf(h, "%s\x00%d\x00", n, len(b))
		h.Write(b)
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

// AllSets is the rule sets of every pack that rivus ships, whether or not a program uses its library. For the tests and the
// tools that look at every row of the shipped models (the rows that no case reaches); a run of `rivus analyze` loads packs with Select.
func AllSets() ([]*model.RuleSet, error) {
	all, err := Load()
	if err != nil {
		return nil, err
	}
	out := make([]*model.RuleSet, 0, len(all))
	for _, p := range all {
		rs, err := p.RuleSet()
		if err != nil {
			return nil, err
		}
		out = append(out, rs)
	}
	return out, nil
}
