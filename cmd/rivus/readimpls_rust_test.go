package main

import (
	"slices"
	"testing"

	"github.com/yagihash/rivus/internal/modelfile"
)

// A check on a method of a trait drops what the body of an implementation returns, unless a bundled model file of the
// method says read_impls: then the code of the project's own implementation is read, whatever row of it is in use. Each
// table entry runs with a project that implements the trait and with one that does not: `returned` is the value that the
// implementation reads from outside, `moved` the one that the row passes on.
func TestRustReadImplsOfAModelFile(t *testing.T) {
	t.Parallel()
	const common = `pub trait Clean { fn clean(&self, s: &str) -> String; }
pub fn input() -> String { String::new() }
pub fn out(_s: &str) {}
pub fn returned(t: &impl Clean) { out(&t.clean("x")); }
pub fn moved(t: &impl Clean) { out(&t.clean(&input())); }
pub fn returned_dyn(t: &dyn Clean) { out(&t.clean("x")); }
pub fn moved_dyn(t: &dyn Clean) { out(&t.clean(&input())); }
`
	const impl = `pub struct Mine;
impl Clean for Mine { fn clean(&self, _s: &str) -> String { input() } }
`
	const (
		head   = "model: a/b\nlanguage: rust\n"
		marked = head + "read_impls: true\n"
		source = "entries:\n- function: zz::input\n  value_from: [{label: http.request, at: result0}]\n"
		moves  = "- function: zz::Clean::clean\n  moves: [{from: arg1, to: result0}]\n"
		check  = "  adds_check: [{label: checked.for_every_rule, at: result0}]\n"
		user   = head + "entries:\n"
		extend = user + "- extend: zz::Clean::clean\n  add:\n    adds_check: [{label: checked.for_every_rule, at: result0}]\n"
	)
	const sinks = `rules:
  - rule: injection
    pairs:
      - pair: input
        value_from: [{label: "http.*"}, {label: "rpc.*"}, {label: "cli.*"}, {label: "vcs.*"}, {label: archive.entry_name}, {label: validation.target}]
        used_as: [{function: "zz::out", at: arg0}]
`
	all := []string{"moved", "moved_dyn", "returned", "returned_dyn"}
	passed := []string{"moved", "moved_dyn"}
	cases := []struct {
		name          string
		bundled, user string
		with, without []string // the functions with a finding where the trait is implemented, and where it is not
	}{
		{"bundled row only", marked + source + moves, "", all, passed},
		{"the user's row wins", marked + source + moves, user + moves + check, all, nil},
		{"the user extends with a check", marked + source + moves, extend, all, nil},
		{"the user cancels and writes a row", marked + source + moves, user + "- cancel: zz::Clean::clean\n" + moves + check, all, nil},
		{"not marked, the user adds a check", head + source + moves, extend, nil, nil},
	}
	for impls, src := range map[bool]string{true: common + impl, false: common} {
		dir := t.TempDir()
		writeTree(t, dir, map[string]string{
			"Cargo.toml": "[package]\nname = \"zz\"\nversion = \"0.1.0\"\nedition = \"2021\"\n",
			"src/lib.rs": src,
		})
		stream := zooRustStream(t, dir)
		for _, tc := range cases {
			files := []modelfile.File{{Name: "b.yaml", Data: []byte(tc.bundled), Bundled: true}}
			if tc.user != "" {
				files = append(files, modelfile.File{Name: "u.yaml", Data: []byte(tc.user)})
			}
			want := tc.without
			if impls {
				want = tc.with
			}
			if got := modelFindings(t, stream, src, "fn ", files, sinks); !slices.Equal(got, want) {
				t.Errorf("%s, implemented %v: findings in %q, want %q", tc.name, impls, got, want)
			}
		}
	}
}
