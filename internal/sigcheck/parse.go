package sigcheck

import (
	"errors"
	"go/ast"
	"go/parser"
	"go/token"
	"regexp"
	"strconv"
	"strings"
)

// Signature is a written function type that has been read.
type Signature struct {
	fn *ast.FuncType
	// paths are the import paths of the qualified names, by the name that stands for each in fn
	paths map[string]string
}

// qualified is a name with the import path before it, which the Go parser does not take. A string literal (a struct
// tag) is taken first, so that a dot in it is not read as such a name.
var qualified = regexp.MustCompile(`"(?:[^"\\]|\\.)*"|` + "`[^`]*`" + `|([\p{L}\p{N}_][\p{L}\p{N}_~+-]*(?:[./][\p{L}\p{N}_~+-]+)*)\.([\p{L}_][\p{L}\p{N}_]*)`)

var errNotAType = errors.New("not a function type")

// Parse reads a written Go signature, such as `func(string, ...bool) error` or `func[T any]([]T)`.
func Parse(s string) (*Signature, error) {
	paths := map[string]string{}
	names := map[string]string{}
	s = qualified.ReplaceAllStringFunc(s, func(m string) string {
		if m[0] == '"' || m[0] == '`' {
			return m
		}
		at := strings.LastIndex(m, ".")
		path, name := m[:at], m[at+1:]
		q, ok := names[path]
		if !ok {
			q = "_q" + strconv.Itoa(len(names))
			names[path], paths[q] = q, path
		}
		return q + "." + name
	})
	rest, ok := strings.CutPrefix(s, "func")
	if !ok || rest == "" || (rest[0] != '(' && rest[0] != '[') {
		return nil, errNotAType
	}
	f, err := parser.ParseFile(token.NewFileSet(), "", "package p\nfunc _"+rest, 0)
	if err != nil || len(f.Decls) != 1 {
		return nil, errNotAType
	}
	d, ok := f.Decls[0].(*ast.FuncDecl)
	if !ok || d.Body != nil {
		return nil, errNotAType
	}
	return &Signature{fn: d.Type, paths: paths}, nil
}
