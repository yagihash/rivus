package main

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"

	"github.com/yagihash/rivus/internal/model/builtin"
)

// The directories of the repository that hold the converted files.
const (
	builtinDir = "internal/model/builtin/models"
	packDir    = "internal/packs/models"
	rulesDir   = "internal/model/builtin/rules"
)

// placeOf is the path, from the root of the repository, of the model file made of the embedded rule file of that name.
func placeOf(name string) string {
	if _, err := builtin.Source(name); err == nil {
		return builtinDir + "/" + name
	}
	return packDir + "/" + name
}

// stale are the files of the directories under root that are none of files.
func stale(root string, files map[string][]byte) ([]string, error) {
	var out []string
	for _, dir := range []string{builtinDir, packDir, rulesDir} {
		found, err := os.ReadDir(filepath.Join(root, dir))
		if err != nil {
			return nil, err
		}
		for _, f := range found {
			// the .go files of a directory embed it; they are not made
			if _, ok := files[dir+"/"+f.Name()]; !ok && filepath.Ext(f.Name()) == ".yaml" {
				out = append(out, dir+"/"+f.Name())
			}
		}
	}
	slices.Sort(out)
	return out, nil
}

// write makes the directories under root hold exactly files.
func write(root string, files map[string][]byte) error {
	for path, data := range files {
		path = filepath.Join(root, path)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			return err
		}
		if err := os.WriteFile(path, data, 0o644); err != nil {
			return err
		}
	}
	old, err := stale(root, files)
	if err != nil {
		return err
	}
	for _, path := range old {
		if err := os.Remove(filepath.Join(root, path)); err != nil {
			return fmt.Errorf("remove the file that is no longer made: %w", err)
		}
	}
	return nil
}
