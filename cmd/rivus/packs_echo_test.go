package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/yagihash/rivus/internal/report"
)

// The fixed cases of the pack of echo (internal/packs/models/go-echo.yaml). The library is a stub module that a replace points
// to, so nothing is fetched; the names and signatures are those of echo v4.16.6 (echo.go, context.go, context_fs.go), and as
// there Context is an interface whose implementation reads the request, the registered path and the names of the parameters.

const echoStub = `package echo

import (
	"encoding/json"
	"io"
	"net/http"
)

type Context interface {
	Request() *http.Request
	Path() string
	Param(name string) string
	ParamNames() []string
	QueryParam(name string) string
	FormValue(name string) string
	Cookie(name string) (*http.Cookie, error)
	Bind(i interface{}) error
	String(code int, s string) error
	HTML(code int, html string) error
	HTMLBlob(code int, b []byte) error
	Blob(code int, contentType string, b []byte) error
	File(file string) error
	Attachment(file string, name string) error
	Inline(file string, name string) error
	Redirect(code int, url string) error
}

type HandlerFunc func(c Context) error

type MiddlewareFunc func(next HandlerFunc) HandlerFunc

type Route struct{}

type Echo struct{ handler HandlerFunc }

func New() *Echo { return &Echo{} }

func (e *Echo) GET(path string, h HandlerFunc, m ...MiddlewareFunc) *Route {
	e.handler = h
	return &Route{}
}

// Start calls the handler with a context, as echo's router does, so that the calls on Context have an implementation. The
// context holds no request that a server got: what is tainted in it is by the source of the pack alone.
func (e *Echo) Start(address string) error { return e.handler(&context{request: &http.Request{}}) }

type context struct {
	request *http.Request
	path    string
	pnames  []string
	pvalues []string
}

func (c *context) Request() *http.Request        { return c.request }
func (c *context) Path() string                  { return c.path }
func (c *context) ParamNames() []string          { return c.pnames }
func (c *context) Param(name string) string      { return c.pvalues[0] }
func (c *context) QueryParam(name string) string { return c.request.URL.Query().Get(name) }
func (c *context) FormValue(name string) string  { return c.request.FormValue(name) }

func (c *context) Cookie(name string) (*http.Cookie, error) { return c.request.Cookie(name) }

func (c *context) Bind(i interface{}) error {
	b, err := io.ReadAll(c.request.Body)
	if err != nil {
		return err
	}
	return json.Unmarshal(b, i)
}

func (c *context) String(code int, s string) error                   { return nil }
func (c *context) HTML(code int, html string) error                  { return nil }
func (c *context) HTMLBlob(code int, b []byte) error                 { return nil }
func (c *context) Blob(code int, contentType string, b []byte) error { return nil }
func (c *context) File(file string) error                            { return nil }
func (c *context) Attachment(file string, name string) error         { return nil }
func (c *context) Inline(file string, name string) error             { return nil }
func (c *context) Redirect(code int, url string) error               { return nil }
`

const echoImport = "github.com/labstack/echo/v4"

// echoSourceOnly is the source row of the pack alone: with the pack taken off, it shows what the pure rows cut.
const echoSourceOnly = `model: test/echo-source
language: go
entries:
  - type: "github.com/labstack/echo/v4.Context"
    value_from: [{label: http.request, as: parameter}]
`

// echoFiles is the stub, a library that calls echo (fw) and the program main.go.
func echoFiles(mainGo string) map[string]string {
	return map[string]string{
		"echo/go.mod":  "module " + echoImport + "\n\ngo 1.21\n",
		"echo/echo.go": echoStub,
		"fw/go.mod":    "module example.com/fw\n\ngo 1.21\n\nrequire " + echoImport + " v4.16.6\n\nreplace " + echoImport + " => ../echo\n",
		"fw/fw.go": `package fw

import "github.com/labstack/echo/v4"

// Serve runs echo with a handler of its own: the program does not name echo.
func Serve() {
	e := echo.New()
	e.GET("/run", func(c echo.Context) error { return c.String(200, c.QueryParam("q")) })
	_ = e.Start(":0")
}
`,
		"app/go.mod": "module example.com/app\n\ngo 1.26\n\nrequire (\n\texample.com/fw v0.0.0\n\t" + echoImport + " v4.16.6\n)\n\n" +
			"replace example.com/fw => ../fw\n\nreplace " + echoImport + " => ../echo\n",
		"app/main.go": mainGo,
	}
}

