package main

import (
	"bytes"
	"go/ast"
	"go/parser"
	"go/token"
	"path/filepath"
	"reflect"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"go.yaml.in/yaml/v4"

	"github.com/yagihash/rivus/internal/model"
)

// testString is a string of a test that writes a rule file of the current format, or a part of one.
type testString struct {
	path       string
	start, end int // the offsets of the expression
	line, last int // its first and last line
	text       string
	joined     bool // it is added to something that is not a literal

	converted []byte // the one file that replaces it, or nil
	reasons   []reason
}

// reason is why a string is not converted: the class that is counted, and what is said at its place.
type reason struct{ class, detail string }

func (s *testString) on(line int) bool { return line >= s.line && line <= s.last }

func (s *testString) refuse(class string) {
	s.reasons = append(s.reasons, reason{class, class})
}

// ruleKeys are the top-level keys that only a rule file of the current format has: its lists, its name and what it
// says of itself.
var ruleKeys = func() []string {
	out := []string{"ruleset", "self_first", "replaces_bodies", "pack"}
	t := reflect.TypeFor[model.RuleSet]()
	for i := range t.NumField() {
		f := t.Field(i)
		if key, _, _ := strings.Cut(f.Tag.Get("yaml"), ","); key != "" && key != "-" && f.Type.Kind() == reflect.Slice {
			out = append(out, key)
		}
	}
	return out
}()

var (
	topLine    = regexp.MustCompile(`(?m)^(` + strings.Join(ruleKeys, "|") + `):`)
	rowLine    = regexp.MustCompile(`(?m)^\s*-\s*\{?\s*(symbol|field|marker|kind):\s`)
	formatVerb = regexp.MustCompile(`%[-+# 0-9.*\[\]]*[vTtbcdoOqxXUeEfFgGspw]`)
)

// isRules says whether a string looks like rules of the current format. It takes too much rather than too little: what
// is not a rule file is then listed as refused.
func isRules(s string) bool {
	if !strings.Contains(s, ":") {
		return false
	}
	var top map[string]any
	if yaml.Unmarshal([]byte(s), &top) == nil {
		if _, ok := top["model"]; ok { // a model file of the new format
			return false
		}
		if slices.ContainsFunc(ruleKeys, func(k string) bool { _, ok := top[k]; return ok }) {
			return true
		}
	}
	return topLine.MatchString(s) || rowLine.MatchString(s)
}

// operands are the parts of a chain of +.
func operands(e ast.Expr) []ast.Expr {
	switch x := e.(type) {
	case *ast.BinaryExpr:
		if x.Op == token.ADD {
			return append(operands(x.X), operands(x.Y)...)
		}
	case *ast.ParenExpr:
		return operands(x.X)
	}
	return []ast.Expr{e}
}

// stringOf is the value of an expression that is made of string literals only.
func stringOf(e ast.Expr) (string, bool) {
	var out strings.Builder
	for _, o := range operands(e) {
		lit, ok := o.(*ast.BasicLit)
		if !ok || lit.Kind != token.STRING {
			return "", false
		}
		s, err := strconv.Unquote(lit.Value)
		if err != nil {
			return "", false
		}
		out.WriteString(s)
	}
	return out.String(), true
}

// nameOf is the name of a variable, or of the field that is read.
func nameOf(e ast.Expr) string {
	switch x := e.(type) {
	case *ast.Ident:
		return x.Name
	case *ast.SelectorExpr:
		return x.Sel.Name
	}
	return ""
}

// joinedNames are the names that the tests of a directory add to other strings.
func joinedNames(dir string) (map[string]bool, error) {
	paths, err := filepath.Glob(filepath.Join(dir, "*_test.go"))
	if err != nil {
		return nil, err
	}
	out := map[string]bool{}
	for _, path := range paths {
		f, err := parser.ParseFile(token.NewFileSet(), path, nil, parser.SkipObjectResolution)
		if err != nil {
			return nil, err
		}
		ast.Inspect(f, func(n ast.Node) bool {
			switch x := n.(type) {
			case *ast.BinaryExpr:
				if x.Op == token.ADD {
					for _, o := range operands(x) {
						if name := nameOf(o); name != "" {
							out[name] = true
						}
					}
				}
			case *ast.AssignStmt:
				if x.Tok == token.ADD_ASSIGN {
					for _, o := range []ast.Expr{x.Lhs[0], x.Rhs[0]} {
						if name := nameOf(o); name != "" {
							out[name] = true
						}
					}
				}
			}
			return true
		})
	}
	return out, nil
}

