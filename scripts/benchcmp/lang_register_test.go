package main

import "testing"

// rivus analyze -batch loads Go packages, so a language read by an extractor cannot be batched: the drift check would have to drop one of the two.
func TestRegisterLangRefusesAnExtractorWithABatch(t *testing.T) {
	defer func() {
		if recover() == nil {
			delete(registry, "both")
			t.Error("a language with both was registered")
		}
	}()
	RegisterLang(Lang{Name: "both", Extractor: true, Batch: func(string, string, ...string) (string, []string) { return "", nil }})
}
