package xsscontenttype

import (
	"encoding/json"
	"fmt"
	"html"
	"io"
	"net/http"
	"os/exec"
	"strings"
	"time"
)

// A function whose name ends in Q has an xss finding at its write, one whose name ends in CSS has a css_injection
// finding and no xss, any other none
// (cmd/rivus/go_xss_contenttype_test.go).

const jsonType = "application/json"

func q(r *http.Request) string { return r.URL.Query().Get("q") }

// --- not a place for xss: a Content-Type that is not HTML, set as a constant before the write, on every path

func jsonSet(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.Write([]byte(q(r)))
}

func jsonCharset(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("content-type", "Application/JSON; charset=utf-8")
	w.Write([]byte(q(r)))
}

func problemJSON(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/problem+json")
	w.Write([]byte(q(r)))
}

func plainFprintf(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/plain")
	fmt.Fprintf(w, "hello %s", q(r))
}

func plainFprint(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	fmt.Fprint(w, q(r))
}

func plainFprintln(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/plain")
	fmt.Fprintln(w, q(r))
}

func plainWriteString(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/plain")
	io.WriteString(w, q(r))
}

func csvSet(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/csv")
	w.Write([]byte(q(r)))
}

func octetSet(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/octet-stream")
	w.Write([]byte(q(r)))
}

func pngSet(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "image/png")
	w.Write([]byte(q(r)))
}

func viaVariable(w http.ResponseWriter, r *http.Request) {
	h := w.Header()
	h.Set("Content-Type", "text/plain")
	w.Write([]byte(q(r)))
}

func viaConst(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", jsonType)
	w.Write([]byte(q(r)))
}

func twoWrites(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.Write([]byte("["))
	w.Write([]byte(q(r)))
	w.Write([]byte("]"))
}

func otherHeaderAfter(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("X-Request", r.URL.Path)
	w.Header().Set("Cache-Control", "no-store")
	w.Write([]byte(q(r)))
}

func htmlThenJSON(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html")
	w.Header().Set("Content-Type", "application/json")
	w.Write([]byte(q(r)))
}

func bothBranches(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/plain")
	if r.Method == "GET" {
		w.Write([]byte(q(r)))
		return
	}
	w.Write([]byte(q(r)))
}

// audio, video, a playlist and PDF are not run as HTML either; the parameters and the case of the value do not count
func mediaAudioMpeg(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "audio/mpeg")
	w.Write([]byte(q(r)))
}

func mediaAudioMp4(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "audio/mp4")
	w.Write([]byte(q(r)))
}

func mediaAudioAac(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "audio/aac")
	w.Write([]byte(q(r)))
}

func mediaAudioOgg(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "audio/ogg")
	w.Write([]byte(q(r)))
}

func mediaAudioWav(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "audio/wav")
	w.Write([]byte(q(r)))
}

func mediaAudioWebm(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "audio/webm")
	w.Write([]byte(q(r)))
}

func mediaAudioFlac(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "audio/flac")
	w.Write([]byte(q(r)))
}

func mediaVideoMp4(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "video/mp4")
	w.Write([]byte(q(r)))
}

func mediaVideoWebm(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "video/webm")
	w.Write([]byte(q(r)))
}

func mediaVideoOgg(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "video/ogg")
	w.Write([]byte(q(r)))
}

func mediaVideoMpeg(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "video/mpeg")
	w.Write([]byte(q(r)))
}

func mediaVideoMp2t(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "video/mp2t")
	w.Write([]byte(q(r)))
}

func mediaVideoQuicktime(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "video/quicktime")
	w.Write([]byte(q(r)))
}

func mediaAudioMpegurl(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "audio/mpegurl")
	w.Write([]byte(q(r)))
}

func mediaAudioXMpegurl(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "audio/x-mpegurl")
	w.Write([]byte(q(r)))
}

func mediaApplicationVndAppleMpegurl(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/vnd.apple.mpegurl")
	w.Write([]byte(q(r)))
}

func mediaApplicationXMpegurl(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/x-mpegurl")
	w.Write([]byte(q(r)))
}

func mediaApplicationPdf(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/pdf")
	w.Write([]byte(q(r)))
}

func mediaCodecs(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "video/mp4; codecs=avc1.42E01E")
	w.Write([]byte(q(r)))
}

