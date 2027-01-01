package taint

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/yagihash/rivus/internal/testutil"
)

// The elements of a slice that a linear search finds by a key have a cell for each constant key (testdata/go/cases/keyindex).
func TestKeyIndexCells(t *testing.T) { checkCase(t, "keyindex") }

// A key field that is written through the address of an element taken first, or by a method of the element with a pointer receiver
// (or a function given the address), gives the cells up as `X[i].k = ..` does (testdata/go/cases/keyindexaddr).
func TestKeyIndexKeyWriteForms(t *testing.T) { checkCase(t, "keyindexaddr") }

// A key field written through its own address, or through an address of an element that is held, gives the cells up too
// (testdata/go/cases/keyindexheld).
func TestKeyIndexKeyWriteThroughHeldAddress(t *testing.T) { checkCase(t, "keyindexheld") }

// TestKeyIndexKeyWriteConstIndexAndBoxed covers the writes of a key at a constant index and through a converted value.
func TestKeyIndexKeyWriteConstIndexAndBoxed(t *testing.T) { checkCase(t, "keyindexboxed") }

// Many calls that hand the address of an element to callees with the same long chain of calls below them walk that chain once
// (the memo of keyindex_methodwrite.go), and the answer is the same as when it is walked for each call: the type keeps its cells.
func TestKeyIndexMayWriteIsMemoized(t *testing.T) {
	const callers, chain = 30, 10
	var src strings.Builder
	src.WriteString(`package gen

type elem struct{ tag, v string }

type Tags struct{ ts []elem }

func (d *Tags) byTag(tag string) int {
	for i := 0; i < len(d.ts); i++ {
		if d.ts[i].tag == tag {
			return i
		}
	}
	return -1
}

func (d *Tags) put(tag, v string) {
	if i := d.byTag(tag); i >= 0 {
		d.ts[i].v = v
	}
}

func (d *Tags) get(tag string) string {
	if i := d.byTag(tag); i >= 0 {
		return d.ts[i].v
	}
	return ""
}
`)
	for c := 0; c < callers; c++ {
		fmt.Fprintf(&src, "\nfunc (d *Tags) touch%d(tag string) {\n\tif i := d.byTag(tag); i >= 0 {\n\t\tlink0(&d.ts[i], %d)\n\t}\n}\n", c, c)
	}
	for k := 0; k < chain; k++ {
		next := fmt.Sprintf("link%d(e, n)", k+1)
		if k == chain-1 {
			next = "e.v = \"x\""
		}
		fmt.Fprintf(&src, "\nfunc link%d(e *elem, n int) {\n\tif n > 0 {\n\t\tlink%d(e, n-1)\n\t}\n\t%s\n}\n", k, k, next)
	}
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "go.mod"), []byte("module example.com/gen\n\ngo 1.22\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "gen.go"), []byte(src.String()), 0o644); err != nil {
		t.Fatal(err)
	}
	prog := loadIR(t, dir, "./...")
	rules := testutil.Rules(t)
	eng := prog.engine(prog.sites(rules), rules, DefaultOptions())
	ki := eng.keyIndexes()
	if ki == nil || len(ki.fields) == 0 {
		t.Fatalf("the searched type lost its cells (or none was found): %+v", ki)
	}
	// each link is walked once, and the touch methods are not walked (they are the callers); without the memo it is callers*chain.
	if ki.mayWriteWalks > chain+callers {
		t.Fatalf("walked %d functions for %d calls over a chain of %d: the memo does not hold", ki.mayWriteWalks, callers, chain)
	}
	t.Logf("walked %d functions for %d calls (without the memo: about %d)", ki.mayWriteWalks, callers, callers*chain)
}
