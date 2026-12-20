package main

import (
	"net/http"
	"strings"
	"time"

	"rivuslab/lab"
)

func main() {
	serve(nil, nil)
}

func serve(w http.ResponseWriter, r *http.Request) {
	http.ServeContent(w, r, lab.Source(), time.Time{}, strings.NewReader("ok"))
}
