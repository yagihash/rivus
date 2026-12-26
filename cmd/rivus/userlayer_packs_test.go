package main

import (
	"encoding/json"
	"fmt"
	"maps"
	"os/exec"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/yagihash/rivus/internal/model"
	"github.com/yagihash/rivus/internal/report"
)

const (
	ginContext = "(*github.com/gin-gonic/gin.Context)."
	ginModel   = userModelHead + "entries:\n"
	// what a user's file does to what the gin pack brings
	ginReplaced  = ginModel + "- function: " + ginContext + "String\n  moves: none\n"
	ginExtended  = ginModel + "- extend: " + ginContext + "DefaultQuery\n  add: {used_as: [{label: sql.statement, at: arg1}]}\n"
	ginCancelled = ginModel + "- cancel: " + ginContext + "String\n"
	xssReplaced  = "rules:\n- cancel: xss\n- rule: xss\n  pairs: [{pair: input, value_from: {any_except: [file.content]}, used_as: [{function: " + ginContext + "DefaultQuery, at: arg1}]}]\n"
	xssCancelled = "rules:\n- cancel: xss\n"
)

// userPackFiles are the rows of the table: the kind of the user's file, by what it does to a pack that comes in after
// the rules are read. want are the sinks of the findings, "function category".
var userPackFiles = []struct {
	name  string
	files map[string]string
	want  []string
}{
	{"model replaces", map[string]string{"m.yaml": ginReplaced}, []string{"File path_traversal", "Redirect open_redirect"}},
	{"model extends", map[string]string{"m.yaml": ginExtended}, []string{"Default sql_injection", "Escaped xss", "File path_traversal", "Redirect open_redirect", "String xss"}},
	{"model cancels", map[string]string{"m.yaml": ginCancelled}, []string{"File path_traversal", "Redirect open_redirect"}},
	{"rules replace", map[string]string{"r.yaml": xssReplaced}, []string{"Default xss", "File path_traversal", "Redirect open_redirect"}},
	{"rules extend", map[string]string{"r.yaml": userHidesXSS}, []string{"File path_traversal", "Redirect open_redirect", "String xss"}},
	{"rules cancel", map[string]string{"r.yaml": xssCancelled}, []string{"File path_traversal", "Redirect open_redirect"}},
	{"both formats, replaces", map[string]string{"old.yaml": userOldRun, "m.yaml": ginReplaced}, []string{"File path_traversal", "Own own", "Redirect open_redirect"}},
	{"both formats, extends", map[string]string{"old.yaml": userOldRun, "m.yaml": ginExtended}, []string{"Default sql_injection", "Escaped xss", "File path_traversal", "Own own", "Redirect open_redirect", "String xss"}},
	{"both formats, cancels", map[string]string{"old.yaml": userOldRun, "m.yaml": ginCancelled}, []string{"File path_traversal", "Own own", "Redirect open_redirect"}},
}

// userPackWorkspace is a program that uses gin (a pack added once the code is read) and validator (a replacement pack,
// added before the bodies are read), so that packs come in twice.
func userPackWorkspace(t *testing.T) *workspace {
	t.Helper()
	w := newWorkspace(t)
	w.write("go.mod", "module example.com/tmp\n\ngo 1.26\n\nrequire (\n\tgithub.com/gin-gonic/gin v1.12.0\n\tgithub.com/go-playground/validator/v10 v10.30.6\n)\n\nreplace (\n\tgithub.com/gin-gonic/gin => ./gin\n\tgithub.com/go-playground/validator/v10 => ./validator\n)\n")
	w.write("gin/go.mod", "module github.com/gin-gonic/gin\n\ngo 1.21\n")
	w.write("gin/gin.go", `package gin

type Context struct{}

func (c *Context) Query(key string) string                     { return "" }
func (c *Context) DefaultQuery(key, def string) string         { return def }
func (c *Context) String(code int, format string, values ...any) {}
func (c *Context) Redirect(code int, location string)          {}
func (c *Context) File(path string)                            {}
`)
	w.write("validator/go.mod", "module github.com/go-playground/validator/v10\n\ngo 1.21\n")
	w.write("validator/validator.go", "package validator\n\ntype Validate struct{}\n\nfunc New() *Validate { return &Validate{} }\n\nfunc (v *Validate) Struct(s any) error { return nil }\n")
	w.write("lib/lib.go", "package lib\n\nfunc Run(s string) {}\n")
	w.write("main/main.go", `package main

import (
	"html"

	"example.com/tmp/lib"
	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
)

func String(c *gin.Context)   { c.String(200, c.Query("q")) }
func Escaped(c *gin.Context)  { c.String(200, html.EscapeString(c.Query("q"))) }
func Redirect(c *gin.Context) { c.Redirect(302, c.Query("q")) }
func File(c *gin.Context)     { c.File(c.Query("q")) }
func Default(c *gin.Context)  { _ = c.DefaultQuery("a", c.Query("q")) }
func Own(c *gin.Context)      { lib.Run(c.Query("q")) }
func Valid(c *gin.Context)    { _ = validator.New().Struct(c.Query("q")) }

func main() {}
`)
	return w
}

