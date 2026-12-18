// Command taintdebt counts the "debt" of the analysis core (internal/taint and internal/valuecalls) and prints it in a fixed order.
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

func main() {
	root := flag.String("root", ".", "repository root")
	special := flag.String("special", "", "comma-separated file names (without .go) of internal/taint that are special parts")
	flag.Parse()
	if err := run(*root, *special); err != nil {
		fmt.Fprintln(os.Stderr, "taint-debt:", err)
		os.Exit(1)
	}
}

func run(root, special string) error {
	var (
		srcFiles, testFiles, srcLines, testLines int
		fns                                      []fn
		consts                                   []konst
	)
	have := map[string]bool{}
	for _, pkg := range []string{"internal/taint", "internal/valuecalls"} {
		dir := filepath.Join(root, pkg)
		ents, err := os.ReadDir(dir)
		if err != nil {
			return err
		}
		for _, e := range ents {
			if e.IsDir() || !strings.HasSuffix(e.Name(), ".go") {
				continue
			}
			path := filepath.Join(dir, e.Name())
			data, err := os.ReadFile(path)
			if err != nil {
				return err
			}
			n := strings.Count(string(data), "\n")
			if strings.HasSuffix(e.Name(), "_test.go") {
				testFiles++
				testLines += n
				continue
			}
			srcFiles++
			srcLines += n
			if pkg == "internal/taint" {
				have[strings.TrimSuffix(e.Name(), ".go")] = true
			}
			fset := token.NewFileSet()
			f, err := parser.ParseFile(fset, path, data, 0)
			if err != nil {
				return err
			}
			rel := pkg + "/" + e.Name()
			for _, d := range f.Decls {
				switch d := d.(type) {
				case *ast.FuncDecl:
					name := d.Name.Name
					if d.Recv != nil && len(d.Recv.List) == 1 {
						name = recvName(d.Recv.List[0].Type) + "." + name
					}
					fns = append(fns, fn{name, rel, fset.Position(d.End()).Line - fset.Position(d.Pos()).Line + 1})
				case *ast.GenDecl:
					if d.Tok != token.CONST {
						continue
					}
					for _, s := range d.Specs {
						for _, id := range s.(*ast.ValueSpec).Names {
							if strings.HasPrefix(id.Name, "max") {
								consts = append(consts, konst{id.Name, fmt.Sprintf("%s:%d", rel, fset.Position(id.Pos()).Line)})
							}
						}
					}
				}
			}
		}
	}
	var over100, over200 []fn
	for _, f := range fns {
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
	sort.Slice(consts, func(i, j int) bool { return consts[i].where < consts[j].where })

	var parts []string
	for _, p := range strings.Split(special, ",") {
		if p != "" {
			parts = append(parts, p)
		}
	}
	sort.Strings(parts)

	fmt.Printf("files (non-test): %d\nlines (non-test): %d\n", srcFiles, srcLines)
	fmt.Printf("files (test): %d\nlines (test): %d\n", testFiles, testLines)
	fmt.Printf("functions: %d\n", len(fns))
	fmt.Printf("functions over 100 lines: %d\n", len(over100))
	for _, f := range over100 {
		fmt.Printf("  %4d  %s  %s\n", f.lines, f.name, f.file)
	}
	fmt.Printf("functions over 200 lines: %d\n", len(over200))
	for _, f := range over200 {
		fmt.Printf("  %4d  %s  %s\n", f.lines, f.name, f.file)
	}
	fmt.Printf("limit constants (max*): %d\n", len(consts))
	for _, c := range consts {
		fmt.Printf("  %s  %s\n", c.name, c.where)
	}
	if err := printLoosen(root); err != nil {
		return err
	}
	fmt.Printf("special parts: %d\n", len(parts))
	for _, p := range parts {
		if !have[p] {
			fmt.Printf("  %s  (MISSING: no internal/taint/%s.go; fix the list in scripts/taint-debt.sh)\n", p, p)
			continue
		}
		fmt.Printf("  %s\n", p)
	}
	for _, p := range parts {
		if !have[p] {
			return fmt.Errorf("special part %s has no file", p)
		}
	}
	return nil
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
