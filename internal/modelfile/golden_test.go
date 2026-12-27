package modelfile

import (
	"encoding/json"
	"os"
	"testing"

	"github.com/yagihash/rivus/internal/model"
)

// sameAsGolden checks that got is what testdata/rulesets.golden.json holds under the name of the test. An entry is the
// JSON of the value, but for the keys that are null, false or "" (an empty list and a list that is not there stay apart),
// and with a pattern as it is written.
func sameAsGolden(t *testing.T, got any) {
	t.Helper()
	data, err := os.ReadFile("testdata/rulesets.golden.json")
	if err != nil {
		t.Fatal(err)
	}
	var golden map[string]any
	if err := json.Unmarshal(data, &golden); err != nil {
		t.Fatal(err)
	}
	var value any
	if err := json.Unmarshal([]byte(canonical(got)), &value); err != nil {
		t.Fatal(err)
	}
	// encoding/json sees nothing of a SymbolPattern
	if rs, ok := got.(model.RuleSet); ok {
		for i, s := range rs.Sources {
			value.(map[string]any)["Sources"].([]any)[i].(map[string]any)["SiblingsFunc"] = s.SiblingsFunc.String()
		}
	}
	want, ok := golden[t.Name()]
	if !ok {
		t.Fatalf("no entry %q in the golden file; got\n%s", t.Name(), canonical(pruned(value)))
	}
	if g, w := canonical(pruned(value)), canonical(want); g != w {
		t.Errorf("got\n%s\nwant\n%s", g, w)
	}
}

func pruned(v any) any {
	switch v := v.(type) {
	case map[string]any:
		for k, x := range v {
			if x == nil || x == false || x == "" {
				delete(v, k)
				continue
			}
			v[k] = pruned(x)
		}
	case []any:
		for i, x := range v {
			v[i] = pruned(x)
		}
	}
	return v
}
