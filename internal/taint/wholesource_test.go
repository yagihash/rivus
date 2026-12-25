package taint

import (
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/yagihash/rivus/internal/frontend/goir"
	"github.com/yagihash/rivus/internal/frontend/gossa"
	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/model"
	"github.com/yagihash/rivus/internal/modelfile"
	"github.com/yagihash/rivus/internal/sg"
)

// wholeSourceRun analyses the files (a Go module) with the model file and a sink zz.Out, and gives the names of the
// functions of package zz that have a finding, with the labels of what reaches it.
func wholeSourceRun(t *testing.T, files map[string]string, file string, patterns ...string) []string {
	t.Helper()
	var got []string
	for _, f := range wholeSourceResult(t, files, file, patterns...).Findings {
		got = append(got, enclosingName(files["zz.go"], f.Sink.Position.Line))
	}
	slices.Sort(got)
	return slices.Compact(got)
}

// enclosingName is the name of the function that holds the line of src.
func enclosingName(src string, line int) string {
	lines := strings.Split(src, "\n")
	for i := line - 1; i >= 0; i-- {
		if rest, ok := strings.CutPrefix(lines[i], "func "); ok {
			if strings.HasPrefix(rest, "(") { // a method
				_, rest, _ = strings.Cut(rest, ") ")
			}
			name, _, _ := strings.Cut(rest, "(")
			return name
		}
	}
	return ""
}

