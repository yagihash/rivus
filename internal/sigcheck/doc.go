// Package sigcheck holds the function type that a model row writes against the function of the same name in the
// program that is analysed: a row was checked against one version of a library, and the program may use another.
//
// A Go signature is a function type without the receiver, written with the whole import path of each named type
// (`func(string) (*net/http.Response, error)`, what types.TypeString prints). It is matched against go/types, so the
// names of parameters, of results and of the function's own type parameters do not count, and two spellings of one
// type (`any` and `interface{}`, `byte` and `uint8`, a type and the alias the program writes for it) are the same.
//
// A symbol that writes type arguments, `(*path.Box[string]).Get`, is held against the declaration with them put in place.
//
// The Dart extractor does the same for Dart (extractor/dart/lib/signature.dart). Rust rows are matched by name.
package sigcheck
