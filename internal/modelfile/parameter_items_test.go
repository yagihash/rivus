package modelfile

import (
	"os"
	"regexp"
	"testing"
)

// Every shape of the table of testdata/errors.md is refused with its code, in each language and in an extend too.
func TestLoadRefusesParameterItems(t *testing.T) {
	doc, err := os.ReadFile("testdata/errors.md")
	if err != nil {
		t.Fatal(err)
	}
	rows := regexp.MustCompile("(?m)^\\| `(\\{.*\\})` \\| (E-[a-z-]+) \\|$").FindAllStringSubmatch(string(doc), -1)
	if len(rows) != 6 {
		t.Fatalf("the table has %d items, want 6", len(rows))
	}
	for _, r := range rows {
		item, code := r[1], r[2]
		for name, files := range map[string]codeCase{
			"go":   userModel("entries:\n- function: a.F\n  value_from: [" + item + "]\n"),
			"rust": {"m.yaml", "model: a/b\nlanguage: rust\nentries:\n- function: a::f\n  value_from: [" + item + "]\n"},
			"extend": {"bundled.yaml", head + "entries:\n- function: a.F\n  moves: none\n",
				"m.yaml", userHead + "entries:\n- extend: a.F\n  add: {value_from: [" + item + "]}\n"},
		} {
			t.Run(name+"/"+item, func(t *testing.T) {
				wantCode(t, files, Options{}, code)
			})
		}
	}
}