func wholeSourceResult(t *testing.T, files map[string]string, file string, patterns ...string) *Result {
	t.Helper()
	set, err := modelfile.Load([]modelfile.File{{Name: "m.yaml", Data: []byte(file)}})
	if err != nil {
		t.Fatal(err)
	}
	layered, err := set.Layer(modelfile.Options{})
	if err != nil {
		t.Fatal(err)
	}
	rs, err := layered.RuleSet(modelfile.FileID{Name: "m.yaml"})
	if err != nil {
		t.Fatal(err)
	}
	sink, err := model.Parse(strings.NewReader("ruleset: t/sink\nsinks: [{symbol: zz.Out, args: [0], category: injection, accepts: [user_input, file_content]}]\n"+
		"propagators: [{symbol: zz.Fill, flows: [{from: arg0, to: arg1}], calls: [{fn: arg0, params: 0, ret: arg1}]}]\n"), "sink.yaml")
	if err != nil {
		t.Fatal(err)
	}
	rules := model.Merge(rs, sink)
	if err := rules.Validate(); err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	for name, data := range files {
		if err := os.MkdirAll(filepath.Dir(filepath.Join(dir, name)), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, name), []byte(data), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if len(patterns) == 0 {
		patterns = []string{"./..."}
	}
	p, err := gossa.Load(dir, patterns, gossa.Options{NaiveForm: true, WithLifted: true, Deps: true, OnLifted: goir.LiftedTable})
	if err != nil {
		t.Fatal(err)
	}
	prog, err := goir.Extract(p, goir.Options{All: true})
	if err != nil {
		t.Fatal(err)
	}
	g, err := sg.Build(ir.MemSource(prog))
	if err != nil {
		t.Fatal(err)
	}
	l := &loaded{gossa: p, ir: prog, texts: goir.NewTexts(p), sg: g}
	return l.engine(l.sites(rules), rules, DefaultOptions()).Run()
}

// A value that a rule makes a source as a whole (a type row, a result of a function, a field) does not give its labels to
// the fields of its type that have a rule of their own, however the value is handed on; other fields, what the program
// writes there and what something else was made of the value stay sources.
func TestWholeSourceDoesNotReachNamedFields(t *testing.T) {
	dep := map[string]string{
		"dep/go.mod": "module dep\n\ngo 1.27\n",
		"dep/dep.go": `package dep

type Req struct {
	Host, Tag, Path, Alt string
	URL             *URL
	U               URL
	In              Inner
}

type URL struct{ Host string }

type Inner struct{ A string }

func Host(r *Req) string { return r.Host }

func Path(r *Req) string { return r.Path }

func URLHost(r *Req) string { return r.URL.Host }

func Same(r *Req) *Req { return r }
`,
	}
	var picks, fields string
	for i := range 30 {
		n := strconv.Itoa(i)
		picks += "\tif i == " + n + " {\n\t\treturn m.U" + n + "\n\t}\n"
		fields += "\tU" + n + " dep.URL\n"
	}
	var src = `package zz

import "dep"

type Req = dep.Req

type Box struct{ R *Req }

type Holder struct{ R *Req }

func In() string { return "" }

func Get() *Req { return nil }

func GetValue() Req { return Req{} }

func Out(s string) {}

var opaque func(*Req) string

var opaqueURL func(*Req) *dep.URL

// dropped

func direct(r *Req) { Out(r.Host) }

func otherLabel(r *Req) { Out(r.Tag) }

func readHost(r *Req) { Out(r.Host) }

func passed(r *Req) { readHost(r) }

func returned(r *Req) string { return r.Host }

func viaReturn(r *Req) { Out(returned(r)) }

func boxed(r *Req) {
	b := Box{R: r}
	Out(b.R.Host)
}

func alias(r *Req) {
	r2 := r
	Out(r2.Host)
}

func copied(r *Req) {
	c := *r
	Out(c.Host)
}

func inner(r *Req) { Out(r.In.A) }

func result() { Out(Get().Host) }

func valueResult() {
	v := GetValue()
	Out(v.Host)
}

func field(h *Holder) { Out(h.R.Host) }

func depHost(r *Req) { Out(dep.Host(r)) }

func depSame(r *Req) { Out(dep.Same(r).Host) }

func aliasRow(r *Req) { Out(r.Alt) }

func viaAny(r *Req) {
	var a any = r
	Out(a.(*Req).Host)
}

func closure(r *Req) {
	func() { Out(r.Host) }()
}

func slice(r *Req) {
	rs := []*Req{r}
	Out(rs[0].Host)
}

func channel(r *Req) {
	c := make(chan *Req, 1)
	c <- r
	Out((<-c).Host)
}

func mapped(r *Req) {
	m := map[string]*Req{"k": r}
	Out(m["k"].Host)
}

var global *Req

func store(r *Req) { global = r }

func fromGlobal() { Out(global.Host) }

// kept

func keptAnyURL(r *Req) {
	var a any = r
	Out(a.(*Req).URL.Host)
}

func keptURL(r *Req) { Out(r.URL.Host) }

func keptPath(r *Req) { Out(r.Path) }

func keptPassedURL(r *Req) { Out(dep.URLHost(r)) }

func keptDepPath(r *Req) { Out(dep.Path(r)) }

func keptBoxedURL(r *Req) {
	b := Box{R: r}
	Out(b.R.URL.Host)
}

func keptWritten(r *Req) {
	r.Host = In()
	Out(r.Host)
}

func keptWrittenOwn(r *Req) {
	r.Host = r.URL.Host
	Out(r.Host)
}

func keptOpaque(r *Req) { Out(opaque(r)) }

func keptOpaqueURL(r *Req) { Out(opaqueURL(r).Host) }

func keptOpaqueResult() { Out(opaqueURL(Get()).Host) }

func keptField(h *Holder) { Out(h.R.Path) }

func wrapOpaque(r *Req) *dep.URL { return opaqueURL(r) }

func keptWrappedOpaque(r *Req) { Out(wrapOpaque(r).Host) }

type D0 struct{ A *D1 }
type D1 struct{ B *D2 }
type D2 struct{ C *D3 }
type D3 struct {
	R    *Req
	Host string
}

// the value is stored below the depth that rivus keeps: the cell that stands for it is not its place
func keptCut(r *Req) {
	d := &D0{A: &D1{B: &D2{C: &D3{}}}}
	d.A.B.C.R = r
	Out(d.A.B.C.Host)
}

// a callee that is no type row's: what it makes of a value is not the value
func wrapValue(v Req) *dep.URL { return opaqueURL(&v) }

func keptWrappedValue() { Out(wrapValue(GetValue()).Host) }

// more parts of a parameter in one result than a summary keeps: they are merged into the whole of the parameter
func pick(m *Many, i int) dep.URL {
` + picks + `	return dep.URL{}
}

func keptWidened() { Out(pick(GetMany(), 1).Host) }

func GetURL() dep.URL { return dep.URL{} }

// what f returns is put into dst, a field of the value: it is not a value of the type of r
func Fill(f func() dep.URL, dst *dep.URL) {}

func keptFilledField() {
	r := &Req{}
	Fill(GetURL, &r.U)
	Out(r.U.Host)
}

type Many struct {
	Host string
` + fields + `}

func GetMany() *Many { return nil }
`
	const file = `model: a/b
language: go
entries:
- type: "*dep.Req"
  value_from: [{label: http.request, as: parameter}]
- function: zz.In
  value_from: [{label: http.request, at: result0}]
- function: zz.Get
  value_from: [{label: http.request, at: result0}]
- function: zz.GetValue
  value_from: [{label: http.request, at: result0}]
- field: zz.Holder.R
  value_from: [{label: http.request}]
- function: zz.GetURL
  value_from: [{label: http.request, at: result0}]
- function: zz.GetMany
  value_from: [{label: http.request, at: result0}]
- field: zz.Many.Host
  value_from: none
- field: zz.Req.Alt
  value_from: none
- field: dep.Req.Host
  value_from: none
- field: dep.Req.In
  value_from: none
- field: dep.Req.Tag
  value_from: [{label: rpc.request.metadata}]
`
	files := map[string]string{"go.mod": "module zz\n\ngo 1.27\n\nrequire dep v0.0.0\n\nreplace dep => ./dep\n", "zz.go": src}
	for k, v := range dep {
		files[k] = v
	}
	got := wholeSourceRun(t, files, file, ".")
	// otherLabel: the field's own label is user_input too (llm.response), so it is found there
	want := []string{"keptAnyURL", "keptBoxedURL", "keptCut", "keptDepPath", "keptField", "keptFilledField", "keptOpaque", "keptOpaqueResult", "keptOpaqueURL", "keptPassedURL", "keptPath", "keptURL", "keptWidened", "keptWrappedOpaque", "keptWrappedValue", "keptWritten", "keptWrittenOwn", "otherLabel"}
	if !slices.Equal(got, want) {
		t.Errorf("findings in %q, want %q", got, want)
	}
}