// ruleStrings are the strings of rules of a test file, in its order.
func ruleStrings(path string, joined map[string]bool) ([]*testString, error) {
	set := token.NewFileSet()
	f, err := parser.ParseFile(set, path, nil, parser.SkipObjectResolution)
	if err != nil {
		return nil, err
	}
	var out []*testString
	named := map[ast.Expr]bool{} // the values that a joined name stands for
	name := func(to ast.Expr, value ast.Expr) {
		if joined[nameOf(to)] {
			named[value] = true
		}
	}
	add := func(e ast.Expr, text string, isJoined bool) {
		if !isRules(text) {
			return
		}
		from, to := set.Position(e.Pos()), set.Position(e.End())
		out = append(out, &testString{path: path, start: from.Offset, end: to.Offset, line: from.Line, last: to.Line, text: text, joined: isJoined || named[e]})
	}
	var visit func(n ast.Node) bool
	visit = func(n ast.Node) bool {
		switch x := n.(type) {
		case *ast.ValueSpec:
			for i, v := range x.Values {
				if i < len(x.Names) {
					name(x.Names[i], v)
				}
			}
		case *ast.AssignStmt:
			for i, v := range x.Rhs {
				if i < len(x.Lhs) {
					name(x.Lhs[i], v)
				}
				if x.Tok == token.ADD_ASSIGN {
					named[v] = true
				}
			}
		case *ast.KeyValueExpr:
			name(x.Key, x.Value)
		case *ast.BasicLit:
			if s, ok := stringOf(x); ok {
				add(x, s, false)
			}
		case *ast.BinaryExpr:
			if x.Op != token.ADD {
				return true
			}
			if s, ok := stringOf(x); ok {
				add(x, s, false)
				return false
			}
			for _, o := range operands(x) {
				if s, ok := stringOf(o); ok {
					add(o, s, true)
				} else {
					ast.Inspect(o, visit)
				}
			}
			return false
		}
		return true
	}
	ast.Inspect(f, visit)
	return out, nil
}

// convert fills in the file that replaces the string, or why there is none.
func (s *testString) convert(have map[string]bool) error {
	switch {
	case formatVerb.MatchString(s.text):
		s.refuse("a format string")
		return nil
	case s.joined:
		s.refuse("joined with other strings")
		return nil
	}
	rs, err := model.Parse(strings.NewReader(s.text), s.path)
	if err != nil {
		class := "rivus refuses it (wrong on purpose, or a part of a file)"
		if !topLine.MatchString(s.text) {
			class = "a part of a file"
		}
		s.reasons = append(s.reasons, reason{class, class + ": " + err.Error()})
		return nil
	}
	var doc yaml.Node
	if err := yaml.NewDecoder(bytes.NewReader([]byte(s.text))).Decode(&doc); err != nil {
		return err
	}
	if len(commentsIn(&doc)) > 0 {
		s.refuse("comments, which would be lost")
	}
	// the names of the model and of the file are by the place, so that two strings do not take the same one
	stem := strings.TrimSuffix(filepath.Base(s.path), "_test.go") + "-" + strconv.Itoa(s.line)
	u, err := convertUser(stem+".yaml", []byte(s.text), rs, have)
	if err != nil {
		s.reasons = append(s.reasons, reason{"the conversion fails", "the conversion fails: " + err.Error()})
		return nil
	}
	for _, h := range u.byHand {
		class := h.reason
		if strings.HasPrefix(class, "rivus has rows of ") {
			class = "rivus has rows of the target"
		}
		s.reasons = append(s.reasons, reason{"to be moved by hand: " + class, "to be moved by hand: " + h.reason})
	}
	switch {
	case len(s.reasons) > 0:
	case len(u.files) == 0:
		s.refuse("says nothing")
	case len(u.files) > 1:
		s.refuse("needs a model file and a rule file, and a string holds one")
	default:
		s.converted = u.files[0].Data
	}
	return nil
}
