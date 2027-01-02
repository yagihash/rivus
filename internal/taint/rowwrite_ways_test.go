package taint

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/yagihash/rivus/internal/testutil"
)

// commandTree is a program of commands that call each other on their tree and write the whole command, through a row
// of a user, to the writer that a method gives. links is the number of fields of a command that hold another command.
func commandTree(links int) string {
	var b strings.Builder
	b.WriteString("package tree\n\nimport (\n\t\"bufio\"\n\t\"encoding/json\"\n\t\"io\"\n\t\"net/http\"\n\t\"os\"\n\t\"strings\"\n)\n\n")
	b.WriteString("type Command struct {\n\tout io.Writer\n\tname string\n\tparent *Command\n")
	for i := range links {
		fmt.Fprintf(&b, "\tc%d *Command\n", i)
	}
	b.WriteString("}\n")
	b.WriteString(`
func (c *Command) Out() io.Writer {
	if c.out != nil {
		return c.out
	}
	if c.parent != nil {
		return c.parent.Out()
	}
	return os.Stdout
}

func (c *Command) Root() *Command {
	if c.parent != nil {
		return c.parent.Root()
	}
	return c
}

func (c *Command) Execute() error {
	if c.parent != nil {
		return c.Root().Execute()
	}
	return c.run()
}

func (c *Command) run() error {
	w := bufio.NewWriter(c.Out())
	if err := json.NewEncoder(w).Encode(c); err != nil {
		return err
	}
`)
	for i := range links {
		fmt.Fprintf(&b, "\tif c.c%d != nil {\n\t\treturn c.c%d.Execute()\n\t}\n", i, i)
	}
	b.WriteString(`	return nil
}

// dump writes more fields of two objects at one place than the ways of one parameter are kept apart for, and only a
// field of the second one holds data of a request: the ways of the two parameters are not one.
type Big struct {
`)
	for i := range 2 * maxOutElems {
		fmt.Fprintf(&b, "\tf%d string\n", i)
	}
	b.WriteString(`}

func put(v string, w io.Writer) {
	json.NewEncoder(bufio.NewWriter(w)).Encode(v)
}

func dump(a, b *Big, w io.Writer) {
`)
	for i := range 2 * maxOutElems {
		fmt.Fprintf(&b, "\tput(a.f%d, w)\n\tput(b.f%d, w)\n", i, i)
	}
	b.WriteString(`}

// few writes one field, and the request's data is in another: few ways are not made one, so there is no note.
func few(a *Big, w io.Writer) {
	json.NewEncoder(bufio.NewWriter(w)).Encode(a.f1)
}

func ServeFew(rw http.ResponseWriter, r *http.Request) {
	few(&Big{f2: r.FormValue("q")}, rw)
}

// mixed writes many checked fields and one unchecked one: the ways of checked data and of the rest are not one.
func put2(v string, w io.Writer) {
	json.NewEncoder(bufio.NewWriter(w)).Encode(v)
}

func mixed(a *Big, w io.Writer) {
`)
	last := 2*maxOutElems - 1
	for i := range last {
		fmt.Fprintf(&b, "\tput2(strings.TrimSpace(a.f%d), w)\n", i)
	}
	fmt.Fprintf(&b, "\tput2(a.f%d, w)\n}\n\nfunc ServeMixed(rw http.ResponseWriter, r *http.Request) {\n\tmixed(&Big{f%d: r.FormValue(\"q\")}, rw)\n}\n\n", last, last)
	b.WriteString(`// captured writes more captured values than are kept apart, through a function that is given the closure: a read of the
// whole closure leaves out what it captured, so the ways are not made one of it.
func put3(v string, w io.Writer) {
	json.NewEncoder(bufio.NewWriter(w)).Encode(v)
}

func call(f func()) { f() }

func ServeCaptured(rw http.ResponseWriter, r *http.Request) {
`)
	for i := range maxOutElems + 1 {
		fmt.Fprintf(&b, "\tv%d := r.FormValue(\"q\")\n\tif r == nil {\n\t\tv%d = \"\"\n\t}\n", i, i)
	}
	b.WriteString("\tcall(func() {\n")
	for i := range maxOutElems + 1 {
		fmt.Fprintf(&b, "\t\tput3(v%d, rw)\n", i)
	}
	b.WriteString("\t})\n}\n\n")
	b.WriteString(`func ServeDump(rw http.ResponseWriter, r *http.Request) {
	dump(&Big{}, &Big{f7: r.FormValue("q")}, rw)
}

func Serve(rw http.ResponseWriter, r *http.Request) {
	c := &Command{name: r.FormValue("q")}
	c.Execute()
}
`)
	return b.String()
}

// The ways to the note of a row's write do not grow with the paths of what is written: a command tree that writes a
// whole command keeps a bounded number of them, and the caller with data from a request still gets the note.
func TestRowWriteWaysAreBounded(t *testing.T) {
	cases := filepath.Join(testutil.Testdata(), "cases", "rowresponse")
	for _, links := range []int{2, 8} {
		t.Run(fmt.Sprint(links), func(t *testing.T) {
			dir := t.TempDir()
			for name, src := range map[string]string{"go.mod": "module tree\n\ngo 1.24\n", "tree.go": commandTree(links)} {
				if err := os.WriteFile(filepath.Join(dir, name), []byte(src), 0o600); err != nil {
					t.Fatal(err)
				}
			}
			rules := testutil.Layered(t, nil, filepath.Join(testutil.Testdata(), "rules.yaml"),
				filepath.Join(testutil.Testdata(), "rules.rules.yaml"), filepath.Join(cases, "rows.yaml"), filepath.Join(cases, "rows.rules.yaml"))
			prog := loadIR(t, dir, "./...")
			rules.Expand(prog.gossa, 0)
			res := prog.engine(prog.sites(rules), rules, DefaultOptions()).Run()

			noted := 0
			for _, u := range res.Uncertainties {
				if u.Kind == KindDynamicDispatch && strings.HasSuffix(u.Detail, "was not taken as a sink") {
					noted++
				}
			}
			if noted != 4 {
				t.Errorf("notes of the writes: %d, want 4 (the command tree, put, put2 and put3, not few)", noted)
			}
			t.Logf("sink reaches: %d, largest %d", res.Stats.SummarySinkReaches, res.Stats.LargestSinkReaches)
			if res.Stats.SummarySinkReaches == 0 || res.Stats.LargestSinkReaches > 3*maxOutElems {
				t.Errorf("sink reaches of the largest summary: %d, want 1 to %d", res.Stats.LargestSinkReaches, 3*maxOutElems)
			}
		})
	}
}
