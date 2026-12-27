package main

import (
	"encoding/json"
	"path"
	"path/filepath"
	"strings"
	"testing"

	"github.com/yagihash/rivus/internal/testutil"
)

// testdata/go-std-models/escapers: the escaping functions of the template packages claim no xss category, so a value they
// returned still reaches an xss sink, in a context where they work (a quoted attribute, the inside of a JavaScript string) and in
// one where they do not (an unquoted attribute, a URL). Both finish as a finding with a context_dependent_sanitizer note that
// says where the function is enough; TestStdModelFixtures checks the number of findings, this checks the note.
func TestStdEscaperFixturesCarryTheNote(t *testing.T) {
	t.Parallel()
	dir := filepath.Join(testutil.Testdata(), "..", "go-std-models")
	out := runIn(t, binary, dir, nil, "analyze", "-no-builtin-sources-sinks", "-no-project-rules", "-rules", "lab.yaml", "-rules", "lab.rules.yaml", "-workers", "2", "-detail", "summary", "./escapers/...")
	var res struct {
		Findings []struct {
			Sink struct {
				Position struct{ File string } `json:"position"`
			} `json:"sink"`
			Uncertainties []struct {
				Kind   string `json:"kind"`
				Detail string `json:"detail"`
			} `json:"uncertainties"`
		} `json:"findings"`
	}
	if err := json.Unmarshal(out, &res); err != nil {
		t.Fatal(err)
	}
	if len(res.Findings) == 0 {
		t.Fatal("no findings in escapers")
	}
	for _, f := range res.Findings {
		name := path.Dir(f.Sink.Position.File)
		var detail string
		for _, u := range f.Uncertainties {
			if u.Kind == "context_dependent_sanitizer" {
				detail = u.Detail
			}
		}
		switch {
		case detail == "":
			t.Errorf("%s: no context_dependent_sanitizer note", name)
		case strings.Contains(name, "HTMLEscape") && !strings.Contains(detail, "quoted attribute value; not in an unquoted attribute"):
			t.Errorf("%s: the note does not say where HTML escaping is not enough: %q", name, detail)
		case strings.Contains(name, "JSEscape") && !strings.Contains(detail, "quoted JavaScript string"):
			t.Errorf("%s: the note does not say that the value is for a JavaScript string: %q", name, detail)
		}
	}
}
