package modelfile

import (
	"slices"
	"strings"
	"testing"
)

func loadText(t *testing.T, c codeCase) string {
	t.Helper()
	if _, err := Load(c.files()); err != nil {
		return err.Error()
	}
	return ""
}

func TestErrorSaysFileAndLine(t *testing.T) {
	got := loadText(t, userModel("entries:\n- function: a.F\n  used_as: [{label: sql.statment, at: arg0}]\n"))
	want := `m.yaml:5: E-unknown-label: there is no label "sql.statment"; did you mean "sql.statement"?`
	if got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

// A file that is neither kind can be a link to anything, so nothing of it is shown.
func TestOtherFileIsNotQuoted(t *testing.T) {
	for _, data := range []string{"token: s3cret\n", "s3cret\n", "- s3cret\n", "*s3cret\n", "a: *s3cret\n"} {
		got := loadText(t, codeCase{"x.yaml", data})
		if got == "" || strings.Contains(got, "s3cret") {
			t.Errorf("%q: %q", data, got)
		}
	}
}

func TestControlCharactersAreEscaped(t *testing.T) {
	got := loadText(t, userModel("entries: []\n\"a\\e[31m\": 1\n"))
	if got == "" || strings.ContainsRune(got, '\x1b') {
		t.Errorf("got %q", got)
	}
}

func TestPositions(t *testing.T) {
	row := func(key, value string) codeCase {
		switch key {
		case "from":
			return userModel("entries:\n- function: a.F\n  moves: [{from: \"" + value + "\", to: result0}]\n")
		case "to":
			return userModel("entries:\n- function: a.F\n  moves: [{from: arg0, to: \"" + value + "\"}]\n")
		}
		return userModel("entries:\n- function: a.F\n  used_as: [{label: sql.statement, at: \"" + value + "\"}]\n")
	}
	for _, c := range []struct {
		key, value string
		want       Code
	}{
		{"from", "recv", ""}, {"from", "arg1.content", ""}, {"to", "result0[].value", ""}, {"at", "arg0.query", ""},
		{"at", "result0", CodePosition}, {"at", "arg", CodePosition}, {"from", "", CodeValue},
		{"to", "throw", CodePositionUnimplemented},
	} {
		got := loadText(t, row(c.key, c.value))
		if (c.want == "") != (got == "") || !strings.Contains(got, string(c.want)) {
			t.Errorf("%s %q: got %q, want %q", c.key, c.value, got, c.want)
		}
	}
}

func TestSignatures(t *testing.T) {
	for s, ok := range map[string]bool{
		"func(string) (*net/http.Response, error)":          true,
		"func(gopkg.in/yaml.v3.Node, ...bool) error":        true,
		"func[T any](example.com/a/b.List[T]) map[string]T": true,
		"func(string) {}": false,
		"string":          false,
		"func(string":     false,
	} {
		got := loadText(t, bundledModel("entries:\n- function: a.F\n  signature: \""+s+"\"\n  moves: none\n"))
		if ok != (got == "") {
			t.Errorf("%q: got %q", s, got)
		}
	}
}

// The reserved checks hide without being written; url.host_fixed only for uses that are a request's destination.
func TestHidingChecks(t *testing.T) {
	set, err := Load(codeCase{"r.yaml", "rules:\n- rule: x\n  pairs: [{pair: p, value_from: [{label: http.request}], used_as: [{label: sql.statement}]}]\n  also_report_when_checked: [converted.number]\n"}.files())
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, h := range set.Rules[0].Rules[0].(*Rule).Hiding() {
		got = append(got, h.Check)
		if h.Check == "url.host_fixed" && !slices.Equal(h.OnlyUses, []string{"url.request_target", "network.address", "http.redirect_location"}) {
			t.Errorf("url.host_fixed hides for %v", h.OnlyUses)
		}
	}
	if want := []string{"url.host_fixed", "checked.for_every_rule"}; !slices.Equal(got, want) {
		t.Errorf("hiding = %v, want %v", got, want)
	}
}

func TestCancelledMovesDoNotClash(t *testing.T) {
	got := loadText(t, codeCase{
		"bundled.yaml", head + "entries:\n- function: a.F\n  moves: none\n",
		"m.yaml", "model: c/d\nlanguage: go\nentries:\n- cancel: a.F\n- function: a.F\n  moves: [{from: arg0, to: result0}]\n",
	})
	if got != "" {
		t.Errorf("a row written again with flows: %q", got)
	}
}

func TestBodiesConflictIsTheSameEveryTime(t *testing.T) {
	c := userModel("bodies:\n  read_anyway: [{function: a.F}]\n  replaced_by_rows: [{function: a.F}]\nentries: []\n")
	want := "m.yaml:5: E-bodies-conflict: go a.F is set to replaced_by_rows here and to read elsewhere; keep one setting"
	for range 50 {
		if got := loadText(t, c); got != want {
			t.Fatalf("got %q, want %q", got, want)
		}
	}
}

func TestCallbackStore(t *testing.T) {
	row := func(store string) codeCase {
		return userModel("entries:\n- function: a.F\n  callbacks: [{function_at: arg0, value_from: [{label: store.read, at: arg0" + store + "}]}]\n")
	}
	if got := loadText(t, row(", store: {name: db, key: {fixed: users}}")); got != "" {
		t.Errorf("with a store: %q", got)
	}
	// a read may leave the store out, a write may not
	if got := loadText(t, row("")); got != "" {
		t.Errorf("without a store: %q", got)
	}
	write := userModel("entries:\n- function: a.F\n  used_as: [{label: store.write, at: arg0}]\n")
	if got := loadText(t, write); !strings.Contains(got, string(CodeMissingField)) {
		t.Errorf("a write without a store: %q", got)
	}
}

// What follows a second "---" would be neither read nor checked, so it is refused; a trailing "---" is no second document.
func TestSecondDocumentIsRefused(t *testing.T) {
	if got := loadText(t, userModel("entries: []\n---\nentries: [{function: a.F, moves: none}]\n")); !strings.Contains(got, "second YAML document") {
		t.Errorf("a second document: %q", got)
	}
	for name, rest := range map[string]string{"trailing": "entries: []\n---\n", "with a comment": "entries: []\n---\n# nothing\n"} {
		if got := loadText(t, userModel(rest)); got != "" {
			t.Errorf("%s: %s", name, got)
		}
	}
}
