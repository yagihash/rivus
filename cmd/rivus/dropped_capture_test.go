package main

import (
	"encoding/json"
	"path/filepath"
	"strings"
	"testing"
)

// The closures of a dependency that capture a value and do not carry it: the project's call that gives such a value from
// a source says so, one note for each function of the dependency. The shapes are a closure that is stored (in what another
// function returns, a struct, a slice, a variable of the package) or passed on; a value made from the parameter; a
// returned closure that is not of the form of an option; and a closure returned by a function of a recursion. The
// controls give a constant (the "Const" functions, which call the same functions of the dependency and are not counted),
// a value to a closure that is only called where it is made (here), and a value to a closure that is never used (dead).
func TestDroppedCaptureOfDependencyGo(t *testing.T) {
	root := t.TempDir()
	third, app := filepath.Join(root, "third"), filepath.Join(root, "app")
	write(t, filepath.Join(third, "go.mod"), "module example.com/third\n\ngo 1.21\n")
	write(t, filepath.Join(third, "third.go"), `package third

import "strings"

type Cfg struct{ v string }

func (c *Cfg) V() string { return c.v }

type Opt struct{ f func(*Cfg) }

func newOpt(f func(*Cfg)) *Opt { return &Opt{f} }

func New(o *Opt) *Cfg { c := &Cfg{}; o.f(c); return c }

func Wrapped(s string) *Opt { return newOpt(func(c *Cfg) { c.v = s }) }

func InStruct(s string) *Opt { return &Opt{func(c *Cfg) { c.v = s }} }

func InSlice(s string) []func(*Cfg) { return []func(*Cfg){func(c *Cfg) { c.v = s }} }

func RunAll(fs []func(*Cfg)) *Cfg {
	c := &Cfg{}
	for _, f := range fs {
		f(c)
	}
	return c
}

var hook func(*Cfg)

func SetHook(s string) { hook = func(c *Cfg) { c.v = s } }

func RunHook() *Cfg { c := &Cfg{}; hook(c); return c }

func apply(f func(*Cfg)) *Cfg { c := &Cfg{}; f(c); return c }

func Passed(s string) *Cfg { return apply(func(c *Cfg) { c.v = s }) }

func Made(s string) func(*Cfg) {
	t := strings.ToUpper(s)
	return func(c *Cfg) { c.v = t }
}

func Run(f func(*Cfg)) *Cfg { c := &Cfg{}; f(c); return c }

func Getter(s string) func() string { return func() string { return s } }

func Get(g func() string) string { return g() }

func Rec(s string, n int) func(*Cfg) {
	if n > 0 {
		return Rec(s, n-1)
	}
	return func(c *Cfg) { c.v = s }
}

func Here(s string) *Cfg {
	c := &Cfg{}
	func() { c.v = s }()
	return c
}

func Dead(s string) *Opt {
	f := func(c *Cfg) { c.v = s }
	_ = f
	return &Opt{func(c *Cfg) {}}
}
`)
	write(t, filepath.Join(app, "go.mod"), "module example.com/app\n\ngo 1.21\n\nrequire example.com/third v0.0.0\n\nreplace example.com/third => ../third\n")
	write(t, filepath.Join(app, "main.go"), `package main

import (
	"net/http"
	"os/exec"

	"example.com/third"
)

func sink(s string) { exec.Command("sh", "-c", s) }

func in(r *http.Request) string { return r.FormValue("a") }

func wrapped(w http.ResponseWriter, r *http.Request)  { sink(third.New(third.Wrapped(in(r))).V()) }
func inStruct(w http.ResponseWriter, r *http.Request) { sink(third.New(third.InStruct(in(r))).V()) }
func inSlice(w http.ResponseWriter, r *http.Request)  { sink(third.RunAll(third.InSlice(in(r))).V()) }
func global(w http.ResponseWriter, r *http.Request)   { third.SetHook(in(r)); sink(third.RunHook().V()) }
func passed(w http.ResponseWriter, r *http.Request)   { sink(third.Passed(in(r)).V()) }
func made(w http.ResponseWriter, r *http.Request)     { sink(third.Run(third.Made(in(r))).V()) }
func getter(w http.ResponseWriter, r *http.Request)   { sink(third.Get(third.Getter(in(r)))) }
func rec(w http.ResponseWriter, r *http.Request)      { sink(third.Run(third.Rec(in(r), 2)).V()) }
func here(w http.ResponseWriter, r *http.Request)     { sink(third.Here(in(r)).V()) }
func dead(w http.ResponseWriter, r *http.Request)     { sink(third.New(third.Dead(in(r))).V()) }

func wrappedConst() { sink(third.New(third.Wrapped("x")).V()) }
func getterConst()  { sink(third.Get(third.Getter("x"))) }

func main() {
	for _, h := range []http.HandlerFunc{wrapped, inStruct, inSlice, global, passed, made, getter, rec, here, dead} {
		http.Handle("/", h)
	}
	wrappedConst()
	getterConst()
}
`)
	out := runIn(t, binary, app, nil, "analyze", "-dep-dir", "../third", "./...")
	var r struct {
		Uncertain []struct {
			Kind   string `json:"kind"`
			Detail string `json:"detail"`
			Symbol string `json:"symbol"`
		} `json:"uncertainties"`
	}
	if err := json.Unmarshal(out, &r); err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	got := map[string]int{}
	for _, u := range r.Uncertain {
		if u.Kind == "depth_limit" && strings.HasPrefix(u.Detail, "capture_unbound: what is passed") {
			name := u.Symbol[strings.LastIndex(u.Symbol, ".")+1:]
			got[name]++
			if !strings.Contains(u.Detail, "[1 places in 1 functions") {
				t.Errorf("%s: the calls with a constant are counted: %s", name, u.Detail)
			}
		}
	}
	for name, want := range map[string]int{"Wrapped": 1, "InStruct": 1, "InSlice": 1, "SetHook": 1, "Passed": 1, "Made": 1, "Getter": 1, "Rec": 1, "Here": 0, "Dead": 0} {
		if got[name] != want {
			t.Errorf("notes on %s = %d, want %d", name, got[name], want)
		}
	}
	if t.Failed() {
		t.Logf("%s", out)
	}
}
