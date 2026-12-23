package packs

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/BurntSushi/toml"
	"go.yaml.in/yaml/v4"

	"github.com/yagihash/rivus/internal/model"
)

// Deps are the libraries that the program uses, by language: name -> versions. A version is "" when the build or the lock file that
// says it does not. Only lock files are read, and only for the versions: nothing leaves the machine.
type Deps struct {
	ByLang map[string]map[string][]string
	// Via says, for each of those libraries, where the program uses it from.
	Via    map[string]map[string]Via
	Unread []Unread
}

// Via is where a library is used from: the project's own code, or only a dependency's.
type Via struct {
	FromProject bool
	Caller      string
}

func (d *Deps) addVia(lang, name string, u UnitUse) {
	if d.Via == nil {
		d.Via = map[string]map[string]Via{}
	}
	if d.Via[lang] == nil {
		d.Via[lang] = map[string]Via{}
	}
	e, ok := d.Via[lang][name]
	switch {
	case !ok:
		e = Via{FromProject: u.FromProject, Caller: u.Caller}
	case u.FromProject != e.FromProject:
		if u.FromProject {
			e = Via{FromProject: true, Caller: u.Caller}
		}
	case u.Caller != "" && (e.Caller == "" || u.Caller < e.Caller):
		e.Caller = u.Caller
	}
	d.Via[lang][name] = e
}

// Unread is a lock file that was there and could not be read, or that is not there (so the versions of the libraries of that
// language are not known). The reason is one of a few fixed words: the text of a decoder's error quotes the file.
type Unread struct {
	Lang string `json:"lang"`
	// File is the manifest or lock file; Module is the module that go.work replaces (one of them is set).
	File   string `json:"file,omitempty"`
	Module string `json:"module,omitempty"`
	Reason string `json:"reason"`
}

const (
	reasonInvalid    = "cannot be read (not valid)"
	reasonNoLock     = "not found: the versions of the dependencies are not known"
	reasonNotRegular = "is not a regular file"
	reasonOutside    = "points outside the analysed directory (not read)"
	reasonReplaced   = "is replaced in go.work: the version of the build may not be the code that is read"
)

func (d *Deps) add(lang, name, version string) {
	if d.ByLang == nil {
		d.ByLang = map[string]map[string][]string{}
	}
	if d.ByLang[lang] == nil {
		d.ByLang[lang] = map[string][]string{}
	}
	for _, v := range d.ByLang[lang][name] {
		if v == version {
			return
		}
	}
	d.ByLang[lang][name] = append(d.ByLang[lang][name], version)
}

// unread notes a file; its name comes from the project (a glob's directory, a path written in a manifest), so it is made printable here.
func (d *Deps) unread(lang, file, reason string) {
	d.Unread = append(d.Unread, Unread{Lang: lang, File: printable(file), Reason: reason})
}

// GoBuild is what the Go build says of the modules of the program: the module of each package that is not the project's, and the
// version of each module (go.mod and go.sum, go.work and replace included, the indirect requirements too).
type GoBuild struct {
	PackageModules map[string]string
	ModuleVersions map[string]string
	// ByPrefix says that PackageModules is not there and a package is of the module whose path is the longest prefix of its own
	// (GoModBuild).
	ByPrefix bool
}

// GoModBuild is the build as dir/go.mod says it, for a program whose Go packages were not loaded (a stream of IR): every
// requirement, the indirect ones too. A go.mod that is not there or cannot be read says nothing, and no Go library is used.
func GoModBuild(dir string) *GoBuild {
	b := &GoBuild{ModuleVersions: map[string]string{}, ByPrefix: true}
	d := &Deps{}
	raw, found := d.readFile(model.LangGo, dir, "go.mod")
	if !found || raw == nil {
		return b
	}
	inBlock := false
	for _, line := range strings.Split(string(raw), "\n") {
		code, _, _ := strings.Cut(line, "//")
		code = strings.TrimSpace(code)
		switch {
		case inBlock && code == ")":
			inBlock = false
			continue
		case !inBlock && code == "require (":
			inBlock = true
			continue
		case !inBlock && strings.HasPrefix(code, "require "):
			code = strings.TrimSpace(strings.TrimPrefix(code, "require"))
		case !inBlock:
			continue
		}
		if f := strings.Fields(code); len(f) == 2 {
			b.ModuleVersions[strings.Trim(f[0], `"`)] = f[1]
		}
	}
	return b
}

func (b *GoBuild) moduleOf(pkg string) string {
	if !b.ByPrefix {
		return b.PackageModules[pkg]
	}
	best := ""
	for mod := range b.ModuleVersions {
		if (pkg == mod || strings.HasPrefix(pkg, mod+"/")) && len(mod) > len(best) {
			best = mod
		}
	}
	return best
}

// Libraries says which libraries the units are of, and at which versions. The versions of Go come from the build, the ones of
// Dart from pubspec.lock and the ones of Rust from Cargo.lock, both read in dir. A lock file is read only when a unit of its
// language is there; one that is not there says so (the version is then not known), and the packs do not need the manifest.
func Libraries(dir string, units []Unit, build *GoBuild) *Deps {
	uses := make([]UnitUse, len(units))
	for i, u := range units {
		uses[i] = UnitUse{Unit: u}
	}
	return LibrariesFrom(dir, uses, build)
}

