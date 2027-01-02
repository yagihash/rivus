package main

import (
	"fmt"
	"path/filepath"
	"testing"

	"github.com/yagihash/rivus/internal/report"
)

// The fixed cases of the pack of fiber (internal/packs/models/go-fiber.yaml). The library is a stub module that a replace
// points to, so nothing is fetched; the names and parameters are those of fiber v2.52.14 (ctx.go, client.go,
// middleware/proxy). As there the parsers put nothing of the context into the value they are given where the body can show
// it (they only keep the value, in state that the handlers share), and Route gives the path of the request when no route matched.

const fiberImport = "github.com/gofiber/fiber/v2"

const fiberStub = `package fiber

import (
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
)

type Ctx struct {
	request *http.Request
	route   *Route
	path    string
}

type Route struct{ Path string }

// kept is state that the handlers share: the parsers put what they are given in it, and Query reads it, as the body of fiber
// carries what one handler parses to the context of another.
var kept []interface{}

func (c *Ctx) Params(key string, defaultValue ...string) string { return c.request.PathValue(key) }
func (c *Ctx) Query(key string, defaultValue ...string) string {
	return c.request.URL.Query().Get(key) + fmt.Sprint(kept...)
}
func (c *Ctx) Get(key string, defaultValue ...string) string    { return c.request.Header.Get(key) }
func (c *Ctx) Body() []byte {
	b, _ := io.ReadAll(c.request.Body)
	return b
}

func (c *Ctx) Route() *Route {
	if c.route == nil {
		return &Route{Path: c.path}
	}
	return c.route
}

func (c *Ctx) BodyParser(out interface{}) error {
	kept = append(kept, out)
	return nil
}
func (c *Ctx) CookieParser(out interface{}) error {
	kept = append(kept, out)
	return nil
}
func (c *Ctx) ParamsParser(out interface{}) error {
	kept = append(kept, out)
	return nil
}
func (c *Ctx) QueryParser(out interface{}) error {
	kept = append(kept, out)
	return nil
}
func (c *Ctx) ReqHeaderParser(out interface{}) error {
	kept = append(kept, out)
	return nil
}

func (c *Ctx) Redirect(location string, status ...int) error              { return nil }
func (c *Ctx) RedirectBack(fallback string, status ...int) error          { return nil }
func (c *Ctx) Location(path string)                                       {}
func (c *Ctx) Format(body interface{}) error                              { return nil }
func (c *Ctx) SendString(body string) error                               { return nil }
func (c *Ctx) SendFile(file string, compress ...bool) error               { return nil }
func (c *Ctx) Download(file string, filename ...string) error             { return nil }
func (c *Ctx) SaveFile(fileheader *multipart.FileHeader, path string) error { return nil }

type Handler = func(*Ctx) error

type App struct{ handler Handler }

func New() *App { return &App{} }

func (a *App) Get(path string, h Handler) { a.handler = h }

func (a *App) Listen(addr string) error { return a.handler(&Ctx{request: &http.Request{}}) }

type Agent struct{}

func (a *Agent) SendFile(filename string, fieldname ...string) *Agent { return a }
func (a *Agent) SendFiles(filenamesAndFieldnames ...string) *Agent    { return a }

type Client struct{}

func (c *Client) Get(url string) *Agent    { return &Agent{} }
func (c *Client) Head(url string) *Agent   { return &Agent{} }
func (c *Client) Post(url string) *Agent   { return &Agent{} }
func (c *Client) Put(url string) *Agent    { return &Agent{} }
func (c *Client) Patch(url string) *Agent  { return &Agent{} }
func (c *Client) Delete(url string) *Agent { return &Agent{} }

func Get(url string) *Agent    { return &Agent{} }
func Head(url string) *Agent   { return &Agent{} }
func Post(url string) *Agent   { return &Agent{} }
func Put(url string) *Agent    { return &Agent{} }
func Patch(url string) *Agent  { return &Agent{} }
func Delete(url string) *Agent { return &Agent{} }
`

