package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/yagihash/rivus/internal/model"
	"github.com/yagihash/rivus/internal/model/builtin"
	"github.com/yagihash/rivus/internal/modelfile"
	"github.com/yagihash/rivus/internal/taint"
	"github.com/yagihash/rivus/internal/testutil"
)

// The commands in the files of the skill (skills/rivus-usage/) are run against testdata/go, so that an example that does not work
// (a flag that is gone, a path that is wrong, an exit code that changed) fails here.
//
// How an example is written: a fenced block whose first line is "```sh example" (the attributes follow, separated by spaces):
//
//	exit=N         the exit code that every command of the block must end with (default 0)
//	needs=dart     the block is run only where RIVUS_DART is set (make test, CI), and is skipped by the short tests; needs=rust likewise (RIVUS_RUST)
//
// Each line of the block is one command that starts with "rivus " (no pipe, no quote: the line is split at the spaces), run in order
// from testdata/go. Empty lines and lines that start with # are left out. A fenced block of the language sh without the word
// "example" is an error: a command that is shown must be one that is run (the other blocks are written as ```text).
//
// A model file or a rule file that is shown is written as "```yaml example". The test reads the blocks of one document together, as the
// files of a user (a rule file may use a label that a model file beside it declares); a block of yaml without "example" is an error too.

// skillExample is one block of commands.
type skillExample struct {
	file     string // the path of the file, relative to the skill directory
	line     int    // the line of the fence
	exit     int
	needs    string
	commands [][]string
	yaml     string // the text of a model file or a rule file (then there is no command)
}

const skillDir = "../../skills/rivus-usage"

// parseSkillExamples reads the examples of a Markdown text. It stops with an error for a block that is not written as the rules above say.
func parseSkillExamples(file, text string) ([]skillExample, error) {
	var out []skillExample
	lines := strings.Split(text, "\n")
	for i := 0; i < len(lines); i++ {
		fence := strings.TrimSpace(lines[i])
		if !strings.HasPrefix(fence, "```") || fence == "```" {
			if fence == "```" {
				// a block with no language: skip to its end so that its content is not taken for a fence
				for i++; i < len(lines) && strings.TrimSpace(lines[i]) != "```"; i++ {
				}
			}
			continue
		}
		if strings.HasPrefix(fence, "````") {
			return nil, fmt.Errorf("%s:%d: a fence of four or more backticks is not read by this test; write ```", file, i+1)
		}
		info := strings.Fields(strings.TrimPrefix(fence, "```"))
		start := i + 1
		end := start
		for end < len(lines) && strings.TrimSpace(lines[end]) != "```" {
			end++
		}
		if end == len(lines) {
			return nil, fmt.Errorf("%s:%d: the block is not closed", file, i+1)
		}
		body := lines[start:end]
		i = end
		if info[0] == "yaml" {
			if len(info) != 2 || info[1] != "example" {
				return nil, fmt.Errorf("%s:%d: a block of yaml must be written ```yaml example (it is read as a model or rule file), or as ```text", file, start)
			}
			if strings.TrimSpace(strings.Join(body, "\n")) == "" {
				return nil, fmt.Errorf("%s:%d: the block of yaml example is empty", file, start)
			}
			out = append(out, skillExample{file: file, line: start, yaml: strings.Join(body, "\n")})
			continue
		}
		if info[0] != "sh" && info[0] != "bash" && info[0] != "shell" {
			continue
		}
		ex := skillExample{file: file, line: start}
		if len(info) < 2 || info[1] != "example" {
			return nil, fmt.Errorf("%s:%d: a block of %s must be written ```%s example (and be run), or as ```text", file, start, info[0], info[0])
		}
		for _, a := range info[2:] {
			k, v, _ := strings.Cut(a, "=")
			switch k {
			case "exit":
				n, err := strconv.Atoi(v)
				if err != nil {
					return nil, fmt.Errorf("%s:%d: exit=%q is not a number", file, start, v)
				}
				ex.exit = n
			case "needs":
				if v != "dart" && v != "rust" {
					return nil, fmt.Errorf("%s:%d: needs=%q: dart or rust", file, start, v)
				}
				ex.needs = v
			default:
				return nil, fmt.Errorf("%s:%d: the attribute %q is not known (exit=N, needs=dart|rust)", file, start, a)
			}
		}
		for j, l := range body {
			l = strings.TrimSpace(l)
			if l == "" || strings.HasPrefix(l, "#") {
				continue
			}
			if strings.ContainsAny(l, "|;&<>$`'\"") {
				return nil, fmt.Errorf("%s:%d: %q: no pipe, quote or variable in an example (a command is split at the spaces)", file, start+j+1, l)
			}
			w := strings.Fields(l)
			if w[0] != "rivus" || len(w) < 2 {
				return nil, fmt.Errorf("%s:%d: %q: a command of an example starts with \"rivus <command>\"", file, start+j+1, l)
			}
			ex.commands = append(ex.commands, w[1:])
		}
		if len(ex.commands) == 0 {
			return nil, fmt.Errorf("%s:%d: the example has no command", file, start)
		}
		out = append(out, ex)
	}
	return out, nil
}

