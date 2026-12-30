package graphdb

import (
	"reflect"
	"strings"
	"testing"
)

// A list of ids of any length up to inChunk is brought to one of inSizes, without a change of the set it names.
func TestInArgsHasAFewLengths(t *testing.T) {
	lengths := map[int]bool{}
	var ids []int64
	for n := 1; n <= inChunk; n++ {
		ids = append(ids, int64(n))
		in, args := inArgs(ids)
		if got := strings.Count(in, "?"); got != len(args) || got < n {
			t.Fatalf("%d ids: %d placeholders, %d arguments", n, got, len(args))
		}
		set := map[any]bool{}
		for _, a := range args {
			set[a] = true
		}
		if len(set) != n {
			t.Fatalf("%d ids: the arguments name %d values", n, len(set))
		}
		lengths[len(args)] = true
	}
	if want := (map[int]bool{1: true, 4: true, 16: true, 64: true, inChunk: true}); !reflect.DeepEqual(lengths, want) {
		t.Errorf("lengths %v, want %v", lengths, want)
	}
}

// A statement that is kept answers as a new one does after its rows were left unread, or failed to be made.
func TestKeptStatementAnswersAgain(t *testing.T) {
	path, _ := callsFixture(t)
	d, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer d.Close()
	const q = `SELECT id FROM callsites WHERE func_id = ? ORDER BY id`
	for i, c := range []struct{ fn, first int64 }{{2, 10}, {1, 12}, {2, 10}} {
		var got int64
		// QueryRow leaves the rows after the first unread
		if err := d.db.QueryRow(q, c.fn).Scan(&got); err != nil || got != c.first {
			t.Fatalf("read %d: %d %v, want %d", i, got, err, c.first)
		}
	}
	before := d.Prepared()
	for range 2 {
		var n int
		if err := d.db.QueryRow(`SELECT x FROM nowhere`).Scan(&n); err == nil || !strings.Contains(err.Error(), "nowhere") {
			t.Fatalf("a text that cannot be prepared: %v", err)
		}
	}
	if d.Prepared() != before {
		t.Errorf("a statement that failed was counted or kept")
	}
}
