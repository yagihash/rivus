package graphdb_test

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/yagihash/rivus/internal/graphdb"
)

func writeTree(t *testing.T, root string, files ...string) {
	t.Helper()
	for _, f := range files {
		p := filepath.Join(root, filepath.FromSlash(f))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(f), 0o644); err != nil {
			t.Fatal(err)
		}
	}
}

func paths(es []graphdb.Entry) []string {
	var out []string
	for _, e := range es {
		out = append(out, e.Path)
	}
	return out
}

// What a scoped listing has is what the whole listing has, left to the scopes and the files of the root: the names, the sort and the
// directories that are left out are the same.
func TestListTreeScopedIsTheWholeListingLeftToTheScopes(t *testing.T) {
	root := t.TempDir()
	writeTree(t, root, "go.mod", "a/x.go", "a/deep/y.go", "b/z.go", "b/sub/w.go", "dart/lib/m.dart", "c/node_modules/q.go", "build/o.go", "a/build/k.go")
	whole, err := graphdb.ListTree([]string{root}, nil)
	if err != nil {
		t.Fatal(err)
	}
	got, err := graphdb.ListTreeScoped([]string{root}, nil, []graphdb.Scope{
		{Dir: filepath.Join(root, "a"), Deep: true},
		{Dir: filepath.Join(root, "b")},                     // flat: b/z.go, not b/sub/w.go
		{Dir: filepath.Join(root, "c", "node_modules")},     // under a directory that is left out
		{Dir: filepath.Join(root, "build"), Deep: true},     // a build directory at the top is left out
		{Dir: filepath.Join(root, "a", "deep")},             // held by a
		{Dir: filepath.Join(filepath.Dir(root), "outside")}, // not in the root
	})
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"a/build/k.go", "a/deep/y.go", "a/x.go", "b/z.go", "go.mod"}
	if !reflect.DeepEqual(paths(got), want) {
		t.Errorf("scoped:\n got %v\nwant %v", paths(got), want)
	}
	in := map[string]bool{}
	for _, p := range paths(whole) {
		in[p] = true
	}
	for _, p := range paths(got) {
		if !in[p] {
			t.Errorf("%s is listed by the scoped listing and not by the whole one", p)
		}
	}
	if len(paths(whole)) <= len(want) {
		t.Errorf("the whole listing has more: %v", paths(whole))
	}
}

func TestListTreeScopedWithNoScopeIsTheWholeListing(t *testing.T) {
	root := t.TempDir()
	writeTree(t, root, "go.mod", "a/x.go", "dart/m.dart")
	whole, _ := graphdb.ListTree([]string{root}, nil)
	none, err := graphdb.ListTreeScoped([]string{root}, nil, nil)
	if err != nil || !reflect.DeepEqual(whole, none) {
		t.Errorf("%v %v", none, err)
	}
	if len(whole) != 3 || !strings.HasSuffix(whole[0].Path, "a/x.go") {
		t.Errorf("%v", paths(whole))
	}
}

// An entry that carries the content the analysis read is hashed from that, whatever the file is now; a link, or a file that is gone, is read.
func TestHashFilesTakesTheContentTheAnalysisRead(t *testing.T) {
	root := t.TempDir()
	writeTree(t, root, "a.go", "b.go")
	read := graphdb.HashBytes([]byte("what was read"))
	link := filepath.Join(root, "l.go")
	if err := os.Symlink(filepath.Join(root, "b.go"), link); err != nil {
		t.Skip(err)
	}
	recs, err := graphdb.HashFiles([]graphdb.Entry{
		{Path: "a.go", Abs: filepath.Join(root, "a.go"), Kind: "source", SHA256: read, Size: 13},
		{Path: "l.go", Abs: link, Kind: "source", SHA256: read, Size: 13},
		{Path: "gone.go", Abs: filepath.Join(root, "gone.go"), Kind: "source", SHA256: read, Size: 13},
	}, time.Time{})
	if err != nil {
		t.Fatal(err)
	}
	if recs[0].SHA256 != read || recs[0].Size != 13 {
		t.Errorf("the content that was read is the hash: %+v", recs[0])
	}
	if recs[1].SHA256 == read || recs[2].SHA256 != "unreadable" {
		t.Errorf("a link is read, and a file that is gone is unreadable: %+v %+v", recs[1], recs[2])
	}
	if _, err := graphdb.HashFiles([]graphdb.Entry{{Path: "a.go", Abs: filepath.Join(root, "a.go"), Kind: "source", SHA256: read}}, time.Now().Add(-time.Hour)); err == nil {
		t.Error("a file written after the run began is an error, though its hash was given")
	}
}
