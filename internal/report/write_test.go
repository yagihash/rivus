package report

import (
	"bytes"
	"encoding/json"
	"errors"
	"testing"

	"github.com/yagihash/rivus/internal/sites"
	"github.com/yagihash/rivus/internal/taint"
)

// encoded is what json.Encoder writes with the settings of WriteJSON: the bytes that WriteJSON has to give.
func encoded(t *testing.T, v any) []byte {
	t.Helper()
	var b bytes.Buffer
	enc := json.NewEncoder(&b)
	enc.SetIndent("", "  ")
	enc.SetEscapeHTML(false)
	if err := enc.Encode(v); err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}

func writeCases() map[string]any {
	// what an element could be mistaken for: the placeholder of a list, HTML characters, line separators
	odd := "<a&b>\u2028\n  \"findings\": [\n    null"
	finding := &taint.Finding{ID: odd}
	full := &Report{
		SchemaVersion: SchemaVersion,
		Rules:         []string{odd},
		Packages:      []string{"p"},
		Sites:         []*sites.Site{{ID: "s1"}, {ID: odd}},
		Findings:      []*taint.Finding{finding, {}, nil},
		Uncertainties: []*taint.Uncertainty{{Snippet: odd}, {}},
		Suppressions:  []*taint.Suppression{{}},
	}
	return map[string]any{
		"report":             full,
		"report, one":        &Report{Findings: []*taint.Finding{finding}},
		"report, nil lists":  &Report{},
		"report, empty":      &Report{Sites: []*sites.Site{}, Findings: []*taint.Finding{}, Uncertainties: []*taint.Uncertainty{}},
		"query":              &QueryResult{Findings: []*taint.Finding{finding, finding}, Notes: []string{odd}},
		"query, no findings": &QueryResult{Findings: []*taint.Finding{}},
		"other value":        map[string]any{"findings": []string{odd}},
	}
}

func TestWriteJSONIsTheEncodersOutput(t *testing.T) {
	for name, v := range writeCases() {
		t.Run(name, func(t *testing.T) {
			want := encoded(t, v)
			var got bytes.Buffer
			if err := WriteJSON(&got, v); err != nil {
				t.Fatal(err)
			}
			if !bytes.Equal(got.Bytes(), want) {
				t.Errorf("got:\n%s\nwant:\n%s", got.Bytes(), want)
			}
			// writing takes nothing from the value
			if after := encoded(t, v); !bytes.Equal(after, want) {
				t.Errorf("the value changed:\n%s", after)
			}
		})
	}
}

var errClosed = errors.New("closed")

// limitedWriter takes n bytes and then fails.
type limitedWriter struct{ n int }

func (w *limitedWriter) Write(p []byte) (int, error) {
	if len(p) > w.n {
		n := w.n
		w.n = 0
		return n, errClosed
	}
	w.n -= len(p)
	return len(p), nil
}

func TestWriteJSONReturnsTheErrorOfTheWriter(t *testing.T) {
	big := &Report{}
	for range 2000 {
		big.Findings = append(big.Findings, &taint.Finding{ID: "f"})
	}
	size := len(encoded(t, big))
	for _, n := range []int{0, size / 2, size - 1} {
		if err := WriteJSON(&limitedWriter{n}, big); !errors.Is(err, errClosed) {
			t.Errorf("after %d of %d bytes: %v", n, size, err)
		}
	}
}
