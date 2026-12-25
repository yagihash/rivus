package limits

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/printer"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/yagihash/rivus/internal/taint"
)

const root = "../.."

// goDirs are the packages whose constants are looked at: those that cut off what a flow goes through.
var goDirs = []string{"internal/taint", "internal/sites", "internal/valuecalls", "internal/ir", "internal/model", "internal/frontend", "internal/sg", "internal/irssa", "internal/runlimit", "internal/runsite"}

// limitName matches the names that a limit is given; a constant with a number of 2 or more is looked at whatever its name.
var limitName = regexp.MustCompile(`^max|[a-z_]Max|^Max|Most|[Ll]imit|[Bb]udget|^MAX_|_MAX`)

// Every constant that may be a limit has a row, or is named as none, and the rows say what the source says.
func TestEveryLimitConstantHasARow(t *testing.T) {
	t.Parallel()
	found := goConstants(t)
	for k, v := range extractorConstants(t) {
		found[k] = v
	}
	if len(found) < 40 {
		t.Fatalf("only %d constants found: the walk looks at the wrong files", len(found))
	}
	rows := map[string]string{}
	for _, l := range constants {
		k := l.file + ":" + l.name
		if _, ok := rows[k]; ok {
			t.Errorf("%s has two rows", k)
		}
		rows[k] = l.value
		v, ok := found[k]
		switch {
		case !ok:
			t.Errorf("%s has a row, and there is no such constant: remove the row", k)
		case v != l.value:
			t.Errorf("%s is %s, the row says %s: check the class and what happens past it again", k, v, l.value)
		}
	}
	for k, v := range found {
		_, row := rows[k]
		_, none := notLimits[k]
		switch {
		case !row && !none:
			t.Errorf("%s = %s has no row: add it to constants (table_test.go), or to notLimits when it bounds nothing that a flow goes through", k, v)
		case row && none:
			t.Errorf("%s is both a row and in notLimits", k)
		}
	}
	for k := range notLimits {
		if _, ok := found[k]; !ok {
			t.Errorf("notLimits names %s, which is not there", k)
		}
	}
}

// Every field of taint.Options is a row or named as no limit, and the rows give the defaults.
func TestEveryOptionHasARow(t *testing.T) {
	t.Parallel()
	def := reflect.ValueOf(taint.DefaultOptions())
	seen := map[string]bool{}
	for _, l := range options {
		seen[l.name] = true
		f := def.FieldByName(l.name)
		if !f.IsValid() {
			t.Errorf("options has a row for %s, which is not a field", l.name)
			continue
		}
		if got := fmt.Sprint(f.Interface()); got != l.value {
			t.Errorf("the default of %s is %s, the row says %s", l.name, got, l.value)
		}
	}
	for i := range def.NumField() {
		name := def.Type().Field(i).Name
		if !seen[name] && !slices.Contains(notLimitOptions, name) {
			t.Errorf("taint.Options.%s has no row: add it to options or notLimitOptions (table_test.go)", name)
		}
	}
}

// Each row has what its class asks for, and the tests and files that it names are there.
func TestRowsAreWhole(t *testing.T) {
	t.Parallel()
	for _, l := range slices.Concat(constants, options, bounds) {
		id := strings.TrimPrefix(l.file+":"+l.name, ":")
		if l.past == "" {
			t.Errorf("%s: nothing says what happens past it", id)
		}
		switch l.class {
		case 'a', 'd':
			if l.why == "" {
				t.Errorf("%s: class %c with no line that shows it", id, l.class)
			}
		case 'b':
			if l.note == "" || len(l.tests) == 0 {
				t.Errorf("%s: class b needs the note and a test that reaches it", id)
			}
		case 'c':
			if l.why == "" {
				t.Errorf("%s: class c needs the smallest shape that loses the flow", id)
			}
		default:
			t.Errorf("%s: class %q", id, l.class)
		}
		if l.file != "" {
			if _, err := os.Stat(filepath.Join(root, l.file)); err != nil {
				t.Errorf("%s: %v", id, err)
			}
		}
		for _, ref := range l.tests {
			file, fn, _ := strings.Cut(ref, ":")
			src, err := os.ReadFile(filepath.Join(root, file))
			if err != nil || !strings.Contains(string(src), "func "+fn+"(") {
				t.Errorf("%s: there is no test %s", id, ref)
			}
		}
	}
}

