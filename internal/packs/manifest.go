package packs

import (
	"bufio"
	"os"
	"path/filepath"
	"strings"

	"github.com/BurntSushi/toml"
	"go.yaml.in/yaml/v4"

	"github.com/yagihash/rivus/internal/model"
)

// Manifest is the libraries that the project names, by language. It does not choose any pack (the use of the program does): it says
// which packs a run did not load although the project names their library (Summary.NotLoaded).
type Manifest struct {
	// Direct are the libraries that the manifest of dir asks for (go.mod's requirements that are not `// indirect`, pubspec.yaml's
	// dependencies, Cargo.toml's dependencies and its workspace members'), and, for Go, the modules that the program imports.
	Direct map[string]map[string]bool
	// Wide are the libraries that the program may reach through code that was not read: the Go modules that have a package in the
	// import graph of the build, and, for Dart and Rust, every name in pubspec.lock and Cargo.lock too (they are only named: nothing
	// says the program reaches them).
	Wide map[string]map[string]bool
	// Unread are the manifest files, `use` paths and workspace members that could not be read or that leave the directory.
	Unread []Unread
	// Replaced are the modules that go.work replaces (the build then reads other code than the version it names).
	Replaced []string
}

func (m *Manifest) add(set *map[string]map[string]bool, lang, name string) {
	if *set == nil {
		*set = map[string]map[string]bool{}
	}
	if (*set)[lang] == nil {
		(*set)[lang] = map[string]bool{}
	}
	(*set)[lang][name] = true
}

// ReadManifest reads what the project names in dir. A file that is not there or cannot be read names nothing (deps_unread says the
// lock files that could not be read). build is the Go build (nil: none).
func ReadManifest(dir string, build *GoBuild) *Manifest {
	m := &Manifest{}
	scratch := &Deps{} // readFile notes what it cannot read: Select adds the notes that Libraries did not make
	m.readGo(scratch, dir, build)
	m.readDart(scratch, dir)
	m.readRust(scratch, dir)
	m.Unread = scratch.Unread
	return m
}

func (m *Manifest) readGo(d *Deps, dir string, build *GoBuild) {
	if build != nil && !build.ByPrefix {
		for _, mod := range build.PackageModules {
			m.add(&m.Direct, model.LangGo, mod)
			m.add(&m.Wide, model.LangGo, mod)
		}
	}
	m.readGoMod(d, dir, "go.mod")
	m.Replaced = workReplaced(d, dir)
	for _, mod := range workModules(d, dir) {
		m.readGoMod(d, dir, filepath.Join(mod, "go.mod"))
	}
}

// workModules lists the directories that dir/go.work `use`s, relative to dir. One that is outside dir is noted, not listed.
func workModules(d *Deps, dir string) []string {
	b, found := d.readFile(model.LangGo, dir, "go.work")
	if !found || b == nil {
		return nil
	}
	var out []string
	inBlock := false
	for _, line := range strings.Split(string(b), "\n") {
		code, _, _ := strings.Cut(line, "//")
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
		if code == "" {
			continue
		}
		written := strings.Trim(code, `"`)
		p := filepath.Clean(written)
		if filepath.IsAbs(p) {
			rel, ok := relInside(dir, p)
			if !ok {
				d.unread(model.LangGo, written, reasonOutside)
				continue
			}
			p = rel
		} else if _, ok := relInside(dir, filepath.Join(dir, p)); !ok {
			d.unread(model.LangGo, written, reasonOutside)
			continue
		}
		out = append(out, p)
	}
	return out
}

// workReplaced lists the module paths that dir/go.work replaces (`replace m => ...`, `replace m v => ...`, and the block form).
func workReplaced(d *Deps, dir string) []string {
	b, found := d.readFile(model.LangGo, dir, "go.work")
	if !found || b == nil {
		return nil
	}
	var out []string
	inBlock := false
	for _, line := range strings.Split(string(b), "\n") {
		code, _, _ := strings.Cut(line, "//")
		code = strings.TrimSpace(code)
		switch {
		case inBlock && code == ")":
			inBlock = false
			continue
		case !inBlock && code == "replace (":
			inBlock = true
			continue
		case !inBlock && strings.HasPrefix(code, "replace "):
			code = strings.TrimSpace(strings.TrimPrefix(code, "replace"))
		case !inBlock:
			continue
		}
		if f := strings.Fields(code); len(f) > 0 && !strings.Contains(code, "(") {
			out = append(out, strings.Trim(f[0], `"`))
		}
	}
	return out
}

// readGoMod adds the requirements of dir/rel (a go.mod) that are not indirect.
func (m *Manifest) readGoMod(d *Deps, dir, rel string) {
	b, found := d.readFile(model.LangGo, dir, rel)
	if !found || b == nil {
		return
	}
	sc := bufio.NewScanner(strings.NewReader(string(b)))
	sc.Buffer(nil, 1<<20)
	inBlock := false
	for sc.Scan() {
		code, comment, _ := strings.Cut(strings.TrimSpace(sc.Text()), "//")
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
		if f := strings.Fields(code); len(f) == 2 && !indirect {
			m.add(&m.Direct, model.LangGo, strings.Trim(f[0], `"`))
		}
	}
}

