package main

import (
	"encoding/json"
	"flag"
	"maps"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/yagihash/rivus/internal/model"
	"github.com/yagihash/rivus/internal/report"
)

const (
	userModelHead = "model: example/app\nlanguage: go\n"
	userRunIsSQL  = userModelHead + "entries:\n- function: example.com/tmp/lib.Run\n  used_as: [{label: sql.statement, at: arg0}]\n"
	userOldRun    = "sinks:\n  - {symbol: example.com/tmp/lib.Run, category: own}\n"
	userHidesXSS  = "rules:\n- extend: xss\n  add: {not_reported_when_checked: [html.escaped]}\n"
	userTokWeb    = userModelHead + "entries:\n- function: example.com/tmp/lib.Token\n  value_from: [{label: http.request, at: result}]\n"
	userTokFile   = userModelHead + "entries:\n- function: example.com/tmp/lib.Token\n  value_from: [{label: file.content, at: result}]\n"
)

func userLayerWorkspace(t *testing.T) *workspace {
	t.Helper()
	w := newWorkspace(t)
	w.write("lib/lib.go", "package lib\n\nfunc Run(s string) {}\nfunc Token() string { return \"\" }\n")
	w.write("main/main.go", `package main

import (
	"fmt"
	"html"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"

	"example.com/tmp/lib"
)

func XSS(w http.ResponseWriter, r *http.Request) { fmt.Fprint(w, html.EscapeString(r.FormValue("q"))) }
func Cmd(r *http.Request)                        { exec.Command(r.FormValue("c")) }
func Cleaned(r *http.Request)                    { os.Open(filepath.Clean(r.FormValue("p"))) }
func Own(r *http.Request)                        { lib.Run(r.FormValue("q")) }
func Tok()                                       { exec.Command(lib.Token()) }
func Based()                                     { lib.Run(filepath.Base("x")) }

func main() {}
`)
	return w
}

// found are the functions that hold the sink of a finding, sorted.
func found(t *testing.T, out []byte) []string {
	t.Helper()
	var rep report.Report
	if err := json.Unmarshal(out, &rep); err != nil {
		t.Fatal(err)
	}
	got := map[string]bool{}
	for _, f := range rep.Findings {
		got[f.Sink.Func[strings.LastIndex(f.Sink.Func, ".")+1:]] = true
	}
	return slices.Sorted(maps.Keys(got))
}

