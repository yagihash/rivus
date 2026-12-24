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

// An option that carries one of the values it captured (a parameter) and not another (made from a parameter): the flow of
// the second is not followed, and a call that binds the first still says capture_unbound. The control captures parameters
// only: both are followed, with no note.
func TestOptionClosurePartlyCarriedGo(t *testing.T) {
	root := t.TempDir()
	third, app := filepath.Join(root, "third"), filepath.Join(root, "app")
	write(t, filepath.Join(third, "go.mod"), "module example.com/third\n\ngo 1.21\n")
	write(t, filepath.Join(third, "third.go"), `package third

type Cfg struct{ W, V string }

type P func(*Cfg)

func WithMade(k, s string) P {
	t := s + "x"
	return func(c *Cfg) { c.W = k; c.V = t }
}

func WithBoth(k, s string) P { return func(c *Cfg) { c.W = k; c.V = s } }
`)
	write(t, filepath.Join(app, "go.mod"), "module example.com/app\n\ngo 1.21\n\nrequire example.com/third v0.0.0\n\nreplace example.com/third => ../third\n")
	write(t, filepath.Join(app, "main.go"), `package main

import (
	"net/http"
	"os/exec"

	"example.com/third"
)

func partly(w http.ResponseWriter, r *http.Request) {
	var c third.Cfg
	o := third.WithMade(r.Host, r.FormValue("a"))
	o(&c)
	exec.Command("sh", "-c", c.V)
}

func whole(w http.ResponseWriter, r *http.Request) {
	var c third.Cfg
	o := third.WithBoth(r.Host, r.FormValue("a"))
	o(&c)
	exec.Command("sh", "-c", c.V)
}

func main() {
	http.HandleFunc("/p", partly)
	http.HandleFunc("/w", whole)
}
`)
	out := runIn(t, binary, app, nil, "analyze", "-dep-dir", "../third", "./...")
	var r struct {
		Findings []struct {
			Sink struct {
				Func string `json:"func"`
			} `json:"sink"`
		} `json:"findings"`
		Uncertain []struct {
			Detail string `json:"detail"`
			Func   string `json:"func"`
		} `json:"uncertainties"`
	}
	if err := json.Unmarshal(out, &r); err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	noted := map[string]bool{}
	for _, u := range r.Uncertain {
		if strings.HasPrefix(u.Detail, "capture_unbound") {
			noted[u.Func[strings.LastIndex(u.Func, ".")+1:]] = true
		}
	}
	if !noted["WithMade"] {
		t.Errorf("no capture_unbound on the option that carries only one of its values:\n%s", out)
	}
	if noted["WithBoth"] {
		t.Errorf("capture_unbound on the option that carries all its values:\n%s", out)
	}
	for _, f := range r.Findings {
		if strings.HasSuffix(f.Sink.Func, ".whole") {
			return
		}
	}
	t.Errorf("whole is not reported:\n%s", out)
}
