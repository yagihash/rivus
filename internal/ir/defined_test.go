package ir

import (
	"strings"
	"testing"
)

// A saved IR file comes from outside: a defined_type that says too little would be taken for a type with no fields.
func TestReadRefusesAHalfDefinedType(t *testing.T) {
	t.Parallel()
	head := `{"schema_version":"` + SchemaVersion + `"}` + "\n"
	p, err := Read(strings.NewReader(head + `{"kind":"defined_type","defined_type":{"id":"p.T","underlying":"[]int"}}` + "\n"))
	if err != nil {
		t.Fatal(err)
	}
	if got, ok := p.Declarations().Underlying("p.T"); !ok || got != "[]int" {
		t.Errorf("p.T is %q (%v)", got, ok)
	}
	for _, body := range []string{`{"id":"p.T"}`, `{"underlying":"[]int"}`, `{}`} {
		_, err := Read(strings.NewReader(head + `{"kind":"defined_type","defined_type":` + body + "}\n"))
		if err == nil || !strings.Contains(err.Error(), "needs its id and its underlying type") {
			t.Errorf("%s was read: %v", body, err)
		}
	}
}