// The user's files of the new format are layered with what rivus ships: they add to it, hide with it, cancel and replace.
func TestUserFilesLayeredWithBuiltin(t *testing.T) {
	t.Parallel()
	w := userLayerWorkspace(t)
	for _, c := range []struct {
		name  string
		files map[string]string
		flags []string
		want  []string
	}{
		{name: "no file", want: []string{"Cleaned", "Cmd", "XSS"}},
		{name: "a function that is not shipped", files: map[string]string{"m.yaml": userRunIsSQL}, want: []string{"Cleaned", "Cmd", "Own", "XSS"}},
		{name: "a rule names a function", files: map[string]string{"r.yaml": "rules:\n- rule: own_exec\n  pairs: [{pair: input, value_from: {any_except: [file.content]}, used_as: [{function: example.com/tmp/lib.Run, at: arg0}]}]\n"}, want: []string{"Cleaned", "Cmd", "Own", "XSS"}},
		{name: "extend hides what was checked", files: map[string]string{"r.yaml": userHidesXSS}, want: []string{"Cleaned", "Cmd"}},
		{name: "extend that hides nothing here", files: map[string]string{"r.yaml": "rules:\n- extend: path_traversal\n  add: {not_reported_when_checked: [html.escaped]}\n"}, want: []string{"Cleaned", "Cmd", "XSS"}},
		{name: "cancel a rule", files: map[string]string{"r.yaml": "rules:\n- cancel: command_injection\n"}, want: []string{"Cleaned", "XSS"}},
		{name: "cancel a function", files: map[string]string{"m.yaml": userModelHead + "entries:\n- cancel: os/exec.Command\n"}, want: []string{"Cleaned", "XSS"}},
		{name: "replace a function", files: map[string]string{"m.yaml": userModelHead + "entries:\n- function: path/filepath.Clean\n  moves: none\n"}, want: []string{"Cmd", "XSS"}},
		{name: "a file named as a shipped one", files: map[string]string{"go-stdlib.yaml": userRunIsSQL, "default-rules.yaml": userHidesXSS}, want: []string{"Cleaned", "Cmd", "Own"}},
		{name: "both formats", files: map[string]string{"old.yaml": userOldRun, "r.yaml": userHidesXSS}, want: []string{"Cleaned", "Cmd", "Own"}},
		{name: "a label of the user's", files: map[string]string{
			"m.yaml": userModelHead + "labels: {value_from: [{name: acme/tok.x, means: x}]}\nentries:\n- function: example.com/tmp/lib.Token\n  value_from: [{label: acme/tok.x, at: result}]\n",
			"r.yaml": "rules:\n- extend: command_injection\n  add: {to_pair: {input: {value_from: [{label: acme/tok.x}]}}}\n",
		}, want: []string{"Cleaned", "Cmd", "Tok", "XSS"}},
		{name: "a row of the user's without the shipped sinks", files: map[string]string{"m.yaml": userRunIsSQL}, flags: []string{"-no-builtin-sources-sinks"}, want: nil},
		{name: "extend of a shipped row without the shipped sinks", files: map[string]string{"m.yaml": userModelHead + "entries:\n- extend: path/filepath.Base\n  add: {value_from: [{label: cli.argument, at: result}]}\n- function: example.com/tmp/lib.Run\n  used_as: [{label: sql.statement, at: arg0}]\n"}, flags: []string{"-no-builtin-sources-sinks"}, want: []string{"Based"}},
		{name: "a use that extend adds to a shipped row, without the shipped sinks", files: map[string]string{"src.yaml": userTokWeb, "ext.yaml": userModelHead + "entries:\n- extend: os/exec.Command\n  add: {used_as: [{label: sql.statement, at: arg0}]}\n"}, flags: []string{"-no-builtin-sources-sinks"}, want: []string{"Tok"}},
		{name: "a use of the user's own row in place of a shipped one, without the shipped sinks", files: map[string]string{"src.yaml": userTokWeb, "own.yaml": userModelHead + "entries:\n- function: os/exec.Command\n  used_as: [{label: sql.statement, at: arg0}]\n"}, flags: []string{"-no-builtin-sources-sinks"}, want: []string{"Tok"}},
		{name: "a shipped rule names the user's row, without the shipped sinks", files: map[string]string{"src.yaml": userTokFile, "none.yaml": userModelHead + "entries:\n- function: os/exec.Command\n  moves: none\n"}, flags: []string{"-no-builtin-sources-sinks"}, want: nil},
		{name: "a rule of the user's names a shipped function, without the shipped sinks", files: map[string]string{"src.yaml": userTokWeb, "r.yaml": "rules:\n- rule: own_exec\n  pairs: [{pair: input, value_from: {any_except: [file.content]}, used_as: [{function: os/exec.Command, at: arg0}]}]\n"}, flags: []string{"-no-builtin-sources-sinks"}, want: []string{"Tok"}},
		{name: "without the shipped rules", files: map[string]string{"m.yaml": userModelHead + "entries:\n- function: example.com/tmp/lib.Token\n  value_from: [{label: http.request, at: result}]\n", "r.yaml": "rules:\n- rule: own_exec\n  pairs: [{pair: input, value_from: {any_except: [file.content]}, used_as: [{function: os/exec.Command, at: arg0}]}]\n"}, flags: []string{"-no-builtin-rules"}, want: []string{"Tok"}},
	} {
		t.Run(c.name, func(t *testing.T) {
			args := append([]string{"analyze"}, c.flags...)
			for _, name := range slices.Sorted(maps.Keys(c.files)) {
				w.write(c.name+"/"+name, c.files[name])
				args = append(args, "-rules", c.name+"/"+name)
			}
			if got := found(t, w.run(append(args, "./main")...)); !slices.Equal(got, c.want) {
				t.Errorf("findings in %v, want %v", got, c.want)
			}
		})
	}
}

