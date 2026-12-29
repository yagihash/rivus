package modelfile

import (
	"strings"
	"testing"
)

// A signature that does not read is answered with an example of the language of the entry.
func TestSignatureFixIsOfTheLanguage(t *testing.T) {
	for language, want := range map[string]string{
		"go":   "such as `func(string) (int, error)`",
		"dart": "such as `String Function(int)`",
		"rust": "such as `fn(&str) -> usize`",
	} {
		c := codeCase{"m.yaml", "model: a/b\nlanguage: " + language + "\nentries:\n- function: a.F\n  signature: \"(\"\n  moves: none\n"}
		if got := loadText(t, c); !strings.Contains(got, "E-signature-syntax") || !strings.Contains(got, want) {
			t.Errorf("%s: %q, want %q", language, got, want)
		}
	}
}
