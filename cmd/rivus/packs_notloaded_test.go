package main

import (
	"bytes"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// The fixed cases of summary.packs.not_loaded, used_in and reading: the modules of packs_use_test.go, analysed by the binary.

type packsResult struct {
	Loaded []struct {
		Pack          string `json:"pack"`
		UsedIn        string `json:"used_in"`
		ExampleCaller string `json:"example_caller"`
	} `json:"loaded"`
	NotLoaded []struct {
		Pack      string `json:"pack"`
		Library   string `json:"library"`
		Reason    string `json:"reason"`
		Candidate bool   `json:"candidate"`
	} `json:"not_loaded"`
	Reading struct {
		NoDeps bool `json:"no_deps"`
	} `json:"reading"`
	Excluded []string `json:"excluded"`
}

func packsSummaryOf(t *testing.T, dir string, args ...string) (*packsResult, string) {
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
			Packs *packsResult `json:"packs"`
		} `json:"summary"`
	}
	if err := json.Unmarshal(stdout.Bytes(), &res); err != nil {
		t.Fatalf("%v\n%s\n%s", err, stdout.String(), stderr.String())
	}
	if res.Summary.Packs == nil {
		return &packsResult{}, stderr.String()
	}
	return res.Summary.Packs, stderr.String()
}

func TestPacksNotLoaded(t *testing.T) {
	t.Parallel()
	const usesGin = "package main\n\nimport \"github.com/gin-gonic/gin\"\n\nfunc main() { gin.New().GET(\"/\", func(c *gin.Context) { _ = c.Query(\"q\") }) }\n"
	const usesFw = "package main\n\nimport \"example.com/fw\"\n\nfunc main() { fw.Serve() }\n"
	cases := []struct {
		name       string
		files      map[string]string
		args       []string
		workspace  bool
		loaded     string // pack:used_in:example_caller
		notLoaded  string // pack:library:reason, or ""
		stderrNote bool   // stderr says that the pack was not loaded
	}{
		{
			name: "go.work: the module is below, the project uses gin",
			files: map[string]string{
				"go.work": "go 1.21\n\nuse ./app\n",
			},
			workspace: true,
			args:      []string{"./app/..."},
			loaded:    "go/gin:project:example.com/app",
		},
		{
			name:   "gin is called by a framework that a replace puts in a directory (the project's code)",
			files:  appFiles(requireFwIndirect, usesFw),
			loaded: "go/gin:project:example.com/fw",
		},
		{
			name:       "the framework's body is not read: gin is beyond what was read",
			files:      appFiles(requireFwIndirect, usesFw),
			args:       []string{"-no-deps"},
			notLoaded:  "go/gin:github.com/gin-gonic/gin:beyond_read_depth",
			stderrNote: true,
		},
		{
			name:       "a requirement that nothing uses, a module whose go.mod is below go.work",
			files:      map[string]string{"go.work": "go 1.21\n\nuse ./app\n", "app/go.mod": "module example.com/app\n\ngo 1.21\n" + requireGin, "app/main.go": "package main\n\nfunc main() {}\n"},
			workspace:  true,
			args:       []string{"./app/..."},
			notLoaded:  "go/gin:github.com/gin-gonic/gin:no_use_in_program",
			stderrNote: true,
		},
		{
			name:       "left out by -rules-exclude: in the result, not on stderr",
			files:      appFiles(requireGin, usesGin),
			args:       []string{"-rules-exclude", "builtin:go/gin"},
			notLoaded:  "go/gin:github.com/gin-gonic/gin:excluded",
			stderrNote: false,
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			root := t.TempDir()
			writeTree(t, root, libraries())
			files := c.files
			if _, ok := files["app/go.mod"]; !ok {
				files = appFilesWith(files, requireGin, usesGin)
			}
			writeTree(t, root, files)
			dir := filepath.Join(root, "app")
			if c.workspace {
				dir = root
			}
			sum, stderr := packsSummaryOf(t, dir, c.args...)
			var loaded, notLoaded string
			if len(sum.Loaded) > 0 {
				l := sum.Loaded[0]
				loaded = l.Pack + ":" + l.UsedIn + ":" + l.ExampleCaller
			}
			if len(sum.NotLoaded) > 0 {
				n := sum.NotLoaded[0]
				notLoaded = n.Pack + ":" + n.Library + ":" + n.Reason
			}
			if loaded != c.loaded || notLoaded != c.notLoaded || len(sum.NotLoaded) > 1 {
				t.Fatalf("loaded %q not_loaded %q (%+v), want %q and %q", loaded, notLoaded, sum.NotLoaded, c.loaded, c.notLoaded)
			}
			if got := strings.Contains(stderr, "was not loaded"); got != c.stderrNote {
				t.Fatalf("stderr says not loaded: %v, want %v\n%s", got, c.stderrNote, stderr)
			}
			if c.notLoaded != "" && sum.Reading.NoDeps != (len(c.args) > 0 && c.args[0] == "-no-deps") {
				t.Fatalf("reading: %+v", sum.Reading)
			}
		})
	}
}

// appFilesWith adds the app of appFiles(requires, source) to files that do not say it (a go.work case that has no app of its own).
func appFilesWith(files map[string]string, requires, source string) map[string]string {
	out := appFiles(requires, source)
	for k, v := range files {
		out[k] = v
	}
	return out
}