// LibrariesFrom is Libraries for units that say where they are used from (Uses): the result says it for each library (Deps.Via).
func LibrariesFrom(dir string, units []UnitUse, build *GoBuild) *Deps {
	d := &Deps{}
	var dart, rust []string
	for _, u := range units {
		switch u.Lang {
		case model.LangGo:
			if build == nil {
				continue
			}
			if mod := build.moduleOf(u.Name); mod != "" {
				d.add(model.LangGo, mod, build.ModuleVersions[mod])
				d.addVia(model.LangGo, mod, u)
			}
		case model.LangDart:
			dart = append(dart, u.Name)
			d.addVia(model.LangDart, u.Name, u)
		case model.LangRust:
			rust = append(rust, u.Name)
			d.addVia(model.LangRust, u.Name, u)
		}
	}
	if len(dart) > 0 {
		d.dartVersions(dir, dart)
	}
	if len(rust) > 0 {
		d.rustVersions(dir, rust)
	}
	sortUnread(d.Unread)
	return d
}

func sortUnread(u []Unread) {
	sort.Slice(u, func(i, j int) bool {
		if u[i].Lang != u[j].Lang {
			return u[i].Lang < u[j].Lang
		}
		if u[i].File != u[j].File {
			return u[i].File < u[j].File
		}
		return u[i].Module < u[j].Module
	})
}

// readFile reads a regular file under dir. found is false for a file that is not there; a file that cannot be read is noted.
// A symlink that leaves dir (checked on the resolved paths, so a different spelling of dir does not matter) is noted and not read.
func (d *Deps) readFile(lang, dir, rel string) (b []byte, found bool) {
	path := filepath.Join(dir, rel)
	real, err := filepath.EvalSymlinks(path)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, false
	}
	if err != nil {
		d.unread(lang, rel, reasonInvalid)
		return nil, true
	}
	if _, ok := relInside(dir, real); !ok {
		d.unread(lang, rel, reasonOutside)
		return nil, true
	}
	fi, err := os.Stat(real)
	if err != nil {
		d.unread(lang, rel, reasonInvalid)
		return nil, true
	}
	if !fi.Mode().IsRegular() {
		d.unread(lang, rel, reasonNotRegular)
		return nil, true
	}
	b, err = os.ReadFile(real)
	if err != nil {
		d.unread(lang, rel, reasonInvalid)
		return nil, true
	}
	return b, true
}

// relInside is p relative to root, both with their symlinks resolved (a path that does not exist is taken as it is): ok is false
// when p is not root or under it. Building rel from the resolved root keeps /var and /private/var from giving a rel with "..".
func relInside(root, p string) (rel string, ok bool) {
	if r, err := filepath.EvalSymlinks(root); err == nil {
		root = r
	}
	if r, err := filepath.EvalSymlinks(p); err == nil {
		p = r
	}
	rel, err := filepath.Rel(root, p)
	if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return "", false
	}
	return rel, true
}

// printable drops control characters of a name that comes from a project file, before it goes to a report.
func printable(s string) string {
	return strings.Map(func(r rune) rune {
		if r < 0x20 || r == 0x7f {
			return -1
		}
		return r
	}, s)
}

// dartLock reads pubspec.lock, which lists the indirect packages too: the versions of the hosted packages, and the names of the
// others (a path, git or SDK package has no version that says which code it is).
func (d *Deps) dartLock(dir string) (versions map[string]string, others []string) {
	versions = map[string]string{}
	lb, ok := d.readFile(model.LangDart, dir, "pubspec.lock")
	if !ok {
		d.unread(model.LangDart, "pubspec.lock", reasonNoLock)
	}
	if lb == nil {
		return versions, nil
	}
	var lock struct {
		Packages map[string]struct {
			Version string `yaml:"version"`
			Source  string `yaml:"source"`
		} `yaml:"packages"`
	}
	if err := yaml.Unmarshal(lb, &lock); err != nil {
		d.unread(model.LangDart, "pubspec.lock", reasonInvalid)
	}
	for n, p := range lock.Packages {
		if p.Source == "hosted" {
			versions[n] = p.Version
		} else {
			others = append(others, n)
		}
	}
	return versions, others
}

// dartVersions adds the Dart packages (names) with the versions of the hosted ones from pubspec.lock.
func (d *Deps) dartVersions(dir string, names []string) {
	versions, _ := d.dartLock(dir)
	for _, n := range names {
		d.add(model.LangDart, n, versions[n])
	}
}

// rustLock reads Cargo.lock: the versions of the crates of a registry (a crate can be there at several), and the names of the
// crates of another source.
func (d *Deps) rustLock(dir string) (versions map[string][]string, others []string) {
	versions = map[string][]string{}
	lb, ok := d.readFile(model.LangRust, dir, "Cargo.lock")
	if !ok {
		d.unread(model.LangRust, "Cargo.lock", reasonNoLock)
	}
	if lb == nil {
		return versions, nil
	}
	var lock struct {
		Package []struct {
			Name    string `toml:"name"`
			Version string `toml:"version"`
			Source  string `toml:"source"`
		} `toml:"package"`
	}
	if _, err := toml.Decode(string(lb), &lock); err != nil {
		d.unread(model.LangRust, "Cargo.lock", reasonInvalid)
	}
	for _, p := range lock.Package {
		if strings.HasPrefix(p.Source, "registry+") || strings.HasPrefix(p.Source, "sparse+") {
			versions[p.Name] = append(versions[p.Name], p.Version)
		} else {
			others = append(others, p.Name)
		}
	}
	return versions, others
}

// rustVersions adds the crates (names as the code writes them) with the versions from Cargo.lock.
func (d *Deps) rustVersions(dir string, names []string) {
	versions, _ := d.rustLock(dir)
	for _, n := range names {
		vs := versions[n]
		if len(vs) == 0 {
			// Cargo reads - and _ as the same
			for ln, v := range versions {
				if model.SameCrate(ln, n) {
					vs = v
				}
			}
		}
		if len(vs) == 0 {
			d.add(model.LangRust, n, "")
		}
		for _, v := range vs {
			d.add(model.LangRust, n, v)
		}
	}
}
