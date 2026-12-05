package main

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// Source is what the comparison reads of the source of one fixture (a directory of rivus-bench: fixtures/go/<fixture>): where the calls start,
// and which functions a function of the fixture calls. It does not come from rivus: it is read from the files, so that it is the same on every run.
type Source struct {
	dir     string              // the directory of the fixture, absolute
	files   map[string]bool     // base names of the .go files of the fixture
	startOf map[Pos]Pos         // the opening parenthesis of a call -> the start of the call expression
	callees map[string][]string // function -> the functions of the fixture that its body names, sorted
	funcs   map[string]bool     // the functions and methods that the fixture declares
}

// LoadSource parses the .go files of dir (no _test.go).
func LoadSource(dir string) (*Source, error) {
	names, err := filepath.Glob(filepath.Join(dir, "*.go"))
	if err != nil {
		return nil, err
	}
	sort.Strings(names)
	abs, err := filepath.Abs(dir)
	if err != nil {
		return nil, err
	}
	s := &Source{dir: abs, files: map[string]bool{}, startOf: map[Pos]Pos{}, callees: map[string][]string{}, funcs: map[string]bool{}}
	fset := token.NewFileSet()
	var decls []*ast.FuncDecl
	for _, n := range names {
		if strings.HasSuffix(n, "_test.go") {
			continue
		}
		src, err := os.ReadFile(n)
		if err != nil {
			return nil, err
		}
		f, err := parser.ParseFile(fset, n, src, 0)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", n, err)
		}
		base := filepath.Base(n)
		s.files[base] = true
		pos := func(p token.Pos) Pos {
			q := fset.Position(p)
			return Pos{File: base, Line: q.Line, Col: q.Column}
		}
		ast.Inspect(f, func(n ast.Node) bool {
			if c, ok := n.(*ast.CallExpr); ok {
				s.startOf[pos(c.Lparen)] = pos(c.Pos())
			}
			return true
		})
		for _, d := range f.Decls {
			if fd, ok := d.(*ast.FuncDecl); ok && fd.Body != nil {
				decls = append(decls, fd)
			}
		}
	}
	methods := map[string][]string{} // method name -> "T.m" of each type
	for _, d := range decls {
		name := declName(d)
		s.funcs[name] = true
		if d.Recv != nil {
			methods[d.Name.Name] = append(methods[d.Name.Name], name)
		}
	}
	for _, d := range decls {
		set := map[string]bool{}
		ast.Inspect(d.Body, func(n ast.Node) bool {
			switch x := n.(type) {
			case *ast.SelectorExpr:
				// x.m: every method m of the fixture (the type of x is not resolved), and the function pkg.f is not one of the fixture
				for _, m := range methods[x.Sel.Name] {
					set[m] = true
				}
				ast.Inspect(x.X, func(n ast.Node) bool { return visitIdent(n, s, set) })
				return false
			case *ast.Ident:
				return visitIdent(n, s, set)
			}
			return true
		})
		name := declName(d)
		delete(set, name)
		for c := range set {
			s.callees[name] = append(s.callees[name], c)
		}
		sort.Strings(s.callees[name])
	}
	return s, nil
}

func visitIdent(n ast.Node, s *Source, set map[string]bool) bool {
	if id, ok := n.(*ast.Ident); ok && s.funcs[id.Name] {
		set[id.Name] = true
	}
	return true
}

// declName is "f" for a function and "T.m" for a method (the same as funcName gives for the symbol that rivus prints).
func declName(d *ast.FuncDecl) string {
	if d.Recv == nil || len(d.Recv.List) == 0 {
		return d.Name.Name
	}
	t := d.Recv.List[0].Type
	for {
		switch x := t.(type) {
		case *ast.StarExpr:
			t = x.X
			continue
		case *ast.ParenExpr:
			t = x.X
			continue
		case *ast.IndexExpr:
			t = x.X
			continue
		case *ast.IndexListExpr:
			t = x.X
			continue
		case *ast.Ident:
			return x.Name + "." + d.Name.Name
		}
		return d.Name.Name
	}
}

// Reach is fn and every function of the fixture that it calls, directly or not. The functions are the ones that a body names: a call, a function
// passed as a value, a method called on any value (all the methods of that name). Without a Source it is fn alone.
func (s *Source) Reach(fn string) map[string]bool {
	out := map[string]bool{fn: true}
	if s == nil {
		return out
	}
	queue := []string{fn}
	for len(queue) > 0 {
		f := queue[0]
		queue = queue[1:]
		for _, c := range s.callees[f] {
			if !out[c] {
				out[c] = true
				queue = append(queue, c)
			}
		}
	}
	return out
}

// normalize turns the place that rivus reports into the one of the ground truth: the opening parenthesis of a call into the start of the call.
func (s *Source) normalize(p Pos) Pos {
	if s != nil {
		if q, ok := s.startOf[p]; ok {
			return q
		}
	}
	return p
}

// inside says whether file, as rivus prints it, is a file of the fixture. rivus prints the path relative to the directory it analysed (-C), or
// absolute. A file outside the directory (the harness of rivus-bench, a library) or without a name is not.
func (s *Source) inside(file string) bool {
	if file == "" {
		return false
	}
	if s == nil {
		return true
	}
	rel := file
	if filepath.IsAbs(file) {
		var err error
		if rel, err = filepath.Rel(s.dir, file); err != nil {
			return false
		}
	}
	rel = filepath.ToSlash(filepath.Clean(rel))
	return s.files[rel] // the fixture is a flat directory
}
