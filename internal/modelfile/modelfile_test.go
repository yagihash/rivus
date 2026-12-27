package modelfile

import (
	"errors"
	"go/ast"
	"go/parser"
	"go/token"
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"
)

// codeCase is one set of files that is wrong in one way. A file whose name starts with "bundled" is a bundled one.
type codeCase []string // name, content, name, content, ...

func (c codeCase) files() []File {
	var out []File
	for i := 0; i < len(c); i += 2 {
		out = append(out, File{Name: c[i], Data: []byte(c[i+1]), Bundled: strings.HasPrefix(c[i], "bundled")})
	}
	return out
}

// id is the file of the case that has the name.
func (c codeCase) id(name string) FileID { return FileID{name, strings.HasPrefix(name, "bundled")} }

const head = "model: a/b\nlanguage: go\n"

func userModel(rest string) codeCase    { return codeCase{"m.yaml", head + rest} }
func bundledModel(rest string) codeCase { return codeCase{"bundled.yaml", head + rest} }
func userRules(rest string) codeCase    { return codeCase{"r.yaml", "rules:\n" + rest} }

const baseRule = "rules:\n- rule: sql\n  pairs: [{pair: input, value_from: [{label: http.request}], used_as: [{label: sql.statement}]}]\n"

func withBaseRule(rest string) codeCase {
	return codeCase{"bundled-rules.yaml", baseRule, "r.yaml", "rules:\n" + rest}
}

var codeCases = map[Code]codeCase{
	CodeSyntax:                userModel("entries: [\n"),
	CodeValue:                 {"m.yaml", "model: a/b\nlanguage: cobol\nentries: []\n"},
	CodeMissingField:          {"m.yaml", "model: a/b\nlanguage: go\n"},
	CodeUnknownField:          userModel("entries: []\nfoo: 1\n"),
	CodeOldFormat:             {"m.yaml", "ruleset: x\nsources: []\n"},
	CodeUnknownLabel:          userModel("entries:\n- function: a.F\n  used_as: [{label: sql.statment, at: arg0}]\n"),
	CodeLabelWrongRole:        userModel("entries:\n- function: a.F\n  used_as: [{label: http.request, at: arg0}]\n"),
	CodeLabelName:             userModel("labels: {checks: [{name: nameless, means: x}]}\nentries: []\n"),
	CodeLabelRoleConflict:     userModel("labels: {checks: [{name: a/x.y, means: x}], used_as: [{name: a/x.y, means: x}]}\nentries: []\n"),
	CodePrefixMatchesNothing:  userRules("- rule: x\n  pairs: [{pair: p, value_from: [{label: \"htm.*\"}], used_as: [{label: sql.statement}]}]\n"),
	CodePosition:              userModel("entries:\n- function: a.F\n  moves: [{from: argument0, to: result0}]\n"),
	CodePositionUnimplemented: userModel("entries:\n- function: a.F\n  moves: [{from: arg0, to: throw}]\n"),
	CodeSignatureSyntax:       bundledModel("entries:\n- function: a.F\n  signature: \"func(\"\n  moves: none\n"),
	CodeUnknownCondition:      userModel("entries:\n- function: a.F\n  used_as: [{label: sql.statement, at: arg0, only_when: [{fact: moon_is_full}]}]\n"),
	CodeConditionField:        userModel("entries:\n- function: a.F\n  used_as: [{label: sql.statement, at: arg0, only_when: [{fact: argument_type_is, of: arg0, types: []}]}]\n"),
	CodeEmptyList:             userModel("entries:\n- function: a.F\n  used_as: []\n"),
	CodeUnknownPair:           withBaseRule("- extend: sql\n  add: {to_pair: {other: {used_as: [{label: sql.statement}]}}}\n"),
	CodeDuplicatePair:         withBaseRule("- extend: sql\n  add: {pairs: [{pair: input, value_from: [{label: http.request}], used_as: [{label: sql.statement}]}]}\n"),
	CodeDuplicateRule:         withBaseRule("- rule: sql\n  pairs: [{pair: p, value_from: [{label: http.request}], used_as: [{label: sql.statement}]}]\n"),
	CodeDuplicateRow:          userModel("entries:\n- function: a.F\n  moves: none\n- function: a.F\n  moves: none\n"),
	CodeNoExtendTarget:        userModel("entries:\n- extend: a.F\n  add: {moves: none}\n"),
	CodeNoCancelTarget:        userModel("entries:\n- cancel: a.F\n"),
	CodeExtendCancelled: {
		"bundled.yaml", head + "entries:\n- function: a.F\n  moves: none\n",
		"m.yaml", "model: c/d\nlanguage: go\nentries:\n- cancel: a.F\n- extend: a.F\n  add: {moves: none}\n",
	},
	CodeBodiesConflict: {
		"m.yaml", head + "bodies: {read_anyway: [{function: a.F}]}\nentries: []\n",
		"n.yaml", "model: c/d\nlanguage: go\nbodies: {replaced_by_rows: [{function: a.F}]}\nentries: []\n",
	},
	CodeNotYetUsable:            userModel("entries:\n- field: a.T.F\n  value_from: [{label: http.request, already_checked: []}]\n"),
	CodeKeyConflict:             userModel("entries:\n- function: a.F\n  moves: [{from: arg0, to: result0, through_pointer: true}]\n"),
	CodeMovesConflict:           userModel("entries:\n- function: a.F\n  moves: [none, {from: arg0, to: result0}]\n"),
	CodeValueFromConflict:       userModel("entries:\n- function: a.F\n  value_from: [none, {label: http.request, at: result0}]\n"),
	CodeVersionRange:            bundledModel("checked: [{package: p, versions: \">=two\", checked_with: \"1.0.0\", how: snippets, on: 2026-01-01}]\nentries: []\n"),
	CodeBundledReplaceUnchecked: bundledModel("library: {module: a}\nbodies: {default: replaced_by_rows}\nentries: []\n"),
	CodeUserOnly:                bundledModel("entries:\n- cancel: a.F\n"),
	CodeBundledOnly:             userModel("record_only: {}\nentries: []\n"),
	CodeNoCurrentForm:           userModel("entries:\n- function: a.F\n  removes_check: [{label: html.escaped, at: result0}]\n"),
}

