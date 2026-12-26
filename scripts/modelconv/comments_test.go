package main

import (
	"slices"
	"strings"
	"testing"

	"github.com/yagihash/rivus/internal/model"
)

// commentLines counts the comment lines of a file by its text alone, apart from the parser that copies them: the lines
// that start with `#`, and the `#` after a blank at the end of another line. It holds for the files that have no such
// text inside a string.
func commentLines(data []byte) int {
	n := 0
	for _, l := range strings.Split(string(data), "\n") {
		if strings.HasPrefix(strings.TrimSpace(l), "#") || strings.Contains(l, " #") {
			n++
		}
	}
	return n
}

// Every comment of the embedded files is in the model files.
func TestEmbeddedCommentsCopied(t *testing.T) {
	embedded, err := bundled()
	if err != nil {
		t.Fatal(err)
	}
	var sum comments
	want := 0
	for _, rs := range embedded {
		c, err := convert(rs)
		if err != nil {
			t.Fatal(err)
		}
		source, err := ruleSource(c.name)
		if err != nil {
			t.Fatal(err)
		}
		got, err := c.copyComments(source)
		if err != nil {
			t.Fatal(err)
		}
		n := commentLines(source)
		if got.total != n || commentLines(c.data) != got.copied {
			t.Errorf("%s: %d comment lines, total %d, copied %d, written %d", c.name, n, got.total, got.copied, commentLines(c.data))
		}
		want += n
		sum.add(got)
	}
	if want == 0 || sum.copied != want || len(sum.lost) > 0 {
		t.Errorf("copied %d of %d comment lines; lost: %v", sum.copied, want, sum.lost)
	}
}

// The comments of each place that a rule file has one go above what was made of its row, or are listed.
func TestCommentShapes(t *testing.T) {
	const source = `# about the file
ruleset: rivus/go/made@1
read_impls: true # beside a key of the file
# the section of sources
sources:
  # above the first row
  - {kind: call_result, symbol: a.Read, labels: [user_input]} # beside the first row
  - kind: call_result
    # above a key
    symbol: a.Get
    labels: [user_input]
  # a row that is not converted
  - kind: call_result
    symbol: a.Made
    labels: [other] # beside its key
propagators:
  # joined with the source of the same function
  - symbol: a.Read
    flows: [{from: arg0, to: result}]
    rationale: "keeps # and more"
config_reads:
  # about a fact
  - symbol: a.Env
rejected:
  # about a record
  - {symbol: a.No, kind: sink, why: "not one # of them"}
`
	rs, err := model.ParseBuiltin(strings.NewReader(source), "go-made.yaml")
	if err != nil {
		t.Fatal(err)
	}
	c, err := convert(rs)
	if err != nil {
		t.Fatal(err)
	}
	got, err := c.copyComments([]byte(source))
	if err != nil {
		t.Fatal(err)
	}
	const want = `# about the file

model: rivus/go/made
language: go
# beside a key of the file
read_impls: true
facts:
    # about a fact
    - function: a.Env
      reads_config: true
entries:
    # the section of sources
    # above the first row
    # beside the first row
    # joined with the source of the same function
    - function: a.Read
      value_from:
        - at: result
          label: http.request
      moves:
        - from: arg0
          to: result
      rationale: 'keeps # and more'
    # above a key
    - function: a.Get
      value_from:
        - at: result
          label: http.request
record_only:
    rejected:
        # about a record
        - symbol: a.No
          type: ""
          covers: null
          kind: sink
          position: ""
          why: 'not one # of them'
`
	if string(c.data) != want {
		t.Errorf("model file:\n%s", c.data)
	}
	lost := []string{"go-made.yaml:13: 1 lines", "go-made.yaml:15: 1 lines"}
	if got.total != 11 || got.copied != 9 || !slices.Equal(got.lost, lost) {
		t.Errorf("got %+v, want 9 of 11 lines copied and lost %v", got, lost)
	}
}
