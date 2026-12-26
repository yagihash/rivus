package main

import (
	"bytes"
	"errors"
	"flag"
	"fmt"
	"go/format"
	"io"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"github.com/yagihash/rivus/internal/modelfile"
)

// `modelconv gotests [-write] <file|dir|file:line>...` converts the rule files that Go tests write as strings. Each
// place is a test file, a directory of them, or one string by a line it is on. Without -write it only says what it
// would do. A string is replaced only where all of it is converted and the result is one file, since rivus reads one
// YAML document from a file; every other string is listed with its reason.
//
// It does not follow values: a string that code adds a header to through a variable that the name check does not
// see (a value of a map, a field of an unkeyed struct) is converted as if it stood alone, so the tests of a rewritten
// package have to be run.

// The command is told apart here, before main reads its own flags.
func init() {
	if len(os.Args) > 1 && os.Args[1] == "gotests" {
		os.Exit(goTestsCommand(os.Args[2:], os.Stdout, os.Stderr))
	}
}

// inputsOfConversion are the directories whose tests hold rules of the current format as what is converted or compared:
// a walk leaves them out, and they are converted only when they are named.
var inputsOfConversion = []string{"internal/modelfile", "scripts/modelconv"}

func goTestsCommand(args []string, stdout, stderr io.Writer) int {
	flags := flag.NewFlagSet("gotests", flag.ContinueOnError)
	flags.SetOutput(stderr)
	write := flags.Bool("write", false, "rewrite the strings")
	if err := flags.Parse(args); err != nil {
		return 2
	}
	if flags.NArg() == 0 {
		fmt.Fprintln(stderr, "modelconv gotests: name a test file, a directory or file:line")
		return 2
	}
	found, err := convertGoTests(flags.Args())
	if err == nil && *write {
		err = rewrite(found)
	}
	if err != nil {
		fmt.Fprintln(stderr, "modelconv gotests:", printable(err.Error()))
		return 1
	}
	report(stdout, found, *write)
	return 0
}

// resolved is the one name of a file, however it is named: its offsets hold for one rewrite only, and the
// directories that a walk leaves out are told by the whole path.
func resolved(path string) (string, error) {
	abs, err := filepath.Abs(path)
	if err != nil {
		return "", err
	}
	return filepath.EvalSymlinks(abs)
}

// places are the test files of the arguments, each with the lines that are asked for: none is every string of it.
func places(args []string) (map[string][]int, error) {
	out := map[string][]int{}
	whole := map[string]bool{}
	for _, arg := range args {
		path, line := arg, 0
		if i := strings.LastIndex(arg, ":"); i >= 0 {
			n, err := strconv.Atoi(arg[i+1:])
			if err != nil || n < 1 {
				return nil, fmt.Errorf("%s: what follows the colon is not a line", arg)
			}
			path, line = arg[:i], n
		}
		path, err := resolved(path)
		if err != nil {
			return nil, err
		}
		info, err := os.Stat(path)
		if err != nil {
			return nil, err
		}
		switch {
		case info.IsDir() && line > 0:
			return nil, fmt.Errorf("%s: a directory has no lines", arg)
		case info.IsDir():
			files := 0
			err := filepath.WalkDir(path, func(p string, d fs.DirEntry, err error) error {
				if err != nil {
					return err
				}
				if d.IsDir() {
					slashed := filepath.ToSlash(p)
					left := slices.ContainsFunc(inputsOfConversion, func(dir string) bool { return slashed == dir || strings.HasSuffix(slashed, "/"+dir) })
					if p != path && (left || d.Name() == "testdata" || strings.HasPrefix(d.Name(), ".")) {
						return filepath.SkipDir
					}
					return nil
				}
				if strings.HasSuffix(p, "_test.go") {
					p, err := resolved(p) // a link to a file that is found by its own name too
					if err != nil {
						return err
					}
					whole[p] = true
					files++
				}
				return nil
			})
			if err != nil {
				return nil, err
			}
			if files == 0 {
				return nil, fmt.Errorf("%s: no test files", arg)
			}
		case !strings.HasSuffix(path, "_test.go"):
			return nil, fmt.Errorf("%s: not a test file", arg)
		case line == 0:
			whole[path] = true
		default:
			out[path] = append(out[path], line)
		}
	}
	for path := range whole {
		out[path] = nil
	}
	return out, nil
}

