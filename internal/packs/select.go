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
	// Include are the packs named by `-rules builtin:NAME`, loaded whether or not the program uses the library.
	Include []string
	// Exclude are the packs named by `-rules-exclude builtin:NAME`: not loaded, even when the program uses the library.
	Exclude []string
	// Libraries are the libraries the program that was read uses (Libraries). nil: there is no program (the packs that Auto
	// would load are none).
	Libraries *Deps
	// Manifest is what the project names (ReadManifest). nil: the packs that were not loaded are not listed.
	Manifest *Manifest
	// Reading is how the program was read.
	Reading Reading
	// Decided are the decisions on the replacement packs that were made before the code was read (Decide). One that is not there
	// is made from Libraries.
	Decided Decisions
}

// Reading is how the uses were counted: what of the dependencies the program has depends on it (Summary.Reading).
type Reading struct {
	// NoDeps is -no-deps: no body of a dependency was read.
	NoDeps bool `json:"no_deps,omitempty"`
	// DepDepth is -dep-depth N (Go): the bodies N imports or more away were not read. 0: every body.
	DepDepth int `json:"dep_depth,omitempty"`
	// BodyReplacedDeclarations is the number of packages declared as replaced by their models (-body-replaced, a rule file, -dep-depth).
	BodyReplacedDeclarations int `json:"body_replaced_declarations,omitempty"`
	// DependenciesNotRead is the number of dependencies that were reached and left out by -own-packages-only.
	DependenciesNotRead int `json:"dependencies_not_read,omitempty"`
}

// Limited says that a body of a dependency may be missing from the program.
func (r Reading) Limited() bool {
	return r.NoDeps || r.DepDepth > 0 || r.BodyReplacedDeclarations > 0 || r.DependenciesNotRead > 0
}

// Reasons that a pack was not loaded (NotLoaded.Reason).
const (
	// NoUseInProgram: the project names the library and nothing of the program that was read uses it.
	NoUseInProgram = "no_use_in_program"
	// BeyondReadDepth: the library may be used by a body that was not read.
	BeyondReadDepth = "beyond_read_depth"
	// Excluded: -rules-exclude.
	Excluded = "excluded"
	// VersionOutsideVerified, VersionUnknown: a replacement pack that would leave out the code of a version that is not checked.
	VersionOutsideVerified = "version_outside_verified"
	VersionUnknown         = "version_unknown"
)

// NotLoaded is a pack that was not loaded although the project names its library: the manifest alone would have loaded it.
type NotLoaded struct {
	// Pack is `lang/name`, Library the one of its dependencies the project names.
	Pack    string `json:"pack"`
	Library string `json:"library"`
	// Version is the version of Library that is not checked (version_outside_verified).
	Version string `json:"version,omitempty"`
	Reason  string `json:"reason"`
	// Candidate is true for a beyond_read_depth that only a manifest or a lock file names (Dart, Rust): nothing says that the body
	// that was not read reaches it. Go's comes from the import graph of the build.
	Candidate bool `json:"candidate,omitempty"`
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
	// DepsUnread are the manifests and lock files that were there and could not be read, or that cannot say the versions (`file`), and
	// the modules of a loaded pack that go.work replaces (`module`: the version of the build may not be the code that is read). The
	// packs of that language may be missing, or loaded without knowing whether the version is one that was checked.
	DepsUnread []Unread `json:"deps_unread,omitempty"`
	// NotLoaded are the packs that were not loaded although the project names their library (the manifest selection of before would
	// have loaded them), and why. Not every pack: a pack of a library the project does not name is not listed.
	NotLoaded []NotLoaded `json:"not_loaded,omitempty"`
	// Reading is how the uses were counted. Present with NotLoaded, or with a loaded pack.
	Reading *Reading `json:"reading,omitempty"`
}

