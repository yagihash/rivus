package taint

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/sg"
)

// askLine is a line of a fixture that says what the walk is to answer for the object made (or passed to ask) there.
var askLine = regexp.MustCompile(`// ask (\w+):(.*)$`)

type question struct {
	line        int
	field, want string
}

func questionsOf(t *testing.T, file string) []question {
	t.Helper()
	f, err := os.Open(file)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	var out []question
	s := bufio.NewScanner(f)
	for n := 1; s.Scan(); n++ {
		if m := askLine.FindStringSubmatch(s.Text()); m != nil {
			out = append(out, question{n, m[1], strings.TrimSpace(m[2])})
		}
	}
	if len(out) == 0 {
		t.Fatalf("%s asks nothing", file)
	}
	return out
}

// objectsAt are the objects of the class X that the instructions of the line make, or pass to the function ask.
func objectsAt(p *sg.Program, line int) []*sg.Value {
	// (not the box of a captured variable, which is a pointer to the pointer)
	isX := func(v *sg.Value) bool {
		t, _ := strings.CutPrefix(string(v.Type), "*")
		return !strings.HasPrefix(t, "*") && (strings.HasSuffix(t, ".X") || strings.HasSuffix(t, ".dart#X"))
	}
	var made []*sg.Value
	for _, fn := range p.Funcs {
		for _, b := range fn.Blocks {
			for _, in := range b.Instrs {
				if in.Pos.Line != line {
					continue
				}
				switch {
				case in.Op == ir.OpCall && (strings.HasSuffix(string(in.StaticID), ".ask") || strings.HasSuffix(string(in.StaticID), "#ask")):
					made = append(made, in.Args[0])
				case (in.Op == ir.OpAlloc || in.Op == ir.OpCall) && len(in.Dsts) == 1 && isX(in.Dsts[0]):
					made = append(made, in.Dsts[0])
				}
			}
		}
	}
	return made
}

// shortName is a type or a function without its package.
func shortName(s string) string {
	star := ""
	if strings.HasPrefix(s, "*") {
		star, s = "*", s[1:]
	}
	if i := strings.LastIndexAny(s, ".#"); i >= 0 {
		s = s[i+1:]
	}
	return star + s
}

func answer(w *objectWalk, obj *sg.Value, field string) string {
	values, why := w.of(obj, field)
	if why != "" {
		return "untraced " + string(why)
	}
	var names []string
	for _, s := range append(slices.Clone(values.types), values.funcs...) {
		// a generic type is written whole: its arguments have packages of their own
		if !strings.Contains(s, "[") {
			s = shortName(s)
		}
		names = append(names, s)
	}
	slices.Sort(names)
	return strings.Join(names, " ")
}

func checkQuestions(t *testing.T, p *sg.Program, file string) {
	t.Helper()
	w := newObjectWalk(p, &builtTypes{})
	for _, q := range questionsOf(t, file) {
		objects := objectsAt(p, q.line)
		name := filepath.Base(file) + ":" + strconv.Itoa(q.line)
		if len(objects) != 1 {
			t.Errorf("%s: %d objects on the line, want 1", name, len(objects))
			continue
		}
		got := answer(w, objects[0], q.field)
		// the reason of an untraced answer is named by a part of it
		if want, ok := strings.CutPrefix(q.want, "untraced"); ok {
			if !strings.HasPrefix(got, "untraced ") || !strings.Contains(got, strings.TrimSpace(want)) {
				t.Errorf("%s: %s holds %q, want %q", name, q.field, got, q.want)
			}
		} else if got != q.want {
			t.Errorf("%s: %s holds %q, want %q", name, q.field, got, q.want)
		}
	}
}

func TestFieldValuesOfAGoObject(t *testing.T) {
	l := loadIR(t, "testdata/fieldvalues", ".")
	checkQuestions(t, l.sg, "testdata/fieldvalues/main.go")
}

