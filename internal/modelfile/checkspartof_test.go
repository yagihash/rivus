package modelfile

import "testing"

func TestChecksPartOf(t *testing.T) {
	row := func(at string) *Row {
		p, ok := splitPosition(at)
		if !ok {
			t.Fatal(at)
		}
		return &Row{Parts: []RowPart{{Effects: Effects{AddsCheck: []CheckUse{{Label: "url.percent_encoded", At: p}}}}}}
	}
	for _, c := range []struct {
		at, language, to string
		want             bool
	}{
		{"result", "go", "results", true},
		{"results", "go", "results", false},
		{"result", "go", "result", false},
		{"arg1", "go", "args", true},
		{"vararg0", "go", "varargs", true},
		{"varargs", "go", "vararg0", false},
		{"arg1.content", "go", "arg1", true},
		{"arg1", "go", "arg1", false},
		{"arg1", "go", "arg0", false},
		{"arg0.content", "rust", "recv", true}, // recv is arg0 there
		{"arg0.content", "go", "recv", false},
	} {
		if got := row(c.at).ChecksPartOf(c.language, []string{c.to}); got != c.want {
			t.Errorf("a check at %s, a flow to %s (%s): %v", c.at, c.to, c.language, got)
		}
	}
}
