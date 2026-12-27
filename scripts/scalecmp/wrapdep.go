package main

import (
	"encoding/json"
	"fmt"
	"io"
)

// The wrapdep shape of gen-scale is a chain of functions of a dependency (wraplib), each wrapping the callback it takes and giving it to the
// next. The dependency is what the shape grows, so rivus reads it. For Go it is a module below the program that go.mod replaces by its
// directory. For Dart it is a hosted package (see prepareDartPubCache).

func (s *Shape) wrapdep() bool { return s.Gen == genBench && s.GenShapes == "wrapdep" }

// verify fails when the output in r is not a measurement of the shape: the number of findings is not the one the shape says, or the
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
	return s.checkDepRead(r)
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
