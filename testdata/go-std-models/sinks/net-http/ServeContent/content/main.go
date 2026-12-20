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
	http.ServeContent(w, r, "x", time.Time{}, lab.SourceReadSeeker())
}
