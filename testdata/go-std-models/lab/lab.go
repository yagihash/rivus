// Package lab holds the sources and the sinks that every snippet uses.
// They are named by lab.yaml, so no builtin source or sink is needed.
// Its own code calls no function of the standard library.
package lab

import (
	"archive/zip"
	"bufio"
	"bytes"
	"compress/gzip"
	"context"
	"crypto/ecdsa"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"database/sql"
	"encoding/csv"
	"encoding/json"
	"flag"
	"go/ast"
	"go/scanner"
	"go/types"
	"io"
	"io/fs"
	"log/slog"
	"math/big"
	"mime/multipart"
	"net"
	"net/http"
	"net/mail"
	"net/netip"
	"net/textproto"
	"net/url"
	"os"
	"regexp"
	"regexp/syntax"
	"runtime"
	"strings"
	"syscall"
	"text/template"
	"time"
)

var v any

//go:noinline
func Source() string { return "" }

//go:noinline
func SourceInt() int { return 0 }

//go:noinline
func SourceRune() rune { return 0 }

//go:noinline
func SourceReader() io.Reader { return nil }

//go:noinline
func SourceFile() *os.File { return nil }

//go:noinline
func SourceBuffer() *bytes.Buffer { return nil }

//go:noinline
func SourceIP() net.IP { return nil }

//go:noinline
func SourceDuration() time.Duration { return 0 }

//go:noinline
func SourceTime() time.Time { return time.Time{} }

//go:noinline
func SourceReadSeeker() io.ReadSeeker { return nil }

//go:noinline
func SourceRequest() *http.Request { return nil }

//go:noinline
func SourceMultipartReader() *multipart.Reader { return nil }

//go:noinline
func SourcePart() *multipart.Part { return nil }

//go:noinline
func SourceBytes() []byte { return nil }

//go:noinline
func SourceURL() *url.URL { return nil }

//go:noinline
func SourceUserinfo() *url.Userinfo { return nil }

//go:noinline
func SourceResponse() *http.Response { return nil }

//go:noinline
func SourceBufReader() *bufio.Reader { return nil }

//go:noinline
func SourceReaderAt() io.ReaderAt { return nil }

//go:noinline
func SourceSectionReader() *io.SectionReader { return nil }

//go:noinline
func SourceLimitedReader() *io.LimitedReader { return nil }

//go:noinline
func SourceNumber() json.Number { return "" }

//go:noinline
func SourceCSVReader() *csv.Reader { return nil }

//go:noinline
func SourceMap() map[string]string { return nil }

//go:noinline
func SourceValues() url.Values { return nil }

//go:noinline
func SourceHeader() http.Header { return nil }

//go:noinline
func SourceDecoder() *json.Decoder { return nil }

//go:noinline
func SourceForm() *multipart.Form { return nil }

//go:noinline
func SourceResponseController() *http.ResponseController { return nil }

//go:noinline
func SourceScanner() *bufio.Scanner { return nil }

//go:noinline
func SourceSlogValue() slog.Value { return slog.Value{} }

//go:noinline
func SourceZipFile() *zip.File { return nil }

//go:noinline
func SourceBigInt() *big.Int { return nil }

//go:noinline
func SourceBytesReader() *bytes.Reader { return nil }

//go:noinline
func SourcePkixName() pkix.Name { return pkix.Name{} }

//go:noinline
func SourceContext() context.Context { return nil }

//go:noinline
func SourceCert() *x509.Certificate { return nil }

//go:noinline
func SourceCSR() *x509.CertificateRequest { return nil }

//go:noinline
func SourceMailAddress() *mail.Address { return nil }

//go:noinline
func SourceRegexp() *regexp.Regexp { return nil }

//go:noinline
func SourceTextprotoReader() *textproto.Reader { return nil }

//go:noinline
func SourceMultipartWriter() *multipart.Writer { return nil }

//go:noinline
func SourcePrefix() netip.Prefix { return netip.Prefix{} }

//go:noinline
func SourceAddrPort() netip.AddrPort { return netip.AddrPort{} }

//go:noinline
func SourceAddr() netip.Addr { return netip.Addr{} }

// RW is a ResponseWriter that is not a source.
//
//go:noinline
func RW() http.ResponseWriter { return nil }

// Cond is a condition rivus cannot decide.
//
//go:noinline
func Cond() bool { return v != nil }

//go:noinline
func Sink(s string) { v = s }

//go:noinline
func SinkBytes(b []byte) { v = b }

//go:noinline
func SinkAny(x any) { v = x }

// SinkXSS is a sink of category xss, to see what a sanitizer neutralises; Sink (command) is a category it does not.
//
//go:noinline
func SinkXSS(s string) { v = s }

//go:noinline
func SourceECDSAPub() *ecdsa.PublicKey { var x *ecdsa.PublicKey; return x }

//go:noinline
func SourceTLSConn() *tls.Conn { var x *tls.Conn; return x }

//go:noinline
func SourceProcessState() *os.ProcessState { var x *os.ProcessState; return x }

//go:noinline
func SourceProcess() *os.Process { var x *os.Process; return x }

//go:noinline
func SourceFlagSet() *flag.FlagSet { var x *flag.FlagSet; return x }

//go:noinline
func SourceBuilder() *strings.Builder { var x *strings.Builder; return x }

//go:noinline
func SourceIPMask() net.IPMask { var x net.IPMask; return x }

//go:noinline
func SourceTimer() *time.Timer { var x *time.Timer; return x }

//go:noinline
func SourceTicker() *time.Ticker { var x *time.Ticker; return x }

//go:noinline
func SourceServer() *http.Server { var x *http.Server; return x }

//go:noinline
func SourceWaitStatus() syscall.WaitStatus { var x syscall.WaitStatus; return x }

//go:noinline
func SourceSignal() syscall.Signal { var x syscall.Signal; return x }

//go:noinline
func SourceStrings() []string { var x []string; return x }

//go:noinline
func SourceConn() net.Conn { var x net.Conn; return x }

//go:noinline
func SourceTLSConfig() *tls.Config { var x *tls.Config; return x }

//go:noinline
func SourceRows() *sql.Rows { var x *sql.Rows; return x }

//go:noinline
func SourceFunc() *runtime.Func { var x *runtime.Func; return x }

//go:noinline
func SourceSyntaxRegexp() *syntax.Regexp { var x *syntax.Regexp; return x }

//go:noinline
func SourceTemplate() *template.Template { var x *template.Template; return x }

//go:noinline
func SourceGzipReader() *gzip.Reader { var x *gzip.Reader; return x }

//go:noinline
func SourceECDSAPriv() *ecdsa.PrivateKey { var x *ecdsa.PrivateKey; return x }

//go:noinline
func SourceExpr() ast.Expr { var x ast.Expr; return x }

//go:noinline
func SourceFS() fs.FS { var x fs.FS; return x }

//go:noinline
func SourceStmt() *sql.Stmt { var x *sql.Stmt; return x }

//go:noinline
func SourcePipeWriter() *io.PipeWriter { var x *io.PipeWriter; return x }

//go:noinline
func SourceTypesScope() *types.Scope { var x *types.Scope; return x }

//go:noinline
func SourceTypesVar() *types.Var { var x *types.Var; return x }

//go:noinline
func SourceGoScanner() *scanner.Scanner { var x *scanner.Scanner; return x }
