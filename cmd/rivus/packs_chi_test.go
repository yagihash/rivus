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

// The fixed cases of the pack of chi (internal/packs/models/go-chi.yaml). The library is a stub module that a replace points to, so
// nothing is fetched; its names, signatures and the way its functions call each other are those of chi v5.5.0 (context.go).
// RouteContext takes the routing context out of the request's context, so read with the body the whole of it is tainted by the
// request, the route patterns the program wrote too. With the pack RouteContext is cut and what comes from the request is a source.

const chiStub = `package chi

import (
	"context"
	"net/http"
)

type ctxKey struct{}

type RouteParams struct{ Keys, Values []string }

type Context struct {
	RoutePath     string
	RouteMethod   string
	URLParams     RouteParams
	RoutePatterns []string
}

func URLParam(r *http.Request, key string) string { return URLParamFromCtx(r.Context(), key) }

func URLParamFromCtx(ctx context.Context, key string) string {
	if rctx := RouteContext(ctx); rctx != nil {
		return rctx.URLParam(key)
	}
	return ""
}

func RouteContext(ctx context.Context) *Context {
	val, _ := ctx.Value(ctxKey{}).(*Context)
	return val
}

func (x *Context) URLParam(key string) string {
	for k := len(x.URLParams.Keys) - 1; k >= 0; k-- {
		if x.URLParams.Keys[k] == key {
			return x.URLParams.Values[k]
		}
	}
	return ""
}
`

// chiFiles is the stub, a library that calls chi (fw) and the program of appBody.
func chiFiles(imports []string, appBody string) map[string]string {
	imp := ""
	for _, i := range imports {
		imp += "\t\"" + i + "\"\n"
	}
	return map[string]string{
		"chi/go.mod": "module github.com/go-chi/chi/v5\n\ngo 1.21\n",
		"chi/chi.go": chiStub,
		"fw/go.mod":  "module example.com/fw\n\ngo 1.21\n\nrequire github.com/go-chi/chi/v5 v5.5.0\n\nreplace github.com/go-chi/chi/v5 => ../chi\n",
		"fw/fw.go": `package fw

import (
	"net/http"

	"github.com/go-chi/chi/v5"
)

func ID(r *http.Request) string { return chi.URLParam(r, "id") }
`,
		"app/go.mod": "module example.com/app\n\ngo 1.26\n\nrequire (\n\texample.com/fw v0.0.0\n\tgithub.com/go-chi/chi/v5 v5.5.0\n)\n\n" +
			"replace example.com/fw => ../fw\n\nreplace github.com/go-chi/chi/v5 => ../chi\n",
		"app/main.go": "package main\n\nimport (\n\t\"net/http\"\n\t\"os/exec\"\n\n" + imp + ")\n\n" + appBody +
			"\nfunc main() { http.HandleFunc(\"/\", h); _ = http.ListenAndServe(\":0\", nil) }\n",
	}
}

type chiRun struct {
	sources []string // the symbols of the sources of the findings, sorted
	packs   []string
}

func analyzeChi(t *testing.T, imports []string, appBody string, args ...string) chiRun {
	t.Helper()
	root := t.TempDir()
	writeTree(t, root, chiFiles(imports, appBody))
	// the stub stands for a library that is a dependency; a directory that a replace points to is otherwise the project
	cmd := exec.Command(binary, append([]string{"analyze", "-C", filepath.Join(root, "app"), "-dep-dir", "../chi"}, args...)...)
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
			Source struct {
				Symbol string `json:"symbol"`
			} `json:"source"`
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
	var out chiRun
	for _, f := range res.Findings {
		out.sources = append(out.sources, f.Source.Symbol)
	}
	slices.Sort(out.sources)
	if res.Summary.Packs != nil {
		for _, p := range res.Summary.Packs.Loaded {
			out.packs = append(out.packs, p.Pack+":"+p.How)
		}
	}
	return out
}

const chiImport = "github.com/go-chi/chi/v5"

func chiHandler(expr string) string {
	return "func h(w http.ResponseWriter, r *http.Request) { _ = exec.Command(" + expr + ").Run() }\n"
}