func (m *Manifest) readDart(d *Deps, dir string) {
	if b, found := d.readFile(model.LangDart, dir, "pubspec.yaml"); found && b != nil {
		var spec struct {
			Dependencies map[string]yaml.Node `yaml:"dependencies"`
		}
		if yaml.Unmarshal(b, &spec) == nil {
			for n := range spec.Dependencies {
				m.add(&m.Direct, model.LangDart, n)
				m.add(&m.Wide, model.LangDart, n)
			}
		}
	}
	if b, found := d.readFile(model.LangDart, dir, "pubspec.lock"); found && b != nil {
		var lock struct {
			Packages map[string]yaml.Node `yaml:"packages"`
		}
		if yaml.Unmarshal(b, &lock) == nil {
			for n := range lock.Packages {
				m.add(&m.Wide, model.LangDart, n)
			}
		}
	}
}

func (m *Manifest) readRust(d *Deps, dir string) {
	names := map[string]bool{}
	var members []string
	if m.cargoNames(d, dir, "Cargo.toml", names, &members) {
		for _, mem := range members {
			for _, rel := range memberDirs(d, dir, mem) {
				m.cargoNames(d, dir, filepath.Join(rel, "Cargo.toml"), names, nil)
			}
		}
	}
	for n := range names {
		m.add(&m.Direct, model.LangRust, n)
		m.add(&m.Wide, model.LangRust, n)
	}
	if b, found := d.readFile(model.LangRust, dir, "Cargo.lock"); found && b != nil {
		var lock struct {
			Package []struct {
				Name string `toml:"name"`
			} `toml:"package"`
		}
		if _, err := toml.Decode(string(b), &lock); err == nil {
			for _, p := range lock.Package {
				m.add(&m.Wide, model.LangRust, p.Name)
			}
		}
	}
}

// cargoNames adds the crates one Cargo.toml depends on to names (the dev-dependencies are not counted), and the members of its
// workspace to members (when not nil). It says whether the file was there and valid.
func (m *Manifest) cargoNames(d *Deps, dir, rel string, names map[string]bool, members *[]string) bool {
	b, found := d.readFile(model.LangRust, dir, rel)
	if !found || b == nil {
		return false
	}
	var c struct {
		Dependencies map[string]any `toml:"dependencies"`
		Target       map[string]struct {
			Dependencies map[string]any `toml:"dependencies"`
		} `toml:"target"`
		Workspace struct {
			Members []string `toml:"members"`
		} `toml:"workspace"`
	}
	if _, err := toml.Decode(string(b), &c); err != nil {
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
	take(c.Dependencies)
	for _, t := range c.Target {
		take(t.Dependencies)
	}
	if members != nil {
		*members = append(*members, c.Workspace.Members...)
	}
	return true
}

// memberDirs lists, relative to root, the directories a `members` entry of a workspace names: a path, or a path ending in /* (every
// directory under it). A directory outside root (or one that is a symlink out of it) is noted, not listed.
func memberDirs(d *Deps, root, pattern string) []string {
	written := pattern
	pattern = filepath.Clean(pattern)
	inside := func(p string) (string, bool) {
		if filepath.IsAbs(p) {
			return relInside(root, p)
		}
		return relInside(root, filepath.Join(root, p))
	}
	if filepath.Base(pattern) == "*" {
		parent := filepath.Dir(pattern)
		prel, ok := inside(parent)
		if !ok {
			d.unread(model.LangRust, written, reasonOutside)
			return nil
		}
		entries, err := os.ReadDir(filepath.Join(root, prel))
		if err != nil {
			return nil
		}
		var out []string
		for _, e := range entries {
			child := filepath.Join(root, prel, e.Name())
			if !e.IsDir() {
				// a symlink to a directory is not IsDir: look through it, and note one that leaves root
				if fi, err := os.Stat(child); err != nil || !fi.IsDir() {
					continue
				}
			}
			if rel, ok := relInside(root, child); ok {
				out = append(out, rel)
			} else {
				d.unread(model.LangRust, filepath.Join(prel, e.Name()), reasonOutside)
			}
		}
		return out
	}
	rel, ok := inside(pattern)
	if !ok {
		d.unread(model.LangRust, written, reasonOutside)
		return nil
	}
	return []string{rel}
}

// mergeUnread is what Libraries could not read plus what the manifest could not (the ones that Libraries noted already are not
// repeated), in the order of Libraries.
func mergeUnread(read []Unread, m *Manifest) []Unread {
	out := append([]Unread(nil), read...)
	if m == nil {
		return out
	}
	for _, u := range m.Unread {
		dup := false
		for _, o := range out {
			dup = dup || o == u
		}
		if !dup {
			out = append(out, u)
		}
	}
	sortUnread(out)
	return out
}
