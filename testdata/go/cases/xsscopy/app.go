package xsscopy

import (
	"bufio"
	"bytes"
	"io"
	"net/http"
	"os"
	"os/exec"
	"strings"
)

// A reader or a buffer that holds a value from outside, written into a writer (cmd/rivus/go_xss_copy_test.go). A function
// whose name ends in F has an xss finding, C a css_injection one, R a command_injection one, Q none of them.

func copyStringReaderF(w http.ResponseWriter, r *http.Request) {
	io.Copy(w, strings.NewReader(r.FormValue("x")))
}

func copyBufferedValueF(w http.ResponseWriter, r *http.Request) {
	var b bytes.Buffer
	b.WriteString(r.FormValue("x"))
	io.Copy(w, &b)
}

func copyNF(w http.ResponseWriter, r *http.Request) {
	io.CopyN(w, strings.NewReader(r.FormValue("x")), 10)
}

func copyBufferF(w http.ResponseWriter, r *http.Request) {
	io.CopyBuffer(w, strings.NewReader(r.FormValue("x")), nil)
}

func bufferWriteToF(w http.ResponseWriter, r *http.Request) {
	var b bytes.Buffer
	b.WriteString(r.FormValue("x"))
	b.WriteTo(w)
}

func bytesReaderWriteToF(w http.ResponseWriter, r *http.Request) {
	bytes.NewReader([]byte(r.FormValue("x"))).WriteTo(w)
}

func stringReaderWriteToF(w http.ResponseWriter, r *http.Request) {
	strings.NewReader(r.FormValue("x")).WriteTo(w)
}

func bufioReaderWriteToF(w http.ResponseWriter, r *http.Request) {
	bufio.NewReader(strings.NewReader(r.FormValue("x"))).WriteTo(w)
}

func cssCopyC(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/css")
	io.Copy(w, strings.NewReader(r.FormValue("x")))
}

// --- what is written is read back from the writer

func writeToBufferR(w http.ResponseWriter, r *http.Request) {
	var a, b bytes.Buffer
	a.WriteString(r.FormValue("x"))
	a.WriteTo(&b)
	exec.Command("sh", "-c", b.String()).Run()
}

func bytesReaderToBufferR(w http.ResponseWriter, r *http.Request) {
	var b bytes.Buffer
	bytes.NewReader([]byte(r.FormValue("x"))).WriteTo(&b)
	exec.Command("sh", "-c", b.String()).Run()
}

func stringReaderToBufferR(w http.ResponseWriter, r *http.Request) {
	var b bytes.Buffer
	strings.NewReader(r.FormValue("x")).WriteTo(&b)
	exec.Command("sh", "-c", b.String()).Run()
}

func bufioReaderToBufferR(w http.ResponseWriter, r *http.Request) {
	var b bytes.Buffer
	bufio.NewReader(strings.NewReader(r.FormValue("x"))).WriteTo(&b)
	exec.Command("sh", "-c", b.String()).Run()
}

func copyNToBufferR(w http.ResponseWriter, r *http.Request) {
	var b bytes.Buffer
	io.CopyN(&b, strings.NewReader(r.FormValue("x")), 10)
	exec.Command("sh", "-c", b.String()).Run()
}

func copyBufferToBufferR(w http.ResponseWriter, r *http.Request) {
	var b bytes.Buffer
	io.CopyBuffer(&b, strings.NewReader(r.FormValue("x")), nil)
	exec.Command("sh", "-c", b.String()).Run()
}

func copyBufferScratchR(w http.ResponseWriter, r *http.Request) {
	buf := make([]byte, 64)
	io.CopyBuffer(io.Discard, strings.NewReader(r.FormValue("x")), buf)
	exec.Command("sh", "-c", string(buf)).Run()
}

// --- not a place for xss

func jsonCopyQ(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	io.Copy(w, strings.NewReader(r.FormValue("x")))
	io.CopyN(w, strings.NewReader(r.FormValue("x")), 10)
	io.CopyBuffer(w, strings.NewReader(r.FormValue("x")), nil)
}

func imageWriteToQ(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "image/png")
	var b bytes.Buffer
	b.WriteString(r.FormValue("x"))
	b.WriteTo(w)
	bytes.NewReader([]byte(r.FormValue("x"))).WriteTo(w)
	strings.NewReader(r.FormValue("x")).WriteTo(w)
	bufio.NewReader(strings.NewReader(r.FormValue("x"))).WriteTo(w)
}

func stdoutAndFileQ(w http.ResponseWriter, r *http.Request) {
	io.Copy(os.Stdout, strings.NewReader(r.FormValue("x")))
	strings.NewReader(r.FormValue("x")).WriteTo(os.Stdout)
	bufio.NewReader(strings.NewReader(r.FormValue("x"))).WriteTo(os.Stdout)
	f, err := os.Create("out")
	if err != nil {
		return
	}
	var b bytes.Buffer
	b.WriteString(r.FormValue("x"))
	b.WriteTo(f)
}

func fileToResponseQ(w http.ResponseWriter, r *http.Request) {
	f, err := os.Open("index.html")
	if err != nil {
		return
	}
	io.Copy(w, f)
}