// foundSinks are the sinks of the findings, "function category", sorted.
func foundSinks(t *testing.T, out []byte) []string {
	t.Helper()
	var rep report.Report
	if err := json.Unmarshal(out, &rep); err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, f := range rep.Findings {
		got = append(got, f.Sink.Func[strings.LastIndex(f.Sink.Func, ".")+1:]+" "+f.Category)
	}
	slices.Sort(got)
	return got
}

// The user's files of the new format take effect on a pack that comes in after the rules are read, and the rules are then
// those of a run that has the pack from the start, so its findings, uncertainties and ids are too.
func TestPacksAddedLaterAreLayeredWithUserFiles(t *testing.T) {
	t.Parallel()
	for _, c := range userPackFiles {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			w := userPackWorkspace(t)
			var paths multiFlag
			args := []string{"analyze"}
			for _, name := range slices.Sorted(maps.Keys(c.files)) {
				w.write(name, c.files[name])
				paths = append(paths, w.dir+"/"+name)
				args = append(args, "-rules", name)
			}
			if got := foundSinks(t, w.run(append(args, "./main")...)); !slices.Equal(got, c.want) {
				t.Errorf("findings %q, want %q", got, c.want)
			}

			refs := multiFlag{"builtin:gin", "builtin:validator"}
			first := &common{dir: w.dir, rules: append(slices.Clone(refs), paths...)}
			want, err := first.loadRules()
			if err != nil {
				t.Fatal(err)
			}
			later := &common{dir: w.dir, rules: paths}
			got, err := later.loadRulesBeforeRead()
			if err != nil {
				t.Fatal(err)
			}
			// in two goes, as a replacement pack and the packs of after the read come in
			for _, ref := range []string{"builtin:validator", "builtin:gin"} {
				sets, err := (&common{rules: multiFlag{ref}}).loadPacks(nil, nil)
				if err != nil {
					t.Fatal(err)
				}
				if err := later.addPackSets(got, sets); err != nil {
					t.Fatal(err)
				}
			}
			// which pack's set comes first says nothing (model.Merge), and differs: the replacement pack came in first
			for _, r := range []*model.Rules{got, want} {
				slices.SortStableFunc(r.Sets, func(a, b *model.RuleSet) int { return strings.Compare(a.Name, b.Name) })
			}
			if !reflect.DeepEqual(got, want) {
				v, w := reflect.ValueOf(*got), reflect.ValueOf(*want)
				for i := range v.NumField() {
					if f := v.Type().Field(i); f.IsExported() && !reflect.DeepEqual(v.Field(i).Interface(), w.Field(i).Interface()) {
						t.Errorf("Rules.%s differs from a run that has the packs from the start", f.Name)
					}
				}
				t.Error("the rules differ from those of a run that has the packs from the start")
			}
		})
	}
}

// query -sink of a function that a pack makes a sink already gives one finding for it, with a pack coming in on the way.
func TestQuerySinkOfPackFunctionBesideUserFiles(t *testing.T) {
	t.Parallel()
	w := userPackWorkspace(t)
	w.write("m.yaml", ginExtended)
	var got struct {
		Findings []json.RawMessage `json:"findings"`
		Sites    []json.RawMessage `json:"sites"`
	}
	out := w.run("query", "-sink", ginContext+"Redirect", "-rules", "m.yaml", "./main")
	if err := json.Unmarshal(out, &got); err != nil {
		t.Fatal(err)
	}
	if len(got.Findings) != 1 || len(got.Sites) > 1 {
		t.Errorf("query -sink: %d findings and %d sites, want one of each:\n%s", len(got.Findings), len(got.Sites), out)
	}
}

// a set of a pack that was in the rules before is there once after another comes in.
func TestPackSetsAreOnceEach(t *testing.T) {
	t.Parallel()
	w := userPackWorkspace(t)
	w.write("r.yaml", userHidesXSS)
	c := &common{dir: w.dir, rules: multiFlag{w.dir + "/r.yaml"}}
	rules, err := c.loadRulesBeforeRead()
	if err != nil {
		t.Fatal(err)
	}
	for _, ref := range []string{"builtin:validator", "builtin:gin"} {
		sets, err := (&common{rules: multiFlag{ref}}).loadPacks(nil, nil)
		if err != nil {
			t.Fatal(err)
		}
		if err := c.addPackSets(rules, sets); err != nil {
			t.Fatal(err)
		}
	}
	seen := map[string]int{}
	for _, s := range rules.Sets {
		if s.Pack != nil {
			seen[strings.TrimPrefix(s.Pack.Ref(), "builtin:")]++
		}
	}
	if !maps.Equal(seen, map[string]int{"go/gin": 1, "go/validator": 1}) {
		t.Errorf("packs %v, want each once", seen)
	}
}

