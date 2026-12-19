package main

import (
	"bytes"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"testing"
)

// The fixed cases of the choice of packs by use: modules that are made on disk (a library is a directory that a replace points to,
// so that nothing is fetched), analysed by the binary, and the packs that summary.packs says were loaded.

func writeTree(t *testing.T, root string, files map[string]string) {
	t.Helper()
	for name, body := range files {
		p := filepath.Join(root, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
}

// libraries are the modules of the fixtures: gin (the module of the pack of gin), a framework that calls gin, and sqlx (a driver
// that is only imported).
func libraries() map[string]string {
	return map[string]string{
		"gin/go.mod": "module github.com/gin-gonic/gin\n\ngo 1.21\n",
		"gin/gin.go": `package gin

type Context struct{ q string }

func (c *Context) Query(k string) string { return c.q + k }

type Engine struct{}

func New() *Engine { return &Engine{} }

func (e *Engine) GET(path string, h func(*Context)) { h(&Context{}) }
`,
		"fw/go.mod": "module example.com/fw\n\ngo 1.21\n\nrequire github.com/gin-gonic/gin v1.9.1\n\nreplace github.com/gin-gonic/gin => ../gin\n",
		"fw/fw.go": `package fw

import "github.com/gin-gonic/gin"

func Serve() { gin.New().GET("/", func(c *gin.Context) { _ = c.Query("q") }) }
`,
		"sqlx/go.mod": "module github.com/jmoiron/sqlx\n\ngo 1.21\n",
		"sqlx/sqlx.go": `package sqlx

var registered bool

func init() { registered = true }
`,
	}
}

func packsLoaded(t *testing.T, dir string, args ...string) []string {
	t.Helper()
	cmd := exec.Command(binary, append([]string{"analyze", "-C", dir}, args...)...)
	cmd.Env = append(os.Environ(), "GOPROXY=off", "GOTOOLCHAIN=local")
	var stdout, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	if err := cmd.Run(); err != nil {
		if ee, ok := err.(*exec.ExitError); !ok || ee.ExitCode() != 1 { // 1: findings
			t.Fatalf("%v\n%s", err, stderr.String())
		}
	}
	var res struct {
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
	var out []string
	if res.Summary.Packs != nil {
		for _, l := range res.Summary.Packs.Loaded {
			out = append(out, l.Pack+":"+l.How)
		}
	}
	sort.Strings(out)
	return out
}

func appFiles(requires, source string) map[string]string {
	return map[string]string{
		"app/go.mod":  "module example.com/app\n\ngo 1.21\n" + requires,
		"app/main.go": source,
	}
}

const (
	requireGin = "\nrequire github.com/gin-gonic/gin v1.9.1\n\nreplace github.com/gin-gonic/gin => ../gin\n"
	requireFw  = "\nrequire example.com/fw v0.0.0\n\nreplace example.com/fw => ../fw\n"
	// the framework needs gin at the version it asks for, and the replace of gin has to be in the module of the program
	requireFwIndirect = requireFw + "\nrequire github.com/gin-gonic/gin v1.9.1 // indirect\n\nreplace github.com/gin-gonic/gin => ../gin\n"
	requireSqlx       = "\nrequire github.com/jmoiron/sqlx v1.3.5\n\nreplace github.com/jmoiron/sqlx => ../sqlx\n"
)

func TestPacksAreChosenByUse(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name  string
		files map[string]string
		args  []string
		want  []string
	}{
		{
			// the module of the program is not at the top: go.work lists it, and no go.mod is there to read
			name: "go.work with the module below it",
			files: func() map[string]string {
				f := appFiles(requireGin, "package main\n\nimport \"github.com/gin-gonic/gin\"\n\nfunc main() { gin.New().GET(\"/\", func(c *gin.Context) { _ = c.Query(\"q\") }) }\n")
				f["go.work"] = "go 1.21\n\nuse ./app\n"
				return f
			}(),
			args: []string{"./app/..."},
			want: []string{"go/gin:auto"},
		},
		{
			// gin is an indirect requirement: the framework calls it, and the framework's body is read
			name:  "a library that only a framework calls",
			files: appFiles(requireFwIndirect, "package main\n\nimport \"example.com/fw\"\n\nfunc main() { fw.Serve() }\n"),
			want:  []string{"go/gin:auto"},
		},
		{
			// the same program, with the dependencies not read: the call into gin is in a body that is not there
			name:  "the framework's body is not read",
			files: appFiles(requireFwIndirect, "package main\n\nimport \"example.com/fw\"\n\nfunc main() { fw.Serve() }\n"),
			args:  []string{"-no-deps"},
			want:  nil,
		},
		{
			// gin is a direct requirement that nothing uses: its rows would match nothing
			name:  "a requirement that nothing uses",
			files: appFiles(requireGin, "package main\n\nfunc main() {}\n"),
			want:  nil,
		},
		{
			// a driver is only imported: its init is in the program
			name:  "a driver that is only imported",
			files: appFiles(requireSqlx, "package main\n\nimport _ \"github.com/jmoiron/sqlx\"\n\nfunc main() {}\n"),
			want:  []string{"go/sqlx:auto"},
		},
		{
			// by name, the pack is loaded whatever the program uses
			name:  "a pack by name",
			files: appFiles(requireGin, "package main\n\nfunc main() {}\n"),
			args:  []string{"-rules", "builtin:go/gin"},
			want:  []string{"go/gin:explicit"},
		},
		{
			name:  "a pack that is left out",
			files: appFiles(requireGin, "package main\n\nimport \"github.com/gin-gonic/gin\"\n\nfunc main() { gin.New() }\n"),
			args:  []string{"-rules-exclude", "builtin:go/gin"},
			want:  nil,
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			root := t.TempDir()
			writeTree(t, root, libraries())
			writeTree(t, root, c.files)
			dir := root
			if _, ok := c.files["go.work"]; !ok {
				dir = filepath.Join(root, "app")
			}
			got := packsLoaded(t, dir, c.args...)
			if strings.Join(got, ",") != strings.Join(c.want, ",") {
				t.Fatalf("loaded %v, want %v", got, c.want)
			}
		})
	}
}

// A crate that Cargo.toml renames (`web-framework = { package = "axum" }`) is the crate the extractor names in the program, axum,
// not the name the code writes: the pack of axum is loaded for it. Needs the Rust extractor (RIVUS_RUST).
func TestRustPackOfARenamedCrate(t *testing.T) {
	t.Parallel()
	bin := rustBinary(t)
	root := t.TempDir()
	writeTree(t, root, map[string]string{
		"app/Cargo.toml":  "[package]\nname = \"app\"\nversion = \"0.1.0\"\nedition = \"2021\"\n\n[workspace]\n\n[dependencies]\nweb-framework = { package = \"axum\", path = \"../axum\" }\n",
		"app/src/main.rs": "fn main() {\n    web_framework::serve(\"x\");\n}\n",
		"axum/Cargo.toml": "[package]\nname = \"axum\"\nversion = \"0.7.5\"\nedition = \"2021\"\n\n[workspace]\n",
		"axum/src/lib.rs": "pub fn serve(s: &str) -> String { s.to_string() }\n",
	})
	app := filepath.Join(root, "app")
	cmd := exec.Command(bin, app)
	cmd.Dir = app
	stream, err := cmd.Output()
	if err != nil {
		t.Fatalf("the extractor failed: %v", err)
	}
	irFile := filepath.Join(root, "app.jsonl")
	writeTree(t, root, map[string]string{"app.jsonl": string(stream)})
	if got := packsLoaded(t, app, "-ir", irFile, "-no-project-rules"); strings.Join(got, ",") != "rust/axum:auto" {
		t.Fatalf("loaded %v, want [rust/axum:auto]", got)
	}
}
