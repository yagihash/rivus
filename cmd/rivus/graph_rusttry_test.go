package main

import (
	"bufio"
	"bytes"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

// `?` on a Result calls the `From::from` of the error type that the function returns, and `vec![x; n]` the `clone` of the type of `x`, from
// code of std. The calls are at the `?` and at the invocation of `vec!` in the project.
func TestGraphCallsOfTryAndVecThatStdMakes(t *testing.T) {
	t.Parallel()
	bin := os.Getenv("RIVUS_RUST")
	if bin == "" {
		skipOrFail(t, "RIVUS_RUST")
	}
	bin, _ = filepath.Abs(bin)
	dir := t.TempDir()
	write(t, filepath.Join(dir, "Cargo.toml"), "[package]\nname = \"tv\"\nversion = \"0.1.0\"\nedition = \"2021\"\n")
	write(t, filepath.Join(dir, "Cargo.lock"), "version = 4\n\n[[package]]\nname = \"tv\"\nversion = \"0.1.0\"\n")
	write(t, filepath.Join(dir, "src", "main.rs"), `struct Low;
struct High;

impl From<Low> for High {
    fn from(_e: Low) -> High {
        High
    }
}

#[derive(Clone)]
struct P(i32);

fn step() -> Result<u32, Low> {
    Err(Low)
}

fn run() -> Result<u32, High> {
    let v = step()?;
    Ok(v)
}

fn main() {
    let _ = run();
    let v = vec![P(1); 3];
    let _ = v.len();
}
`)
	stream, err := exec.Command(bin, dir).Output()
	if err != nil {
		t.Fatalf("the extractor failed: %v", err)
	}
	irFile := filepath.Join(dir, "p.jsonl")
	write(t, irFile, string(stream))
	db := filepath.Join(dir, "g.db")
	runIn(t, binary, dir, nil, "index", "-ir", irFile, "-no-project-rules", "-graph", db)
	out := runIn(t, binary, dir, nil, "graph", "calls", "-graph", db)
	got := map[string]bool{}
	sc := bufio.NewScanner(bytes.NewReader(out))
	for sc.Scan() {
		var l struct {
			Site   string `json:"site"`
			Callee *struct {
				ID string `json:"id"`
			} `json:"callee"`
		}
		if err := json.Unmarshal(sc.Bytes(), &l); err != nil {
			t.Fatal(err)
		}
		if l.Callee != nil {
			got[l.Site+" "+l.Callee.ID] = true
		}
	}
	for _, want := range []string{
		"src/main.rs:18:13 <tv::High as std::convert::From<tv::Low>>::from", // `?`
		"src/main.rs:24:13 <tv::P as std::clone::Clone>::clone",             // vec! at its invocation
	} {
		if !got[want] {
			t.Errorf("no call %q; the calls: %v", want, got)
		}
	}
}
