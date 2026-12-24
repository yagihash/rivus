package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

// The wrapdep shape of gen-scale is a chain of functions of a dependency (wraplib), each wrapping the callback it takes and giving it to the
// next. The dependency is what the shape grows, so rivus reads it. For Go it is a module below the program that go.mod replaces by its
// directory. For Dart it is a hosted package: the program is app/, and the pub cache that holds the package is pub-cache/ beside it, named
// by PUB_CACHE.

func (s *Shape) wrapdep() bool { return s.Gen == genBench && s.GenShapes == "wrapdep" }

// withoutNoDeps is args with the dependencies read.
func withoutNoDeps(args []string) []string {
	return slices.DeleteFunc(slices.Clone(args), func(a string) bool { return a == "-no-deps" })
}

// place is where rivus runs for the input generated in dir, and what is added to its environment.
func (s *Shape) place(dir string) (runDir string, env []string) {
	if s.wrapdep() && s.Lang == "dart" {
		cache := filepath.Join(dir, "pub-cache")
		if abs, err := filepath.Abs(cache); err == nil { // a relative path would be read from app/
			cache = abs
		}
		return filepath.Join(dir, "app"), []string{"PUB_CACHE=" + cache}
	}
	return dir, nil
}

// prepareDartWrapdep makes app/ of dir ready: its files go to lib/ (as in prepareDart), rules.yaml names them in the package of gen-scale
// (scalebench), and `dart pub get` resolves the dependency from the cache that gen-scale wrote, without the network.
func prepareDartWrapdep(ctx context.Context, s *Shape, dir string) error {
	app, env := s.place(dir)
	if err := moveToLib(app); err != nil {
		return err
	}
	rules := strings.ReplaceAll(dartRules, "package:scalegen/", "package:scalebench/")
	if err := os.WriteFile(filepath.Join(app, "rules.yaml"), []byte(rules), 0o644); err != nil {
		return err
	}
	// --suppress-analytics: the tool otherwise writes its configuration into the home directory.
	if err := commandTo(ctx, io.Discard, app, env, "dart", "--suppress-analytics", "pub", "get", "--offline", "--enforce-lockfile"); err != nil {
		return fmt.Errorf("dart pub get: %w", err)
	}
	return nil
}

// checkDepRead fails when an uncertainty says that wraplib was not read: the counts are then of guesses at its calls, not of the chain.
func checkDepRead(out io.Reader) error {
	var guessed string
	err := eachUncertainty(out, func(kind, symbol string) {
		if kind == "missing_source" || (kind == "unmodeled_library_call" && strings.Contains(symbol, "wraplib")) {
			guessed = kind + " " + symbol
		}
	})
	if err != nil {
		return fmt.Errorf("the output of rivus is not JSON: %w", err)
	}
	if guessed != "" {
		return fmt.Errorf("the dependency was not read (%s): the counts are of guesses", guessed)
	}
	return nil
}

// verify fails when the output in r is not a measurement of the shape: the number of findings is not the one the shape says, or (wrapdep) the
// dependency was not read.
func (s *Shape) verify(r io.ReadSeeker) error {
	if s.Findings != nil {
		_, summary, err := readOutput(r)
		if err != nil {
			return fmt.Errorf("the output of rivus is not JSON: %w", err)
		}
		if summary.Findings != *s.Findings {
			return fmt.Errorf("%d findings, want %d", summary.Findings, *s.Findings)
		}
		if _, err := r.Seek(0, io.SeekStart); err != nil {
			return err
		}
	}
	if s.wrapdep() {
		return checkDepRead(r)
	}
	return nil
}

// eachUncertainty calls f for each of `uncertainties` of the output, one element in the memory at a time (see read.go).
func eachUncertainty(r io.Reader, f func(kind, symbol string)) error {
	dec := json.NewDecoder(r)
	if tok, err := dec.Token(); err != nil || tok != json.Delim('{') {
		return fmt.Errorf("not an object: %v", err)
	}
	for dec.More() {
		key, err := dec.Token()
		if err != nil {
			return err
		}
		if key != "uncertainties" {
			if err := skipValue(dec); err != nil {
				return err
			}
			continue
		}
		tok, err := dec.Token()
		if err != nil {
			return err
		}
		if tok == nil {
			continue
		}
		if tok != json.Delim('[') {
			return fmt.Errorf("uncertainties is not an array")
		}
		for dec.More() {
			var u struct {
				Kind   string `json:"kind"`
				Symbol string `json:"symbol"`
			}
			if err := dec.Decode(&u); err != nil {
				return err
			}
			f(u.Kind, u.Symbol)
		}
		if _, err := dec.Token(); err != nil {
			return err
		}
	}
	_, err := dec.Token()
	return err
}
