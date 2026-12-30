package model

// Pack marks a rule file as a pack: the model of one library (a web framework, a database driver) that is loaded when the program
// uses the library, and not for every project. The file is an ordinary rule file in every other respect; the marker says
// which library it is for, so that rivus can tell when to load it and whether the version in use is one that its rows were
// checked against (`checked` of the same file).
type Pack struct {
	// Name is the name of the pack (`gin`), what -rules builtin:NAME and -rules-exclude builtin:NAME call it. Unique within a language.
	Name string `json:"name"`
	// Lang is the language of the dependencies: go, dart or rust.
	Lang string `json:"lang"`
	// Dependencies are the libraries whose use loads the pack, named as the language's manifest names them (the module path of
	// go.mod, a package of pubspec.lock, a crate of Cargo.lock). The record in `checked` of the file says the range of
	// versions the rows were checked against; a library with no record is one whose range nobody wrote down, and the summary says
	// that the version in use is outside the verified ones. One of them is enough to load the pack.
	Dependencies []string `json:"dependencies"`
}

// Languages of the dependencies of a pack.
const (
	LangGo   = "go"
	LangDart = "dart"
	LangRust = "rust"
)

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
