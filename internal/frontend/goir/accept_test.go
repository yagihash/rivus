package goir_test

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"testing"

	"github.com/yagihash/rivus/internal/frontend/accept"
	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/testutil"
)

// The extractor in use, read twice, gives the same result: the same functions, the same IR and candidates of each.
// A new extractor is put in as the second one.
var stdPatterns = []string{"bytes", "strings", "sort", "sync", "net/http", "encoding/json", "go/types", "text/template", "regexp", "bufio"}

func repoRoot() string { return filepath.Dir(filepath.Dir(testutil.Testdata())) }

// baseEntry is one input of baseIR: its IR is made once (or the error of making it).
type baseEntry struct {
	once sync.Once
	prog *ir.Program
	err  error
}

var (
	baseMu sync.Mutex
	bases  = map[string]*baseEntry{}
)

// baseIR is the IR of an input in the load order by default, made once for the package and shared by the tests
// that compare against it (the same code read again, the load order changed). Nobody may change what it returns:
// a test that changes an IR reads its own.
func baseIR(t *testing.T, dir string, patterns ...string) *ir.Program {
	t.Helper()
	key := dir + "\x00" + strings.Join(patterns, "\x00")
	baseMu.Lock()
	e := bases[key]
	if e == nil {
		e = &baseEntry{}
		bases[key] = e
	}
	baseMu.Unlock()
	e.once.Do(func() {
		e.prog, e.err = accept.Current.Run(dir, patterns, accept.Options{})
	})
	if e.err != nil {
		t.Fatal(e.err)
	}
	return e.prog
}

// acceptOrder reads the code in the order it is by itself, and again in other orders of the load (the packages in the
// reverse order, the files into the file set in other orders: see gossa.Options.LoadOrder). The results must be the same.
func acceptOrder(t *testing.T, dir string, patterns ...string) {
	t.Helper()
	base := baseIR(t, dir, patterns...)
	for _, seed := range []string{"a", "b", "c"} {
		t.Run(seed, func(t *testing.T) {
			t.Parallel()
			q, err := accept.Current.Run(dir, patterns, accept.Options{LoadOrder: seed})
			if err != nil {
				t.Fatal(err)
			}
			if r := accept.Compare(base, q); !r.Empty() {
				t.Fatalf("the order of the load (seed %q) changes the result:\n%s", seed, r.Summary(20))
			}
		})
	}
}

func TestAcceptOrderTestdata(t *testing.T) {
	t.Parallel()
	acceptOrder(t, testutil.Testdata(), "./...")
}

func TestAcceptOrderCurated(t *testing.T) {
	t.Parallel()
	acceptOrder(t, filepath.Join(repoRoot(), "testdata", "go-curated"), "./...")
}

func TestAcceptOrderZoo(t *testing.T) {
	t.Parallel()
	acceptOrder(t, filepath.Join(repoRoot(), "testdata", "zoo-go"), "./...")
}

func TestAcceptOrderStd(t *testing.T) {
	t.Parallel()
	if testing.Short() {
		t.Skip("reads the standard library")
	}
	//lint:ignore SA1019 runtime.GOROOT is the toolchain this program was built with, which is the one whose source is read here; it is only deprecated for a binary moved to another machine
	acceptOrder(t, filepath.Join(runtime.GOROOT(), "src"), stdPatterns...)
}

func acceptSame(t *testing.T, dir string, patterns ...string) {
	t.Helper()
	pa := baseIR(t, dir, patterns...)
	pb, err := accept.Current.Run(dir, patterns, accept.Options{})
	if err != nil {
		t.Fatal(err)
	}
	if r := accept.Compare(pa, pb); !r.Empty() {
		limit := 20
		if testing.Verbose() || os.Getenv("RIVUS_ACCEPT_ALL") != "" {
			limit = 0
		}
		t.Fatalf("the two results differ:\n%s", r.Summary(limit))
	}
}

func TestAcceptTestdata(t *testing.T) {
	t.Parallel()
	acceptSame(t, testutil.Testdata(), "./...")
}

func TestAcceptCurated(t *testing.T) {
	t.Parallel()
	acceptSame(t, filepath.Join(repoRoot(), "testdata", "go-curated"), "./...")
}

func TestAcceptZoo(t *testing.T) {
	t.Parallel()
	acceptSame(t, filepath.Join(repoRoot(), "testdata", "zoo-go"), "./...")
}

// The standard library is a material that the zoo does not have: many functions, third-party-free, every
// feature of the language.
func TestAcceptStd(t *testing.T) {
	t.Parallel()
	if testing.Short() {
		t.Skip("reads the standard library")
	}
	//lint:ignore SA1019 runtime.GOROOT is the toolchain this program was built with, which is the one whose source is read here; it is only deprecated for a binary moved to another machine
	acceptSame(t, filepath.Join(runtime.GOROOT(), "src"), stdPatterns...)
}

// The test must see a difference: a check that finds none when one is put in sees nothing.
func TestAcceptSeesWhatIsMissing(t *testing.T) {
	t.Parallel()
	p := baseIR(t, testutil.Testdata(), "./...")
	same, err := accept.Current.Run(testutil.Testdata(), []string{"./..."}, accept.Options{})
	if err != nil {
		t.Fatal(err)
	}
	if r := accept.Compare(p, same); !r.Empty() {
		t.Fatalf("the same code, read twice, differs:\n%s", r.Summary(20))
	}
	clone := func(t *testing.T) *ir.Program {
		q, err := accept.Current.Run(testutil.Testdata(), []string{"./..."}, accept.Options{})
		if err != nil {
			t.Fatal(err)
		}
		return q
	}
	callIn := func(t *testing.T, q *ir.Program, withCandidates bool) (*ir.Func, int, int) {
		for _, f := range q.Funcs {
			for bi := range f.Blocks {
				for ii, in := range f.Blocks[bi].Instrs {
					if in.Callee != nil && (!withCandidates || len(in.Callee.Candidates) > 0) {
						return f, bi, ii
					}
				}
			}
		}
		t.Fatal("no such call in the testdata")
		return nil, 0, 0
	}
	cases := map[string]func(t *testing.T, q *ir.Program){
		"an instruction removed": func(t *testing.T, q *ir.Program) {
			f, bi, ii := callIn(t, q, false)
			is := f.Blocks[bi].Instrs
			f.Blocks[bi].Instrs = append(append([]ir.Instr(nil), is[:ii]...), is[ii+1:]...)
		},
		"an operator changed": func(t *testing.T, q *ir.Program) {
			f, bi, ii := callIn(t, q, false)
			f.Blocks[bi].Instrs[ii].Callee.Symbol += "x"
		},
		"a function removed": func(_ *testing.T, q *ir.Program) { q.Funcs = q.Funcs[1:] },
		"a candidate removed": func(t *testing.T, q *ir.Program) {
			f, bi, ii := callIn(t, q, true)
			c := f.Blocks[bi].Instrs[ii].Callee
			c.Candidates = c.Candidates[1:]
		},
		"a global removed": func(t *testing.T, q *ir.Program) {
			if len(q.Globals) == 0 {
				t.Skip("no globals")
			}
			q.Globals = q.Globals[1:]
		},
	}
	for name, mutate := range cases {
		t.Run(strings.ReplaceAll(name, " ", "_"), func(t *testing.T) {
			t.Parallel()
			q := clone(t)
			mutate(t, q)
			if r := accept.Compare(p, q); r.Empty() {
				t.Fatalf("%s: no difference was found", name)
			}
		})
	}
}
