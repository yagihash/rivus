package model

import (
	"fmt"
	"regexp"
	"strings"
)

// Pack marks a rule file as a pack: the model of one library (a web framework, a database driver) that is loaded when the project
// depends on the library, and not for every project. The file is an ordinary rule file in every other respect; the marker says
// which library it is for, so that rivus can tell when to load it and whether the version in use is one that its rows were
// checked against (the verified_versions of the same file).
type Pack struct {
	// Name is the name of the pack (`gin`), what -rules builtin:NAME and -rules-exclude builtin:NAME call it. Unique within a language.
	Name string `yaml:"name" json:"name"`
	// Lang is the language of the dependencies: go, dart or rust.
	Lang string `yaml:"lang" json:"lang"`
	// Dependencies are the libraries whose presence loads the pack, named as the language's manifest names them (the module path of
	// go.mod, a package of pubspec.lock, a crate of Cargo.lock). The record in verified_versions of the file says the range of
	// versions the rows were checked against; a library with no record is one whose range nobody wrote down, and the summary says
	// that the version in use is outside the verified ones. One of them is enough to load the pack.
	Dependencies []string `yaml:"dependencies" json:"dependencies"`
}

// Languages of the dependencies of a pack.
const (
	LangGo   = "go"
	LangDart = "dart"
	LangRust = "rust"
)

var packNameRe = regexp.MustCompile(`^[a-z0-9][a-z0-9_-]*$`)

// Ref is how a pack is named in a flag after `builtin:`: lang/name.
func (p *Pack) Ref() string { return p.Lang + "/" + p.Name }

// DependencyMatcher says whether the name that a pack writes is the one a manifest has, for the language.
func DependencyMatcher(lang string) func(pattern, name string) bool {
	switch lang {
	case LangDart:
		return SamePackage
	case LangRust:
		return SameCrate
	}
	return MatchMajor
}

func (rs *RuleSet) validatePack() error {
	p := rs.Pack
	if p == nil {
		return nil
	}
	if !packNameRe.MatchString(p.Name) {
		return fmt.Errorf("pack.name: %q is not a name (lower case letters, digits, - and _)", p.Name)
	}
	switch p.Lang {
	case LangGo, LangDart, LangRust:
	default:
		return fmt.Errorf("pack.lang: %q is not go, dart or rust", p.Lang)
	}
	if len(p.Dependencies) == 0 {
		return fmt.Errorf("pack.dependencies is required: the library whose presence loads the pack")
	}
	seen := map[string]bool{}
	for i, d := range p.Dependencies {
		what := fmt.Sprintf("pack.dependencies[%d]", i)
		// a Go module whose path has the major in it is written with /v* (MajorWildcard), as in verified_versions
		if err := CheckMajorWildcard(d, what); err != nil {
			return err
		}
		if strings.TrimSpace(d) == "" || strings.ContainsAny(strings.ReplaceAll(d, MajorWildcard, ""), " \t\r\n*") || strings.Contains(d, "...") {
			return fmt.Errorf("%s: %q is not the name of one library", what, d)
		}
		if seen[d] {
			return fmt.Errorf("%s: %s is written twice", what, d)
		}
		seen[d] = true
	}
	return nil
}