// A generic function is one body for its declaration and one for each instance of it, all on the same line.
func TestFieldValuesInAGenericFunction(t *testing.T) {
	l := loadIR(t, "testdata/fieldvalues", ".")
	line := 0
	data, err := os.ReadFile("testdata/fieldvalues/main.go")
	if err != nil {
		t.Fatal(err)
	}
	for i, text := range strings.Split(string(data), "\n") {
		if strings.Contains(text, "// ask-generic ") {
			line = i + 1
		}
	}
	w := newObjectWalk(l.sg, &builtTypes{})
	var got []string
	for _, o := range objectsAt(l.sg, line) {
		got = append(got, answer(w, o, "out"))
	}
	slices.Sort(got)
	want := []string{"Wrap[example.com/fieldvalues.A]", "untraced the type of a stored value is not told"}
	if len(got) != len(want) || !strings.HasSuffix(got[0], "A]") || got[1] != want[1] {
		t.Errorf("objects on line %d hold %q, want %q", line, got, want)
	}
}

// The Go frontend writes nil for the zero value of a struct and of a type parameter too.
func TestFieldValuesThatAreZeroValues(t *testing.T) {
	l := loadIR(t, "testdata/fieldvalues", ".")
	w := newObjectWalk(l.sg, &builtTypes{})
	untold := "untraced the type of a stored value is not told"
	for _, c := range []struct{ fn, typ, field, want string }{
		{"zeroValues", ".X", "ptr", ""},
		{"zeroValues", ".X", "done", ""},
		{"zeroValues", ".X", "list", ""},
		{"zeroValues", ".X", "val", ""},
		{"zeroValues", ".X", "err", ""},
		{"zeroValues", ".X", "lit", ""},
		{"zeroValues", ".X", "value", "B"},
		{"zeroValues", ".X", "array", untold},
		{"zeroInField", "B]", "out", "B"},
		{"zeroOfParameter", "T]", "out", untold},
		{"zeroOfParameter[example.com/fieldvalues.B]", "]", "out", "B"},
		{"typedNils", "P]", "out", "*P"},
		{"typedNils", "NM]", "out", "NM"},
		{"typedNils", "NF]", "out", "NF"},
		{"zeroOfAlias", ".Z", "out", "B"},
	} {
		var object *sg.Value
		for _, b := range l.sg.ByID["example.com/fieldvalues."+c.fn].Blocks {
			for _, in := range b.Instrs {
				if in.Op == ir.OpAlloc && strings.HasSuffix(string(in.Dsts[0].Type), c.typ) {
					object = in.Dsts[0]
				}
			}
		}
		if object == nil {
			t.Fatalf("no object in %s", c.fn)
		}
		if got := answer(w, object, c.field); got != c.want {
			t.Errorf("%s: %s holds %q, want %q", c.fn, c.field, got, c.want)
		}
	}
}

func TestWhichTypeStringsNameAType(t *testing.T) {
	t.Parallel()
	for typ, want := range map[string]bool{
		"example.com/a.A": true, "*example.com/a.A": true, "package:a/a.dart#A": true,
		"example.com/a.Box[int]": true, "example.com/a.Box[*example.com/a.A]": true, "example.com/a.Pair[example.com/a.Box[string],error]": true,
		"": false, "T": false, "*T": false, "example.com/a.Box[T]": false, "example.com/a.Pair[int,T]": false,
		"example.com/a.Box[example.com/a.Box[T]]": false, "[]example.com/a.A": false, "string": false,
	} {
		if got := namesAType(typ); got != want {
			t.Errorf("namesAType(%q) = %v, want %v", typ, got, want)
		}
	}
}

// testdata/ir/dart_fieldvalues.jsonl is the IR that rivus-dart gives for testdata/ir/dart_fieldvalues.dart (the file
// lib/main.dart of a package fieldvalues), with the same comments as the fixture of Go.
func TestFieldValuesOfADartObject(t *testing.T) {
	f, err := os.Open("../../testdata/ir/dart_fieldvalues.jsonl")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	prog, err := ir.Read(f)
	if err != nil {
		t.Fatal(err)
	}
	g, err := sg.Build(ir.MemSource(prog))
	if err != nil {
		t.Fatal(err)
	}
	checkQuestions(t, g, "../../testdata/ir/dart_fieldvalues.dart")
}