// A pack that the files of the new format were not layered with is not added past them: the run fails. The files of the
// old format alone do as before.
func TestPackAddedBesideUserFiles(t *testing.T) {
	shipPacks(t, teleSinkPack)
	project := writeTeleProject(t, "v1.2.0")
	writeTree(t, project, map[string]string{"new.yaml": userRunIsSQL, "old.yaml": userOldRun})
	analyze := func(args ...string) (*report.Report, error) {
		fs := flag.NewFlagSet("analyze", flag.ContinueOnError)
		o := &analyzeOpts{}
		o.register(fs)
		if err := fs.Parse(append([]string{"-C", project}, args...)); err != nil {
			t.Fatal(err)
		}
		return o.analyze([]string{"./..."})
	}
	const ref = "go/tele"
	if _, err := analyze("-rules", filepath.Join(project, "new.yaml")); err == nil || !strings.Contains(err.Error(), "the pack "+ref+" is added after the rules are read") {
		t.Errorf("new format: %v, want an error that names the pack", err)
	}
	for name, args := range map[string][]string{
		"old format":    {"-rules", filepath.Join(project, "old.yaml")},
		"pack left out": {"-rules", filepath.Join(project, "new.yaml"), "-rules-exclude", ref},
	} {
		rep, err := analyze(args...)
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		if l, _ := packOf(rep, ref); (l != nil) != (name == "old format") {
			t.Errorf("%s: loaded %v", name, l != nil)
		}
	}
}

// A shipped pack that -rules names is layered with the user's files where no code is read; where code is, it is added
// after the read, which fails as for any other pack.
func TestUserFilesBesideNamedPack(t *testing.T) {
	t.Parallel()
	w := userLayerWorkspace(t)
	w.write("r.yaml", "rules:\n- rule: own_html\n  pairs: [{pair: input, value_from: {any_except: [file.content]}, used_as: [{label: html.response_body}]}]\n")
	c := &common{dir: w.dir, rules: multiFlag{"builtin:gin", filepath.Join(w.dir, "r.yaml")}}
	rules, err := c.loadRules()
	if err != nil {
		t.Fatal(err)
	}
	const sink = "(*github.com/gin-gonic/gin.Context).String"
	if !slices.ContainsFunc(rules.Sinks[sink], func(s model.Sink) bool { return s.Category == "own_html" }) {
		t.Errorf("sinks of %s: %+v, want one of the user's rule", sink, rules.Sinks[sink])
	}
	cmd := exec.Command(binary, "analyze", "-rules", "builtin:gin", "-rules", "r.yaml", "./main")
	cmd.Dir, cmd.Stdin = w.dir, noInput()
	if out, err := cmd.CombinedOutput(); err == nil || !strings.Contains(string(out), "the pack go/gin is added after the rules are read") {
		t.Errorf("analyze with a named pack: %v\n%s", err, out)
	}
}

// query reads the user's files as analyze does.
func TestUserFilesInQuery(t *testing.T) {
	t.Parallel()
	w := userLayerWorkspace(t)
	w.write("m.yaml", userRunIsSQL)
	var got struct {
		Findings []json.RawMessage `json:"findings"`
		Sites    []json.RawMessage `json:"sites"`
	}
	if err := json.Unmarshal(w.run("query", "-sink", "example.com/tmp/lib.Run", "-rules", "m.yaml", "./main"), &got); err != nil {
		t.Fatal(err)
	}
	if len(got.Findings) != 1 {
		t.Errorf("query -sink: %d findings and %d sites, want one finding", len(got.Findings), len(got.Sites))
	}
}

