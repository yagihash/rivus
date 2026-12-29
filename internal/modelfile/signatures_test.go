package modelfile

import (
	"slices"
	"testing"
)

// An entry whose signature does not fit is left out before the files are put together: what it replaced is in use
// again, an `extend` of it applies by itself where nothing else is left, and what the entry says besides its row (a
// `reads_config`) goes with it.
func TestMismatchedEntryIsLeftOut(t *testing.T) {
	const shipped = `model: rivus/go/base
language: go
entries:
- function: a.F
  value_from: [{label: http.request, at: result}]
`
	const user = `model: c/d
language: go
entries:
- function: a.F
  signature: func() int
  reads_config: true
  moves: none
- function: a.G
  signature: func() int
  moves: none
- extend: a.G
  add: {value_from: [{label: http.request, at: result}]}
- function: a.H
  signature: func() int
  reads_config: true
`
	set, err := Load([]File{{Name: "b.yaml", Data: []byte(shipped), Bundled: true}, {Name: "u.yaml", Data: []byte(user)}})
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		name                  string
		mismatched            map[Signed]bool
		sources               []string // of both files
		configReads, userRows int
	}{
		{"they fit", nil, []string{"a.G"}, 2, 2},
		{"neither fits", map[Signed]bool{{"go", "a.F", "func() int"}: true, {"go", "a.G", "func() int"}: true, {"go", "a.H", "func() int"}: true}, []string{"a.F", "a.G"}, 0, 0},
	} {
		l, err := set.Layer(Options{Mismatched: c.mismatched})
		if err != nil {
			t.Fatal(err)
		}
		var sources []string
		configReads, userRows := 0, 0
		for _, f := range l.Files {
			rs, err := l.RuleSet(f.FileID)
			if err != nil {
				t.Fatal(err)
			}
			for _, s := range rs.Sources {
				sources = append(sources, s.Symbol)
			}
			if !f.Bundled {
				configReads, userRows = len(rs.ConfigReads), len(rs.Propagators)
			}
		}
		slices.Sort(sources)
		if !slices.Equal(sources, c.sources) || configReads != c.configReads || userRows != c.userRows {
			t.Errorf("%s: sources %v, config reads %d, rows of moves %d; want %v, %d, %d", c.name, sources, configReads, userRows, c.sources, c.configReads, c.userRows)
		}
		var lines []int
		for _, s := range l.Signatures {
			lines = append(lines, s.Line)
		}
		slices.Sort(lines)
		if !slices.Equal(lines, []int{4, 8, 13}) {
			t.Errorf("%s: signed entries at %v, want 4, 8 and 13", c.name, lines)
		}
	}
}
