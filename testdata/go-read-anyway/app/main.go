// Command app calls the functions of dep, and ones of its own with the same bodies. The handler named …A passes the
// input as a, the one named …B as b.
package main

import (
	"net/http"
	"os/exec"

	"example.com/ra/dep"
)

func direct(a, b string) string { return b }

type t struct{}

func (t) method(a, b string) string { return b }

func first(a, b string) string { return b }

func second(a, b string) string { return b }

// no body: it is written in assembly
func bodyless(a, b string) string

// its row of calls says that it calls f; its body does not
func give(f func(string, string) string, a, b string) string { return "" }

func q(r *http.Request) string { return r.FormValue("q") }

func pick(r *http.Request) bool { return r.Method == "GET" }

func depDirectA(w http.ResponseWriter, r *http.Request) {
	exec.Command("sh", "-c", dep.Direct(q(r), "")).Run()
}

func depDirectB(w http.ResponseWriter, r *http.Request) {
	exec.Command("sh", "-c", dep.Direct("", q(r))).Run()
}

func depMethodA(w http.ResponseWriter, r *http.Request) {
	exec.Command("sh", "-c", dep.T{}.Method(q(r), "")).Run()
}

func depMethodB(w http.ResponseWriter, r *http.Request) {
	exec.Command("sh", "-c", dep.T{}.Method("", q(r))).Run()
}

func depValueA(w http.ResponseWriter, r *http.Request) {
	f := dep.First
	if pick(r) {
		f = dep.Second
	}
	exec.Command("sh", "-c", f(q(r), "")).Run()
}

func depValueB(w http.ResponseWriter, r *http.Request) {
	f := dep.First
	if pick(r) {
		f = dep.Second
	}
	exec.Command("sh", "-c", f("", q(r))).Run()
}

func ownDirectA(w http.ResponseWriter, r *http.Request) {
	exec.Command("sh", "-c", direct(q(r), "")).Run()
}

func ownDirectB(w http.ResponseWriter, r *http.Request) {
	exec.Command("sh", "-c", direct("", q(r))).Run()
}

func ownMethodA(w http.ResponseWriter, r *http.Request) {
	exec.Command("sh", "-c", t{}.method(q(r), "")).Run()
}

func ownMethodB(w http.ResponseWriter, r *http.Request) {
	exec.Command("sh", "-c", t{}.method("", q(r))).Run()
}

func ownValueA(w http.ResponseWriter, r *http.Request) {
	f := first
	if pick(r) {
		f = second
	}
	exec.Command("sh", "-c", f(q(r), "")).Run()
}

func ownValueB(w http.ResponseWriter, r *http.Request) {
	f := first
	if pick(r) {
		f = second
	}
	exec.Command("sh", "-c", f("", q(r))).Run()
}

func ownBodylessA(w http.ResponseWriter, r *http.Request) {
	exec.Command("sh", "-c", bodyless(q(r), "")).Run()
}

func ownBodylessB(w http.ResponseWriter, r *http.Request) {
	exec.Command("sh", "-c", bodyless("", q(r))).Run()
}

// a function of dep is given to be called: where it has no body, its row is all there is
func givenA(w http.ResponseWriter, r *http.Request) {
	exec.Command("sh", "-c", give(dep.Direct, q(r), "")).Run()
}

func givenB(w http.ResponseWriter, r *http.Request) {
	exec.Command("sh", "-c", give(dep.Direct, "", q(r))).Run()
}

// what is written through the pointer that the body returns is read back from the field
func depAlias(w http.ResponseWriter, r *http.Request) {
	b := &dep.Box{}
	b.Inner().S = q(r)
	exec.Command("sh", "-c", b.Inner().S).Run()
}

// a call through an interface whose method has a row: where the bodies are read, no note says they are not
func depInterfaceA(w http.ResponseWriter, r *http.Request) {
	exec.Command("sh", "-c", dep.NewNamer().Name(q(r), "")).Run()
}

func depInterfaceB(w http.ResponseWriter, r *http.Request) {
	exec.Command("sh", "-c", dep.NewNamer().Name("", q(r))).Run()
}

// the flow goes through a field that the body of Parse writes and the row of Text reads
func depChain(w http.ResponseWriter, r *http.Request) {
	exec.Command("sh", "-c", dep.Parse(q(r)).Text()).Run()
}

func main() {}
