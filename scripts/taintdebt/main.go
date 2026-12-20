// Command taintdebt counts the "debt" of the analysis core (internal/taint, internal/valuecalls, internal/graphdb and cmd/rivus) and prints it in a fixed order.
// scripts/taint-debt.sh runs it and holds the definition of a special part; see the comment at the top of that script.
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

type fn struct {
	name  string
	file  string
	lines int
}

type konst struct{ name, where string }

// pkgStat is what one package adds up to (its _test.go files are counted apart).
type pkgStat struct {
	dir                                      string
	srcFiles, testFiles, srcLines, testLines int
	fns                                      []fn
	consts                                   []konst
}

// packages are the counted directories. The first two are the original scope: their sum keeps the first block of the output, so that a
// day's report can be compared with the day before. The rest is added in the lines of "all packages".
var packages = []string{"internal/taint", "internal/valuecalls", "internal/graphdb", "cmd/rivus"}

const originalPackages = 2

func main() {
	root := flag.String("root", ".", "repository root")
	special := flag.String("special", "", "special parts, one per line: a file name of internal/taint (without .go), a path of a file, or path#declaration; (reason) may follow")
	flag.Parse()
	if err := run(*root, *special); err != nil {
		fmt.Fprintln(os.Stderr, "taint-debt:", err)
		os.Exit(1)
	}
}

func run(root, special string) error {
	stats := make([]*pkgStat, 0, len(packages))
	for _, pkg := range packages {
		st, err := scanPackage(root, pkg)
		if err != nil {
			return err
		}
		stats = append(stats, st)
	}
	sum := func(sts []*pkgStat) *pkgStat {
		t := &pkgStat{}
		for _, st := range sts {
			t.srcFiles += st.srcFiles
			t.testFiles += st.testFiles
			t.srcLines += st.srcLines
			t.testLines += st.testLines
			t.fns = append(t.fns, st.fns...)
			t.consts = append(t.consts, st.consts...)
		}
		return t
	}

	parts, err := parseParts(special)
	if err != nil {
		return err
	}

	printStat(sum(stats[:originalPackages]), "")
	if err := printLoosen(root); err != nil {
		return err
	}
	for _, st := range stats {
		fmt.Printf("package %s:\n", st.dir)
		printStat(st, "  ")
	}
	fmt.Printf("all packages (%s):\n", strings.Join(packages, ", "))
	all := sum(stats)
	printCounts(all, "  ")

	fmt.Printf("special parts: %d\n", len(parts))
	var missing []string
	for _, p := range parts {
		if msg := p.check(root); msg != "" {
			fmt.Printf("  %s  (MISSING: %s; fix the list in scripts/taint-debt.sh)\n", p.spec, msg)
			missing = append(missing, p.spec)
			continue
		}
		if p.reason != "" {
			fmt.Printf("  %s  (%s)\n", p.spec, p.reason)
		} else {
			fmt.Printf("  %s\n", p.spec)
		}
	}
	if len(missing) > 0 {
		return fmt.Errorf("special part %s has no file or declaration", strings.Join(missing, ", "))
	}
	return nil
}