func mediaUpperCase(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "AUDIO/MPEG")
	w.Write([]byte(q(r)))
}

// json.Marshal and MarshalIndent escape < > & only: no sanitizer for xss, a finding with a context_dependent_sanitizer note where the
// response is HTML (or says nothing); a constant JSON Content-Type takes the write away (marshalJSONType)
func marshalQ(w http.ResponseWriter, r *http.Request) {
	b, _ := json.Marshal(map[string]string{"q": q(r)})
	w.Write(b)
}

func marshalJSONType(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	b, _ := json.Marshal(map[string]string{"q": q(r)})
	w.Write(b)
}

func marshalIndentQ(w http.ResponseWriter, r *http.Request) {
	b, _ := json.MarshalIndent(map[string]string{"q": q(r)}, "", " ")
	w.Write(b)
}

func marshalHTMLTypeQ(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html")
	b, _ := json.Marshal(struct{ Q string }{q(r)})
	w.Write(b)
}

func marshalFprintQ(w http.ResponseWriter, r *http.Request) {
	b, _ := json.Marshal([]string{q(r)})
	fmt.Fprintf(w, "%s", b)
}

// --- still a place for xss

func htmlSetQ(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html")
	w.Write([]byte(q(r)))
}

func htmlCharsetQ(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	fmt.Fprint(w, q(r))
}

func svgQ(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "image/svg+xml")
	w.Write([]byte(q(r)))
}

func xhtmlQ(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/xhtml+xml")
	w.Write([]byte(q(r)))
}

func textXMLQ(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/xml")
	w.Write([]byte(q(r)))
}

func appXMLQ(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/xml")
	w.Write([]byte(q(r)))
}

// text/css: not xss but css_injection, at every writer
func writeCSS(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/css")
	w.Write([]byte(q(r)))
}

func fprintCSS(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "Text/CSS; charset=utf-8")
	fmt.Fprint(w, q(r))
}

func fprintlnCSS(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/css")
	fmt.Fprintln(w, q(r))
}

func fprintfCSS(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/css")
	fmt.Fprintf(w, "a { color: %s }", q(r))
}

func fprintfFormatCSS(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/css")
	fmt.Fprintf(w, q(r))
}

func ioWriteStringCSS(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/css")
	io.WriteString(w, q(r))
}

func ioWriterCSS(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/css")
	var out io.Writer = w
	out.Write([]byte(q(r)))
}

func serveContentCSS(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/css")
	http.ServeContent(w, r, "a.css", time.Time{}, strings.NewReader(q(r)))
}

// a type that can be text/css or another safe one is css_injection: neither rule may drop it
func textOrCSSMixedCSS(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/plain")
	if r.URL.Path == "/a.css" {
		w.Header().Set("Content-Type", "text/css")
	}
	fmt.Fprint(w, q(r))
}

func cssOrJSONMixedCSS(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/css")
	if r.URL.Path == "/a.json" {
		w.Header().Set("Content-Type", "application/json")
	}
	w.Write([]byte(q(r)))
}

// the finding is at the write of the helper
func emitMixedCSS(w io.Writer, s string) { fmt.Fprint(w, s) }

func textOrCSSThroughHelper(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/plain")
	if r.URL.Path == "/a.css" {
		w.Header().Set("Content-Type", "text/css")
	}
	emitMixedCSS(w, q(r))
}

// the escaping for HTML is not known to hold in a style sheet: the finding stays, with the note
func escapedCSS(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/css")
	w.Write([]byte(html.EscapeString(q(r))))
}

// a <style> inside HTML is part of the HTML
func styleElementQ(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html")
	fmt.Fprintf(w, "<style>%s</style>", q(r))
}

func dashQ(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/dash+xml")
	w.Write([]byte(q(r)))
}

func javascriptQ(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/javascript")
	w.Write([]byte(q(r)))
}

// one of the two types this handler writes is HTML
func videoOrHTMLQ(w http.ResponseWriter, r *http.Request) {
	if r.Method == "POST" {
		w.Header().Set("Content-Type", "text/html")
	} else {
		w.Header().Set("Content-Type", "video/mp4")
	}
	w.Write([]byte(q(r)))
}

func unknownTypeQ(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/x-something")
	w.Write([]byte(q(r)))
}

func noTypeQ(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte(q(r)))
}

func otherHeaderOnlyQ(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	w.Write([]byte(q(r)))
}