const fiberProxyStub = `package proxy

import (
	"time"

	"github.com/gofiber/fiber/v2"
)

func Do(c *fiber.Ctx, addr string) error                                       { return nil }
func DoRedirects(c *fiber.Ctx, addr string, maxRedirectsCount int) error       { return nil }
func DoDeadline(c *fiber.Ctx, addr string, deadline time.Time) error           { return nil }
func DoTimeout(c *fiber.Ctx, addr string, timeout time.Duration) error         { return nil }
func Forward(addr string) fiber.Handler                                        { return nil }
func DomainForward(hostname, addr string) fiber.Handler                        { return nil }
func BalancerForward(servers []string) fiber.Handler                           { return nil }
`

// fiberSourceOnly is the source row of the context alone: with the pack taken off, it shows what the pure row cuts.
const fiberSourceOnly = `model: test/fiber-source
language: go
entries:
  - type: "*github.com/gofiber/fiber/v2.Ctx"
    value_from: [{label: http.request, as: parameter}]
`

var fiberProgram = casesProgram{
	write: func(t *testing.T, main string) string {
		t.Helper()
		root := t.TempDir()
		writeTree(t, root, map[string]string{
			"fiber/go.mod":                    "module " + fiberImport + "\n\ngo 1.22\n",
			"fiber/fiber.go":                  fiberStub,
			"fiber/middleware/proxy/proxy.go": fiberProxyStub,
			"app/go.mod": "module example.com/app\n\ngo 1.26\n\nrequire " + fiberImport + " v2.52.14\n\n" +
				"replace " + fiberImport + " => ../fiber\n",
			"app/main.go": main,
		})
		return filepath.Join(root, "app")
	},
	file: func(_ *testing.T, n int, c packCase) string {
		return fmt.Sprintf(`package main

import (
	"os/exec"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/proxy"
)

var (
	_ = exec.Command
	_ = time.Second
	_ = proxy.Forward
)

func h%[1]d(c *fiber.Ctx) error {
	%[2]s
	return nil
}

func init() {
	a := fiber.New()
	a.Get("/u%[1]d/:id", h%[1]d)
	_ = a.Listen(":0")
}
`, n, c.body)
	},
	analyze: func(t *testing.T, dir string, flags ...string) *report.Report {
		t.Helper()
		return analyzeBinary(t, dir, append([]string{"-dep-dir", "../fiber"}, flags...)...)
	},
}

// expectFiber checks the categories of the findings of the cases, each with the pack loaded.
func expectFiber(t *testing.T, cases []packCase, categories []string) {
	t.Helper()
	results := analyzeProgramCases(t, fiberProgram, cases, nil)[0]
	for i, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			var want []string
			if categories[i] != "" {
				want = []string{categories[i]}
			}
			expectPack(t, results[i], "go/fiber:auto", want...)
		})
	}
}

func TestFiberPackSource(t *testing.T) {
	t.Parallel()
	const parsed = "var q struct{ N string }\n\t_ = c.%s(&q)\n\t_ = exec.Command(q.N).Run()"
	cases := []packCase{
		{name: "Params", body: `_ = exec.Command(c.Params("id")).Run()`},
		{name: "Query", body: `_ = exec.Command(c.Query("q")).Run()`},
		{name: "Get", body: `_ = exec.Command(c.Get("X")).Run()`},
		{name: "Body", body: `_ = exec.Command(string(c.Body())).Run()`},
		{name: "BodyParser", body: fmt.Sprintf(parsed, "BodyParser")},
		{name: "CookieParser", body: fmt.Sprintf(parsed, "CookieParser")},
		{name: "ParamsParser", body: fmt.Sprintf(parsed, "ParamsParser")},
		{name: "QueryParser", body: fmt.Sprintf(parsed, "QueryParser")},
		{name: "ReqHeaderParser", body: fmt.Sprintf(parsed, "ReqHeaderParser")},
	}
	categories := make([]string, len(cases))
	for i := range categories {
		categories[i] = "command_injection"
	}
	expectFiber(t, cases, categories)
}

