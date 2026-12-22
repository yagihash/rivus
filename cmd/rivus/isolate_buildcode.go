package main

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"

	"github.com/BurntSushi/toml"
)

// runsBuildCode says whether the build of the project can run code of the project or of its dependencies that is not rustc: a build
// script (build.rs, or the file `build` names), a procedural macro, or a cargo configuration (it can name `build.rustc`) in the project, in a
// directory above it or in cargoHome, the CARGO_HOME of the build. Only then can a process be left behind in a session of its own, so only
// then is the user told so. It errs on the side of "yes": a dir that cannot be resolved, a dependency that is not at the place where cargo puts it,
// and a git dependency (its checkout has no fixed place), count as code that runs.
func runsBuildCode(dir, cargoHome string) bool {
	// cargo is run in dir and goes up from its real path; WalkDir does not go into a dir that is itself a link
	// (Abs first: the working directory that a relative dir is joined to can itself be named through a link)
	dir, err := filepath.Abs(dir)
	if err == nil {
		dir, err = filepath.EvalSymlinks(dir)
	}
	if err != nil || hasCargoConfigOutside(dir, cargoHome) {
		return true
	}
	found := false
	_ = filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		if err != nil || found {
			return nil
		}
		if d.Type()&fs.ModeSymlink != 0 {
			// WalkDir does not follow a symbolic link, so a member behind one would go unseen: a link to a directory counts as code
			// that runs. A link to a file falls through: a Cargo.toml or .cargo/config that is one is read through the link.
			if st, err := os.Stat(path); err == nil && st.IsDir() {
				found = true
				return nil
			}
		}
		if d.IsDir() {
			// only the project's own .git and build directory: a workspace member may be named `target` or sit in any other directory,
			// and the project controls what is there, so nothing else is skipped
			if path == filepath.Join(dir, ".git") || path == filepath.Join(dir, "target") {
				return filepath.SkipDir
			}
			return nil
		}
		if d.Name() == "Cargo.toml" && manifestRunsCode(path) {
			found = true
		}
		// build.rustc and build.rustc-wrapper run any program, with no build script
		if d.Name() == "config" || d.Name() == "config.toml" {
			if filepath.Base(filepath.Dir(path)) == ".cargo" {
				found = true
			}
		}
		return nil
	})
	if found {
		return true
	}
	lock, err := os.ReadFile(filepath.Join(dir, "Cargo.lock"))
	if err != nil {
		return true
	}
	pkgs, err := lockPackages(string(lock))
	if err != nil {
		return true
	}
	for _, p := range pkgs {
		if !cratesIOSources[p.source] {
			return true
		}
		matches, _ := filepath.Glob(filepath.Join(cargoHome, "registry", "src", "*", p.name+"-"+p.version, "Cargo.toml"))
		if len(matches) == 0 {
			return true
		}
		for _, m := range matches {
			if manifestRunsCode(m) {
				return true
			}
		}
	}
	return false
}

// hasCargoConfigOutside says whether cargo, run in dir (a real, absolute path), reads a configuration that is not below dir: .cargo/config(.toml) of
// every directory above it, the root included, and config(.toml) of cargoHome. A place that cannot be looked at counts as one that has it.
func hasCargoConfigOutside(dir, cargoHome string) bool {
	places := []string{cargoHome}
	for d := dir; d != filepath.Dir(d); {
		d = filepath.Dir(d)
		places = append(places, filepath.Join(d, ".cargo"))
	}
	for _, p := range places {
		for _, f := range []string{"config.toml", "config"} {
			if _, err := os.Stat(filepath.Join(p, f)); !errors.Is(err, fs.ErrNotExist) {
				return true
			}
		}
	}
	return false
}

// manifestRunsCode reads one Cargo.toml: does its package have a build script, or is it a procedural macro? One that cannot be read counts as yes.
func manifestRunsCode(path string) bool {
	var m struct {
		Package struct {
			Build any `toml:"build"`
		} `toml:"package"`
		Lib struct {
			ProcMacro  bool `toml:"proc-macro"`
			ProcMacro_ bool `toml:"proc_macro"` // the underscore spelling, which cargo still accepts
		} `toml:"lib"`
	}
	if _, err := toml.DecodeFile(path, &m); err != nil {
		return true
	}
	if m.Lib.ProcMacro || m.Lib.ProcMacro_ {
		return true
	}
	switch b := m.Package.Build.(type) {
	case bool:
		return b
	case string:
		return true
	}
	// no `build` key: cargo runs build.rs next to the manifest when there is one
	_, err := os.Stat(filepath.Join(filepath.Dir(path), "build.rs"))
	return err == nil
}
