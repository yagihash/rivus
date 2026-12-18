package ir

import "testing"

func TestCanonPathFollowsTheLongestAliasPrefix(t *testing.T) {
	m := TypeCanon{"web::Query": "web::query::Query", "web::dev::Req": "web::service::Req"}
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
