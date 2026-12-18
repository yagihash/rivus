package main

import (
	"encoding/json"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/yagihash/rivus/internal/report"
)

// The name of an impl method (`<lib1::Req as lib1::Url>::url2`) holds the paths of its type and trait as rustc prints them, and
// `def_name` leaves it so (the models of std name them so). With `extern crate lib1;` the app prints those paths as `app::lib1::...`, the
// crate that defines the method prints `lib1::...`, and the call and the body do not meet: the flow is not found, and nothing says so.
// This is a known miss (@miss(silent)), kept here so that it is seen and so that a fix has to change the expectation: when the extractor
// names the paths of an impl by where they are defined, `extern crate` gets the same want as the form without it (1).
func TestRustImplNamesWithAnExternCrateAreAKnownMiss(t *testing.T) {
	t.Parallel()
	bin := rustBinary(t)
	const lib = `pub struct Req {
    pub u: String,
}

pub trait Url {
    fn url2(&self) -> &str;
}

impl Url for Req {
    fn url2(&self) -> &str {
        &self.u
    }
}
`
	for _, c := range []struct {
		name, main string
		want       int
	}{
		{"no extern crate", "use lib1::{Req, Url};\nfn handle(req: &Req) { let _ = std::fs::File::open(req.url2()); }\nfn main() {}\n", 1},
		{"extern crate (@miss(silent))", "extern crate lib1;\nuse lib1::{Req, Url};\nfn handle(req: &Req) { let _ = std::fs::File::open(req.url2()); }\nfn main() {}\n", 0},
	} {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			dir := t.TempDir()
			write(t, filepath.Join(dir, "Cargo.toml"), "[workspace]\nmembers = [\"lib1\", \"app\"]\nresolver = \"2\"\n")
			write(t, filepath.Join(dir, "lib1", "Cargo.toml"), "[package]\nname = \"lib1\"\nversion = \"0.1.0\"\nedition = \"2021\"\n")
			write(t, filepath.Join(dir, "lib1", "src", "lib.rs"), lib)
			write(t, filepath.Join(dir, "app", "Cargo.toml"), "[package]\nname = \"app\"\nversion = \"0.1.0\"\nedition = \"2021\"\n\n[dependencies]\nlib1 = { path = \"../lib1\" }\n")
			write(t, filepath.Join(dir, "app", "src", "main.rs"), c.main)
			rules := filepath.Join(dir, "rules.yaml")
			write(t, rules, "ruleset: rivus/rust-names-impl@1\n\nsources:\n  - kind: param_type\n    type: \"&lib1::Req\"\n    labels: [user_input]\n\nsinks:\n  - symbol: std::fs::File::open\n    args: [0]\n    category: path_traversal\n    accepts: [user_input]\n")
			stream, err := exec.Command(bin, dir).Output()
			if err != nil {
				t.Fatalf("the extractor failed: %v", err)
			}
			irFile := filepath.Join(dir, "p.jsonl")
			write(t, irFile, string(stream))
			out, err := exec.Command(binary, "analyze", "-ir", irFile, "-rules", rules, "-no-builtin-sources-sinks", "-no-project-rules").Output()
			if err != nil {
				if ee, ok := err.(*exec.ExitError); !ok || ee.ExitCode() != 1 {
					t.Fatalf("analyze: %v", err)
				}
			}
			var rep report.Report
			if err := json.Unmarshal(out, &rep); err != nil {
				t.Fatal(err)
			}
			if len(rep.Findings) != c.want {
				t.Errorf("findings = %d, want %d: %s", len(rep.Findings), c.want, out)
			}
		})
	}
}
