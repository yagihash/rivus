// Functions that a user's file says read configuration (cmd/rivus/configreads_test.go).
package main

import (
	"net/http"
	"os"
)

func source() string { return "" }

func sink(string) {}

func sanitize(s string) string { return s }

var table = map[string]bool{}

func readConf(k string) bool { return table[k] }

func clean(s string, strict bool) string {
	if strict {
		return sanitize(s)
	}
	return s
}

// decided has a condition that decides what clean does: its value comes from readConf.
func decided() {
	sink(clean(source(), readConf("mode")))
}

// readsFile meets the bundled row of os.ReadFile, which makes the path a sink.
func readsFile(w http.ResponseWriter, r *http.Request) {
	_, _ = os.ReadFile(r.FormValue("a"))
}

func main() {
	decided()
	http.HandleFunc("/", readsFile)
}