// goConstants are "file:name" -> value of the constants of goDirs that may be limits: not those of an iota block, not
// strings.
func goConstants(t *testing.T) map[string]string {
	t.Helper()
	out := map[string]string{}
	fset := token.NewFileSet()
	walk(t, goDirs, ".go", func(rel, path string) {
		f, err := parser.ParseFile(fset, path, nil, 0)
		if err != nil {
			t.Fatal(err)
		}
		ast.Inspect(f, func(n ast.Node) bool {
			d, ok := n.(*ast.GenDecl)
			if !ok || d.Tok != token.CONST || usesIota(d) {
				return true
			}
			for _, s := range d.Specs {
				vs := s.(*ast.ValueSpec)
				for i, id := range vs.Names {
					if i >= len(vs.Values) {
						continue
					}
					v := vs.Values[i]
					if b, ok := v.(*ast.BasicLit); ok && b.Kind != token.INT {
						continue
					}
					if _, neg := v.(*ast.UnaryExpr); neg {
						continue
					}
					if !limitName.MatchString(id.Name) && !hasNumber(v) {
						continue
					}
					var b strings.Builder
					if err := printer.Fprint(&b, fset, v); err != nil {
						t.Fatal(err)
					}
					out[rel+":"+id.Name] = b.String()
				}
			}
			return true
		})
	})
	return out
}

func usesIota(d *ast.GenDecl) bool {
	found := false
	ast.Inspect(d, func(n ast.Node) bool {
		if id, ok := n.(*ast.Ident); ok && id.Name == "iota" {
			found = true
		}
		return !found
	})
	return found
}

// hasNumber says whether an integer of 2 or more is written in the expression.
func hasNumber(e ast.Expr) bool {
	found := false
	ast.Inspect(e, func(n ast.Node) bool {
		if b, ok := n.(*ast.BasicLit); ok && b.Kind == token.INT {
			if v, err := strconv.ParseInt(b.Value, 0, 64); err == nil && v >= 2 {
				found = true
			}
		}
		return !found
	})
	return found
}

// extractorConstants are the integer constants of the Rust and Dart extractors.
func extractorConstants(t *testing.T) map[string]string {
	t.Helper()
	out := map[string]string{}
	for _, lang := range []struct {
		dirs []string
		ext  string
		re   *regexp.Regexp
	}{
		{[]string{"extractor/rust/src"}, ".rs", regexp.MustCompile(`(?m)^\s*(?:pub(?:\([^)]*\))?\s+)?(?:const|static)\s+([A-Z][A-Z0-9_]*)\s*:\s*(?:[ui](?:size|\d+))\s*=\s*([^;]+);`)},
		{[]string{"extractor/dart/lib", "extractor/dart/bin"}, ".dart", regexp.MustCompile(`(?m)^\s*(?:static\s+)?const\s+(?:int\s+)?(\w+)\s*=\s*([0-9][^;]*);`)},
	} {
		walk(t, lang.dirs, lang.ext, func(rel, path string) {
			src, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			for _, m := range lang.re.FindAllStringSubmatch(string(src), -1) {
				if m[2] != "0" && m[2] != "1" {
					out[rel+":"+m[1]] = m[2]
				}
			}
		})
	}
	return out
}

// walk calls f for the files of the extension under the dirs that are not tests.
func walk(t *testing.T, dirs []string, ext string, f func(rel, path string)) {
	t.Helper()
	for _, dir := range dirs {
		err := filepath.WalkDir(filepath.Join(root, dir), func(path string, d fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if d.IsDir() {
				if d.Name() == "testdata" {
					return fs.SkipDir
				}
				return nil
			}
			if strings.HasSuffix(path, ext) && !strings.HasSuffix(path, "_test"+ext) {
				rel, err := filepath.Rel(root, path)
				if err != nil {
					return err
				}
				f(filepath.ToSlash(rel), path)
			}
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
	}
}
