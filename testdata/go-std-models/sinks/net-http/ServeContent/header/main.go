package main

import (
	"net/http"
	"time"

	"rivuslab/lab"
)

func main() {
	serve(nil, nil)
}

func serve(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/plain")
	http.ServeContent(w, r, "x", time.Time{}, lab.SourceReadSeeker())
}
