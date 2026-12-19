package packs

import (
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"testing"
)

func TestSelectGoWorkReadsTheUsedModules(t *testing.T) {
	dir := t.TempDir()
	abs := filepath.Join(t.TempDir(), "abs")
	write(t, abs, "go.mod", "module x\n\nrequire github.com/gin-gonic/gin v1.9.1\n")
	write(t, dir, "go.work", "go 1.27\n\nuse (\n\t./app // main\n)\nuse ./lib\nuse ../elsewhere\nuse "+abs+"\n")
	write(t, dir, "app/go.mod", "module a\n\nrequire github.com/gin-gonic/gin v1.9.1\n")
	write(t, dir, "lib/go.mod", "module l\n\nrequire example.com/other v0.1.0\n")
	sel, err := Select(testPacks(t), Request{Auto: true, Dir: dir})
	if err != nil {
		t.Fatal(err)
	}
	if got, want := loadedRefs(sel), []string{"go/gin:auto"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("loaded %v, want %v", got, want)
	}
	want := []Unread{
		{Lang: "go", File: filepath.Join(abs, "go.mod"), Reason: reasonOutside},
		{Lang: "go", File: filepath.Join("..", "elsewhere", "go.mod"), Reason: reasonOutside},
	}
	sort.Slice(want, func(i, j int) bool { return want[i].File < want[j].File })
	if !reflect.DeepEqual(sel.Summary.DepsUnread, want) {
		t.Fatalf("unread %+v, want %+v", sel.Summary.DepsUnread, want)
	}
}

func TestSelectGoModBelowIsNoted(t *testing.T) {
	dir := t.TempDir()
	write(t, dir, "svc/go.mod", "module s\n\nrequire github.com/gin-gonic/gin v1.9.1\n")
	sel, err := Select(testPacks(t), Request{Auto: true, Dir: dir})
	if err != nil {
		t.Fatal(err)
	}
	if got := loadedRefs(sel); len(got) != 0 {
		t.Fatalf("loaded %v", got)
	}
	want := []Unread{{Lang: "go", File: filepath.Join("svc", "go.mod"), Reason: reasonBelow}}
	if sel.Summary == nil || !reflect.DeepEqual(sel.Summary.DepsUnread, want) {
		t.Fatalf("summary %+v, want unread %+v", sel.Summary, want)
	}
}

func TestReadRustMemberSymlinkOutsideIsRefused(t *testing.T) {
	outer := t.TempDir()
	dir := filepath.Join(outer, "proj")
	write(t, outer, "other/Cargo.toml", "[package]\nname = \"o\"\n\n[dependencies]\nsecret = \"1\"\n")
	write(t, dir, "Cargo.toml", "[workspace]\nmembers = [\"in\", \"link\"]\n")
	write(t, dir, "in/Cargo.toml", "[package]\nname = \"i\"\n\n[dependencies]\naxum = \"0.7\"\n")
	if err := os.Symlink(filepath.Join(outer, "other"), filepath.Join(dir, "link")); err != nil {
		t.Fatal(err)
	}
	d := ReadDeps(dir, []string{"rust"}, false)
	if _, ok := d.ByLang["rust"]["secret"]; ok {
		t.Fatalf("a crate of a member outside -C was read: %v", d.ByLang)
	}
	if _, ok := d.ByLang["rust"]["axum"]; !ok {
		t.Fatalf("a member inside -C was not read: %v", d.ByLang)
	}
	var found bool
	for _, u := range d.Unread {
		found = found || (u.File == filepath.Join("link", "Cargo.toml") && u.Reason == reasonOutside)
	}
	if !found {
		t.Fatalf("the refused member is not noted: %+v", d.Unread)
	}
}
