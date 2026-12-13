package main

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/yagihash/rivus/internal/ir"
)

// A crate that a path dependency names and that lies under the project is code of the project even when cargo does not make it a member
// (a package without `[workspace]`): the extractor does not mark its functions as a dependency's, so the sources and sinks in it are listed.
func TestRustPathDependencyUnderTheProjectIsProjectCode(t *testing.T) {
	t.Parallel()
	bin := os.Getenv("RIVUS_RUST")
	if bin == "" {
		skipOrFail(t, "RIVUS_RUST")
	}
	bin, _ = filepath.Abs(bin)
	root, _ := filepath.Abs("../../extractor/rust/test/pathdep")
	stream, err := exec.Command(bin, "--locked", "--offline", root).Output()
	if err != nil {
		t.Fatalf("the extractor failed: %v", err)
	}
	prog, err := ir.Read(bytes.NewReader(stream))
	if err != nil {
		t.Fatal(err)
	}
	found := map[string]bool{}
	for _, f := range prog.Funcs {
		switch string(f.ID) {
		case "pathdep::main", "ext::inner":
			found[string(f.ID)] = true
			if f.Dep {
				t.Errorf("%s is marked as a dependency's function", f.ID)
			}
		}
	}
	for _, id := range []string{"pathdep::main", "ext::inner"} {
		if !found[id] {
			t.Errorf("the stream has no function %s", id)
		}
	}
}