func scanPackage(root, pkg string) (*pkgStat, error) {
	st := &pkgStat{dir: pkg}
	dir := filepath.Join(root, pkg)
	ents, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	for _, e := range ents {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".go") {
			continue
		}
		path := filepath.Join(dir, e.Name())
		data, err := os.ReadFile(path)
		if err != nil {
			return nil, err
		}
		n := strings.Count(string(data), "\n")
		if strings.HasSuffix(e.Name(), "_test.go") {
			st.testFiles++
			st.testLines += n
			continue
		}
		st.srcFiles++
		st.srcLines += n
		fset := token.NewFileSet()
		f, err := parser.ParseFile(fset, path, data, 0)
		if err != nil {
			return nil, err
		}
		rel := pkg + "/" + e.Name()
		for _, d := range f.Decls {
			switch d := d.(type) {
			case *ast.FuncDecl:
				name := d.Name.Name
				if d.Recv != nil && len(d.Recv.List) == 1 {
					name = recvName(d.Recv.List[0].Type) + "." + name
				}
				st.fns = append(st.fns, fn{name, rel, fset.Position(d.End()).Line - fset.Position(d.Pos()).Line + 1})
			case *ast.GenDecl:
				if d.Tok != token.CONST {
					continue
				}
				for _, s := range d.Specs {
					for _, id := range s.(*ast.ValueSpec).Names {
						if strings.HasPrefix(id.Name, "max") {
							st.consts = append(st.consts, konst{id.Name, fmt.Sprintf("%s:%d", rel, fset.Position(id.Pos()).Line)})
						}
					}
				}
			}
		}
	}
	return st, nil
}

func printCounts(st *pkgStat, ind string) {
	fmt.Printf("%sfiles (non-test): %d\n%slines (non-test): %d\n", ind, st.srcFiles, ind, st.srcLines)
	fmt.Printf("%sfiles (test): %d\n%slines (test): %d\n", ind, st.testFiles, ind, st.testLines)
	fmt.Printf("%sfunctions: %d\n", ind, len(st.fns))
	var over100, over200 int
	for _, f := range st.fns {
		if f.lines > 100 {
			over100++
		}
		if f.lines > 200 {
			over200++
		}
	}
	fmt.Printf("%sfunctions over 100 lines: %d\n", ind, over100)
	fmt.Printf("%sfunctions over 200 lines: %d\n", ind, over200)
	fmt.Printf("%slimit constants (max*): %d\n", ind, len(st.consts))
}

// printStat prints the counts with the functions over 100 and 200 lines and the max* constants.
func printStat(st *pkgStat, ind string) {
	var over100, over200 []fn
	for _, f := range st.fns {
		if f.lines > 100 {
			over100 = append(over100, f)
		}
		if f.lines > 200 {
			over200 = append(over200, f)
		}
	}
	byLines := func(s []fn) {
		sort.Slice(s, func(i, j int) bool {
			if s[i].lines != s[j].lines {
				return s[i].lines > s[j].lines
			}
			if s[i].file != s[j].file {
				return s[i].file < s[j].file
			}
			return s[i].name < s[j].name
		})
	}
	byLines(over100)
	byLines(over200)
	consts := append([]konst(nil), st.consts...)
	sort.Slice(consts, func(i, j int) bool { return consts[i].where < consts[j].where })

	fmt.Printf("%sfiles (non-test): %d\n%slines (non-test): %d\n", ind, st.srcFiles, ind, st.srcLines)
	fmt.Printf("%sfiles (test): %d\n%slines (test): %d\n", ind, st.testFiles, ind, st.testLines)
	fmt.Printf("%sfunctions: %d\n", ind, len(st.fns))
	fmt.Printf("%sfunctions over 100 lines: %d\n", ind, len(over100))
	for _, f := range over100 {
		fmt.Printf("%s  %4d  %s  %s\n", ind, f.lines, f.name, f.file)
	}
	fmt.Printf("%sfunctions over 200 lines: %d\n", ind, len(over200))
	for _, f := range over200 {
		fmt.Printf("%s  %4d  %s  %s\n", ind, f.lines, f.name, f.file)
	}
	fmt.Printf("%slimit constants (max*): %d\n", ind, len(consts))
	for _, c := range consts {
		fmt.Printf("%s  %s  %s\n", ind, c.name, c.where)
	}
}

// part is one special part: a whole file (file) or one top-level declaration of a file (file#decl).
type part struct {
	spec, reason string
	file, decl   string
}

