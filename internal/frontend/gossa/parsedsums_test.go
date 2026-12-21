package gossa

import (
	"crypto/sha256"
	"encoding/hex"
	"os"
	"path/filepath"
	"testing"
)

// The load says what it parsed: the hash of the content it read, which the key of an index takes instead of reading the file again.
func TestLoadRecordsTheContentItParsed(t *testing.T) {
	dir := t.TempDir()
	src := []byte("package a\n\nfunc F() int { return 1 }\n")
	for name, b := range map[string][]byte{"go.mod": []byte("module example.com/a\n\ngo 1.22\n"), "a.go": src} {
		if err := os.WriteFile(filepath.Join(dir, name), b, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	p, err := Load(dir, []string{"./..."}, Options{HashParsed: true})
	if err != nil {
		t.Fatal(err)
	}
	sum := sha256.Sum256(src)
	var got ParsedFile
	for name, f := range p.ParsedFiles {
		if filepath.Base(name) == "a.go" {
			got = f
		}
	}
	if got.SHA256 != hex.EncodeToString(sum[:]) || got.Size != int64(len(src)) {
		t.Errorf("a.go: %+v (all: %v)", got, p.ParsedFiles)
	}
}

// Without the option the load does not hash what it parses: only a caller that makes a key pays for it.
func TestLoadHashesParsedFilesOnlyWhenAsked(t *testing.T) {
	dir := t.TempDir()
	for name, b := range map[string]string{"go.mod": "module example.com/a\n\ngo 1.22\n", "a.go": "package a\n"} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(b), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	p, err := Load(dir, []string{"./..."}, Options{})
	if err != nil {
		t.Fatal(err)
	}
	if len(p.ParsedFiles) != 0 {
		t.Errorf("parsed files recorded without HashParsed: %v", p.ParsedFiles)
	}
}
