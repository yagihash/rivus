package main

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/yagihash/rivus/internal/frontend/goir"
	"github.com/yagihash/rivus/internal/frontend/gossa"
	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/model"
)

// loaded is the program of a module that has the one file.
func loaded(t *testing.T, source string) (*gossa.Program, *ir.Program) {
	t.Helper()
	dir := t.TempDir()
	for name, text := range map[string]string{"go.mod": "module example.com/app\n\ngo 1.27\n", "main.go": source} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	prog, err := goir.Load(dir, []string{"./..."}, gossa.Options{})
	if err != nil {
		t.Fatal(err)
	}
	if len(prog.LoadErrors) != 0 {
		t.Fatalf("load errors: %v", prog.LoadErrors)
	}
	code, err := goir.Extract(prog, goir.Options{All: true})
	if err != nil {
		t.Fatal(err)
	}
	return prog, code
}

const escapers = `package main

import (
	htmltemplate "html/template"
	"io"
	"net/http"
	"os"
	texttemplate "text/template"
)

func htmlEscaper(w http.ResponseWriter, r *http.Request) {
	io.WriteString(w, htmltemplate.JSEscaper(r.FormValue("q")))
}

func textEscaper(w http.ResponseWriter, r *http.Request) {
	io.WriteString(w, texttemplate.JSEscaper(r.FormValue("q")))
}

func escapeString(w http.ResponseWriter, r *http.Request) {
	io.WriteString(w, htmltemplate.JSEscapeString(r.FormValue("q")))
}

func inputToPath(w http.ResponseWriter, r *http.Request) {
	os.Open(htmltemplate.JSEscaper(r.FormValue("q")))
}

func fileToResponse(w http.ResponseWriter, r *http.Request) {
	data, _ := os.ReadFile("page.txt")
	io.WriteString(w, htmltemplate.JSEscaper(string(data)))
}

func fileToPath(w http.ResponseWriter, r *http.Request) {
	data, _ := os.ReadFile("page.txt")
	os.Open(htmltemplate.JSEscaper(string(data)))
}

func main() {}
`

// The escapers whose caveat a model file says as a check make the same findings, with the same ids and notes, as their
// current rows. What differs is how a step of a path and the model are called, and the label of the check that the
// value has passed, which is how JSEscapeString answers already.
func TestConvertedEscapersAnswerTheSame(t *testing.T) {
	prog, code := loaded(t, escapers)
	embedded, all, read := readBack(t)
	var rest []*model.RuleSet
	for i, c := range all {
		rest = append(rest, unconverted(embedded[i], c.done))
	}
	// no bundled row of Go reads a file as file_content, so a user's row does
	files := &model.RuleSet{Name: "files", Sources: []model.Source{{Provenance: model.Provenance{Origin: model.OriginHuman},
		Kind: model.KindCallResult, Symbol: "os.ReadFile", Labels: []string{"file_content"}}}}

	before, beforeNotes := analyzed(t, prog, code, append(slices.Clone(embedded), files))
	after, afterNotes := analyzed(t, prog, code, slices.Concat(read, rest, []*model.RuleSet{files}))
	for i, f := range before {
		for _, symbol := range []string{"html/template.JSEscaper", "text/template.JSEscaper"} {
			if strings.Contains(f, `"desc":"propagated by `+symbol+`"`) {
				f = strings.NewReplacer(
					`"desc":"propagated by `+symbol+`"`, `"desc":"sanitized by `+symbol+`"`,
					`"symbol":"`+symbol+`","role":"propagator"`, `"symbol":"`+symbol+`","role":"sanitizer"`,
					`"labels":["user_input"]`, `"labels":["js_escaped"]`,
				).Replace(f)
			}
		}
		before[i] = f
	}
	slices.Sort(before)
	compareLines(t, "finding", before, after)
	compareLines(t, "uncertainty", beforeNotes, afterNotes)

	// xss of the three handlers that write what a user sent, and the path of that and of a file
	if len(after) != 5 {
		t.Errorf("%d findings, want 5: %v", len(after), ids(t, after))
	}
	if !slices.ContainsFunc(after, func(f string) bool { return strings.Contains(f, `"labels":["file_content"]`) }) {
		t.Error("no finding of a value from a file")
	}
}

const bodies = `package main

import (
	"mime"
	"net/http"
	"os"
)

// drop loses what it is given.
func drop(s string) string { return "" }

func readBody(w http.ResponseWriter, r *http.Request) {
	os.Open(drop(r.FormValue("q")))
}

func noBody(w http.ResponseWriter, r *http.Request) {
	os.Open(mime.FormatMediaType(r.FormValue("q"), nil))
}

func main() {}
`

// A row with flows_unless_body is converted to read_anyway, and stands only where the body is not read: the project's
// own function is told by its body, and a function of a dependency that was not read by the row.
func TestConvertedRowStandsWhereTheBodyIsNotRead(t *testing.T) {
	prog, code := loaded(t, bodies)
	embedded, _, _ := readBack(t)
	for name, c := range map[string]struct {
		unlessBody bool
		want       []string // the functions that have a finding
	}{
		"unless the body is read": {true, []string{"example.com/app.noBody"}},
		"a row of every call":     {false, []string{"example.com/app.noBody", "example.com/app.readBody"}},
	} {
		t.Run(name, func(t *testing.T) {
			flow := []model.Flow{{From: "arg0", To: "result"}}
			made := madeSet("go",
				model.Propagator{Symbol: "example.com/app.drop", Flows: flow, FlowsUnlessBody: c.unlessBody},
				model.Propagator{Symbol: "mime.FormatMediaType", Flows: flow, FlowsUnlessBody: c.unlessBody})
			_, read := convertAndRead(t, []*model.RuleSet{made})
			findings, notes := analyzed(t, prog, code, slices.Concat(embedded, read))
			var got []string
			for _, f := range findings {
				for _, fn := range []string{"example.com/app.noBody", "example.com/app.readBody"} {
					if strings.Contains(f, `"symbol":"os.Open","func":"`+fn+`"`) {
						got = append(got, fn)
					}
				}
			}
			slices.Sort(got)
			if !slices.Equal(got, c.want) {
				t.Errorf("findings in %v, want %v", got, c.want)
			}
			// the row is what the dependency is told by, not the guess for a function without one
			if slices.ContainsFunc(notes, func(n string) bool { return strings.Contains(n, `"symbol":"mime.FormatMediaType"`) }) {
				t.Errorf("notes of mime.FormatMediaType: %v", notes)
			}
		})
	}
}
