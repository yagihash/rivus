package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
)

// The output of rivus can be over a gigabyte, nearly all of it `findings` and `uncertainties`, which a measurement does not read. So rivus writes it
// to a file (not into the memory of scalecmp) and it is read as a stream: the members that are not asked for are passed over one element at a time.

// rivusSummary is the part of `summary` that a measurement reads.
type rivusSummary struct {
	Findings          int      `json:"findings"`
	Peak              int64    `json:"memory_peak_bytes"`
	IncompleteReasons []string `json:"incomplete_reasons"`
	// DependencySites has the number of functions that rivus read as a dependency's (0 and absent: none).
	DependencySites struct {
		Functions int `json:"dependency_functions"`
	} `json:"dependency_sites"`
}

// skipped takes a JSON value and keeps nothing of it.
type skipped struct{}

func (*skipped) UnmarshalJSON([]byte) error { return nil }

// readOutput takes `stats` (as written; nil when there is none) and `summary` out of the output of rivus. The whole of the input is checked to be
// one JSON object, so that an output that was cut short is not taken as a result.
func readOutput(r io.Reader) (stats json.RawMessage, summary rivusSummary, err error) {
	dec := json.NewDecoder(r)
	if tok, err := dec.Token(); err != nil || tok != json.Delim('{') {
		return nil, summary, fmt.Errorf("not an object: %v", err)
	}
	for dec.More() {
		key, err := dec.Token()
		if err != nil {
			return nil, summary, err
		}
		switch key {
		case "stats":
			err = dec.Decode(&stats)
		case "summary":
			err = dec.Decode(&summary)
		default:
			err = skipValue(dec)
		}
		if err != nil {
			return nil, summary, err
		}
	}
	if _, err := dec.Token(); err != nil { // the closing brace
		return nil, summary, err
	}
	if _, err := dec.Token(); !errors.Is(err, io.EOF) {
		return nil, summary, errors.New("there is more after the object")
	}
	return stats, summary, nil
}

// skipValue passes over the next value of dec: of an array or an object, one element is in the memory at a time.
func skipValue(dec *json.Decoder) error {
	tok, err := dec.Token()
	if err != nil || (tok != json.Delim('[') && tok != json.Delim('{')) {
		return err
	}
	for dec.More() {
		if tok == json.Delim('{') {
			if _, err := dec.Token(); err != nil { // the key
				return err
			}
		}
		if err := dec.Decode(&skipped{}); err != nil {
			return err
		}
	}
	_, err = dec.Token()
	return err
}