// chiProgram is one program of the handlers of the cases: the body of a case is the expression that its handler runs as a
// command.
var chiProgram = casesProgram{
	write: func(t *testing.T, main string) string {
		t.Helper()
		root := t.TempDir()
		files := chiFiles(nil, "")
		files["app/main.go"] = main
		writeTree(t, root, files)
		return filepath.Join(root, "app")
	},
	file: func(_ *testing.T, n int, c packCase) string {
		return fmt.Sprintf("package main\n\nimport (\n\t\"net/http\"\n\t\"os/exec\"\n\n%[2]s)\n\n"+
			"func h%[1]d(w http.ResponseWriter, r *http.Request) { _ = exec.Command(%[3]s).Run() }\n\n"+
			"func init() { http.HandleFunc(\"/%[1]d\", h%[1]d); _ = http.ListenAndServe(\":0\", nil) }\n", n, c.imports, c.body)
	},
	// the stub stands for a library that is a dependency, as in analyzeChi
	analyze: func(t *testing.T, dir string, flags ...string) *report.Report {
		t.Helper()
		return analyzeBinary(t, dir, append([]string{"-dep-dir", "../chi"}, flags...)...)
	},
}

func TestChiPackSources(t *testing.T) {
	t.Parallel()
	cases := []struct{ name, expr, source string }{
		{"URLParam", `chi.URLParam(r, "id")`, chiImport + ".URLParam"},
		{"URLParamFromCtx", `chi.URLParamFromCtx(r.Context(), "id")`, chiImport + ".URLParamFromCtx"},
		{"Context.URLParam", `chi.RouteContext(r.Context()).URLParam("id")`, "(*" + chiImport + ".Context).URLParam"},
		{"RouteParams.Values", `chi.RouteContext(r.Context()).URLParams.Values[0]`, chiImport + ".RouteParams.Values"},
		{"Context.RoutePath", `chi.RouteContext(r.Context()).RoutePath`, chiImport + ".Context.RoutePath"},
		{"Context.RouteMethod", `chi.RouteContext(r.Context()).RouteMethod`, chiImport + ".Context.RouteMethod"},
		{"Context.URLParams as a whole", `fmt.Sprint(chi.RouteContext(r.Context()).URLParams)`, chiImport + ".Context.URLParams"},
	}
	programs := make([]packCase, len(cases))
	for i, c := range cases {
		imports := "\t\"" + chiImport + "\"\n"
		if strings.HasPrefix(c.expr, "fmt.") {
			imports += "\t\"fmt\"\n"
		}
		programs[i] = packCase{name: c.name, imports: imports, body: c.expr}
	}
	results := analyzeProgramCases(t, chiProgram, programs, nil)[0]
	for i, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			var packs, sources []string
			if s := results[i].rep.Summary.Packs; s != nil {
				for _, p := range s.Loaded {
					packs = append(packs, p.Pack+":"+string(p.How))
				}
			}
			for _, f := range results[i].findings {
				sources = append(sources, f.Source.Symbol)
			}
			if strings.Join(packs, ",") != "go/chi:auto" {
				t.Errorf("loaded %q, want go/chi:auto", packs)
			}
			// A function of chi that calls another row of the pack gives a finding for each, so only that the one of the row is there.
			if !slices.Contains(sources, c.source) {
				t.Errorf("sources %q, want %s among them", sources, c.source)
			}
		})
	}
}

func TestChiPackCutsRouteContext(t *testing.T) {
	t.Parallel()
	for _, expr := range []string{
		`chi.RouteContext(r.Context()).RoutePatterns[0]`,
	} {
		t.Run(expr, func(t *testing.T) {
			t.Parallel()
			if got := analyzeChi(t, []string{chiImport}, chiHandler(expr)); len(got.sources) != 0 {
				t.Errorf("with the pack: sources %q, want no finding", got.sources)
			}
			if got := analyzeChi(t, []string{chiImport}, chiHandler(expr), "-rules-exclude", "builtin:go/chi"); len(got.sources) == 0 {
				t.Errorf("without the pack: no finding, want the one of the request's context")
			}
		})
	}
}

func TestChiPackLoadedByUse(t *testing.T) {
	t.Parallel()
	t.Run("only a dependency calls chi", func(t *testing.T) {
		t.Parallel()
		got := analyzeChi(t, []string{"example.com/fw"}, chiHandler(`fw.ID(r)`))
		if strings.Join(got.packs, ",") != "go/chi:auto" {
			t.Errorf("loaded %q, want go/chi:auto", got.packs)
		}
		if !slices.Contains(got.sources, chiImport+".URLParam") {
			t.Errorf("sources %q, want the source of URLParam inside the dependency", got.sources)
		}
	})
	t.Run("chi is required and not used", func(t *testing.T) {
		t.Parallel()
		if got := analyzeChi(t, nil, chiHandler(`r.FormValue("id")`)); len(got.packs) != 0 {
			t.Errorf("loaded %q, want no pack", got.packs)
		}
	})
}
