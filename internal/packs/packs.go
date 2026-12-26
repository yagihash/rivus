package packs

import (
	"crypto/sha256"
	"embed"
	"encoding/hex"
	"fmt"
	"io/fs"
	"sort"
	"strings"

	"github.com/yagihash/rivus/internal/model"
)

// The directory holds the pack files (`<lang>-<name>.yaml`). `all:` lets a file that starts with a dot keep the directory in the embed when no pack
// is in it.
//
//go:embed all:files
var embedded embed.FS

// Pack is a rule set that is a pack.
type Pack struct {
	*model.RuleSet
}

// Load parses the packs that rivus ships, in the order of their names.
func Load() ([]*Pack, error) {
	sub, err := fs.Sub(embedded, "files")
	if err != nil {
		return nil, err
	}
	return LoadFS(sub)
}

// LoadFS parses the `*.yaml` files at the top of fsys as packs. A file without a `pack:` block, or two packs of the same language
// and name, are errors.
func LoadFS(fsys fs.FS) ([]*Pack, error) {
	names, err := yamlNames(fsys)
	if err != nil {
		return nil, err
	}
	var out []*Pack
	seen := map[string]string{}
	for _, n := range names {
		f, err := fsys.Open(n)
		if err != nil {
			return nil, err
		}
		rs, err := model.ParseBuiltin(f, n)
		f.Close()
		if err != nil {
			return nil, fmt.Errorf("a built-in pack is invalid: %w", err)
		}
		if rs.Pack == nil {
			return nil, fmt.Errorf("a built-in pack is invalid: %s has no pack: block", n)
		}
		if prev, dup := seen[rs.Pack.Ref()]; dup {
			return nil, fmt.Errorf("a built-in pack is invalid: %s and %s are both the pack %s", prev, n, rs.Pack.Ref())
		}
		seen[rs.Pack.Ref()] = n
		pack := &Pack{rs}
		if err := checkReplacement(pack); err != nil {
			return nil, fmt.Errorf("a built-in pack is invalid: %s: %w", n, err)
		}
		out = append(out, pack)
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].Pack.Ref() < out[j].Pack.Ref() })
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

// Source is the text of the file that is named so, for the tools that need what parsing drops (comments).
func Source(name string) ([]byte, error) { return embedded.ReadFile("files/" + name) }

// Hash is the SHA-256 of the pack files (their names and contents): what a saved result needs to know to tell that the packs changed.
func Hash() (string, error) {
	sub, err := fs.Sub(embedded, "files")
	if err != nil {
		return "", err
	}
	names, err := yamlNames(sub)
	if err != nil {
		return "", err
	}
	h := sha256.New()
	for _, n := range names {
		b, err := fs.ReadFile(sub, n)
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
		out = append(out, p.RuleSet)
	}
	return out, nil
}
