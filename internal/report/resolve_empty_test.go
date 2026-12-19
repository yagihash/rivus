package report

import (
	"os"
	"path/filepath"
	"testing"
)

// An output of analyze or sites with nothing in it is an empty list of bookmarks; any other output of rivus is
// not a list of bookmarks, and stays an error.
func TestReadBookmarksEmptyOutputs(t *testing.T) {
	for _, c := range []struct {
		name, in string
		wantErr  bool
		want     int
	}{
		{"analyze", `{"schema_version":"rivus.result/17","target":{}}`, false, 0},
		{"sites", `{"schema_version":"rivus.sites/1","sites":[]}`, false, 0},
		{"resolve", `{"schema_version":"rivus.resolve/2"}`, true, 0},
		{"sites with one site", `{"schema_version":"rivus.sites/1","sites":[{"id":"abc","fingerprint":{"k":"v"}}]}`, false, 1},
	} {
		p := filepath.Join(t.TempDir(), "b.json")
		if err := os.WriteFile(p, []byte(c.in), 0o600); err != nil {
			t.Fatal(err)
		}
		list, err := ReadBookmarks(p)
		if (err != nil) != c.wantErr || len(list) != c.want && !c.wantErr {
			t.Errorf("%s: got %v, %v; wantErr=%v", c.name, list, err, c.wantErr)
		}
	}
}