// Each constructor of the chain returns the next one from four places: 4^11 ways to where the object is made.
func TestFieldValuesOfAnObjectMadeInTooManyWays(t *testing.T) {
	t.Parallel()
	src := "package main\n\ntype X struct{ f func() }\n\nfunc c() bool { return len(\"\") == 0 }\n\nfunc n0() *X { return &X{} }\n"
	const levels = 11
	for i := 1; i <= levels; i++ {
		next := fmt.Sprintf("return n%d()", i-1)
		src += fmt.Sprintf("\nfunc n%d() *X {\n%s\t%s\n}\n", i, strings.Repeat("\tif c() {\n\t\t"+next+"\n\t}\n", 3), next)
	}
	src += fmt.Sprintf("\nfunc main() {\n\ta := n%d()\n\ta.f = nil\n}\n", levels)
	dir := t.TempDir()
	for name, data := range map[string]string{"go.mod": "module example.com/fieldvalues\n\ngo 1.27\n", "main.go": src} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(data), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	l := loadIR(t, dir, ".")
	obj := firstObject(t, l.sg, "main")
	w := &objectTrace{h: newObjectWalk(l.sg, &builtTypes{}), field: "f", frames: map[frameKey]*walkFrame{}, seen: map[located]bool{}}
	if _, ok := w.object(located{obj, &walkFrame{fn: obj.Func}}, 0); ok || w.failed != "the object has too many uses" {
		t.Errorf("got %v, %q", ok, w.failed)
	}
	if len(w.frames) > maxFieldSteps {
		t.Errorf("%d frames, more than the %d steps", len(w.frames), maxFieldSteps)
	}
}

// firstObject is the first object of the class X that the function makes.
func firstObject(t *testing.T, p *sg.Program, fn string) *sg.Value {
	t.Helper()
	for _, b := range p.ByID["example.com/fieldvalues."+fn].Blocks {
		for _, in := range b.Instrs {
			if (in.Op == ir.OpAlloc || in.Op == ir.OpCall) && len(in.Dsts) == 1 && strings.HasSuffix(string(in.Dsts[0].Type), ".X") {
				return in.Dsts[0]
			}
		}
	}
	t.Fatalf("no object in %s", fn)
	return nil
}

// firstInstr is the first instruction of the function that is the op and reads a value of the type first.
func firstInstr(t *testing.T, p *sg.Program, fn string, op ir.Op, typ string) *sg.Instr {
	t.Helper()
	for _, b := range p.ByID["example.com/fieldvalues."+fn].Blocks {
		for _, in := range b.Instrs {
			if in.Op == op && len(in.Args) > 0 && strings.HasSuffix(string(in.Args[0].Type), "example.com/fieldvalues."+typ) {
				return in
			}
		}
	}
	t.Fatalf("no %s in %s", op, fn)
	return nil
}