// Loaded is a pack that the run loaded.
type Loaded struct {
	// Pack is `lang/name`.
	Pack string `json:"pack"`
	// How is "auto" (a library the program uses) or "explicit" (-rules builtin:...).
	How string `json:"how"`
	// Dependencies are the libraries of the pack that the program uses, with the version in use. Empty for an explicit pack when
	// the program uses none of them.
	Dependencies []Use `json:"dependencies,omitempty"`
	// VerifiedVersions are the ranges the rows were checked against, `library range`.
	VerifiedVersions []string `json:"verified_versions"`
	// UsedIn is "project" when the project's own code uses a library of the pack, "dependency" when only a dependency's code does.
	// Empty for an explicit pack that nothing uses.
	UsedIn string `json:"used_in,omitempty"`
	// ExampleCaller is the unit of one function that uses the library (the project's first, else a dependency's).
	ExampleCaller string `json:"example_caller,omitempty"`
	// OutsideVerifiedVersions is true when a version in use is outside every range: the pack is loaded all the same (a replacement
	// pack is not: not_loaded).
	OutsideVerifiedVersions bool `json:"outside_verified_versions,omitempty"`
	// BodiesReplaced is the number of functions whose body the declarations of the pack left out.
	BodiesReplaced int `json:"bodies_replaced,omitempty"`
	// Origin is what the declarations of the pack name as their source (summary.body_replaced_packages[].declared_in).
	Origin string `json:"-"`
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
	deps := req.Libraries
	if deps == nil {
		deps = &Deps{}
	}

	sel := &Selection{}
	sum := &Summary{DepsUnread: mergeUnread(deps.Unread, req.Manifest)}
	for _, p := range all {
		ref := p.Pack.Ref()
		uses := usesOf(p, deps)
		var refused *Use
		if p.Replaces() && !exclude[ref] && (req.Auto || include[ref]) {
			d, ok := req.Decided[ref]
			if !ok {
				d = decide(p, deps)
			}
			if u, no := d.Refused(); no {
				refused = &u
			} else if len(uses) == 0 {
				uses = d.Libraries
			}
		}
		how := ""
		switch {
		case refused != nil:
			reason := VersionOutsideVerified
			if refused.Range == UnknownVersion {
				reason = VersionUnknown
			}
			sum.NotLoaded = append(sum.NotLoaded, NotLoaded{Pack: ref, Library: refused.Name, Version: refused.Version, Reason: reason})
			continue
		case include[ref]:
			how = "explicit"
		case req.Auto && len(uses) > 0 && exclude[ref]:
			sum.Excluded = append(sum.Excluded, ref)
		case req.Auto && len(uses) > 0:
			how = "auto"
		}
		if how == "" {
			if req.Auto && req.Manifest != nil {
				if n := notLoadedOf(p, req, exclude[ref], uses); n != nil {
					sum.NotLoaded = append(sum.NotLoaded, *n)
				}
			}
			continue
		}
		l := Loaded{Pack: ref, How: how, Dependencies: uses, VerifiedVersions: []string{}, Origin: p.Origin}
		l.UsedIn, l.ExampleCaller = usedIn(p, deps, uses)
		for _, v := range p.VerifiedVersions {
			l.VerifiedVersions = append(l.VerifiedVersions, v.Package+" "+v.Versions)
		}
		for _, u := range uses {
			if u.Range == OutsideRange {
				l.OutsideVerifiedVersions = true
			}
		}
		sum.Loaded = append(sum.Loaded, l)
		sum.DepsUnread = mergeUnread(sum.DepsUnread, &Manifest{Unread: replacedOf(p, req.Manifest)})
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
	if len(sum.Loaded) > 0 || len(sum.Excluded) > 0 || len(sum.DepsUnread) > 0 || len(sum.NotLoaded) > 0 {
		if len(sum.Loaded) > 0 || len(sum.NotLoaded) > 0 {
			r := req.Reading
			sum.Reading = &r
		}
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

// usesOf lists the libraries of the pack that the program uses, sorted by name and version.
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

// usedIn says where the program uses the libraries of the pack from, with one caller as an example.
func usedIn(p *Pack, deps *Deps, uses []Use) (in, caller string) {
	if len(uses) == 0 {
		return "", ""
	}
	var best Via
	found := false
	for _, u := range uses {
		v, ok := deps.Via[p.Pack.Lang][u.Name]
		if !ok {
			continue
		}
		switch {
		case !found, v.FromProject && !best.FromProject:
			best, found = v, true
		case v.FromProject == best.FromProject && v.Caller != "" && (best.Caller == "" || v.Caller < best.Caller):
			best = v
		}
	}
	if !found {
		return "", ""
	}
	if best.FromProject {
		return "project", best.Caller
	}
	return "dependency", best.Caller
}

// notLoadedOf says why a pack that the run did not load is one that the project names: nil when the project does not name its library.
func notLoadedOf(p *Pack, req Request, excluded bool, uses []Use) *NotLoaded {
	lang := p.Pack.Lang
	match := model.DependencyMatcher(lang)
	named := func(set map[string]bool) []string {
		var out []string
		for name := range set {
			for _, want := range p.Pack.Dependencies {
				if match(want, name) {
					out = append(out, name)
					break
				}
			}
		}
		sort.Strings(out)
		return out
	}
	direct, wide := named(req.Manifest.Direct[lang]), named(req.Manifest.Wide[lang])
	n := &NotLoaded{Pack: p.Pack.Ref()}
	switch {
	case excluded && len(uses) > 0:
		n.Library, n.Reason = uses[0].Name, Excluded
	case excluded && len(direct)+len(wide) > 0:
		n.Library, n.Reason = append(direct, wide...)[0], Excluded
	case req.Reading.Limited() && len(wide) > 0:
		n.Library, n.Reason, n.Candidate = wide[0], BeyondReadDepth, lang != model.LangGo
	case len(direct) > 0:
		n.Library, n.Reason = direct[0], NoUseInProgram
	default:
		return nil
	}
	return n
}

// replacedOf notes the modules of the pack that go.work replaces: the version that the build names is then not the code that runs.
func replacedOf(p *Pack, m *Manifest) []Unread {
	if m == nil || p.Pack.Lang != model.LangGo {
		return nil
	}
	var out []Unread
	for _, mod := range m.Replaced {
		for _, want := range p.Pack.Dependencies {
			if model.MatchMajor(want, mod) {
				out = append(out, Unread{Lang: model.LangGo, Module: printable(mod), Reason: reasonReplaced})
				break
			}
		}
	}
	return out
}
