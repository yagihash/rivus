package main

import (
	"bufio"
	"bytes"
	"encoding/json"
	"path/filepath"
	"testing"
)

// `vec![x; n]` calls the `clone` of the type of `x`, from code of std. The call is at the invocation of `vec!` in the project.
func TestGraphCallsOfVecThatStdMakes(t *testing.T) {
	t.Parallel()
	bin := rustBinary(t)
	dir := t.TempDir()
	write(t, filepath.Join(dir, "Cargo.toml"), "[package]\nname = \"tv\"\nversion = \"0.1.0\"\nedition = \"2021\"\n")
	write(t, filepath.Join(dir, "Cargo.lock"), "version = 4\n\n[[package]]\nname = \"tv\"\nversion = \"0.1.0\"\n")
	write(t, filepath.Join(dir, "src", "main.rs"), `#[derive(Clone)]
struct P(i32);

fn main() {
    let v = vec![P(1); 3];
    let _ = v.len();
}
`)
	out := rustGraphCalls(t, bin, dir)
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
		"src/main.rs:5:13 <tv::P as std::clone::Clone>::clone", // vec! at its invocation
	} {
		if !got[want] {
			t.Errorf("no call %q; the calls: %v", want, got)
		}
	}
}