// echoProgram is one program of the handlers of the cases: the body of a case is that of its handler, and each case has an
// Echo of its own.
var echoProgram = casesProgram{
	write: func(t *testing.T, main string) string {
		t.Helper()
		root := t.TempDir()
		writeTree(t, root, echoFiles(main))
		return filepath.Join(root, "app")
	},
	file: func(_ *testing.T, n int, c packCase) string {
		return fmt.Sprintf(`package main

import (
	"os/exec"

	"github.com/labstack/echo/v4"
)

var _ = exec.Command

func h%[1]d(c echo.Context) error {
	%[2]s
	return nil
}

func init() {
	e := echo.New()
	e.GET("/u%[1]d/:id", h%[1]d)
	_ = e.Start(":0")
}
`, n, c.body)
	},
	// The stubs are put in place by a replace to a directory, which would make them the project: they are
	// read as dependencies, as the module cache is, so that a row's body is the one of a third party.
	analyze: func(t *testing.T, dir string, flags ...string) *report.Report {
		t.Helper()
		return analyzeBinary(t, dir, append([]string{"-dep-dir", "../echo", "-dep-dir", "../fw"}, flags...)...)
	},
}

type echoRun struct {
	categories []string // the categories of the sinks of the findings, sorted
	packs      []string
}

// analyzeEcho runs the program.
func analyzeEcho(t *testing.T, mainGo string) echoRun {
	t.Helper()
	root := t.TempDir()
	writeTree(t, root, echoFiles(mainGo))
	// the stubs are dependencies, as in echoProgram
	cmd := exec.Command(binary, "analyze", "-C", filepath.Join(root, "app"), "-dep-dir", "../echo", "-dep-dir", "../fw")
	cmd.Env = append(os.Environ(), "GOPROXY=off", "GOTOOLCHAIN=local")
	var stdout, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	if err := cmd.Run(); err != nil {
		if ee, ok := err.(*exec.ExitError); !ok || ee.ExitCode() != 1 { // 1: findings
			t.Fatalf("%v\n%s", err, stderr.String())
		}
	}
	var res struct {
		Findings []struct {
			Category string `json:"category"`
		} `json:"findings"`
		Summary struct {
			Packs *struct {
				Loaded []struct {
					Pack string `json:"pack"`
					How  string `json:"how"`
				} `json:"loaded"`
			} `json:"packs"`
		} `json:"summary"`
	}
	if err := json.Unmarshal(stdout.Bytes(), &res); err != nil {
		t.Fatalf("%v\n%s\n%s", err, stdout.String(), stderr.String())
	}
	var out echoRun
	for _, f := range res.Findings {
		out.categories = append(out.categories, f.Category)
	}
	slices.Sort(out.categories)
	if res.Summary.Packs != nil {
		for _, p := range res.Summary.Packs.Loaded {
			out.packs = append(out.packs, p.Pack+":"+p.How)
		}
	}
	return out
}

// expectEcho checks that the pack was loaded for the case and the categories of its findings.
func expectEcho(t *testing.T, got caseResult, categories ...string) {
	t.Helper()
	expectPack(t, got, "go/echo:auto", categories...)
}

// expectPack checks that pack (its name and how it came in) is the only one loaded for the case, and the categories of its
// findings.
func expectPack(t *testing.T, got caseResult, pack string, categories ...string) {
	t.Helper()
	var packs, found []string
	if s := got.rep.Summary.Packs; s != nil {
		for _, p := range s.Loaded {
			packs = append(packs, p.Pack+":"+string(p.How))
		}
	}
	for _, f := range got.findings {
		found = append(found, string(f.Category))
	}
	slices.Sort(found)
	if strings.Join(packs, ",") != pack {
		t.Errorf("loaded %q, want %s", packs, pack)
	}
	if !slices.Equal(found, categories) {
		t.Errorf("categories %q, want %q", found, categories)
	}
}

