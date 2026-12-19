package packs

import (
	"bufio"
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

// Deps are the direct dependencies of a project, by language: name -> versions. A version is "" when the lock file that says it is not
// there. Only manifests and lock files are read: nothing leaves the machine.
type Deps struct {
	ByLang map[string]map[string][]string
	Unread []Unread
}

// Unread is a manifest or a lock file that was there and could not be read, or that does not say what is needed (so the packs of that
// language may be missing, or their versions are not known). The reason is one of a few fixed words: the text of a decoder's error quotes the file.
type Unread struct {
	Lang   string `json:"lang"`
	File   string `json:"file"`
	Reason string `json:"reason"`
}

const (
	reasonInvalid    = "cannot be read (not valid)"
	reasonNoLock     = "not found: the versions of the dependencies are not known"
	reasonNotRegular = "is not a regular file"
	reasonBelow      = "found below -C and not read: -C has no go.mod and no go.work, so its dependencies are not known"
	reasonOutside    = "is outside -C and not read"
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

func (d *Deps) unread(lang, file, reason string) {
	d.Unread = append(d.Unread, Unread{Lang: lang, File: file, Reason: reason})
}

// ReadDeps reads the direct dependencies of the languages named, from dir. dev says that the dependencies that only tests need (Dart
// `dev_dependencies`, Rust `[dev-dependencies]`) count too (-tests). A language whose manifest is not in dir has no dependencies and
// no note: a directory is not obliged to hold every language.
func ReadDeps(dir string, langs []string, dev bool) *Deps {
	d := &Deps{}
	for _, lang := range langs {
		switch lang {
		case model.LangGo:
			d.readGo(dir)
		case model.LangDart:
			d.readDart(dir, dev)
		case model.LangRust:
			d.readRust(dir, dev)
		}
	}
	sort.Slice(d.Unread, func(i, j int) bool {
		a, b := d.Unread[i], d.Unread[j]
		if a.Lang != b.Lang {
			return a.Lang < b.Lang
		}
		return a.File < b.File
	})
	return d
}

// readFile reads a regular file under dir. found is false for a file that is not there; a file that cannot be read is noted.
func (d *Deps) readFile(lang, dir, rel string) (b []byte, found bool) {
	path := filepath.Join(dir, rel)
	fi, err := os.Stat(path)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, false
	}
	if err != nil {
		d.unread(lang, rel, reasonInvalid)
		return nil, true
	}
	if !fi.Mode().IsRegular() {
		d.unread(lang, rel, reasonNotRegular)
		return nil, true
	}
	b, err = os.ReadFile(path)
	if err != nil {
		d.unread(lang, rel, reasonInvalid)
		return nil, true
	}
	return b, true
}

// readGo: the `require` lines of the go.mod in dir, and of the go.mod of every `use` directory of go.work. With neither in dir, a go.mod
// one level below is only noted: the packs that its dependencies would bring are not loaded.
func (d *Deps) readGo(dir string) {
	b, found := d.readFile(model.LangGo, dir, "go.mod")
	if found {
		d.goMod(b, "go.mod")
	}
	wb, wfound := d.readFile(model.LangGo, dir, "go.work")
	if wb != nil {
		uses, err := goWorkUses(string(wb))
		if err != nil {
			d.unread(model.LangGo, "go.work", reasonInvalid)
		}
		for _, u := range uses {
			// a `use` may be an absolute path: it is read when it is under dir, and noted when it is not
			abs := filepath.Clean(u)
			if !filepath.IsAbs(abs) {
				abs = filepath.Join(dir, abs)
			}
			if !insideDir(dir, abs) {
				d.unread(model.LangGo, filepath.Join(u, "go.mod"), reasonOutside)
				continue
			}
			rel := mustRel(dir, filepath.Join(abs, "go.mod"))
			if rel == "go.mod" {
				continue
			}
			if mb, ok := d.readFile(model.LangGo, dir, rel); ok {
				d.goMod(mb, rel)
			}
		}
	}
	if found || wfound {
		return
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		return
	}
	for _, e := range entries {
		if !e.IsDir() || strings.HasPrefix(e.Name(), ".") {
			continue
		}
		rel := filepath.Join(e.Name(), "go.mod")
		if fi, err := os.Stat(filepath.Join(dir, rel)); err == nil && fi.Mode().IsRegular() {
			d.unread(model.LangGo, rel, reasonBelow)
		}
	}
}

// goWorkUses lists the directories of the `use` lines of a go.work (`use ./a`, or a `use ( ... )` block).
func goWorkUses(src string) ([]string, error) {
	sc := bufio.NewScanner(strings.NewReader(src))
	sc.Buffer(nil, 1<<20)
	var out []string
	inBlock := false
	for sc.Scan() {
		code, _, _ := strings.Cut(sc.Text(), "//")
		code = strings.TrimSpace(code)
		switch {
		case inBlock && code == ")":
			inBlock = false
			continue
		case !inBlock && code == "use (":
			inBlock = true
			continue
		case !inBlock && strings.HasPrefix(code, "use "):
			code = strings.TrimSpace(strings.TrimPrefix(code, "use"))
		case !inBlock:
			continue
		}
		if code != "" {
			out = append(out, strings.Trim(code, "`\""))
		}
	}
	return out, sc.Err()
}

// insideDir says whether path is dir or under it, after symlinks are followed (a path that is not there is judged as it is written).
func insideDir(dir, path string) bool {
	root, err := filepath.EvalSymlinks(dir)
	if err != nil {
		return false
	}
	p, err := filepath.EvalSymlinks(path)
	if err != nil {
		if !errors.Is(err, fs.ErrNotExist) {
			return false
		}
		p = filepath.Join(root, mustRel(dir, path))
	}
	rel, err := filepath.Rel(root, p)
	return err == nil && rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator))
}

