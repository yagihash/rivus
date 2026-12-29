package builtin

import (
	"bytes"
	"slices"
	"strings"

	"github.com/yagihash/rivus/internal/modelfile"
)

// Scope is the languages whose shipped model files a reading takes. The rule file is of every scope. The zero value is
// every language.
type Scope uint8

// All is the scope of every language.
const All Scope = 0

var scopeBits = map[string]Scope{"go": 1, "dart": 2, "rust": 4}

// whole is s, as All where it holds every language: one value for one set of files.
func (s Scope) whole() Scope {
	for _, b := range scopeBits {
		if s&b == 0 {
			return s
		}
	}
	return All
}

// Only is the scope of these languages. It is All where one of them is not a language that rivus has.
func Only(langs ...string) Scope {
	var s Scope
	for _, l := range langs {
		b, ok := scopeBits[l]
		if !ok {
			return All
		}
		s |= b
	}
	return s.whole()
}

// Has reports whether the model files of the language are in the scope.
func (s Scope) Has(language string) bool { return s == All || s&scopeBits[language] != 0 }

// LanguageOf is the language of a shipped model file, which its name starts with.
func LanguageOf(file string) string {
	lang, _, _ := strings.Cut(file, "-")
	return lang
}

// Cover is s widened by the languages that the files of a user are about: the language of each model file, and the
// language of each shipped model file that holds a function which a rule of the user's names. A rule has no language, so
// the second is found by the text of the shipped files, which may take more than is needed and never less.
func (s Scope) Cover(user []modelfile.File) Scope {
	if s == All {
		return All
	}
	var named []string
	for _, f := range user {
		p := modelfile.Parse(f)
		if l := p.Language(); l != "" {
			b, ok := scopeBits[l]
			if !ok {
				return All
			}
			s |= b
		}
		named = append(named, p.RuleFunctions()...)
	}
	if s = s.whole(); s == All {
		return All // Has says yes to everything from here on
	}
	e, err := embedded()
	if err != nil {
		return All // the layering says what is wrong
	}
	for _, f := range slices.Concat(e.models, e.packs) {
		if !s.Has(f.lang) && slices.ContainsFunc(named, func(n string) bool { return bytes.Contains(f.data, []byte(n)) }) {
			s |= scopeBits[f.lang]
		}
	}
	return s.whole()
}
