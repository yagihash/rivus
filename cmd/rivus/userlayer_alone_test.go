package main

import (
	"encoding/json"
	"slices"
	"strings"
	"testing"

	"github.com/yagihash/rivus/internal/report"
	"github.com/yagihash/rivus/internal/taint"
)

// An `extend` does what the same rule of the old format does, whatever flag leaves out the row that it adds to: the
// findings and their ids are the same. -no-builtin-sources-sinks leaves out the bundled sources and sinks alone.
func TestUserExtendBesideFlags(t *testing.T) {
	t.Parallel()
	const (
		gin = "(*github.com/gin-gonic/gin.Context)."
		// what every case has: a source and a sink of the user's, in the old format
		base = "ruleset: base\nsources:\n  - {symbol: example.com/tmp/lib.Token, kind: call_result, labels: [user_input]}\n" +
			"sinks:\n  - {symbol: example.com/tmp/lib.Run, category: own}\n"
	)
	extend := func(target, add string) string {
		return userModelHead + "entries:\n- extend: " + target + "\n  add: " + add + "\n"
	}
	source := func(target string) (string, string) {
		return extend(target, "{value_from: [{label: http.request, at: result}]}"),
			"ruleset: o\nsources:\n  - {symbol: '" + target + "', kind: call_result, labels: [user_input]}\n"
	}
	// a use of the user's own, which a rule of the user's takes: it takes every value, as a sink of the old format does
	// without `accepts`
	sink := func(target, at, n string) (string, string) {
		return userModelHead + "labels: {used_as: [{name: acme/sink.own, means: x}]}\nentries:\n- extend: " + target + "\n  add: {used_as: [{label: acme/sink.own, at: " + at + "}]}\n",
			"ruleset: o\nsinks:\n  - {symbol: '" + target + "', category: added, args: [" + n + "]}\n"
	}
	move := func(target, from string) (string, string) {
		return extend(target, "{moves: [{from: "+from+", to: result}]}"),
			"ruleset: o\npropagators:\n  - {symbol: '" + target + "', flows: [{from: " + from + ", to: result}]}\n"
	}
	// A check covers a move, so the addition says one; a sanitizer of the old format without flows means the arguments
	// (and the receiver) to the result.
	check := func(target string, from ...string) (string, string) {
		var moves []string
		for _, f := range from {
			moves = append(moves, "{from: "+f+", to: result}")
		}
		return extend(target, "{moves: ["+strings.Join(moves, ", ")+"], adds_check: [{label: checked.for_every_rule, at: result}]}"),
			"ruleset: o\nsanitizers:\n  - {symbol: '" + target + "', drops: ['*']}\n"
	}
	pair := func(target, at, n string) (string, string) {
		return "rules:\n- extend: sql_injection\n  add: {pairs: [{pair: own, value_from: [{label: \"*\"}], used_as: [{function: '" + target + "', at: " + at + "}]}]}\n",
			"ruleset: o\nsinks:\n  - {symbol: '" + target + "', category: sql_injection, args: [" + n + "]}\n"
	}
	w := userPackWorkspace(t)
	w.write("lib/lib.go", "package lib\n\nfunc Run(s string) {}\nfunc Token() string { return \"\" }\n")
	w.write("gin/gin.go", "package gin\n\ntype Context struct{}\n\nfunc (c *Context) Param(key string) string             { return \"\" }\nfunc (c *Context) DefaultQuery(key, def string) string { return def }\nfunc (c *Context) File(path string)                    {}\n")
	w.write("main/main.go", `package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"example.com/tmp/lib"
	"github.com/gin-gonic/gin"
)

func Getenv()                      { lib.Run(os.Getenv("X")) }
func Arg0()                        { exec.Command(lib.Token()) }
func Arg1()                        { exec.Command("x", lib.Token()) }
func Suffix()                      { lib.Run(strings.TrimSuffix("x", lib.Token())) }
func Base()                        { lib.Run(filepath.Base(lib.Token())) }
func First()                       { d, _ := filepath.Split(lib.Token()); lib.Run(d) }
func Second()                      { _, f := filepath.Split(lib.Token()); lib.Run(f) }
func Param(c *gin.Context)         { lib.Run(c.Param("p")) }
func Written(c *gin.Context)       { c.File(lib.Token()) }
func Key(c *gin.Context)           { lib.Run(c.DefaultQuery(lib.Token(), "")) }
func Checked(c *gin.Context)       { lib.Run(c.Param(lib.Token())) }
func Fallback(c *gin.Context)      { _ = c.DefaultQuery("a", lib.Token()) }
func Def(c *gin.Context)           { lib.Run(c.DefaultQuery("a", lib.Token())) }

func main() {}
`)
	w.write("base.yaml", base)
	w.write("added.yaml", "rules:\n- rule: added\n  pairs: [{pair: input, value_from: [{label: \"*\"}], used_as: [{label: acme/sink.own}]}]\n")
	run := func(t *testing.T, rules string, flags []string) []string {
		t.Helper()
		args := append([]string{"analyze"}, flags...)
		args = append(args, "-rules", "base.yaml")
		if rules != "" {
			w.write(strings.ReplaceAll(t.Name(), "/", "_")+".yaml", rules)
			args = append(args, "-rules", strings.ReplaceAll(t.Name(), "/", "_")+".yaml")
			if strings.Contains(rules, "acme/sink.own") {
				args = append(args, "-rules", "added.yaml")
			}
		}
		var rep report.Report
		if err := json.Unmarshal(w.run(append(args, "./main")...), &rep); err != nil {
			t.Fatal(err)
		}
		var got []string
		for _, f := range rep.Findings {
			got = append(got, f.Sink.Func[strings.LastIndex(f.Sink.Func, ".")+1:]+" "+f.Category+" "+f.ID)
		}
		slices.Sort(got)
		return got
	}
	standard := [][]string{nil, {"-no-builtin-rules"}, {"-no-builtin-sources-sinks"}}
	pack := [][]string{nil, {"-rules-exclude", "builtin:gin"}, {"-no-builtin-rules"}, {"-no-builtin-sources-sinks"}}
	type shape struct {
		name     string
		new, old string
		flags    [][]string
		in       string // the function of the program that the case is about
		found    bool   // whether there is a finding in it
	}
	var shapes []shape
	add := func(name string, flags [][]string, in string, found bool, n, o string) {
		shapes = append(shapes, shape{name, n, o, flags, in, found})
	}
	n, o := source("os.Getenv")
	add("source", standard, "Getenv", true, n, o)
	n, o = sink("os/exec.Command", "arg1", "1")
	add("sink", standard, "Arg1 added", true, n, o)
	n, o = move("strings.TrimSuffix", "arg1")
	add("moves", standard, "Suffix", true, n, o)
	n, o = check("path/filepath.Base", "args")
	add("check with moves", [][]string{{"-no-builtin-rules"}}, "Base", false, n, o)
	n, o = pair("strings.TrimSuffix", "arg1", "1")
	add("pair of a rule", standard, "Suffix sql_injection", true, n, o)
	n, o = source(gin + "Param")
	add("source on a pack", pack, "Param", true, n, o)
	n, o = sink(gin+"DefaultQuery", "arg1", "1")
	add("sink on a pack", pack, "Fallback added", true, n, o)
	n, o = move(gin+"DefaultQuery", "arg0")
	add("moves on a pack", pack, "Key", true, n, o)
	n, o = check(gin+"Param", "args", "recv")
	add("check with moves on a pack", [][]string{{"-rules-exclude", "builtin:gin"}, {"-no-builtin-rules"}}, "Checked", false, n, o)
	n, o = pair(gin+"DefaultQuery", "arg0", "0")
	add("pair of a rule on a pack", pack, "Key sql_injection", true, n, o)

	for _, c := range shapes {
		for _, flags := range c.flags {
			t.Run(strings.ReplaceAll(c.name+" "+strings.Join(flags, " "), "/", "_"), func(t *testing.T) {
				got, want := run(t, c.new, flags), run(t, c.old, flags)
				if !slices.Equal(got, want) {
					t.Errorf("new format:\n%q\nold:\n%q", got, want)
				}
				// the case is about something: without this, two empty reports would agree
				in := slices.ContainsFunc(want, func(f string) bool { return strings.HasPrefix(f, c.in+" ") })
				if in != c.found {
					t.Errorf("a finding in %s: %v, want %v (%q)", c.in, in, c.found, want)
				}
			})
		}
	}

	// A check that no move stands beside is not applied where the flag took the bundled move: the call is as though
	// nothing was said of it, so the value reaches every result that it reaches without the `extend`. The old format
	// hides it.
	for _, c := range []struct {
		target, at string
		flags      []string
		more       []string // the functions that only the new format has a finding in
		unread     bool     // whether the body of the function is not read, so that the report notes the call
	}{
		{"path/filepath.Base", "result", []string{"-no-builtin-rules"}, []string{"Base"}, true},
		{"path/filepath.Split", "result0", []string{"-no-builtin-rules"}, []string{"First", "Second"}, true},
		{"path/filepath.Split", "result1", []string{"-no-builtin-rules"}, []string{"First", "Second"}, true},
		{gin + "DefaultQuery", "result", []string{"-rules-exclude", "builtin:gin"}, []string{"Def"}, false},
		{gin + "DefaultQuery", "result", []string{"-no-builtin-rules"}, []string{"Def"}, false},
	} {
		t.Run(strings.ReplaceAll("check alone "+c.target+" "+c.at+" "+strings.Join(c.flags, " "), "/", "_"), func(t *testing.T) {
			_, old := check(c.target)
			// the sanitizer of the old format takes the value out of every result
			alone := extend(c.target, "{adds_check: [{label: checked.for_every_rule, at: "+c.at+"}]}")
			got, want := run(t, alone, c.flags), run(t, old, c.flags)
			var more []string
			for _, f := range got {
				if !slices.Contains(want, f) {
					more = append(more, f[:strings.Index(f, " ")])
				}
			}
			if !slices.Equal(more, c.more) || len(got) != len(want)+len(c.more) {
				t.Errorf("findings that the old format does not have: %q, want %q\nnew: %q\nold: %q", more, c.more, got, want)
			}
			if without := run(t, "", c.flags); !slices.Equal(got, without) {
				t.Errorf("with the check:\n%q\nwithout the extend:\n%q", got, without)
			}
			if !c.unread {
				return
			}
			w.write("alone.yaml", alone)
			var rep report.Report
			args := append(append([]string{"analyze"}, c.flags...), "-rules", "base.yaml", "-rules", "alone.yaml", "./main")
			if err := json.Unmarshal(w.run(args...), &rep); err != nil {
				t.Fatal(err)
			}
			if !slices.ContainsFunc(rep.Uncertainties, func(u *taint.Uncertainty) bool {
				return u.Kind == taint.KindUnmodeledLibraryCall && u.Symbol == c.target
			}) {
				t.Errorf("no note of the call of %s", c.target)
			}
		})
	}

	// Additions split over two files: each file has its share of the row, and neither is refused for what stands on a
	// move of the other.
	for _, c := range []struct{ target, a, b string }{
		{"path/filepath.Split", "{adds_check: [{label: checked.for_every_rule, at: result0}]}", "{moves: [{from: arg0, to: result0}]}"},
		{"path/filepath.Split", "{adds_check: [{label: checked.for_every_rule, at: result0}], moves: [{from: arg0, to: result0}]}", "{moves: [{from: arg0, to: result1}]}"},
		{"strings.Cut", "{reorders: true}", "{moves: [{from: arg0, to: result0}]}"},
		{"strings.Cut", "{shared_fields: [0, 1]}", "{moves: [{from: arg0, to: result0}]}"},
		{"strings.Cut", "{value_from: [{label: store.read, at: result}]}", "{moves: [{from: arg0, to: result0}]}"},
		{"strconv.Atoi", "{numeric_moves: [{from: arg0, to: result0}]}", "{moves: [{from: arg0, to: result1}]}"},
	} {
		t.Run(strings.ReplaceAll("two files "+c.target+" "+c.a, "/", "_"), func(t *testing.T) {
			w.write("first.yaml", extend(c.target, c.a))
			w.write("second.yaml", extend(c.target, c.b))
			w.run("analyze", "-no-builtin-rules", "-rules", "base.yaml", "-rules", "first.yaml", "-rules", "second.yaml", "./main")
		})
	}

	// A sink of the user's in the category of a shipped one of the same function: the shipped place does not stay with it.
	t.Run("a use beside a shipped use of one rule, -no-builtin-sources-sinks", func(t *testing.T) {
		got := run(t, extend("os/exec.Command", "{used_as: [{label: process.program, at: arg1}]}"), []string{"-no-builtin-sources-sinks"})
		var in []string
		for _, f := range got {
			if name, rest, _ := strings.Cut(f, " "); strings.HasPrefix(rest, "command_injection ") {
				in = append(in, name)
			}
		}
		if !slices.Equal(in, []string{"Arg1"}) {
			t.Errorf("command_injection in %q, want Arg1 alone", in)
		}
	})
	// And a source of the user's beside a shipped one of the same function: the shipped label does not stay with it.
	t.Run("a source beside a shipped source, -no-builtin-sources-sinks", func(t *testing.T) {
		const metadata = "google.golang.org/grpc/metadata.FromIncomingContext"
		w.write("args.yaml", extend(metadata, "{value_from: [{label: file.content, at: result}]}"))
		c := &common{dir: w.dir, noBuiltinSS: true, rules: multiFlag{"builtin:go/grpc", w.dir + "/args.yaml"}}
		rules, err := c.loadRules()
		if err != nil {
			t.Fatal(err)
		}
		var labels []string
		for _, set := range rules.Sets {
			for _, src := range set.Sources {
				if src.Symbol == metadata {
					labels = append(labels, src.Labels...)
				}
			}
		}
		if !slices.Equal(labels, []string{"file_content"}) {
			t.Errorf("labels of %s: %q, want the user's alone", metadata, labels)
		}
	})
}
