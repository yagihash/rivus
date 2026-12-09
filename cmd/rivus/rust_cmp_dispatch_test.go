package main

import (
	"bufio"
	"bytes"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// A comparison method called through a type parameter on a type of the crate (the derived `eq` of Pair<T> on its field of
// type Ign<T>) has the impl of that type as its only candidate (it used to list every impl of PartialEq of the crate). The call with a bare `T` (the field `v`) keeps every impl.
func TestRustComparisonCallOnATypeOfTheCrateHasOneCandidate(t *testing.T) {
	t.Parallel()
	bin := os.Getenv("RIVUS_RUST")
	if bin == "" {
		skipOrFail(t, "RIVUS_RUST")
	}
	bin, err := filepath.Abs(bin)
	if err != nil {
		t.Fatal(err)
	}
	dir, err := filepath.Abs(filepath.Join("..", "..", "testdata", "rust-cmp-dispatch"))
	if err != nil {
		t.Fatal(err)
	}
	stream, err := exec.Command(bin, dir).Output()
	if err != nil {
		t.Fatalf("the extractor failed: %v", err)
	}
	type instr struct {
		Op     string `json:"op"`
		Callee struct {
			Kind       string   `json:"kind"`
			Symbol     string   `json:"symbol"`
			Candidates []string `json:"candidates"`
		} `json:"callee"`
	}
	var found [][]string
	sc := bufio.NewScanner(bytes.NewReader(stream))
	sc.Buffer(nil, 64<<20)
	for sc.Scan() {
		var l struct {
			Func *struct {
				ID     string `json:"id"`
				Blocks []struct {
					Instrs []instr `json:"instrs"`
				} `json:"blocks"`
			} `json:"func"`
		}
		if json.Unmarshal(sc.Bytes(), &l) != nil || l.Func == nil || !strings.Contains(l.Func.ID, "Pair<T> as std::cmp::PartialEq>::eq") {
			continue
		}
		for _, b := range l.Func.Blocks {
			for _, in := range b.Instrs {
				if in.Op == "call" && in.Callee.Kind == "dynamic" && in.Callee.Symbol == "std::cmp::PartialEq::eq" {
					found = append(found, in.Callee.Candidates)
				}
			}
		}
	}
	if len(found) != 2 {
		t.Fatalf("want two dynamic calls of eq in the derived eq of Pair, got %d", len(found))
	}
	one, bare := found[0], found[1]
	if len(one) > len(bare) {
		one, bare = bare, one
	}
	if len(one) != 1 || !strings.Contains(one[0], "Ign<T> as std::cmp::PartialEq>::eq") {
		t.Errorf("the call on the field of type Ign<T> must have the impl of Ign alone, got %v", one)
	}
	if len(bare) < 3 {
		t.Errorf("the call on a bare T must keep every impl, got %v", bare)
	}
}
