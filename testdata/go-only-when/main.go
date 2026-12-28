// Each function makes one call that is either of the rule "plain" (not_when) or of "css" (only_when), by the fact that
// its name says: match (CSS), other (another value), undecided, branch (CSS on one side of a branch only).
package main

import (
	"io"
	"net/http"

	"example.com/onlywhen/lib"
)

const css = "text/css; charset=utf-8"

func constantMatch() { lib.Data(css, lib.Src()) }

func constantOther() { lib.Data("text/html", lib.Src()) }

func constantUndecided(ct string) { lib.Data(ct, lib.Src()) }

func constantBranch(b bool) {
	ct := "text/html"
	if b {
		ct = css
	}
	lib.Data(ct, lib.Src())
}

// A map of Go is not read by the fact, on either side: the call stays a use of "plain".
func mapMatch() { lib.Respond(map[string]string{"Content-Type": css}, lib.Src()) }

func mapOther() { lib.Respond(map[string]string{"Content-Type": "text/html"}, lib.Src()) }

func mapUndecided(h map[string]string) { lib.Respond(h, lib.Src()) }

func mapBranch(b bool) {
	h := map[string]string{"Content-Type": "text/html"}
	if b {
		h["Content-Type"] = css
	}
	lib.Respond(h, lib.Src())
}

func headerMatch(w http.ResponseWriter) {
	w.Header().Set("Content-Type", css)
	lib.Emit(w, lib.Src())
}

func headerOther(w http.ResponseWriter) {
	w.Header().Set("Content-Type", "text/html")
	lib.Emit(w, lib.Src())
}

func headerUndecided(w http.ResponseWriter, ct string) {
	w.Header().Set("Content-Type", ct)
	lib.Emit(w, lib.Src())
}

func headerBranch(w http.ResponseWriter, b bool) {
	if b {
		w.Header().Set("Content-Type", css)
	}
	lib.Emit(w, lib.Src())
}

// The writer is followed back to the response in the function.
func writerMatch(w http.ResponseWriter) {
	w.Header().Set("Content-Type", css)
	var out io.Writer = w
	lib.Out(out, lib.Src())
}

func writerOther(w http.ResponseWriter) {
	var out io.Writer = w
	lib.Out(out, lib.Src())
}

// The callers say what the writer is: the source is in the helper's caller.
func helper(out io.Writer, s string) { lib.Out(out, s) }

func callerMatch(w http.ResponseWriter) {
	w.Header().Set("Content-Type", css)
	helper(w, lib.Src())
}

func callerOther(w http.ResponseWriter) {
	w.Header().Set("Content-Type", "text/html")
	helper(w, lib.Src())
}

func callerUndecided(w http.ResponseWriter, ct string) {
	w.Header().Set("Content-Type", ct)
	helper(w, lib.Src())
}

func callerBranch(w http.ResponseWriter, b bool) {
	if b {
		w.Header().Set("Content-Type", css)
	}
	helper(w, lib.Src())
}

// Two helpers deep.
func middle(out io.Writer, s string) { helper(out, s) }

func deepMatch(w http.ResponseWriter) {
	w.Header().Set("Content-Type", css)
	middle(w, lib.Src())
}

// A writer that nothing says: only "plain" says that it may be a response.
type holder struct{ out io.Writer }

func elsewhere(h *holder) { lib.Out(h.out, lib.Src()) }

// The header that keeps the sinks of the conditions off says nothing about a sink that has none of them.
func raw(out io.Writer, s string) { lib.Raw(out, s) }

func callerRaw(w http.ResponseWriter) {
	w.Header().Set("Content-Type", css)
	raw(w, lib.Src())
}

func rawOther(w http.ResponseWriter) {
	w.Header().Set("Content-Type", "text/html")
	raw(w, lib.Src())
}

// Both sides of one use: CSS or plain text, but not plain text.
func pick(out io.Writer, s string) { lib.Pick(out, s) }

func pickCSS(w http.ResponseWriter) {
	w.Header().Set("content-type", "text/css")
	pick(w, lib.Src())
}

func pickPlain(w http.ResponseWriter) {
	w.Header().Set("content-type", "text/plain")
	pick(w, lib.Src())
}

func pickNone(w http.ResponseWriter) { pick(w, lib.Src()) }

func main() {
	constantMatch()
	constantOther()
	constantUndecided("")
	constantBranch(true)
	mapMatch()
	mapOther()
	mapUndecided(nil)
	mapBranch(true)
	headerMatch(nil)
	headerOther(nil)
	headerUndecided(nil, "")
	headerBranch(nil, true)
	writerMatch(nil)
	writerOther(nil)
	callerMatch(nil)
	callerOther(nil)
	callerUndecided(nil, "")
	callerBranch(nil, true)
	deepMatch(nil)
	elsewhere(&holder{})
	callerRaw(nil)
	rawOther(nil)
	pickCSS(nil)
	pickPlain(nil)
	pickNone(nil)
}
