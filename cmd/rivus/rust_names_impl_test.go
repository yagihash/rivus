package main

import (
	"encoding/json"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/yagihash/rivus/internal/report"
)

// The name of an impl method (`<lib1::Req as lib1::Url>::url2`) holds the paths of its type and trait as rustc prints them, and
// `def_name` leaves it so (the models of std name them so). The review of the change that made the names the same (#1585) feared
// that `extern crate lib1;` (which makes the app print `app::lib1::...`) would keep the call and the body of such a method apart. For
// a trait method called on the concrete type it does not: the flow is found in both forms, and this pins that. Whether another
// shape (a generic or `dyn` call, a name that is printed with the type arguments) still misses is not shown by any case here.
func TestRustImplNamesOfATraitMethodDoNotDependOnExternCrate(t *testing.T) {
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
		{"extern crate", "extern crate lib1;\nuse lib1::{Req, Url};\nfn handle(req: &Req) { let _ = std::fs::File::open(req.url2()); }\nfn main() {}\n", 1},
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
