package builtin

import (
	"fmt"
	"io/fs"
	"path"
	"strings"
	"testing"

	"github.com/yagihash/rivus/internal/modelfile"
	packmodels "github.com/yagihash/rivus/internal/packs/models"
)

// A flow that ChecksPartOf lets through can be added to every row that rivus ships, and it refuses some.
func TestExtendsOfTheFlowsThatTheShippedRowsTakeAreRead(t *testing.T) {
	y, err := shipped(All)
	if err != nil {
		t.Fatal(err)
	}
	files := map[string]*strings.Builder{}
	refused := 0
	for _, r := range y.l.Rows {
		if said, _ := r.MovesNone(); r.Kind != modelfile.RowFunction || said {
			continue
		}
		var flows []string
		for _, to := range []string{"results", "args", "arg0", "arg1", "recv"} {
			if r.ChecksPartOf(r.Language, []string{to}) {
				refused++
				continue
			}
			flows = append(flows, fmt.Sprintf("{from: args, to: %s}", to))
		}
		if len(flows) == 0 {
			continue
		}
		b := files[r.Language]
		if b == nil {
			b = &strings.Builder{}
			fmt.Fprintf(b, "model: me/%s\nlanguage: %s\nentries:\n", r.Language, r.Language)
			files[r.Language] = b
		}
		fmt.Fprintf(b, "  - extend: %q\n    add:\n      moves: [%s]\n", r.Name, strings.Join(flows, ", "))
	}
	if len(files) == 0 || refused == 0 {
		t.Fatalf("%d languages with rows, %d flows refused: nothing was tried", len(files), refused)
	}
	var user []modelfile.File
	for language, b := range files {
		user = append(user, modelfile.File{Name: language + ".yaml", Data: []byte(b.String())})
	}
	extended, err := Layer(user, modelfile.Options{})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := extended.Load(); err != nil {
		t.Fatal(err)
	}
	packs, err := fs.Glob(packmodels.Files, "*.yaml")
	if err != nil || len(packs) == 0 {
		t.Fatalf("%d packs: %v", len(packs), err)
	}
	for _, p := range packs {
		if _, err := extended.RuleSet(path.Base(p)); err != nil {
			t.Error(err)
		}
	}
}