// A parser fills the value from the context of its own handler: the body, which keeps the value in state that the handlers
// share, must not make the parser of one handler the source of a sink of another.
func TestFiberPackParsersStayInTheirHandler(t *testing.T) {
	t.Parallel()
	var cases []packCase
	var categories []string
	for _, m := range []string{"BodyParser", "CookieParser", "ParamsParser", "QueryParser", "ReqHeaderParser"} {
		cases = append(cases, packCase{name: "only " + m, body: fmt.Sprintf("var q struct{ N string }\n\t_ = c.%s(&q)", m)})
		categories = append(categories, "")
	}
	// one finding, whose source is the context of this handler
	cases = append(cases, packCase{name: "redirect", body: `_ = c.Redirect(c.Query("u"))`})
	categories = append(categories, "open_redirect")
	expectFiber(t, cases, categories)
}

func TestFiberPackSinks(t *testing.T) {
	t.Parallel()
	const v = `c.Query("q")`
	var cases []packCase
	var categories []string
	add := func(name, call, category string) {
		cases = append(cases, packCase{name: name, body: call})
		categories = append(categories, category)
	}
	add("Redirect", "_ = c.Redirect("+v+")", "open_redirect")
	add("RedirectBack", "_ = c.RedirectBack("+v+")", "open_redirect")
	add("Location", "c.Location("+v+")", "open_redirect")
	add("Format", "_ = c.Format("+v+")", "xss")
	add("SendString", "_ = c.SendString("+v+")", "")
	add("SendFile", "_ = c.SendFile("+v+")", "path_traversal")
	add("Download", "_ = c.Download("+v+")", "path_traversal")
	add("the name of a Download", `_ = c.Download("a", `+v+`)`, "")
	add("SaveFile", "_ = c.SaveFile(nil, "+v+")", "path_traversal")
	add("Agent.SendFile", "new(fiber.Agent).SendFile("+v+")", "path_traversal")
	add("Agent.SendFiles", `new(fiber.Agent).SendFiles("a", "b", `+v+`)`, "path_traversal")
	for _, m := range []string{"Get", "Head", "Post", "Put", "Patch", "Delete"} {
		add(m, "fiber."+m+"("+v+")", "ssrf")
		add("Client."+m, "new(fiber.Client)."+m+"("+v+")", "ssrf")
	}
	add("proxy.Do", "_ = proxy.Do(c, "+v+")", "ssrf")
	add("proxy.DoRedirects", "_ = proxy.DoRedirects(c, "+v+", 1)", "ssrf")
	add("proxy.DoDeadline", "_ = proxy.DoDeadline(c, "+v+", time.Now())", "ssrf")
	add("proxy.DoTimeout", "_ = proxy.DoTimeout(c, "+v+", time.Second)", "ssrf")
	add("proxy.Forward", "_ = proxy.Forward("+v+")", "ssrf")
	add("proxy.DomainForward", `_ = proxy.DomainForward("h", `+v+`)`, "ssrf")
	add("the host name of DomainForward", `_ = proxy.DomainForward(`+v+`, "http://a")`, "")
	add("proxy.BalancerForward", "_ = proxy.BalancerForward([]string{"+v+"})", "ssrf")
	expectFiber(t, cases, categories)
}

func TestFiberPackCutsTheRegisteredRoute(t *testing.T) {
	t.Parallel()
	programs := []packCase{{name: "Route", body: `_ = exec.Command(c.Route().Path).Run()`}}
	rules := t.TempDir()
	writeTree(t, rules, map[string]string{"source-only.yaml": fiberSourceOnly})
	results := analyzeProgramCases(t, fiberProgram, programs, nil,
		[]string{"-rules-exclude", "builtin:go/fiber", "-rules", filepath.Join(rules, "source-only.yaml")})
	expectPack(t, results[0][0], "go/fiber:auto")
	if len(results[1][0].findings) == 0 {
		t.Errorf("with the source alone: no finding, want the one the body of fiber carries")
	}
}
