package packs

import (
	"fmt"
	"sort"
	"strings"

	"github.com/yagihash/rivus/internal/model"
)

// Prefix is what a flag writes before the name of a pack: `-rules builtin:gin`, `-rules-exclude builtin:gin`.
const Prefix = "builtin:"

// IsRef says whether a -rules value names a pack (and is not a file).
func IsRef(v string) bool { return strings.HasPrefix(v, Prefix) }

// Request is what the flags ask for.
type Request struct {
	// Auto loads the packs whose dependency the project has (off with -no-builtin-rules).
	Auto bool
	// Include are the packs named by `-rules builtin:NAME`, loaded whether or not the project depends on the library.
	Include []string
	// Exclude are the packs named by `-rules-exclude builtin:NAME`: not loaded, even when the project depends on the library.
	Exclude []string
	// Dir is the directory whose manifests are read; Dev says that what only tests need counts (-tests).
	Dir string
	Dev bool
}

// Selection is the packs a run loads, and what the result says about them.
type Selection struct {
	Sets    []*model.RuleSet
	Summary *Summary
}

// Summary is summary.packs of the result: which packs were loaded and why, at which versions of their libraries, and what could not be read.
// Absent when there is nothing to say (no pack was loaded, left out or unreadable).
type Summary struct {
	Loaded []Loaded `json:"loaded,omitempty"`
	// Excluded are the packs that the project's dependencies would have loaded and that -rules-exclude left out (`lang/name`).
	Excluded []string `json:"excluded,omitempty"`
	// DepsUnread are the manifests and lock files that were there and could not be read, or that cannot say the versions. The packs of
	// that language may be missing, or loaded without knowing whether the version is one that was checked.
	DepsUnread []Unread `json:"deps_unread,omitempty"`
}

// Loaded is a pack that the run loaded.
type Loaded struct {
	// Pack is `lang/name`.
	Pack string `json:"pack"`
	// How is "auto" (a dependency of the project) or "explicit" (-rules builtin:...).
	How string `json:"how"`
	// Dependencies are the libraries of the pack that the project depends on, with the version in use. Empty for an explicit pack when
	// the project does not depend on any of them.
	Dependencies []Use `json:"dependencies,omitempty"`
	// VerifiedVersions are the ranges the rows were checked against, `library range`.
	VerifiedVersions []string `json:"verified_versions"`
	// OutsideVerifiedVersions is true when a version in use is outside every range: the pack is loaded all the same.
	OutsideVerifiedVersions bool `json:"outside_verified_versions,omitempty"`
}

// Ranges of a version in use (Use.Range).
const (
	InRange        = "in_range"
	OutsideRange   = "outside_range"
	UnknownVersion = "unknown_version"
)

// Use is a library that a pack is for, as the project uses it.
type Use struct {
	Name    string `json:"name"`
	Version string `json:"version,omitempty"`
	Range   string `json:"range"`
}

