package ir

import "testing"

func TestCanonPathFollowsTheLongestAliasPrefix(t *testing.T) {
	m := NewTypeCanon(map[string]string{"web::Query": "web::query::Query", "web::dev::Req": "web::service::Req"})
	for in, want := range map[string]string{
		"web::Query":             "web::query::Query",
		"web::Query::get":        "web::query::Query::get",
		"web::dev::Req::extract": "web::service::Req::extract",
		"web::Other::get":        "web::Other::get",
		"std::fs::File::open":    "std::fs::File::open",
	} {
		if got := m.CanonPath(in); got != want {
			t.Errorf("CanonPath(%q) = %q, want %q", in, got, want)
		}
	}
	if got := m.Canon("&mut web::Query"); got != "&mut web::query::Query" {
		t.Errorf("Canon through a reference = %q", got)
	}
	if got := (TypeCanon{}).CanonPath("a::b"); got != "a::b" {
		t.Errorf("no aliases: %q", got)
	}
}

// A Dart name is `<library>#<Type>.<member>`: the path is cut before the `.` that follows the `#`, not at the `.` of `lib1.dart`. A Go
// name has no `#`, so its `.` is not a cut: a method named like an alias is not renamed by the alias of its type.
func TestCanonPathCutsDartNamesAtTheMemberOnly(t *testing.T) {
	m := NewTypeCanon(map[string]string{
		"package:lib1/lib1.dart#Req": "package:lib1/src/req.dart#Req",
		"package:lib1/lib1":          "wrong",
		"pkg.Alias":                  "pkg.Target",
	})
	for in, want := range map[string]string{
		"package:lib1/lib1.dart#Req":       "package:lib1/src/req.dart#Req",
		"package:lib1/lib1.dart#Req.url":   "package:lib1/src/req.dart#Req.url",
		"package:lib1/lib1.dart#Other.url": "package:lib1/lib1.dart#Other.url",
		"package:lib1/lib1.dart#run":       "package:lib1/lib1.dart#run",
		"pkg.Alias":                        "pkg.Target",
		"pkg.Alias.Method":                 "pkg.Alias.Method",
		"(*pkg.Alias).Method":              "(*pkg.Alias).Method",
	} {
		if got := m.CanonPath(in); got != want {
			t.Errorf("CanonPath(%q) = %q, want %q", in, got, want)
		}
	}
}
