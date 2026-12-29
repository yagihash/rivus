package main

import (
	"encoding/json"
	"errors"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

const exitModel = `model: t/exit
language: go
entries:
- field: net/http/httputil.ReverseProxy.Director
  used_as: [{label: url.request_target, at: arg0.URL.Host, on: return}]
  rationale: the request is sent to the host of its URL after Director returns
- field: net/http/httputil.ReverseProxy.Rewrite
  used_as: [{label: url.request_target, at: arg0.Out.URL.Host, on: return}]
  rationale: the request is sent to the host of its URL after Rewrite returns
`

// exitAnalyze gives the lines of the sinks of the findings, and the details of the unresolved assignments.
func exitAnalyze(t *testing.T, source string) (map[int]bool, []string) {
	t.Helper()
	dir := t.TempDir()
	write(t, filepath.Join(dir, "go.mod"), "module zz\n\ngo 1.27\n")
	write(t, filepath.Join(dir, "main.go"), source)
	model := filepath.Join(dir, "exit.yaml")
	write(t, model, exitModel)
	out := runIn(t, binary, dir, nil, "analyze", "-rules", model, "./...")
	var r struct {
		Findings []struct {
			Category string
			Sink     struct{ Position struct{ Line int } }
		}
		Uncertainties []struct{ Kind, Detail string }
	}
	if err := json.Unmarshal(out, &r); err != nil {
		t.Fatal(err)
	}
	lines := map[int]bool{}
	for _, f := range r.Findings {
		if f.Category != "ssrf" {
			t.Errorf("category %q, want ssrf", f.Category)
		}
		lines[f.Sink.Position.Line] = true
	}
	var unresolved []string
	for _, u := range r.Uncertainties {
		if u.Kind == "unresolved_callee" && strings.HasPrefix(u.Detail, "exit_sink_unresolved:") {
			unresolved = append(unresolved, u.Detail)
		}
	}
	return lines, unresolved
}

// What a function that is assigned to Director or Rewrite leaves in the host of the request when it returns is a sink,
// at the function; what it was given and did not write is not.
func TestValueAtTheReturnOfAnAssignedFunctionIsASink(t *testing.T) {
	t.Parallel()
	const source = `package main

import (
	"net/http"
	"net/http/httputil"
	"net/url"
)

var fixed, _ = url.Parse("http://a.example")

type proxy struct{ h string }

func (p *proxy) rewrite(r *http.Request) { r.URL.Host = p.h } // method

func named(r *http.Request) { // named
	if r.Header.Get("a") == "" {
		return
	}
	r.URL.Host = r.Header.Get("b")
}

func set(r *http.Request, h string) { r.URL.Host = h }

func unassigned(r *http.Request) { r.URL.Host = r.Header.Get("b") }

func calledToo(r *http.Request) {}

func serve(w http.ResponseWriter, req *http.Request) {
	h := req.Header.Get("H")
	u, _ := url.Parse(h)
	p := &proxy{h: h}
	method := &httputil.ReverseProxy{}
	method.Director = p.rewrite
	closure := &httputil.ReverseProxy{Director: func(r *http.Request) { r.URL.Host = h }} // closure
	rewrite := &httputil.ReverseProxy{Rewrite: func(pr *httputil.ProxyRequest) { pr.Out.URL.Host = h }} // rewrite
	helper := &httputil.ReverseProxy{Director: func(r *http.Request) { set(r, h) }} // helper
	whole := &httputil.ReverseProxy{Director: func(r *http.Request) { r.URL = u }} // whole URL
	pointee := &httputil.ReverseProxy{Director: func(r *http.Request) { *r.URL = *u }} // pointee
	own := &httputil.ReverseProxy{Director: func(r *http.Request) { r.URL.Host = r.Host }} // own host
	// an overwrite by a constant does not take the value away: taint only adds
	over := &httputil.ReverseProxy{Director: func(r *http.Request) { r.URL.Host = h; r.URL.Host = "a.example" }} // overwritten

	constant := &httputil.ReverseProxy{Director: func(r *http.Request) { r.URL.Host = "a.example" }}
	nothing := &httputil.ReverseProxy{Director: func(r *http.Request) { r.Header.Set("X", h); r.URL.RawQuery = h }}
	target := &httputil.ReverseProxy{Director: func(r *http.Request) { r.URL = fixed }}
	set2 := &httputil.ReverseProxy{Rewrite: func(pr *httputil.ProxyRequest) { pr.SetURL(fixed); pr.SetXForwarded() }}
	directly := &httputil.ReverseProxy{Director: calledToo}
	calledToo(req)
	none := &httputil.ReverseProxy{}
	none.Director = nil
	for _, x := range []*httputil.ReverseProxy{method, closure, rewrite, helper, whole, pointee, own, over, constant, nothing, target, set2, directly, none} {
		x.ServeHTTP(w, req)
	}
}

func main() {
	http.Handle("/a", &httputil.ReverseProxy{Director: named})
	http.HandleFunc("/", serve)
}
`
	found, unresolved := exitAnalyze(t, source)
	for _, mark := range []string{"// method", "// named", "// closure", "// rewrite", "// helper", "// whole URL", "// pointee", "// own host", "// overwritten"} {
		line := markLine(source, mark)
		if !found[line] {
			t.Errorf("%s: no finding at line %d", mark, line)
		}
		delete(found, line)
	}
	if len(found) > 0 || len(unresolved) > 0 {
		t.Errorf("findings that are none at lines %v; unresolved %v", found, unresolved)
	}
}

// An assigned function that is not found is said at the assignment.
func TestAssignedFunctionThatIsNotFound(t *testing.T) {
	t.Parallel()
	const source = `package main

import (
	"net/http"
	"net/http/httputil"
)

type conf struct{ d func(*http.Request) }

var c conf

func main() {
	p := &httputil.ReverseProxy{Director: c.d}
	http.Handle("/", p)
}
`
	found, unresolved := exitAnalyze(t, source)
	if len(found) > 0 || len(unresolved) != 1 || !strings.Contains(unresolved[0], "ReverseProxy.Director") {
		t.Errorf("findings at %v, unresolved %v", found, unresolved)
	}
}

// A field that is no function, a parameter that the function of the field does not have, and a path through a field are
// refused with the line of the row.
func TestExitSinkRefusedByTheTypesOfTheProgram(t *testing.T) {
	t.Parallel()
	for name, c := range map[string]struct{ field, at, want string }{
		"not a function":  {"net/http/httputil.ReverseProxy.FlushInterval", "arg0", "is not a field of a function type (time.Duration)"},
		"no parameter":    {"net/http/httputil.ReverseProxy.Director", "arg1.URL", "takes 1 parameter(s), so there is no arg1"},
		"through a field": {"zz.Outer.Proxy.Director", "arg0.URL.Host", "goes through a field"},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			dir := t.TempDir()
			write(t, filepath.Join(dir, "go.mod"), "module zz\n\ngo 1.27\n")
			write(t, filepath.Join(dir, "main.go"), "package main\n\nimport \"net/http/httputil\"\n\ntype Outer struct{ Proxy *httputil.ReverseProxy }\n\nfunc main() { _ = Outer{Proxy: &httputil.ReverseProxy{}} }\n")
			model := filepath.Join(dir, "exit.yaml")
			write(t, model, "model: t/exit\nlanguage: go\nentries:\n- field: "+c.field+
				"\n  used_as: [{label: url.request_target, at: "+c.at+", on: return}]\n  rationale: r\n")
			cmd := exec.Command(binary, "analyze", "-rules", model, "./...")
			cmd.Dir, cmd.Stdin = dir, noInput()
			out, err := cmd.CombinedOutput()
			var exit *exec.ExitError
			if !errors.As(err, &exit) || exit.ExitCode() != 1 || !strings.Contains(string(out), "exit.yaml:4: ") || !strings.Contains(string(out), c.want) {
				t.Errorf("%v: %s", err, out)
			}
		})
	}
}