// skillFiles are the Markdown files of the skill.
func skillFiles(t *testing.T) []string {
	t.Helper()
	var files []string
	err := filepath.WalkDir(skillDir, func(p string, d os.DirEntry, err error) error {
		if err == nil && !d.IsDir() && strings.HasSuffix(p, ".md") {
			files = append(files, p)
		}
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	return files
}

func TestParseSkillExamples(t *testing.T) {
	t.Parallel()
	text := "text\n```sh example exit=11\n# a comment\nrivus skill check x\n\nrivus sites ./...\n```\n\n```text\nnot run\n```\n```\nplain\n```\n```sh example needs=dart\nrivus analyze -lang dart .\n```\n"
	got, err := parseSkillExamples("f.md", text)
	if err != nil {
		t.Fatal(err)
	}
	y, err := parseSkillExamples("f.md", "```yaml example\nrules: []\n```\n")
	if err != nil || len(y) != 1 || y[0].yaml != "rules: []" {
		t.Fatalf("yaml: %+v %v", y, err)
	}
	if len(got) != 2 || got[0].exit != 11 || len(got[0].commands) != 2 || got[1].needs != "dart" || got[1].commands[0][0] != "analyze" {
		t.Fatalf("got %+v", got)
	}
	for name, bad := range map[string]string{
		"sh without example":   "```sh\nrivus sites\n```\n",
		"not closed":           "```sh example\nrivus sites\n",
		"not rivus":            "```sh example\nls\n```\n",
		"pipe":                 "```sh example\nrivus sites | head\n```\n",
		"quote":                "```sh example\nrivus sites \"a b\"\n```\n",
		"empty":                "```sh example\n# nothing\n```\n",
		"unknown attribute":    "```sh example nope=1\nrivus sites\n```\n",
		"bad exit":             "```sh example exit=x\nrivus sites\n```\n",
		"bad needs":            "```sh example needs=go\nrivus sites\n```\n",
		"yaml without example": "```yaml\nsinks: []\n```\n",
		"empty yaml":           "```yaml example\n\n```\n",
		"bash without example": "```bash\nrivus sites\n```\n",
		"shell not rivus":      "```shell example\nls\n```\n",
		"four backticks":       "````sh example\nrivus sites\n````\n",
	} {
		if _, err := parseSkillExamples("f.md", bad); err == nil {
			t.Errorf("%s: no error", name)
		}
	}
}

// TestSkillExamples runs every example of the skill. A run that picked up no example fails: a change of the way an example is written
// must not make the test pass by running nothing.
func TestSkillExamples(t *testing.T) {
	t.Parallel()
	var all []skillExample
	for _, f := range skillFiles(t) {
		data, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		rel, _ := filepath.Rel(skillDir, f)
		exs, err := parseSkillExamples(rel, string(data))
		if err != nil {
			t.Fatal(err)
		}
		all = append(all, exs...)
	}
	if len(all) == 0 {
		t.Fatal("no example was found in " + skillDir)
	}
	yamls := map[string][]modelfile.File{}
	for _, ex := range all {
		if ex.yaml != "" {
			yamls[ex.file] = append(yamls[ex.file], modelfile.File{Name: fmt.Sprintf("%s:%d", ex.file, ex.line), Data: []byte(ex.yaml)})
		}
	}
	for doc, files := range yamls {
		t.Run(doc+":yaml", func(t *testing.T) {
			if err := loadUserFiles(files); err != nil {
				t.Fatal(err)
			}
		})
	}
	for _, ex := range all {
		if ex.yaml != "" {
			continue
		}
		t.Run(fmt.Sprintf("%s:%d", ex.file, ex.line), func(t *testing.T) {
			switch ex.needs {
			case "dart":
				if os.Getenv("RIVUS_DART") == "" {
					skipOrFail(t, "RIVUS_DART")
				}
			case "rust":
				if os.Getenv("RIVUS_RUST") == "" {
					skipOrFail(t, "RIVUS_RUST")
				}
			}
			// the graph files of index go to the cache of the run (TestMain sets RIVUS_CACHE_DIR), not to the user's
			for _, c := range ex.commands {
				cmd := exec.Command(binary, c...)
				cmd.Dir = testutil.Testdata()
				out, err := cmd.CombinedOutput()
				code := 0
				if ee, ok := err.(*exec.ExitError); ok {
					code = ee.ExitCode()
				} else if err != nil {
					t.Fatalf("rivus %s: %v", strings.Join(c, " "), err)
				}
				if code != ex.exit {
					t.Fatalf("rivus %s: exit %d, the example says %d\n%s", strings.Join(c, " "), code, ex.exit, firstBytes(out, 2000))
				}
			}
		})
	}
}

// loadUserFiles reads files as the command line reads those of a user: the format, the files together with what rivus ships, and the
// rule sets of the analysis made of them.
func loadUserFiles(files []modelfile.File) error {
	y, err := builtin.Layer(files, modelfile.Options{})
	if err != nil {
		return err
	}
	sets, err := y.Load()
	if err != nil {
		return err
	}
	for _, f := range files {
		rs, err := y.UserRuleSet(f.Name)
		if err != nil {
			return err
		}
		sets = append(sets, rs)
	}
	return model.Merge(sets...).Validate()
}

func firstBytes(b []byte, n int) []byte {
	if len(b) > n {
		return b[:n]
	}
	return b
}

// TestSkillKindsTableCoversKinds holds that the table of the kinds of uncertainty in references/output.md has a row for every kind of taint.Kinds.
func TestSkillKindsTableCoversKinds(t *testing.T) {
	t.Parallel()
	data, err := os.ReadFile(filepath.Join(skillDir, "references", "output.md"))
	if err != nil {
		t.Fatal(err)
	}
	// only the table of the section "uncertainty": the tables of the other sections have words in backquotes too
	_, sec, ok := strings.Cut(string(data), "\n## uncertainty\n")
	if !ok {
		t.Fatal("references/output.md has no section \"## uncertainty\"")
	}
	sec, _, _ = strings.Cut(sec, "\n## ")
	listed := map[string]bool{}
	for _, l := range strings.Split(sec, "\n") {
		if !strings.HasPrefix(l, "| `") {
			continue
		}
		cell, _, _ := strings.Cut(strings.TrimPrefix(l, "|"), "|")
		for _, w := range strings.Split(cell, "`") {
			listed[w] = true
		}
	}
	for _, k := range taint.Kinds {
		if !listed[k.Kind] {
			t.Errorf("references/output.md has no row for the kind %q (add it to the table; internal/taint/kinds.go has the sentence)", k.Kind)
		}
	}
	// the sentences too: the table of the document is taint.KindsTable() as it is
	if !strings.Contains(sec, taint.KindsTable()) {
		t.Error("the table of the kinds in references/output.md is not taint.KindsTable() (copy it from internal/taint/kinds.go: the header, the order and each sentence)")
	}
}

// TestSkillReferencesExist holds that every file that SKILL.md points to (references/<name>.md) is there, and that every file of references/ is pointed to.
func TestSkillReferencesExist(t *testing.T) {
	t.Parallel()
	data, err := os.ReadFile(filepath.Join(skillDir, "SKILL.md"))
	if err != nil {
		t.Fatal(err)
	}
	pointed := map[string]bool{}
	for _, w := range strings.FieldsFunc(string(data), func(r rune) bool { return strings.ContainsRune(" `|()\n,、。", r) }) {
		if strings.HasPrefix(w, "references/") && strings.HasSuffix(w, ".md") {
			pointed[w] = true
			if _, err := os.Stat(filepath.Join(skillDir, w)); err != nil {
				t.Errorf("SKILL.md points to %s: %v", w, err)
			}
		}
	}
	files, _ := filepath.Glob(filepath.Join(skillDir, "references", "*.md"))
	for _, f := range files {
		if rel := "references/" + filepath.Base(f); !pointed[rel] {
			t.Errorf("%s is not pointed to by SKILL.md", rel)
		}
	}
	if len(pointed) == 0 {
		t.Error("SKILL.md points to no file of references/")
	}
}
