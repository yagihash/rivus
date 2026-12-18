// Package app imports lib, which does not type-check: it is not built either, with the flow that is in it.
package app

import (
	"net/http"

	"example.com/allunread/lib"
)

func Handler(w http.ResponseWriter, r *http.Request) {
	_ = lib.Broken()
	http.Redirect(w, r, r.FormValue("next"), http.StatusFound)
}