// What is wrong in a file of the project is said without its content; a file of neither format gets the errors of the
// new one.
func TestUserFileErrors(t *testing.T) {
	t.Parallel()
	w := userLayerWorkspace(t)
	fail := func(args ...string) string {
		cmd := exec.Command(binary, append(append([]string{"analyze"}, args...), "./main")...)
		cmd.Dir, cmd.Stdin = w.dir, noInput()
		var stderr strings.Builder
		cmd.Stderr = &stderr
		if err := cmd.Run(); err == nil {
			t.Errorf("%v: no error", args)
		}
		return stderr.String()
	}
	w.write("typo.yaml", "sinkz: []\n")
	if got := fail("-rules", "typo.yaml"); !strings.Contains(got, "typo.yaml:1: E-missing-field: the file is not one of a model file and a rule file") {
		t.Errorf("neither format: %s", got)
	}
	// the second error is of the two files together, and is made when the shipped rows are lowered or layered
	for name, content := range map[string]string{
		"a file alone":  userModelHead + "secretkey: 1\nentries: []\n",
		"with the rest": userModelHead + "entries:\n- extend: secretkey.Nothing\n  add: {moves: [{from: arg0, to: result}]}\n",
	} {
		w.write(".rivus/rules/p.yaml", content)
		got := fail()
		if !strings.Contains(got, "p.yaml: the project rule file is not valid (line ") || strings.Contains(got, "secretkey") {
			t.Errorf("%s: %s", name, got)
		}
		// the error of a file of -rules, which is wrong without the project's, is said whole
		w.write("mine.yaml", userModelHead+"mykey: 1\nentries: []\n")
		if got := fail("-rules", "mine.yaml"); !strings.Contains(got, "mykey") || strings.Contains(got, "secretkey") {
			t.Errorf("%s beside -rules: %s", name, got)
		}
	}
	// an error of the two together, reported at the file of -rules, names the project's file
	row := userModelHead + "entries:\n- function: secretkey.F\n  moves: none\n"
	w.write(".rivus/rules/p.yaml", row)
	w.write("mine.yaml", row)
	if got := fail("-rules", "mine.yaml"); !strings.Contains(got, "p.yaml: the project rule file is not valid (run it") || strings.Contains(got, "secretkey") {
		t.Errorf("clash with the project's: %s", got)
	}
	// what is wrong with a flag is not said to be wrong with the project's file
	w.write(".rivus/rules/p.yaml", userRunIsSQL)
	c := &common{dir: w.dir, rulesExclude: []string{"builtin:nope"}}
	if _, err := c.loadRules(); err == nil || !strings.Contains(err.Error(), "no such pack") {
		t.Errorf("a pack that is not there: %v", err)
	}
}

// -no-builtin-sources-sinks takes what is shipped out of the user's sets too, which the report does not call left out.
func TestUserSetsAreNotNamedAsLeftOut(t *testing.T) {
	t.Parallel()
	w := userLayerWorkspace(t)
	w.write("none.yaml", userModelHead+"entries:\n- function: os/exec.Command\n  moves: none\n")
	c := &common{dir: w.dir, rules: multiFlag{filepath.Join(w.dir, "none.yaml")}, noBuiltinSS: true}
	rules, err := c.loadRules()
	if err != nil {
		t.Fatal(err)
	}
	if got := rules.Sinks["os/exec.Command"]; len(got) != 0 {
		t.Errorf("sinks of os/exec.Command: %+v, want none", got)
	}
	users := 0
	for _, rs := range c.bundles.all {
		if rs.From == model.FromUser {
			users++
			if rs.SourcesSinksLeftOut {
				t.Errorf("%s says that its sources and sinks are left out", rs.Name)
			}
		}
	}
	if users != 1 {
		t.Errorf("%d sets of the user's, want 1", users)
	}
}

// The layering knows the user's files by number: every error and every set that names one says its path.
func TestUserFilesAreNamedByPath(t *testing.T) {
	t.Parallel()
	w := userLayerWorkspace(t)
	load := func(files ...string) (*model.Rules, error) {
		c := &common{dir: w.dir, rules: multiFlag{}}
		for _, f := range files {
			c.rules = append(c.rules, filepath.Join(w.dir, f))
		}
		return c.loadRules()
	}
	// two files with a row for one function: the second is the one that is wrong
	w.write("a.yaml", userRunIsSQL)
	w.write("b.yaml", userRunIsSQL)
	_, err := load("b.yaml", "a.yaml")
	if want := filepath.Join(w.dir, "a.yaml") + ":4: E-duplicate-row"; err == nil || !strings.Contains(err.Error(), want) || strings.Contains(err.Error(), "#file") {
		t.Errorf("error %v, want %s", err, want)
	}
	// a declaration with no reason of its own names its file
	w.write("tele.yaml", userModelHead+"library: {module: example.com/tele}\nbodies: {default: replaced_by_rows}\nentries:\n- function: example.com/tele.Tag\n  moves: none\n")
	w.write("r.yaml", userHidesXSS)
	rules, err := load("tele.yaml", "r.yaml")
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(w.dir, "tele.yaml")
	if len(rules.Declared) != 1 || rules.Declared[0].Source != path || rules.Declared[0].Reason != "bodies of "+path+" says replaced_by_rows" {
		t.Errorf("declarations %+v, want one of %s", rules.Declared, path)
	}
}
