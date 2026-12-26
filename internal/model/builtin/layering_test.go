package builtin

import (
	"io/fs"
	"reflect"
	"testing"

	"github.com/yagihash/rivus/internal/modelfile"
	packmodels "github.com/yagihash/rivus/internal/packs/models"
)

// A user's file that says nothing of the shipped rows leaves every shipped set as it is, with the packs out too: the
// shipped rule file names functions of packs, and no sink is made for one whose pack is out.
func TestLayeringWithPacksOut(t *testing.T) {
	packs, err := fs.Glob(packmodels.Files, "*.yaml")
	if err != nil {
		t.Fatal(err)
	}
	user := modelfile.File{Name: "u.yaml", Data: []byte("model: a/b\nlanguage: go\nentries:\n- function: x.Y\n  moves: none\n")}
	y, err := Layer([]modelfile.File{user}, modelfile.Options{NotLoaded: packs})
	if err != nil {
		t.Fatal(err)
	}
	want, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	got, err := y.Load()
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got, want) {
		for i := range want {
			if !reflect.DeepEqual(got[i], want[i]) {
				t.Errorf("%s differs: %d sinks, want %d", want[i].Origin, len(got[i].Sinks), len(want[i].Sinks))
			}
		}
	}
}