// A pack that a flag leaves out stays out beside the user's files: an `extend` of a row of it brings back nothing of the pack.
func TestExcludedPackBesideUserFiles(t *testing.T) {
	t.Parallel()
	w := userPackWorkspace(t)
	w.write("m.yaml", ginExtended)
	got := foundSinks(t, w.run("analyze", "-rules-exclude", "builtin:gin", "-rules", "m.yaml", "./main"))
	if slices.ContainsFunc(got, func(s string) bool { return strings.HasSuffix(s, " sql_injection") }) {
		t.Errorf("findings %q, want none of the extended pack row", got)
	}
}

// The sets of a second layering are where those of the first were, and the flags that leave out what rivus ships hold for
// it too: the rules are those of a run that has the pack from the start.
func TestSecondLayeringKeepsOrderAndFlags(t *testing.T) {
	t.Parallel()
	for name, flags := range map[string]common{
		"no flag":                                {},
		"-no-builtin-rules":                      {noBuiltin: true},
		"-no-builtin-sources-sinks":              {noBuiltinSS: true},
		"-rules-exclude another pack":            {rulesExclude: multiFlag{"builtin:validator"}},
		"-body-replaced, a set after the user's": {bodyReplaced: multiFlag{"example.com/tmp/lib"}},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			w := userPackWorkspace(t)
			// -rules in an order that is not that of the paths, with a file of the old format between
			w.write("z.yaml", ginExtended)
			w.write("old.yaml", userOldRun)
			w.write("a.yaml", userHidesXSS)
			w.write(".rivus/rules/p.yaml", userRunIsSQL)
			paths := multiFlag{w.dir + "/z.yaml", w.dir + "/old.yaml", w.dir + "/a.yaml"}
			load := func(refs multiFlag, packsFirst bool) (*common, *model.Rules) {
				c := flags
				c.dir, c.rules = w.dir, append(slices.Clone(refs), paths...)
				read := c.loadRulesBeforeRead
				if packsFirst {
					read = c.loadRules
				}
				rules, err := read()
				if err != nil {
					t.Fatal(err)
				}
				return &c, rules
			}
			_, want := load(multiFlag{"builtin:gin"}, true)
			later, got := load(nil, false)
			sets, err := (&common{rules: multiFlag{"builtin:gin"}, noBuiltinSS: flags.noBuiltinSS}).loadPacks(nil, nil)
			if err != nil {
				t.Fatal(err)
			}
			if err := later.addPackSets(got, sets); err != nil {
				t.Fatal(err)
			}
			if flags.noBuiltinSS && len(got.Sinks["os/exec.Command"]) != 0 {
				t.Errorf("a shipped sink is there: %+v", got.Sinks["os/exec.Command"])
			}
			names := func(r *model.Rules) []string {
				var out []string
				for _, s := range r.Sets {
					out = append(out, fmt.Sprintf("%s %s %v", s.Name, s.Origin, s.From))
				}
				return out
			}
			// the pack's set is the last that came in, and before the user's ones from the start
			sortedNames := func(r *model.Rules) []string { return slices.Sorted(slices.Values(names(r))) }
			if !slices.Equal(sortedNames(got), sortedNames(want)) {
				t.Errorf("sets %q, want %q", names(got), names(want))
			}
			for _, r := range []*model.Rules{got, want} {
				slices.SortStableFunc(r.Sets, func(a, b *model.RuleSet) int { return strings.Compare(a.Name, b.Name) })
			}
			if !reflect.DeepEqual(got, want) {
				t.Error("the rules differ from those of a run that has the pack from the start")
			}
		})
	}
}

// What only a pack that comes in later shows to be wrong is said with the file's path, and a file of the project is not
// quoted.
func TestSecondLayeringErrors(t *testing.T) {
	t.Parallel()
	clash := ginModel + "- extend: " + ginContext + "File\n  add: {used_as: [{label: sql.statement, at: arg0}]}\n"
	for name, project := range map[string]bool{"a file of -rules": false, "a file of the project": true} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			w := userPackWorkspace(t)
			path, args := "mine.yaml", []string{"analyze", "-rules", "mine.yaml", "./main"}
			if project {
				path, args = ".rivus/rules/p.yaml", []string{"analyze", "./main"}
			}
			w.write(path, clash)
			cmd := exec.Command(binary, args...)
			cmd.Dir, cmd.Stdin = w.dir, noInput()
			var stderr strings.Builder
			cmd.Stderr = &stderr
			if err := cmd.Run(); err == nil {
				t.Fatal("no error")
			}
			got := stderr.String()
			want := "mine.yaml:4: E-no-current-form"
			if project {
				want = "p.yaml: the project rule file is not valid (line 4;"
				if strings.Contains(got, "sql_injection") {
					t.Errorf("the project's file is quoted: %s", got)
				}
			}
			if !strings.Contains(got, want) || strings.Contains(got, "#user") || strings.Contains(got, "#file") {
				t.Errorf("stderr %q, want %q", got, want)
			}
		})
	}
}
