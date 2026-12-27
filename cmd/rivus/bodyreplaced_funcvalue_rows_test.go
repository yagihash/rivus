package main

import (
	"encoding/json"
	"path/filepath"
	"reflect"
	"sort"
	"testing"
)

// Two rows of one call whose functions given have no body, and a function that writes through a parameter.
func writeFuncValueRowsProject(t *testing.T, root string) {
	t.Helper()
	lib, app := filepath.Join(root, "lib"), filepath.Join(root, "app")
	write(t, filepath.Join(lib, "go.mod"), "module example.com/lib\n\ngo 1.21\n")
	write(t, filepath.Join(lib, "lib.go"), `package lib

func Both(a, b string, f, g func(string) string, out *string) string { return f(a) }

func Run(s string, dst *string, scratch *string, f func(string, *string)) { f(s, scratch) }

func Pass(s string) string { return s }

func Drop(s string) string { return "ok" }

func Copy(src string, dst *string) { *dst = src }

func Nop(src string, dst *string) {}
`)
	write(t, filepath.Join(app, "go.mod"), "module example.com/app\n\ngo 1.21\n\nrequire example.com/lib v0.0.0\n\nreplace example.com/lib => ../lib\n")
	write(t, filepath.Join(app, "main.go"), `package main

import (
	"net/http"
	"os/exec"

	"example.com/lib"
)

func main() {
	http.HandleFunc("/first", func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query().Get("q")
		var out string
		lib.Both(q, "x", lib.Pass, lib.Drop, &out)
		exec.Command(out).Run()
	})
	http.HandleFunc("/second", func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query().Get("q")
		var out string
		lib.Both("x", q, lib.Drop, lib.Pass, &out)
		exec.Command(out).Run()
	})
	http.HandleFunc("/writes", func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query().Get("q")
		var dst, scratch string
		lib.Run(q, &dst, &scratch, lib.Copy)
		exec.Command(dst).Run()
	})
	http.HandleFunc("/nowrite", func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query().Get("q")
		var dst string
		scratch := q
		lib.Run("x", &dst, &scratch, lib.Nop)
		exec.Command(dst).Run()
	})
}
`)
}

const fvRowsRules = `ruleset: t@1
body_replaced_packages:
  - package: example.com/lib
    reason: the body is the model
propagators:
  - symbol: example.com/lib.Both
    calls:
      - {fn: arg2, with: [arg0], ret: result}
      - {fn: arg3, with: [arg1], ret: arg4}
  - symbol: example.com/lib.Run
    calls:
      - {fn: arg3, with: [arg0, arg2], writes: {1: arg1}}
  - symbol: example.com/lib.Pass
    flows: [{from: arg0, to: result}]
  - symbol: example.com/lib.Drop
    pure: true
  - symbol: example.com/lib.Nop
    pure: true
  - symbol: example.com/lib.Copy
    flows: [{from: arg0, to: arg1}]
`

// Each row of a call has a result of its own (the first row's does not reach what the second row's goes to), and what the
// function given writes through its operand goes where the row's `writes` says.
func TestBodyReplacedFunctionValueRowsAreApartAndWrites(t *testing.T) {
	t.Skip("a calls row of a model file has no writes key yet")
	t.Parallel()
	root := t.TempDir()
	writeFuncValueRowsProject(t, root)
	app := filepath.Join(root, "app")
	rules := brRules(t, app, "fvrows.yaml", fvRowsRules)
	out := runIn(t, binary, app, nil, "analyze", "-rules", rules, "./...")
	var got fvReport
	if err := json.Unmarshal(out, &got); err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	var lines []int
	for _, f := range got.Findings {
		lines = append(lines, f.Sink.Position.Line)
	}
	sort.Ints(lines)
	// /second (21): Pass is the second row, whose result goes to out; not /first (15): Drop is the second row, and the result
	// of Pass (the first row) goes to the result of Both only; /writes (27) through `writes`;
	// not /nowrite (34): the function given writes nothing, and what the operand held before it was called is not a write
	if want := []int{21, 27}; !reflect.DeepEqual(lines, want) {
		t.Errorf("findings at lines %v, want %v\n%s", lines, want, out)
	}
}

// A function given that has no model of its own (its body is replaced and nothing says what it does) only marks the operands it
// was given as touched by something not read (opaque). The mark has to reach the destination of the row's `writes`, so that a
// sink of one field of it still finds what the value holds in another field; a function whose model says it does nothing
// (pure) marks nothing and the destination stays clean.
func TestBodyReplacedFunctionValueWithoutModelKeepsDetectionThroughWrites(t *testing.T) {
	t.Skip("a calls row of a model file has no writes key yet")
	t.Parallel()
	root := t.TempDir()
	lib, app := filepath.Join(root, "lib"), filepath.Join(root, "app")
	write(t, filepath.Join(lib, "go.mod"), "module example.com/lib\n\ngo 1.21\n")
	write(t, filepath.Join(lib, "lib.go"), `package lib

func Run(s string, dst any, scratch any, f func(string, any)) { f(s, scratch) }

func Mystery(src string, dst any) {}

func Nop(src string, dst any) {}
`)
	write(t, filepath.Join(app, "go.mod"), "module example.com/app\n\ngo 1.21\n\nrequire example.com/lib v0.0.0\n\nreplace example.com/lib => ../lib\n")
	write(t, filepath.Join(app, "main.go"), `package main

import (
	"net/http"

	"example.com/lib"
)

type Req struct{ Q, Meta string }

func sinkReq(r any) {}

func readQ(r *Req) string { return r.Q }

func main() {
	http.HandleFunc("/mystery", func(w http.ResponseWriter, r *http.Request) {
		var req, scratch Req
		var dst, tmp any = &req, &scratch
		req.Meta = r.URL.Query().Get("q")
		lib.Run("x", dst, tmp, lib.Mystery)
		sinkReq(dst)
	})
	http.HandleFunc("/nop", func(w http.ResponseWriter, r *http.Request) {
		var req, scratch Req
		var dst, tmp any = &req, &scratch
		req.Meta = r.URL.Query().Get("q")
		lib.Run("x", dst, tmp, lib.Nop)
		sinkReq(dst)
	})
}
`)
	rules := brRules(t, app, "fvopaque.yaml", `ruleset: t@1
body_replaced_packages:
  - package: example.com/lib
    reason: the body is the model
sinks:
  - symbol: example.com/app.sinkReq
    args: [0]
    field: Q
    category: command_injection
propagators:
  - symbol: example.com/lib.Run
    calls:
      - {fn: arg3, with: [arg0, arg2], writes: {1: arg1}}
  - symbol: example.com/lib.Nop
    pure: true
`)
	out := runIn(t, binary, app, nil, "analyze", "-rules", rules, "./...")
	var got fvReport
	if err := json.Unmarshal(out, &got); err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	var lines []int
	for _, f := range got.Findings {
		lines = append(lines, f.Sink.Position.Line)
	}
	sort.Ints(lines)
	if want := []int{21}; !reflect.DeepEqual(lines, want) {
		t.Errorf("findings at lines %v, want %v (/mystery kept by the opaque mark, not /nop)\n%s", lines, want, out)
	}
}
