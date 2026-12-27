package main

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/yagihash/rivus/internal/report"
)

// A rule that names a `pub use` re-exported type by the path the crate shows finds the flow through the command line's own route
// (`analyze -lang rust`: the extraction under the sandbox, the workspace's members), not only through an IR file read back with -ir.
func TestRustReexportedTypeRuleThroughAnalyzeLang(t *testing.T) {
	t.Parallel()
	bin := rustBinary(t)
	dir := t.TempDir()
	write(t, filepath.Join(dir, "Cargo.toml"), "[workspace]\nmembers = [\"lib1\", \"app\"]\nresolver = \"2\"\n")
	write(t, filepath.Join(dir, "lib1", "Cargo.toml"), "[package]\nname = \"lib1\"\nversion = \"0.1.0\"\nedition = \"2021\"\n")
	write(t, filepath.Join(dir, "lib1", "src", "lib.rs"), "pub mod inner {\n    pub struct Req2 {\n        pub u: String,\n    }\n\n    impl Req2 {\n        pub fn url(&self) -> String {\n            self.u.clone()\n        }\n    }\n}\n\npub use inner::Req2;\n")
	write(t, filepath.Join(dir, "app", "Cargo.toml"), "[package]\nname = \"app\"\nversion = \"0.1.0\"\nedition = \"2021\"\n\n[dependencies]\nlib1 = { path = \"../lib1\" }\n")
	write(t, filepath.Join(dir, "app", "src", "main.rs"), "fn handle(req: &lib1::Req2) { let _ = std::fs::File::open(req.url()); }\nfn main() {}\n")
	write(t, filepath.Join(dir, "Cargo.lock"), "version = 3\n\n[[package]]\nname = \"app\"\nversion = \"0.1.0\"\ndependencies = [\"lib1\"]\n\n[[package]]\nname = \"lib1\"\nversion = \"0.1.0\"\n")
	rules := filepath.Join(t.TempDir(), "rules.yaml")
	write(t, rules, `model: test/rust-names
language: rust
entries:
  - type: "&lib1::Req2"
    value_from: [{label: http.request, as: parameter}]
  - function: std::fs::File::open
    moves: [{from: args, to: result}]
    used_as: [{label: file.path, at: arg0}]
`)
	args := []string{"analyze", "-lang", "rust", "-C", dir, "-rules", rules, "-no-builtin-sources-sinks", "-no-project-rules", "-yes", "-rust-extractor", bin}
	if runtime.GOOS != "darwin" {
		args = append(args, "-unsafe-host-exec")
	}
	args = append(args, "./...")
	cmd := exec.Command(binary, args...)
	cmd.Env = append(os.Environ(), "RIVUS_RUST_EXTRACTOR="+bin)
	var stderr strings.Builder
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		if ee, ok := err.(*exec.ExitError); !ok || ee.ExitCode() != 1 {
			t.Fatalf("analyze: %v\n%s", err, stderr.String())
		}
	}
	var rep report.Report
	if err := json.Unmarshal(out, &rep); err != nil {
		t.Fatal(err)
	}
	if len(rep.Findings) != 1 || rep.Findings[0].Category != "path_traversal" {
		t.Errorf("want one path_traversal finding, got %d: %s\n%s", len(rep.Findings), out, stderr.String())
	}
}