// What the Go fixture cannot write: what another extractor says of an instruction, and what is not read.
func TestFieldValuesThatAnInstructionLeavesUntraced(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		name, fn, want string
		change         func(t *testing.T, p *sg.Program)
	}{
		{"an instruction that is not read", "callee", "not read", func(t *testing.T, p *sg.Program) {
			firstInstr(t, p, "swap", ir.OpFieldStore, "X").Op = ir.OpUnsupported
		}},
		{"a dependency", "callee", "a dependency", func(_ *testing.T, p *sg.Program) {
			p.ByID["example.com/fieldvalues.swap"].Dep = true
		}},
		{"another language", "literal", "a language", nil},
		{"more getters than are followed", "otherField", "a getter", func(t *testing.T, p *sg.Program) {
			firstInstr(t, p, "otherField", ir.OpFieldLoad, "X").IR.Uncalled = 40
		}},
		{"a read that code not lowered may answer", "otherField", "a getter", func(t *testing.T, p *sg.Program) {
			firstInstr(t, p, "otherField", ir.OpFieldLoad, "X").IR.Operator = "open"
		}},
		{"more setters than are followed", "literal", "a setter", func(t *testing.T, p *sg.Program) {
			firstInstr(t, p, "literal", ir.OpFieldStore, "X").IR.Uncalled = 40
		}},
		{"the address of the object, with no step", "addressOfAnother", "address", func(t *testing.T, p *sg.Program) {
			firstInstr(t, p, "addressOfAnother", ir.OpAddrOf, "X").IR.Path = nil
		}},
		{"an address through a step that is no field", "addressOfAnother", "address", func(t *testing.T, p *sg.Program) {
			firstInstr(t, p, "addressOfAnother", ir.OpAddrOf, "X").IR.Path = []ir.Step{{Kind: ir.StepDeref}}
		}},
		{"a call that an unread class may override", "callee", "override", func(t *testing.T, p *sg.Program) {
			firstInstr(t, p, "callee", ir.OpCall, "X").Callee.ClosedWorldDoubt = true
		}},
		{"a constructor that an unread class may override", "constructors", "not made", func(t *testing.T, p *sg.Program) {
			firstInstr(t, p, "constructors", ir.OpCall, "Out").Callee.ClosedWorldDoubt = true
		}},
		{"a method with no body", "throughInterface", "no body", func(t *testing.T, p *sg.Program) {
			firstInstr(t, p, "throughInterface", ir.OpCall, "Runner").CandidateFns = nil
		}},
		{"arguments that do not match", "callee", "do not match", func(_ *testing.T, p *sg.Program) {
			swap := p.ByID["example.com/fieldvalues.swap"]
			swap.Params = append(swap.Params, nil)
		}},
		{"a parameter that is not read", "callee", "a parameter", func(_ *testing.T, p *sg.Program) {
			p.ByID["example.com/fieldvalues.swap"].Params[0] = nil
		}},
		{"a constructor whose return gives no value", "constructors", "more than the object", func(t *testing.T, p *sg.Program) {
			for _, b := range p.ByID["example.com/fieldvalues.newX"].Blocks {
				b.Terminator().Args = nil
			}
		}},
	} {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			l := loadIR(t, "testdata/fieldvalues", ".")
			obj := firstObject(t, l.sg, c.fn)
			w := newObjectWalk(l.sg, &builtTypes{})
			if got := answer(w, obj, "out"); strings.HasPrefix(got, "untraced") {
				t.Fatalf("before the change: %s", got)
			}
			if c.change == nil {
				obj.Func.ID = "fieldvalues::" + obj.Func.ID
			} else {
				c.change(t, l.sg)
			}
			if got := answer(newObjectWalk(l.sg, &builtTypes{}), obj, "out"); !strings.HasPrefix(got, "untraced") || !strings.Contains(got, c.want) {
				t.Errorf("got %q, want untraced with %q", got, c.want)
			}
		})
	}
}

// An object with more uses than the walk reads is untraced.
func TestFieldValuesOfAnObjectWithTooManyUses(t *testing.T) {
	t.Parallel()
	for uses, want := range map[int]string{maxFieldSteps / 2: "", maxFieldSteps + 1: "untraced the object has too many uses"} {
		dir := t.TempDir()
		src := "package main\n\ntype X struct{ f func() }\n\nfunc main() {\n\ta := &X{}\n" + strings.Repeat("\ta.f = nil\n", uses) + "}\n"
		for name, data := range map[string]string{"go.mod": "module example.com/fieldvalues\n\ngo 1.27\n", "main.go": src} {
			if err := os.WriteFile(filepath.Join(dir, name), []byte(data), 0o644); err != nil {
				t.Fatal(err)
			}
		}
		l := loadIR(t, dir, ".")
		if got := answer(newObjectWalk(l.sg, &builtTypes{}), firstObject(t, l.sg, "main"), "f"); got != want {
			t.Errorf("%d stores: got %q, want %q", uses, got, want)
		}
	}
}