// parseParts reads the list: one part per line, "spec" or "spec (reason)". A spec with no "/" is a file name of internal/taint.
func parseParts(list string) ([]part, error) {
	var parts []part
	seen := map[string]bool{}
	for _, line := range strings.Split(list, "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		spec, reason, _ := strings.Cut(line, " (")
		reason = strings.TrimSuffix(reason, ")")
		spec = strings.TrimSpace(spec)
		if seen[spec] {
			return nil, fmt.Errorf("special part %s is listed twice", spec)
		}
		seen[spec] = true
		file, decl, _ := strings.Cut(spec, "#")
		if !strings.Contains(file, "/") {
			file = "internal/taint/" + file
		}
		if !strings.HasSuffix(file, ".go") {
			file += ".go"
		}
		parts = append(parts, part{spec: spec, reason: reason, file: file, decl: decl})
	}
	sort.Slice(parts, func(i, j int) bool { return parts[i].spec < parts[j].spec })
	return parts, nil
}

// check returns why the part is not there ("" when it is). A declaration is looked for in the syntax of the file, not in its text.
func (p part) check(root string) string {
	path := filepath.Join(root, p.file)
	data, err := os.ReadFile(path)
	if err != nil {
		return "no file " + p.file
	}
	if p.decl == "" {
		return ""
	}
	f, err := parser.ParseFile(token.NewFileSet(), path, data, 0)
	if err != nil {
		return err.Error()
	}
	for _, d := range f.Decls {
		switch d := d.(type) {
		case *ast.FuncDecl:
			if d.Recv == nil && d.Name.Name == p.decl {
				return ""
			}
		case *ast.GenDecl:
			for _, s := range d.Specs {
				switch s := s.(type) {
				case *ast.ValueSpec:
					for _, id := range s.Names {
						if id.Name == p.decl {
							return ""
						}
					}
				case *ast.TypeSpec:
					if s.Name.Name == p.decl {
						return ""
					}
				}
			}
		}
	}
	return fmt.Sprintf("no declaration %s in %s", p.decl, p.file)
}

func recvName(e ast.Expr) string {
	switch t := e.(type) {
	case *ast.StarExpr:
		return recvName(t.X)
	case *ast.IndexExpr:
		return recvName(t.X)
	case *ast.IndexListExpr:
		return recvName(t.X)
	case *ast.Ident:
		return t.Name
	}
	return "?"
}

// printLoosen counts the entries of scripts/bench/loosen.json: each one is a debt to pay back, so the count is part of the debt.
// It is printed by baseline kind (the directory of "file": programs, axes, combos, std ...), by file and by language.
func printLoosen(root string) error {
	data, err := os.ReadFile(filepath.Join(root, "scripts", "bench", "loosen.json"))
	if err != nil {
		return err
	}
	var entries []struct {
		File string `json:"file"`
		Lang string `json:"lang"`
	}
	if err := json.Unmarshal(data, &entries); err != nil {
		return fmt.Errorf("scripts/bench/loosen.json: %w", err)
	}
	// An entry with no file or lang would be counted under an empty key and hide a malformed entry: refuse it where it enters.
	for i, e := range entries {
		if e.File == "" || e.Lang == "" {
			return fmt.Errorf("scripts/bench/loosen.json: entry %d has an empty file or lang", i)
		}
	}
	kinds, files, langs := map[string]int{}, map[string]int{}, map[string]int{}
	for _, e := range entries {
		kind, _, _ := strings.Cut(e.File, "/")
		kinds[kind]++
		files[e.File]++
		langs[e.Lang]++
	}
	fmt.Printf("loosen.json entries (debt to pay back): %d\n", len(entries))
	for _, g := range []struct {
		title string
		m     map[string]int
	}{{"by baseline kind", kinds}, {"by baseline file", files}, {"by language", langs}} {
		fmt.Printf("  %s:\n", g.title)
		keys := make([]string, 0, len(g.m))
		for k := range g.m {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		for _, k := range keys {
			fmt.Printf("    %s  %d\n", k, g.m[k])
		}
	}
	return nil
}