// TestErrorCodes holds together the codes that the package declares, the table of testdata/errors.md and the cases:
// one row and one case for each code.
func TestErrorCodes(t *testing.T) {
	f, err := parser.ParseFile(token.NewFileSet(), "errors.go", nil, 0)
	if err != nil {
		t.Fatal(err)
	}
	var declared []Code
	ast.Inspect(f, func(n ast.Node) bool {
		v, ok := n.(*ast.ValueSpec)
		if !ok {
			return true
		}
		if id, ok := v.Type.(*ast.Ident); ok && id.Name == "Code" {
			for _, x := range v.Values {
				s, err := strconv.Unquote(x.(*ast.BasicLit).Value)
				if err != nil {
					t.Fatal(err)
				}
				declared = append(declared, Code(s))
			}
		}
		return true
	})
	doc, err := os.ReadFile("testdata/errors.md")
	if err != nil {
		t.Fatal(err)
	}
	var table []Code
	for _, m := range regexp.MustCompile(`(?m)^\| (E-[a-z-]+) \|`).FindAllStringSubmatch(string(doc), -1) {
		table = append(table, Code(m[1]))
	}
	slices.Sort(declared)
	slices.Sort(table)
	if !slices.Equal(declared, table) {
		t.Errorf("the codes of errors.go and the table differ:\n%v\n%v", declared, table)
	}
	if cases := slices.Sorted(maps.Keys(codeCases)); !slices.Equal(cases, table) {
		t.Errorf("the cases and the table differ:\n%v\n%v", cases, table)
	}
	for _, code := range table {
		t.Run(string(code), func(t *testing.T) {
			set, err := Load(codeCases[code].files())
			if code == CodeNoCurrentForm { // a file that loads, and cannot be turned into rules
				if err != nil {
					t.Fatal(err)
				}
				l, lerr := set.Layer(Options{})
				if lerr != nil {
					t.Fatal(lerr)
				}
				_, err = l.RuleSet(codeCases[code].id(codeCases[code][0]))
				set = nil
			}
			var es Errors
			if set != nil || !errors.As(err, &es) {
				t.Fatalf("Load = %v, %v; want errors", set, err)
			}
			for _, e := range es {
				if e.Code != code || e.File == "" || e.What == "" || e.Fix == "" {
					t.Errorf("got %q, want only complete %s errors", e, code)
				}
			}
		})
	}
}

func TestSamplesLoad(t *testing.T) {
	names, err := filepath.Glob("testdata/samples/*.yaml")
	if err != nil || len(names) == 0 {
		t.Fatalf("no samples: %v", err)
	}
	var files []File
	for _, n := range names {
		data, err := os.ReadFile(n)
		if err != nil {
			t.Fatal(err)
		}
		files = append(files, File{Name: n, Data: data, Bundled: !strings.HasPrefix(filepath.Base(n), "user-")})
	}
	set, err := Load(files)
	if err != nil {
		t.Fatal(err)
	}
	if len(set.Models)+len(set.Rules) != len(names) {
		t.Errorf("%d models and %d rule files of %d files", len(set.Models), len(set.Rules), len(names))
	}
}