// Select decides which of the packs a run loads.
func Select(all []*Pack, req Request) (*Selection, error) {
	byRef := map[string]*Pack{}
	for _, p := range all {
		byRef[p.Pack.Ref()] = p
	}
	include, err := resolve(all, req.Include, "-rules")
	if err != nil {
		return nil, err
	}
	exclude, err := resolve(all, req.Exclude, "-rules-exclude")
	if err != nil {
		return nil, err
	}
	for ref := range include {
		if exclude[ref] {
			return nil, fmt.Errorf("the pack %s is both loaded (-rules) and left out (-rules-exclude)", ref)
		}
	}
	// the manifests of the languages that have a pack worth looking for
	langSet := map[string]bool{}
	for _, p := range all {
		if req.Auto || include[p.Pack.Ref()] {
			langSet[p.Pack.Lang] = true
		}
	}
	var langs []string
	for l := range langSet {
		langs = append(langs, l)
	}
	sort.Strings(langs)
	var deps *Deps
	if len(langs) > 0 {
		deps = ReadDeps(req.Dir, langs, req.Dev)
	} else {
		deps = &Deps{}
	}

	sel := &Selection{}
	sum := &Summary{DepsUnread: deps.Unread}
	for _, p := range all {
		ref := p.Pack.Ref()
		uses := usesOf(p, deps)
		how := ""
		switch {
		case include[ref]:
			how = "explicit"
		case req.Auto && len(uses) > 0 && exclude[ref]:
			sum.Excluded = append(sum.Excluded, ref)
		case req.Auto && len(uses) > 0:
			how = "auto"
		}
		if how == "" {
			continue
		}
		l := Loaded{Pack: ref, How: how, Dependencies: uses, VerifiedVersions: []string{}}
		for _, v := range p.VerifiedVersions {
			l.VerifiedVersions = append(l.VerifiedVersions, v.Package+" "+v.Versions)
		}
		for _, u := range uses {
			if u.Range == OutsideRange {
				l.OutsideVerifiedVersions = true
			}
		}
		sum.Loaded = append(sum.Loaded, l)
		sel.Sets = append(sel.Sets, p.RuleSet)
	}
	// A lock file that is not there changes what a run says only when a pack of the language was loaded (its version is then not known).
	// With no pack loaded from that language the note says nothing about the result: many projects do not commit pubspec.lock or Cargo.lock.
	loadedLang := map[string]bool{}
	for _, l := range sum.Loaded {
		lang, _, _ := strings.Cut(l.Pack, "/")
		loadedLang[lang] = true
	}
	var unread []Unread
	for _, u := range sum.DepsUnread {
		if u.Reason == reasonNoLock && !loadedLang[u.Lang] {
			continue
		}
		unread = append(unread, u)
	}
	sum.DepsUnread = unread
	if len(sum.Loaded) > 0 || len(sum.Excluded) > 0 || len(sum.DepsUnread) > 0 {
		sel.Summary = sum
	}
	return sel, nil
}

// resolve turns the names of the flags (`builtin:gin`, `builtin:go/gin`) into the refs of the packs. A name without a language names
// the packs of every language that have it.
func resolve(all []*Pack, names []string, flag string) (map[string]bool, error) {
	out := map[string]bool{}
	for _, n := range names {
		want := strings.TrimPrefix(n, Prefix)
		found := false
		for _, p := range all {
			if want == p.Pack.Ref() || want == p.Pack.Name {
				out[p.Pack.Ref()] = true
				found = true
			}
		}
		if !found {
			var refs []string
			for _, p := range all {
				refs = append(refs, Prefix+p.Pack.Ref())
			}
			have := "there is no pack"
			if len(refs) > 0 {
				have = "the packs are " + strings.Join(refs, ", ")
			}
			return nil, fmt.Errorf("%s %s: no such pack (%s)", flag, n, have)
		}
	}
	return out, nil
}

// usesOf lists the libraries of the pack that the project depends on, sorted by name and version.
func usesOf(p *Pack, deps *Deps) []Use {
	match := model.DependencyMatcher(p.Pack.Lang)
	have := deps.ByLang[p.Pack.Lang]
	var names []string
	for name := range have {
		for _, want := range p.Pack.Dependencies {
			if match(want, name) {
				names = append(names, name)
				break
			}
		}
	}
	sort.Strings(names)
	var out []Use
	for _, name := range names {
		vers := append([]string(nil), have[name]...)
		sort.Strings(vers)
		for _, v := range vers {
			out = append(out, Use{Name: name, Version: v, Range: rangeOf(p, match, name, v)})
		}
	}
	return out
}

func rangeOf(p *Pack, match func(pattern, name string) bool, name, version string) string {
	if version == "" {
		return UnknownVersion
	}
	for _, rec := range p.VerifiedVersions {
		if match(rec.Package, name) && rec.Holds(version) {
			return InRange
		}
	}
	return OutsideRange
}
