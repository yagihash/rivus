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

// Types of one name declared inside the methods of different impls (a generic one in three of them, a type that is not generic in the fourth) are four types:
// the drop that ends a value in a method calls the `drop` of the type declared in that method. The head of such a type is a path that starts with `<`, and cut at
// the first `<` it was "" for all four, so the smallest impl was called from every method.
func TestRustDropOfATypeDeclaredInAMethodCallsItsOwnImpl(t *testing.T) {
	t.Parallel()
	bin := os.Getenv("RIVUS_RUST")
	if bin == "" {
		skipOrFail(t, "RIVUS_RUST")
	}
	bin, err := filepath.Abs(bin)
	if err != nil {
		t.Fatal(err)
	}
	dir, err := filepath.Abs(filepath.Join("..", "..", "testdata", "rust-drop-local"))
	if err != nil {
		t.Fatal(err)
	}
	stream, err := exec.Command(bin, dir).Output()
	if err != nil {
		t.Fatalf("the extractor failed: %v", err)
	}
	drops := map[string][]string{} // the owner of the method -> the functions its drops call
	sc := bufio.NewScanner(bytes.NewReader(stream))
	sc.Buffer(nil, 64<<20)
	for sc.Scan() {
		var l struct {
			Func *struct {
				ID     string `json:"id"`
				Blocks []struct {
					Instrs []struct {
						Op     string `json:"op"`
						Callee struct {
							Kind   string `json:"kind"`
							Func   string `json:"func"`
							Symbol string `json:"symbol"`
						} `json:"callee"`
					} `json:"instrs"`
				} `json:"blocks"`
			} `json:"func"`
		}
		if json.Unmarshal(sc.Bytes(), &l) != nil || l.Func == nil || !strings.HasSuffix(l.Func.ID, "::run") {
			continue
		}
		owner, _, _ := strings.Cut(strings.TrimPrefix(l.Func.ID, "<"), " as ")
		for _, b := range l.Func.Blocks {
			for _, in := range b.Instrs {
				if in.Op == "call" && in.Callee.Kind == "static" && in.Callee.Symbol == "std::ops::Drop::drop" {
					drops[owner] = append(drops[owner], in.Callee.Func)
				}
			}
		}
	}
	if len(drops) != 4 {
		t.Fatalf("want a drop in each of the four methods, got %v", drops)
	}
	for owner, fs := range drops {
		if len(fs) != 1 || !strings.HasPrefix(fs[0], "<<"+owner+" as ") {
			t.Errorf("the drop in a method of %s must call the drop of the type declared in it, got %v", owner, fs)
		}
	}
}