// The fields of a generic type and of a type declared in a function are not listed, so a path through one cannot be
// refused: it is in summary.unmatched_rules, also where the row has a use at the value, which meets the same path.
func TestExitSinkThroughATypeThatIsNotListed(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	write(t, filepath.Join(dir, "go.mod"), "module zz\n\ngo 1.27\n")
	write(t, filepath.Join(dir, "main.go"), `package main

import (
	"net/http"
	"net/http/httputil"
)

type Gen[T any] struct {
	Proxy *httputil.ReverseProxy
	X     T
}

func main() {
	type Loc struct{ P *httputil.ReverseProxy }
	g := Gen[int]{Proxy: &httputil.ReverseProxy{}}
	l := Loc{P: &httputil.ReverseProxy{}}
	g.Proxy.Director = func(r *http.Request) {}
	l.P.Director = func(r *http.Request) {}
}
`)
	model := filepath.Join(dir, "exit.yaml")
	write(t, model, `model: t/exit
language: go
entries:
- field: zz.Gen.Proxy.Director
  used_as: [{label: url.request_target, at: arg0.URL.Host, on: return}, {label: url.request_target, at: value}]
  rationale: r
- field: zz.Loc.P.Director
  used_as: [{label: url.request_target, at: arg0.URL.Host, on: return}]
  rationale: r
- field: net/http/httputil.ReverseProxy.Director
  used_as: [{label: url.request_target, at: arg0.URL.Host, on: return}]
  rationale: r
`)
	var r struct {
		Summary struct {
			Unmatched []struct{ Symbol string } `json:"unmatched_rules"`
		}
	}
	if err := json.Unmarshal(runIn(t, binary, dir, nil, "analyze", "-rules", model, "./..."), &r); err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, u := range r.Summary.Unmatched {
		got = append(got, u.Symbol)
	}
	slices.Sort(got)
	if want := []string{"zz.Gen.Proxy.Director", "zz.Loc.P.Director"}; !slices.Equal(got, want) {
		t.Errorf("unmatched_rules = %q, want %q", got, want)
	}
}
