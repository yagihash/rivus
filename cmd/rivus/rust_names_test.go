package main

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/yagihash/rivus/internal/report"
)

// The names of a Rust item are the same whatever way the code sees it: an `extern crate` (with `#[macro_use]`, with `as`), a dependency that
// Cargo renames, and a `pub use` that gives the item a second path. The rule names the type by the path that the crate shows, and the
// flow from it to the sink is found in every form, as in the form that has none of them.
func TestRustNamesDoNotDependOnHowTheItemIsSeen(t *testing.T) {
	t.Parallel()
	bin := rustBinary(t)
	const lib = `pub struct Req {
    pub u: String,
}

impl Req {
    pub fn url(&self) -> &str {
        &self.u
    }
}

pub mod inner {
    pub struct Req2 {
        pub u: String,
    }

    impl Req2 {
        pub fn url(&self) -> &str {
            &self.u
        }
    }
}

pub use inner::Req2;
`
	for _, c := range []struct {
		name, dep, main, typ string
	}{
		{"no extern crate", `lib1 = { path = "../lib1" }`, "use lib1::Req;\nfn handle(req: &Req) { let _ = std::fs::File::open(req.url()); }\nfn main() {}\n", "&lib1::Req"},
		{"extern crate", `lib1 = { path = "../lib1" }`, "extern crate lib1;\nuse lib1::Req;\nfn handle(req: &Req) { let _ = std::fs::File::open(req.url()); }\nfn main() {}\n", "&lib1::Req"},
		{"macro_use extern crate", `lib1 = { path = "../lib1" }`, "#[macro_use]\nextern crate lib1;\nuse lib1::Req;\nfn handle(req: &Req) { let _ = std::fs::File::open(req.url()); }\nfn main() {}\n", "&lib1::Req"},
		{"extern crate as", `lib1 = { path = "../lib1" }`, "extern crate lib1 as l;\nuse l::Req;\nfn handle(req: &Req) { let _ = std::fs::File::open(req.url()); }\nfn main() {}\n", "&lib1::Req"},
		{"renamed in Cargo", `l1 = { package = "lib1", path = "../lib1" }`, "use l1::Req;\nfn handle(req: &Req) { let _ = std::fs::File::open(req.url()); }\nfn main() {}\n", "&lib1::Req"},
		{"pub use", `lib1 = { path = "../lib1" }`, "fn handle(req: &lib1::Req2) { let _ = std::fs::File::open(req.url()); }\nfn main() {}\n", "&lib1::Req2"},
	} {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			dir := t.TempDir()
			write(t, filepath.Join(dir, "Cargo.toml"), "[workspace]\nmembers = [\"lib1\", \"app\"]\nresolver = \"2\"\n")
			write(t, filepath.Join(dir, "lib1", "Cargo.toml"), "[package]\nname = \"lib1\"\nversion = \"0.1.0\"\nedition = \"2021\"\n")
			write(t, filepath.Join(dir, "lib1", "src", "lib.rs"), lib)
			write(t, filepath.Join(dir, "app", "Cargo.toml"), "[package]\nname = \"app\"\nversion = \"0.1.0\"\nedition = \"2021\"\n\n[dependencies]\n"+c.dep+"\n")
			write(t, filepath.Join(dir, "app", "src", "main.rs"), c.main)
			rules := filepath.Join(dir, "rules.yaml")
			write(t, rules, "ruleset: rivus/rust-names@1\n\nsources:\n  - kind: param_type\n    type: \""+c.typ+"\"\n    labels: [user_input]\n\nsinks:\n  - symbol: std::fs::File::open\n    args: [0]\n    category: path_traversal\n    accepts: [user_input]\n")
			stream, err := exec.Command(bin, dir).Output()
			if err != nil {
				t.Fatalf("the extractor failed: %v", err)
			}
			irFile := filepath.Join(dir, "p.jsonl")
			write(t, irFile, string(stream))
			cmd := exec.Command(binary, "analyze", "-ir", irFile, "-rules", rules, "-no-builtin-sources-sinks", "-no-project-rules")
			out, err := cmd.Output()
			if err != nil {
				if ee, ok := err.(*exec.ExitError); !ok || ee.ExitCode() != 1 {
					t.Fatalf("analyze: %v", err)
				}
			}
			var rep report.Report
			if err := json.Unmarshal(out, &rep); err != nil {
				t.Fatal(err)
			}
			if len(rep.Findings) != 1 || rep.Findings[0].Category != "path_traversal" {
				t.Errorf("want one path_traversal finding, got %d: %s", len(rep.Findings), out)
			}
		})
	}
}

// A crate whose bodies a model replaces (--body-replaced) is not read, and still says the other paths of its items: the calls name them where they
// are defined, and a rule that names the public path has to meet them.
func TestRustBodyReplacedCrateStillSaysItsReexports(t *testing.T) {
	t.Parallel()
	bin := rustBinary(t)
	dir := t.TempDir()
	write(t, filepath.Join(dir, "Cargo.toml"), "[workspace]\nmembers = [\"lib1\", \"app\"]\nresolver = \"2\"\n")
	write(t, filepath.Join(dir, "lib1", "Cargo.toml"), "[package]\nname = \"lib1\"\nversion = \"0.1.0\"\nedition = \"2021\"\n")
	write(t, filepath.Join(dir, "lib1", "src", "lib.rs"), "pub mod inner {\n    pub struct Req2;\n}\n\npub use inner::Req2;\n")
	write(t, filepath.Join(dir, "app", "Cargo.toml"), "[package]\nname = \"app\"\nversion = \"0.1.0\"\nedition = \"2021\"\n\n[dependencies]\nlib1 = { path = \"../lib1\" }\n")
	write(t, filepath.Join(dir, "app", "src", "main.rs"), "fn main() { let _ = lib1::Req2; }\n")
	cmd := exec.Command(bin, dir)
	cmd.Env = append(os.Environ(), "RIVUS_BODY_REPLACED=lib1")
	stream, err := cmd.Output()
	if err != nil {
		t.Fatalf("the extractor failed: %v", err)
	}
	want := `"type_alias":{"name":"lib1::Req2","target":"lib1::inner::Req2"}`
	if !strings.Contains(string(stream), want) {
		t.Errorf("the stream has no alias %s", want)
	}
}
