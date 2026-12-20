package graphdb

import (
	"database/sql"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"strconv"
	"strings"
	"testing"

	"github.com/yagihash/rivus/internal/sg"
)

// dump reads every table, rows sorted, with the one value that changes from run to run (meta.created_at) left out.
func dump(t *testing.T, path string) map[string][]string {
	t.Helper()
	db, err := sql.Open("sqlite", "file:"+path+"?mode=ro")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	names, err := db.Query(`SELECT name FROM sqlite_master WHERE type = 'table' AND name NOT LIKE 'sqlite_%'`)
	if err != nil {
		t.Fatal(err)
	}
	var tables []string
	for names.Next() {
		var n string
		if err := names.Scan(&n); err != nil {
			t.Fatal(err)
		}
		tables = append(tables, n)
	}
	if err := names.Err(); err != nil {
		t.Fatal(err)
	}
	names.Close()
	out := map[string][]string{}
	for _, tb := range tables {
		rows, err := db.Query("SELECT * FROM " + tb)
		if err != nil {
			t.Fatal(err)
		}
		cols, _ := rows.Columns()
		for rows.Next() {
			vals := make([]any, len(cols))
			ptrs := make([]any, len(cols))
			for i := range vals {
				ptrs[i] = &vals[i]
			}
			if err := rows.Scan(ptrs...); err != nil {
				t.Fatal(err)
			}
			line := fmt.Sprint(vals...)
			if tb == "meta" && strings.HasPrefix(line, "created_at") {
				continue
			}
			out[tb] = append(out[tb], fmt.Sprint(vals))
		}
		rows.Close()
		sort.Strings(out[tb])
	}
	return out
}

// Writing the same input twice gives a file with the same content (the time of making apart), and the order of the input does not
// matter.
func TestWriteTwiceSameContent(t *testing.T) {
	dir := t.TempDir()
	in := func() *Input {
		return &Input{Graph: edgeProgram(t), Meta: Meta{SourceHash: "h"}}
	}
	a, b := filepath.Join(dir, "a.db"), filepath.Join(dir, "b.db")
	if _, err := Write(a, in()); err != nil {
		t.Fatal(err)
	}
	rev := in()
	for i, j := 0, len(rev.Graph.Funcs)-1; i < j; i, j = i+1, j-1 {
		rev.Graph.Funcs[i], rev.Graph.Funcs[j] = rev.Graph.Funcs[j], rev.Graph.Funcs[i]
	}
	if _, err := Write(b, rev); err != nil {
		t.Fatal(err)
	}
	da, db := dump(t, a), dump(t, b)
	if len(da["edges"]) == 0 || len(da["funcs"]) == 0 {
		t.Fatalf("the dump has no rows: %v", da)
	}
	if !reflect.DeepEqual(da, db) {
		t.Errorf("two writes differ:\n%v\n%v", da, db)
	}
	// the same path again replaces the file with the same content
	if _, err := Write(a, in()); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(da, dump(t, a)) {
		t.Error("writing again to the same path changed the content")
	}
}

// A write that stops halfway leaves the old file readable and no file of its own; the leftovers of a run that was killed are
// removed by the next write.
func TestWriteStoppedKeepsOldFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "g.db")
	if _, err := Write(path, &Input{Graph: &sg.Program{}, Meta: Meta{SourceHash: "old"}}); err != nil {
		t.Fatal(err)
	}
	stale := path + ".tmp-99999"
	if err := os.WriteFile(stale, []byte("half"), 0o600); err != nil {
		t.Fatal(err)
	}
	boom := errors.New("stopped")
	in := &Input{Graph: edgeProgram(t), Meta: Meta{SourceHash: "new"}}
	writeStage = func(string) error { return boom }
	defer func() { writeStage = nil }()
	_, err := Write(path, in)
	if !errors.Is(err, boom) {
		t.Fatalf("err = %v, want the stop", err)
	}
	d, err := Open(path)
	if err != nil {
		t.Fatalf("the old file cannot be read: %v", err)
	}
	info, err := d.Info()
	d.Close()
	if err != nil || info.SourceHash != "old" {
		t.Errorf("info = %+v, %v: want the old file", info, err)
	}
	ents, _ := os.ReadDir(filepath.Dir(path))
	for _, e := range ents {
		if strings.Contains(e.Name(), ".tmp-") {
			t.Errorf("%s was left", e.Name())
		}
	}
}

// The temporary file of a process that is still running (another rivus writing to the same path) is not removed; that of one
// that is gone is.
func TestWriteKeepsLiveTemps(t *testing.T) {
	path := filepath.Join(t.TempDir(), "g.db")
	live := path + ".tmp-" + strconv.Itoa(os.Getppid())
	dead := path + ".tmp-2147483646"
	for _, f := range []string{live, dead} {
		if err := os.WriteFile(f, []byte("x"), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := Write(path, &Input{Graph: &sg.Program{}}); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(live); err != nil {
		t.Errorf("the temporary file of a live process was removed: %v", err)
	}
	if _, err := os.Stat(dead); err == nil {
		t.Error("the temporary file of a process that is gone was kept")
	}
}
