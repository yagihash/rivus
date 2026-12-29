package packs

import (
	"testing"

	"github.com/yagihash/rivus/internal/model/builtin"
	"github.com/yagihash/rivus/internal/modelfile"
)

// A `signature` is held against the program only in a run that layers files of the user's, so a shipped file that writes
// one would have it ignored, without a word, in a run without them.
func TestShippedFilesWriteNoSignature(t *testing.T) {
	all, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	var models []*modelfile.Parsed
	for _, p := range all {
		models = append(models, p.Model())
	}
	layered, err := builtin.LayerPacks(models, nil, modelfile.Options{})
	if err != nil {
		t.Fatal(err)
	}
	for _, row := range layered.Signatures() {
		t.Errorf("%s:%d writes a signature for %s", row.File.Name, row.Line, row.Function)
	}
}
