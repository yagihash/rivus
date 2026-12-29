package goir

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/yagihash/rivus/internal/frontend/gossa"
	"github.com/yagihash/rivus/internal/ir"
)

// A position is the file that holds the code and the place in it, whatever //line directives say; the place they give is
// kept beside it. cgo compiles a copy of a file that points back at it, and there the place is
// the one in the original, also when the original has directives of its own.
func TestPositionsAreOfTheFileThatHoldsTheCode(t *testing.T) {
	t.Parallel()
	const cgoHead = "package pos\n\n/*\nstatic int one(int a, int b) { return a + b; }\nstatic void take(void *p, int n) {}\n#define ONE 1\n*/\nimport \"C\"\nimport \"unsafe\"\n\nvar _ = unsafe.Pointer(nil)\n\n"
	// calls of C functions that cgo rewrites (one over several lines that it puts on one, one line that it puts on two, and one
	// with a function literal, whose lines it writes anew so that they read like later ones), and marks of the calls looked for
	body := func(p string) string {
		return "func " + p + "Run(b []byte) {\n" +
			"\t" + p + "1()\n" +
			// a call inside an argument of a C call, on a line that cgo writes much longer: one above the directive, one below
			"\tC.take(unsafe.Pointer(&b[0]), C.int(" + p + "7()))\n" +
			"\t_ = C.one(5, 6)\n" +
			"\t_ = C.one(1, 2) + C.one(3, 4); " + p + "2()\n" +
			"\tC.take(unsafe.Pointer(&b[0]),\n\t\tC.int(1),\n\t)\n" +
			"\t" + p + "3()\n" +
			"\tC.take(unsafe.Pointer(&b[0]), C.ONE+1)\n" +
			"\tC.take(unsafe.Pointer(&b[0]), C.int(func() int {\n\t\t" + p + "4()\n\t\treturn 1\n\t}()))\n" +
			"\tC.take(unsafe.Pointer(&b[0]), C.int(" + p + "8()))\n" +
			"\t" + p + "5()\n" +
			"}\n"
	}
	funcs := func(p string) string {
		return "\nfunc " + p + "1() {}\nfunc " + p + "2() {}\nfunc " + p + "3() {}\nfunc " + p + "4() {}\nfunc " + p + "5() {}\nfunc " + p + "6() {}\n" +
			"func " + p + "7() int { return 1 }\nfunc " + p + "8() int { return 1 }\n" +
			"func " + p + "Later() int {\n\t" + p + "6()\n\treturn 1\n}\n"
	}
	// directive is put before the second marked call of the body
	with := func(p, directive string) string {
		return strings.Replace(body(p), "\t_ = C.one", directive+"\n\t_ = C.one", 1)
	}
	files := map[string]string{
		"go.mod":   "module example.com/pos\n\ngo 1.22\n",
		"plain.go": "package pos\n\nfunc plainRun() {\n\tplain1()\n//line gram.y:100\n\tplain2()\n//line /etc/other/place.go:777\n\tplain3()\n}\n" + funcs("plain"),
		"cgo.go":   cgoHead + body("cgo") + funcs("cgo"),
		"dir.go":   cgoHead + with("dir", "//line /etc/other/place.go:777") + funcs("dir"),
		"col.go":   cgoHead + with("col", "//line gram.y:5:1") + funcs("col"),
		"top.go":   "//line gram.y:40\n" + cgoHead + body("top") + funcs("top"),
	}
	dir := t.TempDir()
	for name, src := range files {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(src), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	p, err := Load(dir, []string{"."}, gossa.Options{})
	if err != nil {
		t.Fatal(err)
	}
	if len(p.LoadErrors) != 0 {
		t.Skipf("the package does not load here (cgo?): %v", p.LoadErrors)
	}
	prog, err := Extract(p, Options{})
	if err != nil {
		t.Fatal(err)
	}
	texts := NewTexts(p)
	// directive is the file and line that the directive over a marked call gives to the line of it, and whether there is one
	directive := func(prefix, mark string, line int) (ir.DirectivePos, bool) {
		lines := strings.Split(files[prefix+".go"], "\n")
		for i := line - 2; i >= 0; i-- {
			if rest, ok := strings.CutPrefix(lines[i], "//line "); ok {
				parts := strings.Split(rest, ":")
				n, err := strconv.Atoi(parts[1])
				if err != nil {
					t.Fatal(err)
				}
				return ir.DirectivePos{File: parts[0], Line: n + line - i - 2}, true
			}
		}
		return ir.DirectivePos{}, false
	}
	seen := 0
	for _, f := range prog.Funcs {
		for _, b := range f.Blocks {
			for _, in := range b.Instrs {
				if in.Op != ir.OpCall || in.Callee == nil {
					continue
				}
				mark, ok := strings.CutPrefix(in.Callee.Symbol, "example.com/pos.")
				if !ok || !strings.ContainsAny(mark, "12345678") {
					continue
				}
				seen++
				prefix := mark[:len(mark)-1]
				file := prefix + ".go"
				// the call is the one place in the file where the mark stands before "()" without "func"
				var line, col int
				for i, l := range strings.Split(files[file], "\n") {
					if c := strings.Index(l, mark+"()"); c >= 0 && !strings.HasPrefix(l, "func ") {
						// go/ssa places a call at its opening parenthesis
						line, col = i+1, c+len(mark)+1
					}
				}
				// cgo writes the argument of a C call anew, so the column there is not the one of the file
				inCArgument := strings.ContainsAny(mark[len(mark)-1:], "478")
				if in.Pos.File != file || in.Pos.Line != line || in.Pos.Col != col && !inCArgument {
					t.Errorf("%s: at %s:%d:%d, want %s:%d:%d", mark, in.Pos.File, in.Pos.Line, in.Pos.Col, file, line, col)
				}
				got := in.Pos.Directive
				if want, ok := directive(prefix, mark, line); (got == ir.DirectivePos{}) == ok || ok && (filepath.Base(got.File) != filepath.Base(want.File) || got.Line != want.Line || !filepath.IsAbs(want.File) && got.File != want.File) {
					t.Errorf("%s: the directive gives %+v, want %+v", mark, got, want)
				}
				if got := texts.Snippet(in.Pos); !strings.Contains(got, mark+"()") {
					t.Errorf("%s: snippet = %q", mark, got)
				}
			}
		}
	}
	if seen != 36 {
		t.Errorf("%d marked calls found", seen)
	}
}