func convertGoTests(args []string) ([]*testString, error) {
	asked, err := places(args)
	if err != nil {
		return nil, err
	}
	sets, err := bundled()
	if err != nil {
		return nil, err
	}
	have := targets(sets...)
	var out []*testString
	joined := map[string]map[string]bool{} // of each directory
	for _, path := range slices.Sorted(maps.Keys(asked)) {
		dir := filepath.Dir(path)
		if joined[dir] == nil {
			if joined[dir], err = joinedNames(dir); err != nil {
				return nil, err
			}
		}
		found, err := ruleStrings(path, joined[dir])
		if err != nil {
			return nil, err
		}
		if lines := asked[path]; lines != nil {
			for _, line := range lines {
				if !slices.ContainsFunc(found, func(s *testString) bool { return s.on(line) }) {
					return nil, fmt.Errorf("%s:%d: no string of rules on this line", path, line)
				}
			}
			found = slices.DeleteFunc(found, func(s *testString) bool { return !slices.ContainsFunc(lines, s.on) })
		}
		for _, s := range found {
			if err := s.convert(have); err != nil {
				return nil, err
			}
		}
		out = append(out, found...)
	}
	if len(out) == 0 {
		return nil, errors.New("no strings of rules found")
	}
	return out, nil
}

// literal is s as a Go string.
func literal(s []byte) []byte {
	if bytes.ContainsAny(s, "`\r") {
		return []byte(strconv.Quote(string(s)))
	}
	return append(append([]byte{'`'}, s...), '`')
}

// rewrite puts the converted strings in their files. What it wrote is not a string of the current format, so doing it
// again changes nothing.
func rewrite(found []*testString) error {
	byFile := map[string][]*testString{}
	for _, s := range found {
		if s.converted != nil {
			byFile[s.path] = append(byFile[s.path], s)
		}
	}
	for _, path := range slices.Sorted(maps.Keys(byFile)) {
		src, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		all := byFile[path] // in the order of the file
		for _, s := range slices.Backward(all) {
			src = slices.Concat(src[:s.start], literal(s.converted), src[s.end:])
		}
		if src, err = format.Source(src); err != nil {
			return fmt.Errorf("%s: %w", path, err)
		}
		if err := os.WriteFile(path, src, 0o644); err != nil {
			return err
		}
	}
	return nil
}

// report lists every string with what becomes of it, then the numbers. The lines are those of the Go source that the
// replaced strings take, before and after.
func report(w io.Writer, found []*testString, written bool) {
	reasons := map[string]int{}
	files := map[string]bool{}
	converted, before, after, left, leftLines := 0, 0, 0, 0, 0
	for _, s := range found {
		files[s.path] = true
		if s.converted != nil {
			converted++
			before += s.last - s.line + 1
			after += bytes.Count(literal(s.converted), []byte("\n")) + 1
			verb := "would convert"
			if written {
				verb = "converted"
			}
			fmt.Fprintf(w, "%s:%d: %s\n", printable(shown(s.path)), s.line, verb)
			continue
		}
		left++
		leftLines += s.last - s.line + 1
		for _, r := range s.reasons {
			fmt.Fprintf(w, "%s:%d: not converted: %s\n", printable(shown(s.path)), s.line, printable(r.detail))
		}
		classes := map[string]bool{}
		for _, r := range s.reasons {
			classes[r.class] = true
		}
		for c := range classes {
			reasons[c]++
		}
	}
	for _, r := range slices.Sorted(maps.Keys(reasons)) {
		fmt.Fprintf(w, "strings not converted, %s: %d\n", printable(r), reasons[r])
	}
	fmt.Fprintf(w, "files: %d, strings: %d, converted: %d (%d lines, %d after), not converted: %d (%d lines)\n",
		len(files), len(found), converted, before, after, left, leftLines)
}

// shown is a resolved path as it is printed: from the working directory where the file is under it.
func shown(path string) string {
	wd, err := os.Getwd()
	if err == nil {
		wd, err = resolved(wd)
	}
	if err == nil {
		if rel, err := filepath.Rel(wd, path); err == nil && filepath.IsLocal(rel) {
			return rel
		}
	}
	return path
}

// printable escapes the control characters of a text of a test file that goes to the terminal, as the errors of
// modelfile do.
func printable(s string) string {
	line := (&modelfile.Error{What: s}).Error()
	return strings.TrimSuffix(strings.TrimPrefix(line, ": : "), "; ")
}
