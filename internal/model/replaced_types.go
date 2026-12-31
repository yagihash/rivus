package model

import (
	"errors"
	"fmt"
	"sort"
	"strings"
)

// BodyReplacedType is the declaration of a type: the model stands for the code of its methods (BodyReplaced for one
// type). It takes the methods that the type declares, with a pointer receiver or without, and the closures made in them.
// A method that a type has by embedding or inheriting another is the method of the type that declares it.
type BodyReplacedType struct {
	// Type is `pkg.T` of Go (the import path and the name, without type arguments), `package:p/f.dart#C` of Dart, or
	// `crate::T` of Rust.
	Type string `json:"type"`
	// OwnCode makes the declaration take the code of the project too; without it, only the code of the dependencies.
	OwnCode bool `json:"own_code,omitempty"`
	// Reason says why the model can stand for the code (it is shown in the summary of the report).
	Reason string `json:"reason"`
}

// Package is the package (the Rust crate) that declares the type, in the spelling of Type: the import path of Go,
// `package:name` of Dart, the crate of Rust. Type is one that CheckType accepts.
func (t BodyReplacedType) Package() string {
	if file, _, ok := strings.Cut(t.Type, "#"); ok {
		pkg, _, _ := strings.Cut(file, "/")
		return pkg
	}
	if crate, _, ok := strings.Cut(t.Type, "::"); ok {
		return crate
	}
	return t.Type[:max(strings.LastIndexByte(t.Type, '.'), 0)]
}

// TypeDeclaration is a declaration of a type and where it was made.
type TypeDeclaration struct {
	BodyReplacedType
	// Source is the rule set (the file) that declares it.
	Source string
	// User says that the user wrote it (not a built-in rule or a pack).
	User bool
	// From and Pack are as in Declaration.
	From SetFrom
	Pack string
	// name is the type as the program names it (Canonicalize renames it, the report keeps Type as written).
	name string
}

// Matches reports whether the function of the name (a symbol, or the ID of a closure) is one of the type.
func (t TypeDeclaration) Matches(name string) bool {
	typ := t.name
	switch {
	case strings.Contains(typ, "#"): // Dart: package:p/f.dart#C.m
		return strings.HasPrefix(name, typ+".")
	case strings.Contains(typ, "::"): // Rust: crate::T::m, <crate::T as crate::Trait>::m
		if strings.HasPrefix(name, "<") {
			return rustSelfType(name) == typ
		}
		return strings.HasPrefix(stripRustGenerics(name), typ+"::")
	}
	// Go: (pkg.T).m, (*pkg.T[int]).m
	n := stripBrackets(name)
	return strings.HasPrefix(n, "("+typ+").") || strings.HasPrefix(n, "(*"+typ+").")
}

// TypeCovers reports whether the function of the name is one of the type, as a declaration of the type decides it
// (TypeDeclaration.Matches).
func TypeCovers(typ, name string) bool { return TypeDeclaration{name: typeName(typ)}.Matches(name) }

// stripBrackets removes the type arguments of Go, however nested.
func stripBrackets(s string) string {
	if !strings.Contains(s, "[") {
		return s
	}
	var b strings.Builder
	depth := 0
	for i := range len(s) {
		switch c := s[i]; {
		case c == '[':
			depth++
		case c == ']' && depth > 0:
			depth--
		case depth == 0:
			b.WriteByte(c)
		}
	}
	return b.String()
}

// stripRustGenerics removes `<...>` and `::<...>` (the arrow of a function type does not close one).
func stripRustGenerics(s string) string {
	if !strings.Contains(s, "<") {
		return s
	}
	var b []byte
	depth := 0
	for i := range len(s) {
		switch c := s[i]; {
		case c == '<':
			if depth == 0 && strings.HasSuffix(string(b), "::") {
				b = b[:len(b)-2]
			}
			depth++
		case c == '>' && depth > 0 && s[i-1] != '-':
			depth--
		case depth == 0:
			b = append(b, c)
		}
	}
	return string(b)
}

// rustSelfType is the type that `<T as Trait>::m` is an impl for: T without references and type arguments.
func rustSelfType(name string) string {
	s := name[1:]
	depth, end := 0, -1
	for i := 0; i < len(s) && end < 0; i++ {
		switch {
		case s[i] == '<':
			depth++
		case s[i] == '>' && i > 0 && s[i-1] != '-':
			if depth == 0 {
				end = i // <T>::m
			}
			depth--
		case depth == 0 && strings.HasPrefix(s[i:], " as "):
			end = i
		}
	}
	if end < 0 {
		return ""
	}
	t := s[:end]
	for {
		switch {
		case strings.HasPrefix(t, "&"):
			t = t[1:]
		case strings.HasPrefix(t, "'"): // a lifetime: 'a
			_, rest, ok := strings.Cut(t, " ")
			if !ok {
				return ""
			}
			t = rest
		case strings.HasPrefix(t, "mut "), strings.HasPrefix(t, "dyn "):
			t = t[4:]
		default:
			return stripRustGenerics(t)
		}
	}
}

