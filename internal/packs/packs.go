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
		rs, err := model.Parse(f, "builtin:"+n)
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
		out = append(out, &Pack{rs})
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
