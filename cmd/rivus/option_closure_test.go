package main

import (
	"encoding/json"
	"path/filepath"
	"strings"
	"testing"
)

// A functional option of a dependency: a function of the dependency returns a closure that captured its parameter, and
// another function of the dependency calls it. The value reaches what the option configured, in the three forms an option
// has (a func type in an interface, a func over a pointer, one that returns an error). The two controls hold a constant
// where the sink reads: an option given a constant, and a value that was given to another call of the constructor.
func TestOptionClosureOfDependencyGo(t *testing.T) {
	root := t.TempDir()
	third, app := filepath.Join(root, "third"), filepath.Join(root, "app")
	write(t, filepath.Join(third, "go.mod"), "module example.com/third\n\ngo 1.21\n")
	write(t, filepath.Join(third, "third.go"), `package third

type Cfg struct{ v string }

func (c Cfg) V() string { return c.v }

type Opt interface{ apply(Cfg) Cfg }
type fopt func(Cfg) Cfg

func (f fopt) apply(c Cfg) Cfg { return f(c) }

func WithV(s string) Opt { return fopt(func(c Cfg) Cfg { c.v = s; return c }) }

func New(opts ...Opt) Cfg {
	var c Cfg
	for _, o := range opts {
		c = o.apply(c)
	}
	return c
}

type P func(*Cfg)

func WithP(s string) P { return func(c *Cfg) { c.v = s } }

func NewP(opts ...P) *Cfg {
	c := &Cfg{}
	for _, o := range opts {
		o(c)
	}
	return c
}

type E func(*Cfg) error

func WithE(s string) E { return func(c *Cfg) error { c.v = s; return nil } }

func NewE(opts ...E) *Cfg {
	c := &Cfg{}
	for _, o := range opts {
		if o(c) != nil {
			return nil
		}
	}
	return c
}
`)
	write(t, filepath.Join(app, "go.mod"), "module example.com/app\n\ngo 1.21\n\nrequire example.com/third v0.0.0\n\nreplace example.com/third => ../third\n")
	write(t, filepath.Join(app, "main.go"), `package main

import (
	"net/http"
	"os/exec"

	"example.com/third"
)

func inInterface(w http.ResponseWriter, r *http.Request) {
	c := third.New(third.WithV(r.FormValue("a")))
	exec.Command("sh", "-c", c.V())
}

func overPointer(w http.ResponseWriter, r *http.Request) {
	c := third.NewP(third.WithP(r.FormValue("a")))
	exec.Command("sh", "-c", c.V())
}

func withError(w http.ResponseWriter, r *http.Request) {
	c := third.NewE(third.WithE(r.FormValue("a")))
	exec.Command("sh", "-c", c.V())
}

func constantOption(w http.ResponseWriter, r *http.Request) {
	c := third.NewP(third.WithP("x"))
	exec.Command("sh", "-c", c.V())
}

func otherCall(w http.ResponseWriter, r *http.Request) {
	_ = third.NewP(third.WithP(r.FormValue("a")))
	c := third.NewP(third.WithP("x"))
	exec.Command("sh", "-c", c.V())
}

func main() {
	http.HandleFunc("/i", inInterface)
	http.HandleFunc("/p", overPointer)
	http.HandleFunc("/e", withError)
	http.HandleFunc("/c", constantOption)
	http.HandleFunc("/o", otherCall)
}
`)
	out := runIn(t, binary, app, nil, "analyze", "-dep-dir", "../third", "./...")
	var r struct {
		Findings []struct {
			Sink struct {
				Func string `json:"func"`
			} `json:"sink"`
		} `json:"findings"`
	}
	if err := json.Unmarshal(out, &r); err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	got := map[string]bool{}
	for _, f := range r.Findings {
		got[f.Sink.Func[strings.LastIndex(f.Sink.Func, ".")+1:]] = true
	}
	for name, want := range map[string]bool{"inInterface": true, "overPointer": true, "withError": true, "constantOption": false, "otherCall": false} {
		if got[name] != want {
			t.Errorf("%s reported = %v, want %v", name, got[name], want)
		}
	}
}