// CheckType says what is wrong with the name of a type in a declaration (a type in bodies.replaced_by_rows of a model file).
func CheckType(typ string) error {
	switch {
	case typ == "":
		return fmt.Errorf("a type is required (pkg.T of Go, package:name/file.dart#C of Dart, crate::T of Rust)")
	case strings.ContainsAny(typ, " \t\r\n*()<>[]") || strings.Contains(typ, "..."):
		return fmt.Errorf("%q is not the name of a type: no spaces, pattern, pointer mark or type arguments", typ)
	}
	last := typ
	switch {
	case strings.Contains(typ, "#"):
		last = typ[strings.Index(typ, "#")+1:]
	case strings.Contains(typ, "::"):
		last = typ[strings.LastIndex(typ, "::")+2:]
	default:
		// the name of the type follows the last dot of the import path's last element
		tail := typ[strings.LastIndex(typ, "/")+1:]
		if !strings.Contains(tail, ".") {
			return fmt.Errorf("%q is not the name of a type: write pkg.T (Go), package:name/file.dart#C (Dart) or crate::T (Rust)", typ)
		}
		last = tail[strings.LastIndex(tail, ".")+1:]
	}
	if last == "" || strings.ContainsAny(last, ".#:/") {
		return fmt.Errorf("%q is not the name of a type: write pkg.T (Go), package:name/file.dart#C (Dart) or crate::T (Rust)", typ)
	}
	return nil
}

// typeName is the name of a type as the program spells it: rustc writes `_` where Cargo writes `-` in a crate name.
func typeName(typ string) string {
	if crate, rest, ok := strings.Cut(typ, "::"); ok && !strings.Contains(typ, "#") {
		return strings.ReplaceAll(crate, "-", "_") + "::" + rest
	}
	return typ
}

// validateBodyReplacedTypes checks the declarations of types against each other, as validateBodyReplaced does.
func (rs *RuleSet) validateBodyReplacedTypes() error {
	seen := map[string]bool{}
	for _, t := range rs.BodyReplacedTypes {
		refuse := func(text string) error { return &ItemError{ItemType, t.Type, errors.New(text)} }
		if strings.TrimSpace(t.Reason) == "" {
			return refuse("reason is required (what was checked for the type)")
		}
		if seen[typeName(t.Type)] {
			return refuse("is declared twice")
		}
		seen[typeName(t.Type)] = true
		if t.OwnCode && !rs.userWritten() {
			return refuse("own_code is for the rule files of the user only, not for the built-in rules and the packs")
		}
	}
	return nil
}

// userWritten reports whether the set is one the user gave: not shipped with rivus.
func (rs *RuleSet) userWritten() bool { return !rs.builtin && rs.Pack == nil }

func mergeTypeDeclarations(names FileNames, sets []*RuleSet) []TypeDeclaration {
	var out []TypeDeclaration
	for _, rs := range sets {
		for _, t := range rs.BodyReplacedTypes {
			out = append(out, TypeDeclaration{BodyReplacedType: t, Source: rs.Origin, User: rs.userWritten(), From: rs.From, Pack: rs.packRef(), name: typeName(t.Type)})
		}
	}
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].Type != out[j].Type {
			return out[i].Type < out[j].Type
		}
		return names.Of(out[i].Source) < names.Of(out[j].Source)
	})
	return out
}

// ReplacedBy says which declaration's kind of code the function (its ID and symbol) is in, for a function that has no
// body in the program: "package p", "type T", or "" when no declaration names it.
func (r *Rules) ReplacedBy(id, symbol string) string {
	if r == nil {
		return ""
	}
	if u := UnitOf(id); r.ReplacedBody(u) {
		return "package " + u
	}
	name := symbol
	if name == "" {
		name = ClosureName(id)
	}
	for _, t := range r.DeclaredTypes {
		if t.Matches(name) {
			return "type " + t.name
		}
	}
	return ""
}

// HasReadsBodyRow reports whether a row of the name says ReadsBody: the body is read whatever is declared.
func (r *Rules) HasReadsBodyRow(name string) bool {
	if r == nil {
		return false
	}
	for _, p := range r.Propagators[name] {
		if p.ReadsBody {
			return true
		}
	}
	return false
}

// SkipsPackage reports whether the extractor may leave the body of a dependency's package out: it is declared and no
// function of it has a ReadsBody row (that function has to be read, so the package is filtered after the read).
func (r *Rules) SkipsPackage(unit string) bool {
	if r.ReadsUnmodeled() && !r.userDeclares(unit) {
		return false // the functions that no row stands for are read: which those are is told after the read
	}
	return r.ReplacedBody(unit) && !r.keptUnits[strings.ReplaceAll(unit, "-", "_")]
}

// SkipsDeclared is SkipsPackage for a declaration as it is handed to an extractor: false when a package it covers has a
// function with a ReadsBody row.
func (r *Rules) SkipsDeclared(b BodyReplaced) bool {
	for unit := range r.keptUnits {
		if b.Covers(unit) {
			return false
		}
	}
	return true
}

func keptUnits(props map[string][]Propagator) map[string]bool {
	out := map[string]bool{}
	for name, ps := range props {
		for _, p := range ps {
			if p.ReadsBody {
				out[strings.ReplaceAll(UnitOf(name), "-", "_")] = true
			}
		}
	}
	return out
}
