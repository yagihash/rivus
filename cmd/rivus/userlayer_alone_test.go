package main

import (
	"encoding/json"
	"slices"
	"strings"
	"testing"

	"github.com/yagihash/rivus/internal/report"
	"github.com/yagihash/rivus/internal/taint"
)

// An `extend` does what the same rule of the old format did, whatever flag leaves out the row that it adds to: the
// findings and their ids are the same. -no-builtin-sources-sinks leaves out the bundled sources and sinks alone.
func TestUserExtendBesideFlags(t *testing.T) {
	t.Parallel()
	const (
		gin = "(*github.com/gin-gonic/gin.Context)."
		// what every case has: a source and a sink of the user's
		base = "model: test/base\nlanguage: go\nlabels: {used_as: [{name: acme/sink.base, means: x}]}\nentries:\n" +
			"- function: example.com/tmp/lib.Token\n  value_from: [{label: http.request, at: result}]\n" +
			"- function: example.com/tmp/lib.Run\n  used_as: [{label: acme/sink.base, at: args}]\n"
		baseRules = "rules:\n- rule: own\n  pairs: [{pair: input, value_from: [{label: \"*\"}], used_as: [{label: acme/sink.base}]}]\n"
	)
	extend := func(target, add string) string {
		return userModelHead + "entries:\n- extend: " + target + "\n  add: " + add + "\n"
	}
	source := func(target string) string {
		return extend(target, "{value_from: [{label: http.request, at: result}]}")
	}
	// a use of the user's own, which a rule of the user's takes: it takes every value
	sink := func(target, at string) string {
		return userModelHead + "labels: {used_as: [{name: acme/sink.own, means: x}]}\nentries:\n- extend: " + target + "\n  add: {used_as: [{label: acme/sink.own, at: " + at + "}]}\n"
	}
	move := func(target, from string) string {
		return extend(target, "{moves: [{from: "+from+", to: result}]}")
	}
	// A check covers a move, so the addition says one.
	check := func(target string, from ...string) string {
		var moves []string
		for _, f := range from {
			moves = append(moves, "{from: "+f+", to: result}")
		}
		return extend(target, "{moves: ["+strings.Join(moves, ", ")+"], adds_check: [{label: checked.for_every_rule, at: result}]}")
	}
	pair := func(target, at string) string {
		return "rules:\n- extend: sql_injection\n  add: {pairs: [{pair: own, value_from: [{label: \"*\"}], used_as: [{function: '" + target + "', at: " + at + "}]}]}\n"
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
	w.write("base.rules.yaml", baseRules)
	w.write("added.yaml", "rules:\n- rule: added\n  pairs: [{pair: input, value_from: [{label: \"*\"}], used_as: [{label: acme/sink.own}]}]\n")
	run := func(t *testing.T, rules string, flags []string) []string {
		t.Helper()
		args := append([]string{"analyze"}, flags...)
		args = append(args, "-rules", "base.yaml", "-rules", "base.rules.yaml")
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
		name  string
		rows  string
		flags [][]string
		in    string // the function of the program that the case is about
		found bool   // whether there is a finding in it
	}
	var shapes []shape
	add := func(name string, flags [][]string, in string, found bool, rows string) {
		shapes = append(shapes, shape{name, rows, flags, in, found})
	}
	add("source", standard, "Getenv", true, source("os.Getenv"))
	add("sink", standard, "Arg1 added", true, sink("os/exec.Command", "arg1"))
	add("moves", standard, "Suffix", true, move("strings.TrimSuffix", "arg1"))
	add("check with moves", [][]string{{"-no-builtin-rules"}}, "Base", false, check("path/filepath.Base", "args"))
	add("pair of a rule", standard, "Suffix sql_injection", true, pair("strings.TrimSuffix", "arg1"))
	add("source on a pack", pack, "Param", true, source(gin+"Param"))
	add("sink on a pack", pack, "Fallback added", true, sink(gin+"DefaultQuery", "arg1"))
	add("moves on a pack", pack, "Key", true, move(gin+"DefaultQuery", "arg0"))
	add("check with moves on a pack", [][]string{{"-rules-exclude", "builtin:gin"}, {"-no-builtin-rules"}}, "Checked", false, check(gin+"Param", "args", "recv"))
	add("pair of a rule on a pack", pack, "Key sql_injection", true, pair(gin+"DefaultQuery", "arg0"))

	for _, c := range shapes {
		for _, flags := range c.flags {
			t.Run(strings.ReplaceAll(c.name+" "+strings.Join(flags, " "), "/", "_"), func(t *testing.T) {
				got, want := run(t, c.rows, flags), oldResult(t)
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
			// the sanitizer of the old format took the value out of every result
			alone := extend(c.target, "{adds_check: [{label: checked.for_every_rule, at: "+c.at+"}]}")
			got, want := run(t, alone, c.flags), oldResult(t)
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
			args := append(append([]string{"analyze"}, c.flags...), "-rules", "base.yaml", "-rules", "base.rules.yaml", "-rules", "alone.yaml", "./main")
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
			w.run("analyze", "-no-builtin-rules", "-rules", "base.yaml", "-rules", "base.rules.yaml", "-rules", "first.yaml", "-rules", "second.yaml", "./main")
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
		c := withRead(common{dir: w.dir, noBuiltinSS: true, rules: multiFlag{"builtin:go/grpc", w.dir + "/args.yaml"}})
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

// oldFindings are the findings, "function category id", that the rows of these cases written in the old rule-file format gave.
var oldFindings = map[string]string{
	"Arg0/command_injection": "Arg0 command_injection f1:7559205f1d9a02add91b",
	"Arg1/added":             "Arg1 added f1:b5d6d9ebe78f48cb6adb",
	"Arg1/command_injection": "Arg1 command_injection f1:3855820c5651a187c2f9",
	"Base":                   "Base own f1:6f907f4239b442cb2297",
	"Checked":                "Checked own f1:2fd24dca19dd63110f07",
	"Checked#2":              "Checked own f1:df7b3138529315be84f5",
	"Def":                    "Def own f1:0692fd4350ca66ef12a8",
	"Def#2":                  "Def own f1:249960a871363169e2d5",
	"Def/added":              "Def added f1:0da63eb505a604b9fed6",
	"Fallback/added":         "Fallback added f1:404e0abee76cfc46e28d",
	"First":                  "First own f1:1db58de3a3391f6cd522",
	"Getenv":                 "Getenv own f1:c976fe22a23eb9ff1181",
	"Key":                    "Key own f1:4bc3d28c5430f11158fb",
	"Key#2":                  "Key own f1:e44b1cd5ba47bf5e018e",
	"Key/sql_injection":      "Key sql_injection f1:7d499182b062ac14dc41",
	"Param":                  "Param own f1:1c0ce879371984073850",
	"Param#2":                "Param own f1:6285ef092059004a728a",
	"Second":                 "Second own f1:b3f5cd82b047bacf6abf",
	"Suffix":                 "Suffix own f1:81c9f8728d1f835d6d79",
	"Suffix/sql_injection":   "Suffix sql_injection f1:50db5b749a1dbcc056c5",
	"Written/path_traversal": "Written path_traversal f1:f82d4fd2829d4c31241e",
}

// oldResults name, for each case, which of oldFindings the old format gave.
var oldResults = map[string]string{
	"source_":                                                   "Arg0/command_injection Arg1/command_injection Base Checked Def Def#2 First Getenv Key Param#2 Second Written/path_traversal",
	"source_-no-builtin-rules":                                  "Base Def First Getenv Second Suffix",
	"source_-no-builtin-sources-sinks":                          "Base Def First Getenv Second",
	"sink_":                                                     "Arg0/command_injection Arg1/added Arg1/command_injection Base Checked Def Def#2 First Key Param#2 Second Written/path_traversal",
	"sink_-no-builtin-rules":                                    "Arg1/added Base Def First Second Suffix",
	"sink_-no-builtin-sources-sinks":                            "Arg1/added Base Def First Second",
	"moves_":                                                    "Arg0/command_injection Arg1/command_injection Base Checked Def Def#2 First Key Param#2 Second Suffix Written/path_traversal",
	"moves_-no-builtin-rules":                                   "Base Def First Second Suffix",
	"moves_-no-builtin-sources-sinks":                           "Base Def First Second Suffix",
	"check_with_moves_-no-builtin-rules":                        "Def First Second Suffix",
	"pair_of_a_rule_":                                           "Arg0/command_injection Arg1/command_injection Base Checked Def Def#2 First Key Param#2 Second Suffix/sql_injection Written/path_traversal",
	"pair_of_a_rule_-no-builtin-rules":                          "Base Def First Second Suffix Suffix/sql_injection",
	"pair_of_a_rule_-no-builtin-sources-sinks":                  "Base Def First Second Suffix/sql_injection",
	"source_on_a_pack_":                                         "Arg0/command_injection Arg1/command_injection Base Checked Checked#2 Def Def#2 First Key Param Param#2 Second Written/path_traversal",
	"source_on_a_pack_-rules-exclude_builtin:gin":               "Arg0/command_injection Arg1/command_injection Base Checked#2 Def First Param Second",
	"source_on_a_pack_-no-builtin-rules":                        "Base Checked#2 Def First Param Second Suffix",
	"source_on_a_pack_-no-builtin-sources-sinks":                "Base Checked#2 Def First Param Second",
	"sink_on_a_pack_":                                           "Arg0/command_injection Arg1/command_injection Base Checked Def/added Def Def#2 Fallback/added First Key Param#2 Second Written/path_traversal",
	"sink_on_a_pack_-rules-exclude_builtin:gin":                 "Arg0/command_injection Arg1/command_injection Base Def/added Def Fallback/added First Second",
	"sink_on_a_pack_-no-builtin-rules":                          "Base Def/added Def Fallback/added First Second Suffix",
	"sink_on_a_pack_-no-builtin-sources-sinks":                  "Base Def/added Def Fallback/added First Second",
	"moves_on_a_pack_":                                          "Arg0/command_injection Arg1/command_injection Base Checked Def Def#2 First Key Key#2 Param#2 Second Written/path_traversal",
	"moves_on_a_pack_-rules-exclude_builtin:gin":                "Arg0/command_injection Arg1/command_injection Base Def First Key#2 Second",
	"moves_on_a_pack_-no-builtin-rules":                         "Base Def First Key#2 Second Suffix",
	"moves_on_a_pack_-no-builtin-sources-sinks":                 "Base Def First Key#2 Second",
	"check_with_moves_on_a_pack_-rules-exclude_builtin:gin":     "Arg0/command_injection Arg1/command_injection Base Def First Second",
	"check_with_moves_on_a_pack_-no-builtin-rules":              "Base Def First Second Suffix",
	"pair_of_a_rule_on_a_pack_":                                 "Arg0/command_injection Arg1/command_injection Base Checked Def Def#2 First Key Key/sql_injection Param#2 Second Written/path_traversal",
	"pair_of_a_rule_on_a_pack_-rules-exclude_builtin:gin":       "Arg0/command_injection Arg1/command_injection Base Def First Key/sql_injection Second",
	"pair_of_a_rule_on_a_pack_-no-builtin-rules":                "Base Def First Key/sql_injection Second Suffix",
	"pair_of_a_rule_on_a_pack_-no-builtin-sources-sinks":        "Base Def First Key/sql_injection Second",
	"check_alone_path_filepath.Base_result_-no-builtin-rules":   "Def First Second Suffix",
	"check_alone_path_filepath.Split_result0_-no-builtin-rules": "Base Def Suffix",
	"check_alone_path_filepath.Split_result1_-no-builtin-rules": "Base Def Suffix",
	"check_alone_(*github.com_gin-gonic_gin.Context).DefaultQuery_result_-rules-exclude_builtin:gin": "Arg0/command_injection Arg1/command_injection Base First Second",
	"check_alone_(*github.com_gin-gonic_gin.Context).DefaultQuery_result_-no-builtin-rules":          "Base First Second Suffix",
}

// oldResult is what the old format gave for the case of the running subtest, sorted as a run's findings are.
func oldResult(t *testing.T) []string {
	t.Helper()
	_, name, _ := strings.Cut(t.Name(), "/")
	keys, ok := oldResults[name]
	if !ok {
		t.Fatalf("no result of the old format for %q", name)
	}
	var out []string
	for _, k := range strings.Fields(keys) {
		out = append(out, oldFindings[k])
	}
	slices.Sort(out)
	return out
}