func notConstantQ(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", r.URL.Query().Get("t"))
	w.Write([]byte(q(r)))
}

func notConstantVarQ(w http.ResponseWriter, r *http.Request, ct string) {
	w.Header().Set("Content-Type", ct)
	w.Write([]byte(q(r)))
}

func conditionalSetQ(w http.ResponseWriter, r *http.Request) {
	if r.Method == "POST" {
		w.Header().Set("Content-Type", "application/json")
	}
	w.Write([]byte(q(r)))
}

func setInOneBranchQ(w http.ResponseWriter, r *http.Request) {
	if r.Method == "POST" {
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(q(r)))
		return
	}
	w.Write([]byte(q(r)))
}

func setJSONHelper(w http.ResponseWriter) {
	w.Header().Set("Content-Type", "application/json")
}

func setInOtherFunctionQ(w http.ResponseWriter, r *http.Request) {
	setJSONHelper(w)
	w.Write([]byte(q(r)))
}

func writeInQ(w http.ResponseWriter, s string) {
	w.Write([]byte(s))
}

func callerOfWriteIn(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	writeInQ(w, q(r))
}

func htmlAfterJSONQ(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Content-Type", "text/html")
	w.Write([]byte(q(r)))
}

func htmlInBranchAfterJSONQ(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	if r.Method == "POST" {
		w.Header().Set("Content-Type", "text/html")
	}
	w.Write([]byte(q(r)))
}

// WriteHeader after the Set sends the headers as they are: the Content-Type stays
func writeHeaderBetween(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	w.Write([]byte(q(r)))
}

func writeErrHelper(w http.ResponseWriter, desc string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(400)
	b, _ := json.Marshal(struct {
		D string `json:"d"`
	}{desc})
	w.Write(b)
}

func writeErrCaller(w http.ResponseWriter, r *http.Request) { writeErrHelper(w, q(r)) }

func writeHeaderBetweenCond(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	if r.URL.Path == "/x" {
		w.WriteHeader(http.StatusTeapot)
	}
	w.Write([]byte(q(r)))
}

// a Set after WriteHeader does not take effect, and a second Set may change the type: the sink stays
func writeHeaderThenResetQ(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	w.Header().Set("Content-Type", "text/html")
	w.Write([]byte(q(r)))
}

func writeHeaderOnOnePathBeforeQ(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path == "/x" {
		w.WriteHeader(http.StatusOK)
	}
	w.Header().Set("Content-Type", "application/json")
	w.Write([]byte(q(r)))
}

func writeHeaderBeforeQ(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
	w.Header().Set("Content-Type", "application/json")
	w.Write([]byte(q(r)))
}

func writeBeforeSetQ(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("x"))
	w.Header().Set("Content-Type", "application/json")
	w.Write([]byte(q(r)))
}

func passedBetweenQ(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	http.NotFound(w, r)
	w.Write([]byte(q(r)))
}

func headerPassedQ(w http.ResponseWriter, r *http.Request) {
	h := w.Header()
	h.Set("Content-Type", "application/json")
	h.Del("Content-Type")
	w.Write([]byte(q(r)))
}

func headerStoredQ(w http.ResponseWriter, r *http.Request) {
	h := w.Header()
	h.Set("Content-Type", "application/json")
	h["Content-Type"] = []string{"text/html"}
	w.Write([]byte(q(r)))
}

func closureQ(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	f := func() { w.Header().Set("Content-Type", "text/html") }
	f()
	w.Write([]byte(q(r)))
}

func reassignedQ(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w = wrap(w)
	w.Write([]byte(q(r)))
}

func wrap(w http.ResponseWriter) http.ResponseWriter { return w }

func otherObjectQ(w http.ResponseWriter, r *http.Request, w2 http.ResponseWriter) {
	w2.Header().Set("Content-Type", "application/json")
	w.Write([]byte(q(r)))
}

func loopQ(w http.ResponseWriter, r *http.Request) {
	for i := 0; i < 2; i++ {
		w.Write([]byte(q(r)))
		w.Header().Set("Content-Type", "application/json")
	}
}

// a Marshal'd value is still tainted for the sinks of the other categories
func marshalExecQ(w http.ResponseWriter, r *http.Request) {
	b, _ := json.Marshal([]string{q(r)})
	exec.Command("sh", "-c", string(b)).Run()
}
