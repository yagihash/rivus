package taint

import (
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/yagihash/rivus/internal/model"
	"github.com/yagihash/rivus/internal/modelfile"
	"github.com/yagihash/rivus/internal/sites"
)

// fixedMethods stands for the resolvers of the marker and subtype rows: it names the methods they are expanded to.
type fixedMethods map[string]string // the marker or the base type to the method

func (f fixedMethods) marked(name string) []model.MarkedMethod {
	if f[name] == "" {
		return nil
	}
	return []model.MarkedMethod{{Symbol: f[name], Params: []int{0, 1}}}
}
func (f fixedMethods) MarkedMethods(marker string) []model.MarkedMethod    { return f.marked(marker) }
func (f fixedMethods) SubtypeMethods(super, _ string) []model.MarkedMethod { return f.marked(super) }
func (f fixedMethods) Implementations(s string) ([]string, error)          { return []string{s}, nil }
func (f fixedMethods) CallsFunction(string) bool                           { return false }

// A function row of a model file that points at a parameter decides alone where it comes from, over the broad rows: of
// a type (parameter, siblings, subtype_parameter) and of a marker method.
func TestParameterNamedByAFunctionRow(t *testing.T) {
	const src = `package zz

type Req struct{}
type Ctx struct{}
type T struct{}

func In() string { return "" }
func Out(s string) {}

// parameter
func plain(r *Req)      {}
func other(r *Req)      {}
func gone(r *Req)       {}
func one(a, b *Req)     {}
func moving(r *Req)     {}
func result(r *Req) int { return 0 }
func extended(r *Req)   {}
func beyond(r *Req)     {}
func both(r *Req)       {}
func writes(r *Req)     {}
func bothWays(r *Req)   {}
func onlyWrites(s string) {}
func ofUser(r *Req)     {}
func ofBundled(r *Req)  {}
func alone(s, t string) {}

func (*Req) atRecv(x *Req) {}
func (*Req) atArg(x *Req)  {}
func (*Req) noRecv(x *Req) {}

// siblings
func sib(c *Ctx, a, b string)      {}
func sibGone(c *Ctx, a, b string)  {}
func sibTyped(c *Ctx, a, b string) {}

// subtype_parameter and marker
func (*T) sub(a, b string)     {}
func (*T) subGone(a, b string) {}
func (*T) subKept(a, b string) {}
func (*T) mark(a, b string)    {}
func (*T) markGone(a, b string) {}
func (*T) markKept(a, b string) {}

// a value of another source that is given to a parameter is followed
func written(s string) { Out(s) }

func gives() { written(In()) }
`
	const bundled = `model: a/b
language: go
entries:
- type: "*zz.Req"
  value_from: [{label: http.request, as: parameter}]
- type: "*zz.Ctx"
  value_from: [{label: http.request, as: parameter, siblings: true}]
- function: zz.ofBundled
  value_from: [{label: file.content, at: arg0, as: parameter}]
- function: zz.extended
  moves: none
`
	const user = `model: c/d
language: go
entries:
- function: zz.In
  value_from: [{label: http.request, at: result0}]
- function: zz.other
  value_from: [{label: file.content, at: arg0, as: parameter}]
- function: zz.gone
  value_from: none
- function: zz.one
  value_from: [{label: file.content, at: arg1, as: parameter}]
- function: zz.moving
  moves: none
- function: zz.result
  value_from: [{label: file.content, at: result0}]
- extend: zz.extended
  add: {value_from: none}
- extend: zz.ofBundled
  add: {value_from: [{label: http.request, at: arg0, as: parameter}]}
- function: zz.beyond
  value_from: [{label: file.content, at: arg9, as: parameter}, {label: file.content, at: recv, as: parameter}]
- function: zz.both
  value_from: [{label: file.content, at: arg0, as: parameter}, {label: http.request, at: arg0, as: parameter}]
- function: zz.writes
  value_from: [{label: file.content, at: arg0}]
- function: zz.bothWays
  value_from: [{label: file.content, at: arg0}, {label: file.content, at: arg0, as: parameter}]
- function: zz.onlyWrites
  value_from: [{label: file.content, at: arg0}]
- function: zz.alone
  value_from: [{label: file.content, at: arg1, as: parameter}]
- function: (*zz.Req).atRecv
  value_from: [{label: file.content, at: recv, as: parameter}]
- function: (*zz.Req).atArg
  value_from: [{label: file.content, at: arg0, as: parameter}]
- function: (*zz.Req).noRecv
  value_from: none
- function: zz.sib
  value_from: [{label: file.content, at: arg1, as: parameter}]
- function: zz.sibGone
  value_from: none
- function: zz.sibTyped
  value_from: [{label: file.content, at: arg0, as: parameter}]
- function: (*zz.T).sub
  value_from: [{label: file.content, at: arg0, as: parameter}]
- function: (*zz.T).subGone
  value_from: none
- function: (*zz.T).mark
  value_from: [{label: file.content, at: arg1, as: parameter}]
- function: (*zz.T).markGone
  value_from: none
- function: zz.written
  value_from: none
`
	// the type rows of a user's file under a bundled function row, and the broad rows that no function row is about
	const userTypes = `model: e/f
language: go
entries:
- type: "*zz.Req"
  value_from: [{label: http.request, as: parameter}]
`
	broad := `model: g/h
language: go
entries:
- type: zz.Base
  value_from: [{label: http.request, as: subtype_parameter, with_param_type: zz.Ctx}]
- marker: "mustEmbed*"
  value_from: [{label: http.request, as: parameter}]
`
	files := []modelfile.File{
		{Name: "bundled.yaml", Data: []byte(bundled), Bundled: true},
		{Name: "m.yaml", Data: []byte(user)},
		{Name: "types.yaml", Data: []byte(userTypes)},
		{Name: "broad.yaml", Data: []byte(broad)},
	}
	set, err := modelfile.Load(files)
	if err != nil {
		t.Fatal(err)
	}
	layered, err := set.Layer(modelfile.Options{})
	if err != nil {
		t.Fatal(err)
	}
	var sets []*model.RuleSet
	for _, f := range layered.Files {
		rs, err := layered.RuleSet(f.FileID)
		if err != nil {
			t.Fatal(err)
		}
		sets = append(sets, rs)
	}
	// a rule of another set adds up with the function rows, and the sink
	other, err := model.Build(model.RuleSet{
		Name:    "t/other",
		Sources: []model.Source{{Kind: model.KindParamType, Type: "*zz.Ctx", Labels: []string{"acme/database"}}},
		Sinks:   []model.Sink{{Symbol: "zz.Out", Args: []int{0}, Category: "injection", Accepts: []string{"user_input"}}},
	}, "other.yaml", false)
	if err != nil {
		t.Fatal(err)
	}
	rules := model.Merge(append(sets, other)...)
	if err := rules.Validate(); err != nil {
		t.Fatal(err)
	}
	expanded := fixedMethods{"zz.Base": "(*zz.T).sub", "mustEmbed*": "(*zz.T).mark"}
	for _, m := range []string{"sub", "subGone", "subKept"} {
		expanded["zz.Base"] = "(*zz.T)." + m
		rules.ExpandSubtypes(expanded)
	}
	for _, m := range []string{"mark", "markGone", "markKept"} {
		expanded["mustEmbed*"] = "(*zz.T)." + m
		rules.Expand(expanded, 0)
	}

	dir := t.TempDir()
	for name, data := range map[string]string{"go.mod": "module zz\n\ngo 1.27\n", "zz.go": src} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(data), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	l := loadIR(t, dir, "./...")
	st := l.sites(rules)
	// the labels of each parameter that is a source, by function and index (the receiver of a method is 0)
	got := map[string][]string{}
	for _, s := range st.Sites {
		if s.Role == sites.RoleSource && s.IR != nil && s.IR.Param >= 0 {
			k := strings.TrimPrefix(s.Func, "zz.") + " " + strconv.Itoa(s.IR.Param)
			got[k] = append(got[k], s.Labels...)
		}
	}
	for k, v := range got {
		slices.Sort(v)
		got[k] = slices.Compact(v)
	}
	req, file := "user_input", "file_content"
	want := map[string]string{
		"plain 0": req, "other 0": file, "one 0": req, "one 1": file, "moving 0": req, "result 0": req,
		"ofUser 0": req, "ofBundled 0": file + " " + req, "alone 1": file,
		// a position that the function does not have names nothing, and two items about one argument add up
		"beyond 0": req, "both 0": file + " " + req,
		// what a call writes into an argument says nothing of the parameter
		"writes 0": req, "bothWays 0": file,
		"(*zz.Req).atRecv 0": file, "(*zz.Req).atRecv 1": req,
		"(*zz.Req).atArg 0": req, "(*zz.Req).atArg 1": file,
		// the rule of the other set stays beside the function row, and alone under `none`
		"sib 0": "acme/database " + req, "sib 1": file, "sib 2": req,
		"sibGone 0":  "acme/database",
		"sibTyped 0": "acme/database " + file, "sibTyped 1": req, "sibTyped 2": req,
		"(*zz.T).sub 1": file, "(*zz.T).sub 2": req,
		"(*zz.T).subKept 1": req, "(*zz.T).subKept 2": req,
		"(*zz.T).mark 1": req, "(*zz.T).mark 2": file,
		"(*zz.T).markKept 1": req, "(*zz.T).markKept 2": req,
	}
	joined := map[string]string{}
	for k, v := range got {
		joined[k] = strings.Join(v, " ")
	}
	for k, v := range want {
		if joined[k] != v {
			t.Errorf("parameter %s: %q, want %q", k, joined[k], v)
		}
	}
	for k, v := range joined {
		if _, ok := want[k]; !ok {
			t.Errorf("parameter %s is a source (%s)", k, v)
		}
	}
	res := l.engine(st, rules, DefaultOptions()).Run()
	lines := strings.Split(src, "\n")
	var in []string
	for _, f := range res.Findings {
		in = append(in, lines[f.Sink.Position.Line-1])
	}
	if want := []string{"func written(s string) { Out(s) }"}; !slices.Equal(in, want) {
		t.Errorf("findings at %q, want %q", in, want)
	}
}
