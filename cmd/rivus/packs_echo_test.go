package main

import (
	"bytes"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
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
		"app/main.go":      mainGo,
		"source-only.yaml": echoSourceOnly,
	}
}

// echoApp is a program whose one handler has the body.
func echoApp(body string) string {
	return `package main

import (
	"os/exec"

	"github.com/labstack/echo/v4"
)

var _ = exec.Command

func h(c echo.Context) error {
	` + body + `
	return nil
}

func main() {
	e := echo.New()
	e.GET("/u/:id", h)
	_ = e.Start(":0")
}
`
}

type echoRun struct {
	categories []string // the categories of the sinks of the findings, sorted
	packs      []string
}

// analyzeEcho runs the program; sourceOnly replaces the pack by its source row.
func analyzeEcho(t *testing.T, mainGo string, sourceOnly bool) echoRun {
	t.Helper()
	root := t.TempDir()
	writeTree(t, root, echoFiles(mainGo))
	// The stubs are put in place by a replace to a directory, which would make them the project: they are
	// read as dependencies, as the module cache is, so that a row's body is the one of a third party.
	args := []string{"analyze", "-C", filepath.Join(root, "app"), "-dep-dir", "../echo", "-dep-dir", "../fw"}
	if sourceOnly {
		args = append(args, "-rules-exclude", "builtin:go/echo", "-rules", filepath.Join(root, "source-only.yaml"))
	}
	cmd := exec.Command(binary, args...)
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

// expectEcho runs the handler with the pack and checks the categories of the findings.
func expectEcho(t *testing.T, body string, categories ...string) {
	t.Helper()
	got := analyzeEcho(t, echoApp(body), false)
	if strings.Join(got.packs, ",") != "go/echo:auto" {
		t.Errorf("loaded %q, want go/echo:auto", got.packs)
	}
	if !slices.Equal(got.categories, categories) {
		t.Errorf("categories %q, want %q", got.categories, categories)
	}
}

func TestEchoPackSource(t *testing.T) {
	t.Parallel()
	for name, body := range map[string]string{
		"param":  `_ = exec.Command(c.Param("id")).Run()`,
		"query":  `_ = exec.Command(c.QueryParam("q")).Run()`,
		"form":   `_ = exec.Command(c.FormValue("f")).Run()`,
		"header": `_ = exec.Command(c.Request().Header.Get("X")).Run()`,
		"cookie": "ck, _ := c.Cookie(\"a\")\n\t_ = exec.Command(ck.Value).Run()",
		"bind":   "var u struct{ Name string }\n\t_ = c.Bind(&u)\n\t_ = exec.Command(u.Name).Run()",
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			expectEcho(t, body, "command_injection")
		})
	}
}

func TestEchoPackSinks(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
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
	} {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			expectEcho(t, c.body, c.categories...)
		})
	}
}

func TestEchoPackCutsWhatTheProgramRegistered(t *testing.T) {
	t.Parallel()
	for name, body := range map[string]string{
		"Path":       `_ = exec.Command(c.Path()).Run()`,
		"ParamNames": `_ = exec.Command(c.ParamNames()[0]).Run()`,
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			expectEcho(t, body)
			if got := analyzeEcho(t, echoApp(body), true); len(got.categories) == 0 {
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
		got := analyzeEcho(t, "package main\n\nimport \"example.com/fw\"\n\nfunc main() { fw.Serve() }\n", false)
		if strings.Join(got.packs, ",") != "go/echo:auto" {
			t.Errorf("loaded %q, want go/echo:auto", got.packs)
		}
	})
	t.Run("echo is required and not used", func(t *testing.T) {
		t.Parallel()
		got := analyzeEcho(t, "package main\n\nfunc main() {}\n", false)
		if len(got.packs) != 0 {
			t.Errorf("loaded %q, want no pack", got.packs)
		}
	})
}
