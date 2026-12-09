package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
)

// The loosenings that the user approved (scripts/bench/loosen.json). The check of a baseline against the one of its base (-base) fails on any count
// that got worse; an entry of loosen.json lets exactly one count of exactly one baseline go from the value of the base to the value of the change, and
// nothing else. The file is a key of the gate (a change of it needs the user's approval), so only the user can loosen a baseline.

// loosening is an entry of loosen.json. The count is told the way a failing line tells it: Lang, then "/" Program (a program, a context, a kind) when
// there is one, then " " Side (flow, calls, flow_default, a carry, ...) when there is one, and the Metric.
type loosening struct {
	File    string `json:"file"`
	Lang    string `json:"lang"`
	Program string `json:"program,omitempty"`
	Side    string `json:"side,omitempty"`
	Metric  string `json:"metric"`
	From    int    `json:"from"`
	To      int    `json:"to"`
	Reason  string `json:"reason"`
}

func (l loosening) key() string {
	k := l.Lang
	if l.Program != "" {
		k += "/" + l.Program
	}
	if l.Side != "" {
		k += " " + l.Side
	}
	return k
}

func (l loosening) String() string {
	return fmt.Sprintf("%s: %s %s %d -> %d (%s)", l.File, l.key(), l.Metric, l.From, l.To, l.Reason)
}

// defaultLoosenPath is read relative to the directory benchcmp runs in (the root of the repository), like the baselines.
var defaultLoosenPath = "scripts/bench/loosen.json"

// loosenState is what the -base check of this run uses: the entries for the baseline being checked, and which of them it used.
var loosenState struct {
	items []loosening
	used  []bool
}

// resetLoosen empties loosenState. A run of the command starts with useLoosen, which does it; a test calls it when it ends, so that the entries of one test
// do not stay for the next (the state is the package's: a command is one run of the process).
func resetLoosen() { loosenState.items, loosenState.used = nil, nil }

// readLoosen reads loosen.json: a JSON array of entries. A file that cannot be read, a field it does not know, a missing field and trailing data all fail.
func readLoosen(path string) ([]loosening, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	var items []loosening
	if err := dec.Decode(&items); err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	if _, err := dec.Token(); !errors.Is(err, io.EOF) {
		return nil, fmt.Errorf("%s: data after the list", path)
	}
	for i, it := range items {
		if it.File == "" || it.Lang == "" || it.Metric == "" || it.Reason == "" {
			return nil, fmt.Errorf("%s: entry %d needs file, lang, metric and reason", path, i+1)
		}
	}
	return items, nil
}

// addLoosenFlag adds -loosen to a flag set.
func addLoosenFlag(fs *flag.FlagSet) *string {
	return fs.String("loosen", defaultLoosenPath, "with -base: the loosenings that the user approved")
}

// useLoosen loads the entries of loosen.json for the baseline named by baselinePath (by its file name). Without it nothing is loosened.
func useLoosen(loosenPath, baselinePath string) error {
	resetLoosen()
	items, err := readLoosen(loosenPath)
	if err != nil {
		return err
	}
	for _, it := range items {
		if it.File == filepath.Base(baselinePath) {
			loosenState.items = append(loosenState.items, it)
		}
	}
	loosenState.used = make([]bool, len(loosenState.items))
	return nil
}

// loosened says whether a worse count (from -> to) is approved, and marks the entry used.
func loosened(key, metric string, from, to int) bool {
	for i, it := range loosenState.items {
		if it.key() == key && it.Metric == metric && it.From == from && it.To == to {
			loosenState.used[i] = true
			return true
		}
	}
	return false
}

// reportLoosen prints the entries that the check used, and warns of those it did not (an entry left behind after the baseline moved on).
func reportLoosen(w io.Writer) {
	for i, it := range loosenState.items {
		if loosenState.used[i] {
			fmt.Fprintln(w, "  loosened (approved in scripts/bench/loosen.json):", it)
		} else {
			fmt.Fprintln(w, "  WARNING: an entry of scripts/bench/loosen.json was not used (it does not match the base and this change; remove it):", it)
		}
	}
}
