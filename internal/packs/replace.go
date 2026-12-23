package packs

// A replacement pack stands for the code of a library: it declares packages as replaced (body_replaced_packages) and has the rows
// that take their place, and no source and no sink. The bodies it leaves out are not looked at by the analysis, so a row that does
// not fit the code of the version in use would miss a flow without a word: unlike the other packs, it applies only when every
// version it would stand for is one that its verified_versions name. The other packs that declare packages (they have sources or
// sinks of their own) are loaded as every pack is.

import (
	"fmt"
	"sort"
	"strings"

	"github.com/yagihash/rivus/internal/model"
)

// Replaces says whether the pack is a replacement pack.
func (p *Pack) Replaces() bool {
	return len(p.BodyReplaced)+len(p.BodyReplacedTypes) > 0 && len(p.Sources) == 0 && len(p.Sinks) == 0
}

// checkReplacement refuses a replacement pack that could never apply, or that leaves out the code of a library it does not check
// the version of.
func checkReplacement(p *Pack) error {
	if !p.Replaces() {
		return nil
	}
	match := model.DependencyMatcher(p.Pack.Lang)
	for _, dep := range p.Pack.Dependencies {
		ok := false
		for _, rec := range p.VerifiedVersions {
			ok = ok || match(rec.Package, dep) || rec.Package == dep
		}
		if !ok {
			return fmt.Errorf("pack.dependencies: %s has no record in verified_versions (a replacement pack applies only at a checked version)", dep)
		}
	}
	for _, b := range p.BodyReplaced {
		if !underDependency(p, b.Root()) {
			return fmt.Errorf("body_replaced_packages: %s is not of a library of pack.dependencies", b.Package)
		}
	}
	for _, t := range p.BodyReplacedTypes {
		if !underDependency(p, t.Package()) {
			return fmt.Errorf("body_replaced_types: %s is not of a library of pack.dependencies", t.Type)
		}
	}
	return nil
}

func underDependency(p *Pack, root string) bool {
	if p.Pack.Lang == model.LangDart {
		name, ok := strings.CutPrefix(root, "package:")
		if !ok {
			return false
		}
		root = name
	}
	match := model.DependencyMatcher(p.Pack.Lang)
	for _, dep := range p.Pack.Dependencies {
		for at := root; at != ""; at = at[:max(strings.LastIndexByte(at, '/'), 0)] {
			if match(dep, at) {
				return true
			}
		}
	}
	return false
}

// Decision is what a run does with a replacement pack.
type Decision struct {
	// Apply loads the pack: its rows, and the declarations that leave the bodies out.
	Apply bool
	// Libraries are the libraries of the program that the pack is for, or whose code it would leave out.
	Libraries []Use
}

// Refused is the first library whose version keeps the pack from applying.
func (d Decision) Refused() (Use, bool) {
	for _, u := range d.Libraries {
		if u.Range != InRange {
			return u, true
		}
	}
	return Use{}, false
}

// Decisions are the decisions by the ref (lang/name) of the pack.
type Decisions map[string]Decision

// Decide decides the replacement packs of the language from the libraries that the program has. A pack of which the program has no
// library is not in the answer. auto, include and exclude are those of Request.
func Decide(all []*Pack, lang string, present *Deps, req Request) (Decisions, error) {
	include, err := resolve(all, req.Include, "-rules")
	if err != nil {
		return nil, err
	}
	exclude, err := resolve(all, req.Exclude, "-rules-exclude")
	if err != nil {
		return nil, err
	}
	out := Decisions{}
	for _, p := range all {
		ref := p.Pack.Ref()
		if !p.Replaces() || p.Pack.Lang != lang || exclude[ref] || !(req.Auto || include[ref]) {
			continue
		}
		if d := decide(p, present); len(d.Libraries) > 0 {
			out[ref] = d
		}
	}
	return out, nil
}

// decide gates the pack on the version of every library of the program that is one of its dependencies, or that a declaration of it
// would leave out (a module under a declared tree, or one that has a declared package or type, can be one that the pack does not
// name and has no checked version of).
func decide(p *Pack, present *Deps) Decision {
	match := model.DependencyMatcher(p.Pack.Lang)
	holders := map[string]bool{}
	for _, b := range p.BodyReplaced {
		holders[holder(p.Pack.Lang, present, b.Root())] = true
	}
	for _, t := range p.BodyReplacedTypes {
		holders[holder(p.Pack.Lang, present, t.Package())] = true
	}
	var names []string
	for name := range present.ByLang[p.Pack.Lang] {
		unit := name
		if p.Pack.Lang == model.LangDart {
			unit = "package:" + name
		}
		of := holders[name]
		for _, dep := range p.Pack.Dependencies {
			of = of || match(dep, name)
		}
		for _, b := range p.BodyReplaced {
			of = of || b.Covers(unit)
		}
		if of {
			names = append(names, name)
		}
	}
	sort.Strings(names)
	d := Decision{}
	for _, name := range names {
		vers := append([]string(nil), present.ByLang[p.Pack.Lang][name]...)
		sort.Strings(vers)
		for _, v := range vers {
			d.Libraries = append(d.Libraries, Use{Name: name, Version: v, Range: rangeOf(p, match, name, v)})
		}
	}
	_, refused := d.Refused()
	d.Apply = !refused
	return d
}

// holder is the library of the program that has the code of the package: for Go the module with the longest path over it (a
// module of its own inside another one), "" when none has it.
func holder(lang string, present *Deps, pkg string) string {
	best := ""
	for name := range present.ByLang[lang] {
		switch lang {
		case model.LangDart:
			if pkg == "package:"+name {
				return name
			}
		case model.LangRust:
			if model.SameCrate(pkg, name) {
				return name
			}
		default:
			if (pkg == name || strings.HasPrefix(pkg, name+"/")) && len(name) > len(best) {
				best = name
			}
		}
	}
	return best
}

// PresentGo are the modules of the packages that a Go build loaded, with their versions.
func PresentGo(b *GoBuild) *Deps {
	d := &Deps{}
	for _, mod := range b.PackageModules {
		d.add(model.LangGo, mod, b.ModuleVersions[mod])
	}
	return d
}

// Locked are the packages that the lock file of dir names (Dart: pubspec.lock, Rust: Cargo.lock), for the decisions that are made
// before the code is read. A package that does not come from a registry has no version. A lock file that is not there or cannot be
// read names nothing: what it would have said is noted when the uses of the program are read (LibrariesFrom).
func Locked(dir, lang string) *Deps {
	d, quiet := &Deps{}, &Deps{}
	switch lang {
	case model.LangDart:
		versions, others := quiet.dartLock(dir)
		for n, v := range versions {
			d.add(lang, n, v)
		}
		for _, n := range others {
			d.add(lang, n, "")
		}
	case model.LangRust:
		versions, others := quiet.rustLock(dir)
		for n, vs := range versions {
			for _, v := range vs {
				d.add(lang, n, v)
			}
		}
		for _, n := range others {
			d.add(lang, n, "")
		}
	}
	return d
}