func TestEchoPackSource(t *testing.T) {
	t.Parallel()
	programs := []packCase{
		{name: "param", body: `_ = exec.Command(c.Param("id")).Run()`},
		{name: "query", body: `_ = exec.Command(c.QueryParam("q")).Run()`},
		{name: "form", body: `_ = exec.Command(c.FormValue("f")).Run()`},
		{name: "header", body: `_ = exec.Command(c.Request().Header.Get("X")).Run()`},
		{name: "cookie", body: "ck, _ := c.Cookie(\"a\")\n\t_ = exec.Command(ck.Value).Run()"},
		{name: "bind", body: "var u struct{ Name string }\n\t_ = c.Bind(&u)\n\t_ = exec.Command(u.Name).Run()"},
	}
	results := analyzeProgramCases(t, echoProgram, programs, nil)[0]
	for i, c := range programs {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			expectEcho(t, results[i], "command_injection")
		})
	}
}

func TestEchoPackSinks(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name, body string
		categories []string
	}{
		{"HTML", `_ = c.HTML(200, c.QueryParam("q"))`, []string{"xss"}},
		{"HTMLBlob", `_ = c.HTMLBlob(200, []byte(c.QueryParam("q")))`, []string{"xss"}},
		{"Blob as HTML", `_ = c.Blob(200, "text/html", []byte(c.QueryParam("q")))`, []string{"xss"}},
		{"Blob as JSON", `_ = c.Blob(200, "application/json", []byte(c.QueryParam("q")))`, nil},
		{"Blob as video", `_ = c.Blob(200, "video/mp4", []byte(c.QueryParam("q")))`, nil},
		{"Blob as CSS", `_ = c.Blob(200, "text/css; charset=utf-8", []byte(c.QueryParam("q")))`, []string{"css_injection"}},
		{"Blob of an unknown type", `_ = c.Blob(200, c.QueryParam("t"), []byte(c.QueryParam("q")))`, []string{"xss"}},
		{"Blob as text", `_ = c.Blob(200, "text/plain", []byte(c.QueryParam("q")))`, nil},
		{"String", `_ = c.String(200, c.QueryParam("q"))`, nil},
		{"Redirect", `_ = c.Redirect(302, c.QueryParam("u"))`, []string{"open_redirect"}},
		{"File", `_ = c.File(c.QueryParam("f"))`, []string{"path_traversal"}},
		{"Attachment", `_ = c.Attachment(c.QueryParam("f"), "n")`, []string{"path_traversal"}},
		{"the name of an Attachment", `_ = c.Attachment("a", c.QueryParam("n"))`, nil},
		{"Inline", `_ = c.Inline(c.QueryParam("f"), "n")`, []string{"path_traversal"}},
	}
	programs := make([]packCase, len(cases))
	for i, c := range cases {
		programs[i] = packCase{name: c.name, body: c.body}
	}
	results := analyzeProgramCases(t, echoProgram, programs, nil)[0]
	for i, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			expectEcho(t, results[i], c.categories...)
		})
	}
}

func TestEchoPackCutsWhatTheProgramRegistered(t *testing.T) {
	t.Parallel()
	programs := []packCase{
		{name: "Path", body: `_ = exec.Command(c.Path()).Run()`},
		{name: "ParamNames", body: `_ = exec.Command(c.ParamNames()[0]).Run()`},
	}
	rules := t.TempDir()
	writeTree(t, rules, map[string]string{"source-only.yaml": echoSourceOnly})
	results := analyzeProgramCases(t, echoProgram, programs, nil,
		[]string{"-rules-exclude", "builtin:go/echo", "-rules", filepath.Join(rules, "source-only.yaml")})
	for i, c := range programs {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			expectEcho(t, results[0][i])
			if len(results[1][i].findings) == 0 {
				t.Errorf("with the source alone: no finding, want the one the body of echo carries")
			}
		})
	}
}

func TestEchoPackLoadedByUse(t *testing.T) {
	t.Parallel()
	// what a sink of a dependency would find is not listed: that the pack is read is what is seen
	t.Run("only a dependency calls echo", func(t *testing.T) {
		t.Parallel()
		got := analyzeEcho(t, "package main\n\nimport \"example.com/fw\"\n\nfunc main() { fw.Serve() }\n")
		if strings.Join(got.packs, ",") != "go/echo:auto" {
			t.Errorf("loaded %q, want go/echo:auto", got.packs)
		}
	})
	t.Run("echo is required and not used", func(t *testing.T) {
		t.Parallel()
		got := analyzeEcho(t, "package main\n\nfunc main() {}\n")
		if len(got.packs) != 0 {
			t.Errorf("loaded %q, want no pack", got.packs)
		}
	})
}