func mustRel(base, path string) string {
	rel, err := filepath.Rel(base, path)
	if err != nil {
		return ".."
	}
	return rel
}

// goMod adds the `require` lines of a go.mod that are not marked `// indirect`.
func (d *Deps) goMod(b []byte, rel string) {
	sc := bufio.NewScanner(strings.NewReader(string(b)))
	sc.Buffer(nil, 1<<20)
	inBlock := false
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		code, comment, _ := strings.Cut(line, "//")
		code = strings.TrimSpace(code)
		indirect := strings.HasPrefix(strings.TrimSpace(comment), "indirect")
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
		f := strings.Fields(code)
		if len(f) == 2 && !indirect {
			d.add(model.LangGo, strings.Trim(f[0], `"`), f[1])
		}
	}
	if sc.Err() != nil {
		d.unread(model.LangGo, rel, reasonInvalid)
	}
}

// readDart: the names in pubspec.yaml (`dependencies`, and `dev_dependencies` with dev), the versions of the hosted ones from pubspec.lock.
func (d *Deps) readDart(dir string, dev bool) {
	b, found := d.readFile(model.LangDart, dir, "pubspec.yaml")
	if !found || b == nil {
		return
	}
	var spec struct {
		Dependencies    map[string]yaml.Node `yaml:"dependencies"`
		DevDependencies map[string]yaml.Node `yaml:"dev_dependencies"`
	}
	if err := yaml.Unmarshal(b, &spec); err != nil {
		d.unread(model.LangDart, "pubspec.yaml", reasonInvalid)
		return
	}
	names := map[string]bool{}
	for n := range spec.Dependencies {
		names[n] = true
	}
	if dev {
		for n := range spec.DevDependencies {
			names[n] = true
		}
	}
	versions := map[string]string{}
	if lb, ok := d.readFile(model.LangDart, dir, "pubspec.lock"); !ok {
		d.unread(model.LangDart, "pubspec.lock", reasonNoLock)
	} else if lb != nil {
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
			}
		}
	}
	for n := range names {
		d.add(model.LangDart, n, versions[n])
	}
}

// readRust: the names in Cargo.toml (and of the members of its workspace), the versions from Cargo.lock (a crate can be there at several).
func (d *Deps) readRust(dir string, dev bool) {
	names := map[string]bool{}
	var members []string
	if !d.cargoNames(dir, "Cargo.toml", dev, names, &members) {
		return
	}
	for _, m := range members {
		for _, md := range memberDirs(dir, m) {
			if !insideDir(dir, md) {
				d.unread(model.LangRust, filepath.Join(mustRel(dir, md), "Cargo.toml"), reasonOutside)
				continue
			}
			rel, err := filepath.Rel(dir, md)
			if err != nil {
				continue
			}
			d.cargoNames(dir, filepath.Join(rel, "Cargo.toml"), dev, names, nil)
		}
	}
	versions := map[string][]string{}
	if lb, ok := d.readFile(model.LangRust, dir, "Cargo.lock"); !ok {
		d.unread(model.LangRust, "Cargo.lock", reasonNoLock)
	} else if lb != nil {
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
			}
		}
	}
	for n := range names {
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

// cargoNames adds the crates one Cargo.toml depends on to names, and the members of its workspace to members (when not nil). It says
// whether the file was there and valid.
func (d *Deps) cargoNames(dir, rel string, dev bool, names map[string]bool, members *[]string) bool {
	b, found := d.readFile(model.LangRust, dir, rel)
	if !found || b == nil {
		return false
	}
	type tables struct {
		Dependencies    map[string]any `toml:"dependencies"`
		DevDependencies map[string]any `toml:"dev-dependencies"`
	}
	var m struct {
		tables
		Target    map[string]tables `toml:"target"`
		Workspace struct {
			Members []string `toml:"members"`
		} `toml:"workspace"`
	}
	if _, err := toml.Decode(string(b), &m); err != nil {
		d.unread(model.LangRust, rel, reasonInvalid)
		return false
	}
	take := func(tbl map[string]any) {
		for n, v := range tbl {
			// a crate under another name: `foo = { package = "bar" }`
			if t, ok := v.(map[string]any); ok {
				if p, ok := t["package"].(string); ok && p != "" {
					n = p
				}
			}
			names[n] = true
		}
	}
	take(m.Dependencies)
	if dev {
		take(m.DevDependencies)
	}
	for _, t := range m.Target {
		take(t.Dependencies)
		if dev {
			take(t.DevDependencies)
		}
	}
	if members != nil {
		*members = append(*members, m.Workspace.Members...)
	}
	return true
}

// memberDirs lists the directories a `members` entry of a workspace names: a path, or a path ending in /* (every directory under it).
func memberDirs(root, pattern string) []string {
	pattern = filepath.Clean(pattern)
	if filepath.IsAbs(pattern) || strings.HasPrefix(pattern, "..") {
		return nil
	}
	if filepath.Base(pattern) == "*" {
		parent := filepath.Join(root, filepath.Dir(pattern))
		entries, err := os.ReadDir(parent)
		if err != nil {
			return nil
		}
		var out []string
		for _, e := range entries {
			if e.IsDir() {
				out = append(out, filepath.Join(parent, e.Name()))
			}
		}
		return out
	}
	return []string{filepath.Join(root, pattern)}
}
