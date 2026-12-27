package main

import (
	"slices"
	"testing"
)

// The `*` that a condition of a user's row reads has its effect: `*suffix` in `values` takes away a sink whose
// constant ends so, and a `*` in front of a type is the pointer type itself.
func TestStarThatAConditionReads(t *testing.T) {
	t.Parallel()
	w := newWorkspace(t)
	w.write("lib/lib.go", "package lib\n\ntype W struct{}\n\nfunc Send(ct, body string) {}\nfunc Take(v any, body string) {}\n")
	w.write("main/main.go", `package main

import (
	"net/http"

	"example.com/tmp/lib"
)

func JSON(r *http.Request)  { lib.Send("application/json", r.FormValue("q")) }
func Plain(r *http.Request) { lib.Send("text/plain", r.FormValue("q")) }
func Ptr(r *http.Request)   { lib.Take(&lib.W{}, r.FormValue("q")) }
func Val(r *http.Request)   { lib.Take(lib.W{}, r.FormValue("q")) }

func main() {}
`)
	w.write("user.yaml", `model: u/lib
language: go
entries:
- function: example.com/tmp/lib.Send
  used_as:
  - label: html.response_body
    at: arg1
    not_when: [{fact: argument_constant_is, of: arg0, values: ["*/json"]}]
- function: example.com/tmp/lib.Take
  used_as:
  - label: html.response_body
    at: arg1
    only_when: [{fact: argument_type_is, of: arg0, types: ["*example.com/tmp/lib.W"]}]
`)
	out := w.run("analyze", "-rules", "user.yaml", "./...")
	if got, want := found(t, out), []string{"Plain", "Ptr"}; !slices.Equal(got, want) {
		t.Errorf("findings in %v, want %v", got, want)
	}
}
