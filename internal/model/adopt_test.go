package model

import (
	"strings"
	"testing"
)

const adoptHead = "ruleset: t@1\nadopt_rules:\n"

const adoptOK = `  - id: owner-repo
    kind: sink
    rule: sink.arg-word
    words: [owner, repo]
    category: resource_name
    scope: {package: example.com/x/v*, receiver_suffix: Service}
    why: "in the path"
    covers: 3
`

func parseAdopt(body string) (*RuleSet, error) {
	return Parse(strings.NewReader(adoptHead+body), "t.yaml")
}

func TestAdoptRulesAreReadAndNotUsed(t *testing.T) {
	rs, err := parseAdopt(adoptOK + `    representatives: ["(*example.com/x/v*.RepoService).Get"]
    diff_checked: {version: v1.2.3, count: 3}
    extra_ok: "same shape"
    extra_covers: 1
`)
	if err != nil {
		t.Fatal(err)
	}
	a := rs.AdoptRules[0]
	if a.ID != "owner-repo" || *a.Covers != 3 || a.Scope.ReceiverSuffix != "Service" || a.DiffChecked.Count != 3 || a.Line != 3 {
		t.Fatalf("%+v", a)
	}
	if r := Merge(rs); len(r.Symbols()) != 0 {
		t.Fatalf("a decision became a rule: %v", r.Symbols())
	}
}

func TestAdoptRuleArgType(t *testing.T) {
	_, err := parseAdopt(`  - id: slug
    kind: sink
    rule: sink.arg-type
    arg_types: ["package:github/src/common/model/repos.dart#RepositorySlug"]
    category: resource_name
    scope: {package: "package:github", receiver_suffix: Service}
    why: "in the path"
    covers: 10
`)
	if err != nil {
		t.Fatal(err)
	}
}

// a Go type of a module that has a major in its path is written with /v*, as the symbols and the scope are; another pattern is refused.
func TestAdoptRuleArgTypeMajorWildcard(t *testing.T) {
	body := func(typ string) string {
		return `  - id: slug
    kind: sink
    rule: sink.arg-type
    arg_types: [` + typ + `]
    category: resource_name
    scope: {package: example.com/x/v*, receiver_suffix: Service}
    why: "in the path"
    covers: 10
`
	}
	if _, err := parseAdopt(body("example.com/x/v*.Slug")); err != nil {
		t.Fatal(err)
	}
	for _, bad := range []string{"example.com/x/*.Slug", "example.com/x/v*/y/v*.Slug", "example.com/x/v*a.Slug"} {
		if _, err := parseAdopt(body(bad)); err == nil {
			t.Errorf("%s: no error", bad)
		}
	}
}

func TestAdoptRulesAreChecked(t *testing.T) {
	without := func(key string) string {
		var out []string
		for _, l := range strings.Split(adoptOK, "\n") {
			if !strings.HasPrefix(strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(l), "- ")), key+":") {
				out = append(out, l)
			}
		}
		return strings.Join(out, "\n")
	}
	for name, c := range map[string]struct{ body, want string }{
		"no why":                      {without("why"), "why is required"},
		"blank why":                   {strings.Replace(adoptOK, `"in the path"`, `"  "`, 1), "why is required"},
		"no covers":                   {without("covers"), "covers is required"},
		"zero covers":                 {strings.Replace(adoptOK, "covers: 3", "covers: 0", 1), "covers is required"},
		"no id":                       {strings.Replace(adoptOK, "id: owner-repo", `id: ""`, 1), "id is required"},
		"unknown rule":                {strings.Replace(adoptOK, "sink.arg-word", "sink.arg-wrod", 1), "unknown rule"},
		"rule of the other kind":      {strings.Replace(adoptOK, "kind: sink", "kind: source", 1), "is not a rule of kind"},
		"bad kind":                    {strings.Replace(adoptOK, "kind: sink", "kind: calls", 1), "kind is required"},
		"no words":                    {without("words"), "words is required"},
		"two words":                   {strings.Replace(adoptOK, "[owner, repo]", "[owner, owner]", 1), "listed twice"},
		"no category":                 {without("category"), "category is required"},
		"unknown key":                 {adoptOK + "    colour: red\n", "colour"},
		"glob in package":             {strings.Replace(adoptOK, "example.com/x/v*", "example.com/*/github", 1), "pattern over symbols"},
		"glob in functions list":      {strings.Replace(adoptOK, "receiver_suffix: Service", "functions: [\"a.Get*\"]", 1), "pattern over symbols"},
		"no package":                  {strings.Replace(adoptOK, "package: example.com/x/v*, ", "", 1), "package is required"},
		"suffix and prefix":           {strings.Replace(adoptOK, "receiver_suffix: Service", "receiver_suffix: Service, receiver_prefix: Repo", 1), "one of them"},
		"glob in suffix":              {strings.Replace(adoptOK, "receiver_suffix: Service", `receiver_suffix: "*Service"`, 1), "plain letters"},
		"duplicate ids":               {adoptOK + adoptOK, "used twice"},
		"extra without count":         {adoptOK + "    extra_ok: why\n", "go together"},
		"diff without count":          {adoptOK + "    diff_checked: {version: v1}\n", "diff_checked needs"},
		"labels on a sink":            {adoptOK + "    labels: [user_input]\n", "labels is for a source"},
		"arg_types on the wrong rule": {adoptOK + "    arg_types: [a.B]\n", "arg_types is for"},
		"arg-type without types": {`  - id: s
    kind: sink
    rule: sink.arg-type
    category: resource_name
    scope: {package: p, receiver_suffix: Service}
    why: x
    covers: 1
`, "arg_types is required"},
		"arg-type with a whole package": {`  - id: s
    kind: sink
    rule: sink.arg-type
    arg_types: [p.T]
    category: resource_name
    scope: {package: p}
    why: x
    covers: 1
`, "narrower than a package"},
		"source without labels": {`  - id: s
    kind: source
    rule: source.field-word
    words: [body]
    scope: {package: p}
    why: x
    covers: 1
`, "labels is required"},
	} {
		_, err := parseAdopt(c.body)
		if err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: got %v, want %q", name, err, c.want)
		}
	}
}

