package main

import (
	"strings"
	"testing"
)

func TestRustStdLangNamesTheCrateOfTheKind(t *testing.T) {
	l := rustStdLang("/ws")
	rules, err := l.Rules("", "strings")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rules, "function: strings::rt::source_string") {
		t.Fatalf("the rules do not name the crate of the kind:\n%s", rules)
	}
	args := strings.Join(l.Args("/bench", "format"), " ")
	if !strings.Contains(args, "-C /ws/stdlib/rust/format") || !strings.Contains(args, "-lang rust") {
		t.Fatalf("args = %q", args)
	}
}
