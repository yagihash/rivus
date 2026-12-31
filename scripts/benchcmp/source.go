package main

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path"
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
	forOf   map[Pos]Pos         // the `range` keyword of a range statement -> the start of the statement (`for`)
	stmtOf  map[Pos]Pos         // the keyword of a go or defer statement -> the start of the call that the statement makes
	callees map[string][]string // function -> the functions of the fixture that its body names, sorted
	direct  map[string][]string // callees without the guess of x.m (every method m of the fixture): the functions named as identifiers only, sorted
	funcs   map[string]bool     // the functions and methods that the fixture declares
}

// LoadSource parses the .go files of dir (no _test.go).
func LoadSource(dir string) (*Source, error) { return loadSource(dir, false) }

// LoadSourceTree is LoadSource with the .go files of the directories right below dir too (a combo fixture of rivus-bench: carrier/carrier.go is a
// second package). A file is named by its path below dir (fileKey), and a call pkg.f of a function f of such a package is a callee as f is.
func LoadSourceTree(dir string) (*Source, error) { return loadSource(dir, true) }

// LoadSourceXmod is LoadSourceTree for a fixture of the context xmod or xwork (two modules, app/ and lib/): the files are app/*.go and lib/<package>/*.go, named
// by their path below dir, and a call pkg.f of a function f of a package of lib is a callee as f is.
func LoadSourceXmod(dir string) (*Source, error) {
	app, err := filepath.Glob(filepath.Join(dir, "app", "*.go"))
	if err != nil {
		return nil, err
	}
	lib, err := filepath.Glob(filepath.Join(dir, "lib", "*", "*.go"))
	if err != nil {
		return nil, err
	}
	return loadSourceFiles(dir, append(app, lib...), true, "lib")
}

func loadSource(dir string, tree bool) (*Source, error) {
	names, err := filepath.Glob(filepath.Join(dir, "*.go"))
	if err != nil {
		return nil, err
	}
	if tree {
		sub, err := filepath.Glob(filepath.Join(dir, "*", "*.go"))
		if err != nil {
			return nil, err
		}
		names = append(names, sub...)
	}
	return loadSourceFiles(dir, names, tree, "")
}

// loadSourceFiles parses the .go files names of dir. pkgs is the directory below dir that holds the packages that a file imports (empty: dir itself).
func loadSourceFiles(dir string, names []string, tree bool, pkgs string) (*Source, error) {
	subpkgs := map[string]bool{} // the names under which a file imports a package of a directory below dir
	sort.Strings(names)
	abs, err := filepath.Abs(dir)
	if err != nil {
		return nil, err
	}
	s := &Source{dir: abs, files: map[string]bool{}, startOf: map[Pos]Pos{}, forOf: map[Pos]Pos{}, stmtOf: map[Pos]Pos{}, callees: map[string][]string{}, direct: map[string][]string{}, funcs: map[string]bool{}}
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
		if tree {
			rel, err := filepath.Rel(dir, n)
			if err != nil {
				return nil, err
			}
			base = fileKey(rel)
			for _, im := range f.Imports {
				p := strings.Trim(im.Path.Value, `"`)
				if _, err := os.Stat(filepath.Join(dir, pkgs, path.Base(p))); err != nil || !strings.HasSuffix(p, "/"+path.Base(p)) {
					continue
				}
				if im.Name != nil {
					subpkgs[im.Name.Name] = true
				} else {
					subpkgs[path.Base(p)] = true
				}
			}
		}
		s.files[base] = true
		pos := func(p token.Pos) Pos {
			q := fset.Position(p)
			return Pos{File: base, Line: q.Line, Col: q.Column}
		}
		ast.Inspect(f, func(n ast.Node) bool {
			if c, ok := n.(*ast.CallExpr); ok {
				s.startOf[pos(c.Lparen)] = pos(c.Pos())
			}
			switch g := n.(type) {
			case *ast.GoStmt:
				s.stmtOf[pos(g.Go)] = pos(g.Call.Pos())
			case *ast.DeferStmt:
				s.stmtOf[pos(g.Defer)] = pos(g.Call.Pos())
			}
			if r, ok := n.(*ast.RangeStmt); ok && r.Range.IsValid() {
				s.forOf[pos(r.Range)] = pos(r.For)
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
		dset := map[string]bool{}
		ast.Inspect(d.Body, func(n ast.Node) bool {
			switch x := n.(type) {
			case *ast.SelectorExpr:
				// x.m: every method m of the fixture (the type of x is not resolved), and the function pkg.f is not one of the fixture
				for _, m := range methods[x.Sel.Name] {
					set[m] = true
				}
				// pkg.f: a function f of a package of the fixture (LoadSourceTree only)
				if id, ok := x.X.(*ast.Ident); ok && subpkgs[id.Name] && s.funcs[x.Sel.Name] {
					set[x.Sel.Name], dset[x.Sel.Name] = true, true
				}
				ast.Inspect(x.X, func(n ast.Node) bool { return visitIdent(n, s, set, dset) })
				return false
			case *ast.Ident:
				return visitIdent(n, s, set, dset)
			}
			return true
		})
		name := declName(d)
		delete(set, name)
		delete(dset, name)
		s.callees[name] = sortedSet(set)
		s.direct[name] = sortedSet(dset)
	}
	return s, nil
}

func visitIdent(n ast.Node, s *Source, set, dset map[string]bool) bool {
	if id, ok := n.(*ast.Ident); ok && s.funcs[id.Name] {
		set[id.Name] = true
		dset[id.Name] = true
	}
	return true
}

func sortedSet(set map[string]bool) []string {
	var out []string
	for c := range set {
		out = append(out, c)
	}
	sort.Strings(out)
	return out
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
//
// The last part is an approximation: `x.m` is every method named m of the fixture, whatever the type of x is. A function that is not the callee
// is counted, so that the uncertainty of an unrelated method can make a row "uncertain": the silent misses come out fewer than they are (they go to
// UncertainMiss). ReachExact is the reach without that guess; see Result.approxFor.
func (s *Source) Reach(fn string) map[string]bool {
	return reach(fn, s, func(s *Source) map[string][]string { return s.callees })
}

// ReachExact is Reach without the methods that are only named by `x.m` (the functions named as identifiers are kept): a subset of Reach.
func (s *Source) ReachExact(fn string) map[string]bool {
	return reach(fn, s, func(s *Source) map[string][]string { return s.direct })
}

func reach(fn string, s *Source, edges func(*Source) map[string][]string) map[string]bool {
	out := map[string]bool{fn: true}
	if s == nil {
		return out
	}
	e := edges(s)
	queue := []string{fn}
	for len(queue) > 0 {
		f := queue[0]
		queue = queue[1:]
		for _, c := range e[f] {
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

// normalizeSink is normalize for the sink of a flow. rivus reports the sink that a go or defer statement calls directly at the keyword of the statement,
// which is where the ground truth of the calls puts such a call; the ground truth of the flows puts the sink at the start of the call. Only the keyword
// stands for that one call: another call of the line, or a call in the body of a function literal that the statement calls, keeps its own place.
func (s *Source) normalizeSink(p Pos) Pos {
	if s != nil {
		if q, ok := s.stmtOf[p]; ok {
			return q
		}
	}
	return s.normalize(p)
}

// normalizeDecl turns the declaration place that rivus reports for a function into the one of the ground truth. The body of a range-over-func loop is a
// function that rivus declares at the `range` keyword; the ground truth (rivus-bench, "range-body") declares it at the start of the loop (`for`).
func (s *Source) normalizeDecl(p Pos) Pos {
	if s != nil {
		if q, ok := s.forOf[p]; ok {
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
