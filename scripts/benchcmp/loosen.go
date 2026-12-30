package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
)

// The loosenings that the user approved (scripts/bench/loosen.json). The check of a baseline against the one of its base (-base) fails on any count
// that got worse; an entry of loosen.json lets exactly one count of exactly one baseline go from the value of the base to the value of the change, and
// nothing else. The file is a key of the gate (a change of it needs the user's approval), so only the user can loosen a baseline.
//
// An entry works only in the pull request the user approved it for: it names that pull request (PR, compared with $PR_NUMBER) or the commit that pull
// request was made on (Base, compared with $BASE_SHA). Otherwise the same worsening (same from and to) in another pull request later would pass without
// approval. An entry that names another pull request does nothing and is warned of. A push to main has no -base check at all (the scripts skip it
// without $BASE_SHA), so no entry is used there.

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
	PR      int    `json:"pr,omitempty"`   // the pull request that the user approved it in; exactly one of PR and Base
	Base    string `json:"base,omitempty"` // or the commit (40 hex digits) that pull request was made on ($BASE_SHA)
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
	return fmt.Sprintf("%s: %s %s %d -> %d [%s] (%s)", l.File, l.key(), l.Metric, l.From, l.To, l.approvedIn(), l.Reason)
}

func (l loosening) approvedIn() string {
	if l.PR != 0 {
		return "PR #" + strconv.Itoa(l.PR)
	}
	return "base " + l.Base
}

var fullSHA = regexp.MustCompile(`^[0-9a-f]{40}$`)

// appliesTo says whether the entry is for the pull request being checked: its number (prNumber, $PR_NUMBER) or its base commit (baseSHA, $BASE_SHA).
// Nothing known about the run (both empty) matches nothing.
func (l loosening) appliesTo(prNumber, baseSHA string) bool {
	if l.PR != 0 {
		return prNumber == strconv.Itoa(l.PR)
	}
	return baseSHA != "" && baseSHA == l.Base
}

// defaultLoosenPath is read relative to the directory benchcmp runs in (the root of the repository), like the baselines.
var defaultLoosenPath = "scripts/bench/loosen.json"

// loosenState is what the -base check of this run uses: the entries for the baseline being checked, and which of them it used.
var loosenState struct {
	items   []loosening
	applies []bool // whether the entry is for this pull request
	used    []bool
	// perFile: the baseline is a directory of files of a language (baseline_store.go), so an entry names the file the count is in (<measure>/<lang>[-<dir>].json),
	// and loosens a count of that file only.
	perFile bool
}

// resetLoosen empties loosenState. A run of the command starts with useLoosen, which does it; a test calls it when it ends, so that the entries of one test
// do not stay for the next (the state is the package's: a command is one run of the process).
func resetLoosen() {
	loosenState.items, loosenState.applies, loosenState.used, loosenState.perFile = nil, nil, nil, false
}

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
		if (it.PR != 0) == (it.Base != "") {
			return nil, fmt.Errorf("%s: entry %d needs exactly one of pr (the pull request that approved it) and base (the commit it was made on)", path, i+1)
		}
		if it.PR < 0 || (it.Base != "" && !fullSHA.MatchString(it.Base)) {
			return nil, fmt.Errorf("%s: entry %d: pr must be a pull request number and base a full commit id (40 lowercase hex digits)", path, i+1)
		}
	}
	return items, nil
}

// addLoosenFlag adds -loosen to a flag set.
func addLoosenFlag(fs *flag.FlagSet) *string {
	return fs.String("loosen", defaultLoosenPath, "with -base: the loosenings that the user approved")
}

// useLoosen loads the entries of loosen.json for the baseline named by baselinePath that are for this pull request ($PR_NUMBER or
// $BASE_SHA). The other entries are kept apart, so that they are warned of, and never loosen anything. Without it nothing is loosened.
func useLoosen(loosenPath, baselinePath string) error {
	resetLoosen()
	items, err := readLoosen(loosenPath)
	if err != nil {
		return err
	}
	loosenState.perFile = isBaselineDir(baselinePath)
	for _, it := range items {
		if it.File == loosenFileName(baselinePath) || (loosenState.perFile && path.Dir(it.File) == filepath.Base(baselinePath)) {
			loosenState.items = append(loosenState.items, it)
			loosenState.applies = append(loosenState.applies, it.appliesTo(os.Getenv("PR_NUMBER"), os.Getenv("BASE_SHA")))
		}
	}
	loosenState.used = make([]bool, len(loosenState.items))
	return nil
}

// loosened says whether a worse count (from -> to) is approved, and marks the entry used.
func loosened(key, metric string, from, to int) bool {
	for i, it := range loosenState.items {
		if loosenState.perFile && path.Base(it.File) != fragmentFile(keyLang(key)) {
			continue
		}
		if loosenState.applies[i] && it.key() == key && it.Metric == metric && it.From == from && it.To == to {
			loosenState.used[i] = true
			return true
		}
	}
	return false
}

// reportLoosen prints the entries that the check used, and warns of how many it did not (entries left behind after the baseline moved on).
func reportLoosen(w io.Writer) {
	unused := 0
	for i, it := range loosenState.items {
		if loosenState.used[i] {
			fmt.Fprintln(w, "  loosened (approved in scripts/bench/loosen.json):", it)
		} else {
			unused++
		}
	}
	if unused > 0 {
		fmt.Fprintf(w, "  WARNING: %d unused entries of scripts/bench/loosen.json (not matching the base and this change, or for another pull request; remove them)\n", unused)
	}
}

// loosenFileName is how an entry names a baseline that is one file: the name of the file. A directory is named by the files in it (<measure>/<lang>.json).
func loosenFileName(baselinePath string) string {
	if isBaselineDir(baselinePath) {
		return ""
	}
	return filepath.Base(baselinePath)
}

// keyLang is the language key (with ":<dir>" of a direction of the combos) that a count's key starts with: the key is told as "lang[/program][ side]".
func keyLang(key string) string {
	if i := strings.IndexAny(key, "/ "); i >= 0 {
		return key[:i]
	}
	return key
}