func TestAdoptErrorNamesTheEntry(t *testing.T) {
	_, err := parseAdopt(adoptOK + strings.Replace(strings.Replace(adoptOK, "id: owner-repo", "id: second", 1), "covers: 3", "covers: 0", 1))
	if err == nil || !strings.Contains(err.Error(), "(second)") || !strings.Contains(err.Error(), "line 11") {
		t.Fatalf("%v", err)
	}
}

func TestAdoptRuleIDsAreOfTheirKind(t *testing.T) {
	for _, id := range AdoptRuleIDs {
		if !strings.HasPrefix(id, "sink.") && !strings.HasPrefix(id, "source.") {
			t.Errorf("%s", id)
		}
	}
}

func TestExtraWarning(t *testing.T) {
	two := 2
	a := AdoptRule{ID: "x", ExtraOK: "r", ExtraCovers: &two}
	if a.ExtraWarning(2) != "" || a.ExtraWarning(1) != "" {
		t.Error("warned without growth")
	}
	if w := a.ExtraWarning(3); !strings.Contains(w, "3 EXTRA") || !strings.Contains(w, "covered 2") {
		t.Errorf("%q", w)
	}
	if (AdoptRule{}).ExtraWarning(5) != "" {
		t.Error("warned without extra_ok")
	}
}

// ---- generated rows ----

func TestGeneratedRowNeedsADecision(t *testing.T) {
	_, err := Parse(strings.NewReader("ruleset: t@1\nsinks:\n  - symbol: a.B\n    origin: generated\n"), "go-x.adopt.gen.yaml")
	if err == nil || !strings.Contains(err.Error(), "needs decision") {
		t.Fatalf("%v", err)
	}
	_, err = Parse(strings.NewReader("ruleset: t@1\nsinks:\n  - symbol: a.B\n    decision: d\n"), "go-x.yaml")
	if err == nil || !strings.Contains(err.Error(), "decision is for the rows of origin generated") {
		t.Fatalf("%v", err)
	}
	// the default origin of a file is human, and builtin stays for the embedded files
	rs, err := Parse(strings.NewReader("ruleset: t@1\nsinks:\n  - symbol: a.B\n"), "go-x.yaml")
	if err != nil || rs.Sinks[0].Origin != OriginHuman {
		t.Fatalf("%v %+v", err, rs)
	}
}

func TestDecisionList(t *testing.T) {
	parse := func(decision string) (*RuleSet, error) {
		return ParseBuiltin(strings.NewReader("ruleset: t@1\nsinks:\n  - symbol: a.B\n    origin: generated\n    decision: "+decision+"\n"), "t.yaml")
	}
	for decision, want := range map[string]int{"b": 1, "[a, b]": 2} {
		rs, err := parse(decision)
		if err != nil || len(rs.Sinks[0].Decision) != want {
			t.Errorf("%s: %v", decision, err)
		}
	}
	for decision, want := range map[string]string{
		"[b, a]": "dictionary order",
		"[a, a]": "no duplicates",
		"[]":     "needs decision",
	} {
		if _, err := parse(decision); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%s: %v, want %q", decision, err, want)
		}
	}
}
