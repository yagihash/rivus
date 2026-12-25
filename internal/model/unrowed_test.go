package model

import (
	"slices"
	"testing"
)

// The Dart extractor is told the package of a type that rivus ships a declaration of, however the type is written.
func TestUnrowedDartPackagesOfTypes(t *testing.T) {
	r := &Rules{}
	for _, typ := range []string{"package:a/a.dart#C", "package:b#C", "example.com/m.T", "crate::T"} {
		r.DeclaredTypes = append(r.DeclaredTypes, TypeDeclaration{BodyReplacedType: BodyReplacedType{Type: typ}})
	}
	r.DeclaredTypes = append(r.DeclaredTypes, TypeDeclaration{BodyReplacedType: BodyReplacedType{Type: "package:mine/m.dart#C"}, User: true})
	if got := r.UnrowedDartPackages(); got != nil {
		t.Errorf("without ReadUnmodeled: %v", got)
	}
	r.ReadUnmodeled()
	if got, want := r.UnrowedDartPackages(), []string{"package:a", "package:b"}; !slices.Equal(got, want) {
		t.Errorf("packages %v, want %v", got, want)
	}
}
