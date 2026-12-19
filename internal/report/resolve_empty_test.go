package report

import (
	"os"
	"path/filepath"
	"testing"
)

// An output of analyze with no finding is an empty list of bookmarks, not a single bookmark without an id.
func TestReadBookmarksEmptyAnalyzeOutput(t *testing.T) {
	p := filepath.Join(t.TempDir(), "b.json")
	if err := os.WriteFile(p, []byte(`{"schema_version":"rivus.result/17","target":{}}`), 0o600); err != nil {
		t.Fatal(err)
	}
	list, err := ReadBookmarks(p)
	if err != nil || len(list) != 0 {
		t.Fatalf("got %v, %v; want no bookmarks and no error", list, err)
	}
}
