package main

import (
	"database/sql"
	"net/http"
	"net/http/httputil"
	"os"
	"os/exec"

	"example.com/tele"
	"github.com/go-playground/validator/v10"
)

type Commit struct {
	SHA    string
	Author string
}

type Writer interface{ Write(p []byte) (int, error) }

type File struct{ *os.File }

func Run(c Commit) { exec.Command(c.SHA) }

func Open(c Commit) { os.Open(c.SHA) }

func Who(c Commit) { os.Open(c.Author) }

func Tagged(r *http.Request, db *sql.DB) {
	db.Exec(tele.Tag(r.FormValue("q")))
	db.Exec(tele.Kept(r.FormValue("k")))
	var rec tele.Rec
	rec.Put(r.FormValue("p"))
	exec.Command(validator.New().Var(r.FormValue("v"), "required").Error())
}

func Send(r *http.Request, w Writer) {
	w.Write([]byte(r.FormValue("w")))
	http.DefaultClient.Do(r)
}

func Proxy() {
	_ = &httputil.ReverseProxy{Director: func(r *http.Request) { r.URL.Host = os.Getenv("H") }}
}

func Read() {
	b, _ := os.ReadFile("sha")
	exec.Command(string(b))
}

func main() { _ = File{} }
