package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/yagihash/rivus/internal/frontend/goir"
	"github.com/yagihash/rivus/internal/frontend/gossa"
	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/model"
	"github.com/yagihash/rivus/internal/testutil"
)

// bothForms are the embedded rule sets, and what rivus reads of them after the conversion, with the rows that are not
// converted beside it.
func bothForms(t *testing.T) (current, converted []*model.RuleSet) {
	t.Helper()
	embedded, all, read := readBack(t)
	converted = read
	for i, c := range all {
		converted = append(converted, unconverted(embedded[i], c.done))
	}
	return embedded, converted
}

// sinkFunctions are the names of the functions that have an xss finding, without their package.
func sinkFunctions(t *testing.T, findings []string) []string {
	t.Helper()
	var out []string
	for _, line := range findings {
		var f struct {
			Category string `json:"category"`
			Sink     struct {
				Func string `json:"func"`
			} `json:"sink"`
		}
		if err := json.Unmarshal([]byte(line), &f); err != nil {
			t.Fatal(err)
		}
		if f.Category == "xss" {
			out = append(out, f.Sink.Func[strings.LastIndexAny(f.Sink.Func, ".#")+1:])
		}
	}
	slices.Sort(out)
	return slices.Compact(out)
}

// when_arg_type and unless_header_set, alone and together on one row: the fixtures have writes that each condition takes
// away, writes that it does not, and writers for which it cannot be decided.
func TestConvertedHeaderAndTypeConditionsAnswerTheSame(t *testing.T) {
	current, converted := bothForms(t)
	for _, fixture := range []string{"xsscontenttype", "xsswriter"} {
		t.Run(fixture, func(t *testing.T) {
			prog, err := goir.Load(testutil.Testdata(), []string{"./cases/" + fixture}, gossa.Options{})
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
			want, wantNotes := analyzed(t, prog, code, current)
			got, gotNotes := analyzed(t, prog, code, converted)
			compareLines(t, "finding", want, got)
			compareLines(t, "uncertainty", wantNotes, gotNotes)
			functions := sinkFunctions(t, got)
			if fixture == "xsscontenttype" {
				// a function whose name ends in Q has a finding, one that does not has none
				if !slices.Contains(functions, "htmlSetQ") || slices.ContainsFunc(functions, func(f string) bool { return !strings.HasSuffix(f, "Q") }) {
					t.Errorf("functions with a finding: %v", functions)
				}
			}
			if fixture == "xsswriter" {
				// the note of a type that cannot be decided, and of a header that may be set on another response
				has := func(lines []string, text string) bool {
					return slices.ContainsFunc(lines, func(l string) bool { return strings.Contains(l, text) })
				}
				if !has(gotNotes, "was not taken as a sink") || !has(got, "made elsewhere: the Content-Type") {
					t.Error("a note of a condition that cannot be decided is missing")
				}
			}
		})
	}
}

// unless_arg_value: a constant that is in the list takes the sink away, one that is not keeps it, and so does a value
// that is not a constant.
func TestConvertedConstantConditionAnswersTheSame(t *testing.T) {
	dir := t.TempDir()
	for name, text := range map[string]string{
		"go.mod": "module example.com/app\n\ngo 1.27\n\nrequire (\n\tgithub.com/gin-gonic/gin v1.0.0\n\tgithub.com/labstack/echo/v4 v4.0.0\n)\n\n" +
			"replace (\n\tgithub.com/gin-gonic/gin => ./gin\n\tgithub.com/labstack/echo/v4 => ./echo\n)\n",
		"gin/go.mod": "module github.com/gin-gonic/gin\n\ngo 1.27\n",
		"gin/gin.go": `package gin

type Context struct{}

func (c *Context) Query(key string) string                      { return "" }
func (c *Context) Data(code int, contentType string, data []byte) {}
`,
		"echo/go.mod": "module github.com/labstack/echo/v4\n\ngo 1.27\n",
		"echo/echo.go": `package echo

type Context interface {
	QueryParam(name string) string
	Blob(code int, contentType string, b []byte) error
}
`,
		"main.go": `package main

import (
	"github.com/gin-gonic/gin"
	"github.com/labstack/echo/v4"
)

func ginJSON(c *gin.Context) { c.Data(200, "application/json; charset=utf-8", []byte(c.Query("q"))) }

func ginHTML(c *gin.Context) { c.Data(200, "text/html", []byte(c.Query("q"))) }

func ginUnread(c *gin.Context) { c.Data(200, c.Query("type"), []byte(c.Query("q"))) }

func echoJSON(c echo.Context) { c.Blob(200, "application/problem+json", []byte(c.QueryParam("q"))) }

func echoHTML(c echo.Context) { c.Blob(200, "text/html", []byte(c.QueryParam("q"))) }

func echoUnread(c echo.Context) { c.Blob(200, c.QueryParam("type"), []byte(c.QueryParam("q"))) }

func main() {}
`,
	} {
		path := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	prog, err := goir.Load(dir, []string{"."}, gossa.Options{})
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
	current, converted := bothForms(t)
	want, wantNotes := analyzed(t, prog, code, current)
	got, gotNotes := analyzed(t, prog, code, converted)
	compareLines(t, "finding", want, got)
	compareLines(t, "uncertainty", wantNotes, gotNotes)
	if f := sinkFunctions(t, got); !slices.Equal(f, []string{"echoHTML", "echoUnread", "ginHTML", "ginUnread"}) {
		t.Errorf("functions with a finding: %v", f)
	}
}

// unless_arg_entry of an argument and of a named argument. Only Dart has named arguments, so the program is what the
// Dart extractor wrote for testdata/dartcond.
func TestConvertedEntryConditionsAnswerTheSame(t *testing.T) {
	f, err := os.Open(filepath.Join("testdata", "dartcond", "app.jsonl"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	code, err := ir.Read(f)
	if err != nil {
		t.Fatal(err)
	}
	if len(code.LoadErrors) != 0 {
		t.Fatalf("load errors: %v", code.LoadErrors)
	}
	current, converted := bothForms(t)
	texts := ir.NewStreamTexts(code)
	analyze := func(sets []*model.RuleSet) (findings, uncertainties []string) {
		t.Helper()
		rules := model.Merge(sets...)
		if _, err := rules.Fit(code, nil, 0); err != nil {
			t.Fatal(err)
		}
		return analyzedProgram(t, code, texts, rules, false)
	}
	want, wantNotes := analyze(current)
	got, gotNotes := analyze(converted)
	compareLines(t, "finding", want, got)
	compareLines(t, "uncertainty", wantNotes, gotNotes)
	if f := sinkFunctions(t, got); !slices.Equal(f, []string{"argHtml", "argUnread", "foundHtml", "namedHtml", "namedUnread"}) {
		t.Errorf("functions with a finding: %v", f)
	}
}
