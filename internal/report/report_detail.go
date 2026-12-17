package report

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/yagihash/rivus/internal/taint"
)

// Detail levels of the output.
const (
	DetailSummary = "summary" // findings without paths and snippets
	DetailSnippet = "snippet" // everything (default)
)

// DetailLevels are the detail levels: the one list that the check (ValidDetail), the help of -detail and the completion read.
var DetailLevels = []string{DetailSummary, DetailSnippet}

// ValidDetail reports whether level is a detail level.
func ValidDetail(level string) error {
	if level == "" || slices.Contains(DetailLevels, level) {
		return nil
	}
	return fmt.Errorf("unknown detail level %q (want %s)", level, strings.Join(DetailLevels, " or "))
}

// WithDetail returns a copy of the report reduced to the detail level. It
// keeps the agent's context small when only an overview is needed.
func (r *Report) WithDetail(level string) (*Report, error) {
	switch level {
	case "", DetailSnippet:
		return r, nil
	case DetailSummary:
		out := *r
		out.Sites = nil
		out.Findings = make([]*taint.Finding, len(r.Findings))
		for i, f := range r.Findings {
			c := *f
			c.Paths = nil
			c.Source.Snippet = ""
			c.Sink.Snippet = ""
			c.Uncertainties = nil
			for _, u := range f.Uncertainties {
				cu := *u
				cu.Snippet = ""
				c.Uncertainties = append(c.Uncertainties, &cu)
			}
			c.ReferenceNotes = nil
			for _, u := range f.ReferenceNotes {
				cu := *u
				cu.Snippet = ""
				c.ReferenceNotes = append(c.ReferenceNotes, &cu)
			}
			out.Findings[i] = &c
		}
		return &out, nil
	}
	return nil, fmt.Errorf("unknown detail level %q (want %s or %s)", level, DetailSummary, DetailSnippet)
}

// Save writes the report as JSON.
func (r *Report) Save(path string) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	data, err := json.MarshalIndent(r, "", "  ")
	if err != nil {
		return err
	}
	// The report holds snippets of the source: it is private (0600), and it is written to a file beside it that is moved into place
	// when it is complete (as the graph file is), so that a run that stops half way does not leave half of a JSON as the report.
	tmp, err := os.CreateTemp(filepath.Dir(path), filepath.Base(path)+".tmp-*")
	if err != nil {
		return err
	}
	name := tmp.Name()
	_, werr := tmp.Write(data)
	cerr := tmp.Close()
	if werr == nil {
		werr = cerr
	}
	if werr == nil {
		werr = os.Chmod(name, 0o600)
	}
	if werr == nil {
		werr = os.Rename(name, path)
	}
	if werr != nil {
		os.Remove(name)
	}
	return werr
}

// Load reads a saved report.
func Load(path string) (*Report, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var r Report
	if err := json.Unmarshal(data, &r); err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	if r.SchemaVersion != SchemaVersion {
		return nil, fmt.Errorf("%s: unsupported schema %q (want %q)", path, r.SchemaVersion, SchemaVersion)
	}
	return &r, nil
}
