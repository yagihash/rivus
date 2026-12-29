package modelfile

import (
	"path"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/yagihash/rivus/internal/model"
)

// valueKind is what a value of a key names. Every string of a file is read as one kind (reader.str), and whether such a
// value can ever meet anything is answered by unmatchable alone, so that a key cannot be added without saying it.
type valueKind int

const (
	// kindFree is kept or shown, or names something of the file's own: nothing of the program is compared with it.
	kindFree valueKind = iota + 1
	// kindWord, kindLabel, kindPosition, kindSignature and kindPackage have a reader of their own that refuses what
	// cannot take effect: oneOf, the check of the files together, parsePosition, signature and the reading of
	// `library` and `bodies.packages`.
	kindWord
	kindLabel
	kindPosition
	kindSignature
	kindPackage
	// kindConditionText is `via`, `set`, `key` and `seal` of a condition: it is not judged here.
	kindConditionText
	kindConditionValue // an item of `values` of a condition: a constant, or `*suffix`
	kindConditionType  // an item of `types` of a condition
	// kindTarget is what `extend` and `cancel` name: a row that another file has, which is judged where it is written.
	kindTarget
	// kindPattern is a pattern of symbols, with `*`: what it matches cannot be told from a part of it.
	kindPattern
	kindSymbol       // a function or a global, as the output names it
	kindCalledSymbol // marker_call: the symbol of a call, compared as it is written
	kindType
	kindField
	kindMethodName
	kindMethodGlob // of method names (path.Match)
	kindSourceAs   // `as` of an item of value_from
	kindFieldPath  // names of fields from a value, separated by dots (empty_when_received)
)

// unmatchable says why a value of the kind can never meet anything in a program of the language ("" where no language
// is said, as in a rule file), and what to write instead; why is "" where it can.
func unmatchable(kind valueKind, language, s string) (why, fix string) {
	switch kind {
	case kindConditionValue:
		// only a `*` in front is read as more than itself: it makes a suffix
		if s == "*" || strings.LastIndexByte(s, '*') > 0 {
			return "%q cannot be %q: a `*` is read only as the first character, before a suffix", "write the whole value, or one `*` and the end of the value"
		}
	case kindConditionType:
		// a `*` in front or inside is part of a type (`*a.T`, `[]*a.T`, `*const u8`), and no type ends in one
		if strings.HasSuffix(s, "*") {
			return "%q cannot be %q: it is compared as it is written, and no type ends in `*`", "write each type in full"
		}
	case kindSymbol, kindType, kindField:
		if !bracketsPair(s) {
			return "%q %q has a square bracket with no pair", "close every `[`"
		}
	case kindCalledSymbol:
		// a symbol of Go has spaces only in type parameters (`(*a.T[K, V]).M`), and one with `/v*` is equal to none
		if !bracketsPair(s) || language == "go" && strings.ContainsAny(model.StripTypeArgs(s), " \t") || model.HasMajorWildcard(s) {
			return "%q %q is not the symbol of a function", "write the symbol of one function, with its major"
		}
	case kindMethodName:
		if identLen(s) != len(s) {
			return "%q %q is not a name", "write the name of the method"
		}
	case kindMethodGlob:
		const write = "write a glob of method names, such as `mustEmbedUnimplemented*`"
		if _, err := path.Match(s, ""); err != nil {
			return "%q %q is not a glob: " + err.Error(), write
		}
		// a method of Go is named by an identifier; the other languages have methods such as `[]=`
		if language == "go" && !matchesIdentifier(s) {
			return "%q %q is not a method name", write
		}
	case kindFieldPath:
		for name := range strings.SplitSeq(s, ".") {
			if name == "" || identLen(name) != len(name) {
				return "%q %q is not the names of fields separated by dots", "write the names, such as `URL.Host`"
			}
		}
	case kindSourceAs:
		if s == "subtype_parameter" && !hasSubtypes(language) {
			return "%q cannot be %q: it meets no function of Rust", "write each function in a row of its own, with `function:`"
		}
	}
	return "", ""
}

// hasSubtypes reports whether `as: subtype_parameter` can meet something in a program of the language: it takes the
// methods of the type and of its subtypes (ir.SubtypeMethods), and the frontend of Rust says of no function that it is
// a method. The frontend of Go says no supertypes, so there it meets the methods of the type itself alone.
func hasSubtypes(language string) bool { return language != "rust" }

// bracketsPair reports whether every `[` of s has its `]`: no symbol or type of any language has one alone.
func bracketsPair(s string) bool {
	open := 0
	for _, c := range s {
		switch c {
		case '[':
			open++
		case ']':
			if open--; open < 0 {
				return false
			}
		}
	}
	return open == 0
}

// matchesIdentifier reports whether a glob, which path.Match reads, matches some identifier of Go.
func matchesIdentifier(glob string) bool {
	first := true // nothing before has taken the first character of the name
	for i := 0; i < len(glob); {
		switch glob[i] {
		case '*': // it can take any beginning of a name
			first = false
			i++
			continue
		case '?':
			i++
		case '[':
			start := i
			for i++; glob[i] != ']'; i++ {
				if glob[i] == '\\' {
					i++
				}
			}
			i++
			if !classMatchesIdentifier(glob[start:i], first) {
				return false
			}
		default:
			if glob[i] == '\\' {
				i++
			}
			c, n := utf8.DecodeRuneInString(glob[i:])
			if !model.IdentifierRune(c, first) {
				return false
			}
			i += n
		}
		first = false
	}
	return true
}

// classMatchesIdentifier asks path.Match what a class of a glob takes, so that no class is read here a second way.
func classMatchesIdentifier(class string, first bool) bool {
	for r := range unicode.MaxRune + 1 {
		if model.IdentifierRune(r, first) {
			if ok, _ := path.Match(class, string(r)); ok {
				return true
			}
		}
	}
	return false
}
