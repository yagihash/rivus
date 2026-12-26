package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

// A Rust item has two names, the path it is shown by (`pub use`) and the path it is defined at. Rows on the two that give
// different alias arguments are not refused once renamed to one, also in a run that reads Go too, whose rows are validated
// after they are made for the program: the validation comes before the renaming.
func TestRulesOfGoAndRustAreValidatedBeforeTheRenaming(t *testing.T) {
	t.Parallel()
	bin := os.Getenv("RIVUS_RUST")
	if bin == "" {
		skipOrFail(t, "RIVUS_RUST")
	}
	bin, err := filepath.Abs(bin)
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	write(t, filepath.Join(dir, "go.mod"), "module x\n\ngo 1.27\n")
	write(t, filepath.Join(dir, "main.go"), "package main\n\nfunc main() {}\n")
	write(t, filepath.Join(dir, "Cargo.toml"), "[package]\nname = \"web\"\nversion = \"0.1.0\"\nedition = \"2021\"\n[workspace]\n")
	write(t, filepath.Join(dir, "src", "main.rs"),
		"pub mod inner { pub fn f(s: &str) -> &str { s } }\npub use inner::f;\nfn main() { let _ = f(\"a\"); }\n")
	rules := filepath.Join(dir, "rules.yaml")
	write(t, rules, `entries:
    - function: web::f
      moves:
        - alias: true
          from: arg0
          to: result
    - function: web::inner::f
      moves:
        - alias: true
          from: arg1
          to: result
language: rust
model: migrated/fit_mixed_rust-32
`)
	args := []string{"analyze", "-lang", "go,rust", "-C", dir, "-rules", rules, "-no-project-rules", "-yes", "-rust-extractor", bin}
	if runtime.GOOS != "darwin" {
		args = append(args, "-unsafe-host-exec")
	}
	cmd := exec.Command(binary, args...)
	var stderr strings.Builder
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("analyze: %v\n%s", err, stderr.String())
	}
	// both languages are in the report: without Rust there is no alias, and nothing to tell
	for _, want := range []string{`"package": "x"`, `"package": "web"`} {
		if !strings.Contains(string(out), want) {
			t.Errorf("the report has no %s:\n%s", want, out)
		}
	}
}
