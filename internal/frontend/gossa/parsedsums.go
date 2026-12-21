package gossa

import (
	"crypto/sha256"
	"encoding/hex"
	"go/ast"
	"go/parser"
	"go/token"
	"sync"

	"golang.org/x/tools/go/packages"
)

// ParsedFile is what the load read of a file: the SHA-256 of its content (in hex) and its size.
type ParsedFile struct {
	SHA256 string
	Size   int64
}

// parsedSums records the content of the files the load parses, as it reads them, so that the key of an index can hold the
// hash of what the analysis saw (a file that changes after it was read does not make the key and the content differ), without
// reading the files again. A file that is parsed twice with different content (it changed between the two) is not recorded.
type parsedSums struct {
	mu sync.Mutex
	m  map[string]ParsedFile
}

func newParsedSums() *parsedSums { return &parsedSums{m: map[string]ParsedFile{}} }

// install makes the load of cfg record what it parses; it keeps a ParseFile that cfg already has.
func (s *parsedSums) install(cfg *packages.Config) {
	next := cfg.ParseFile
	if next == nil {
		next = func(fset *token.FileSet, filename string, src []byte) (*ast.File, error) {
			return parser.ParseFile(fset, filename, src, parser.AllErrors|parser.ParseComments)
		}
	}
	cfg.ParseFile = func(fset *token.FileSet, filename string, src []byte) (*ast.File, error) {
		sum := sha256.Sum256(src)
		s.add(filename, ParsedFile{hex.EncodeToString(sum[:]), int64(len(src))})
		return next(fset, filename, src)
	}
}

// conflicting marks a file that was read as two different contents.
var conflicting = ParsedFile{SHA256: "!", Size: -1}

func (s *parsedSums) add(name string, f ParsedFile) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if old, ok := s.m[name]; ok && old != f {
		f = conflicting
	}
	s.m[name] = f
}

// snapshot is the files with one content, by absolute name.
func (s *parsedSums) snapshot() map[string]ParsedFile {
	if s == nil {
		return nil
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	out := make(map[string]ParsedFile, len(s.m))
	for k, v := range s.m {
		if v != conflicting {
			out[k] = v
		}
	}
	return out
}
