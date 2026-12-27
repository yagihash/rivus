package modelfile

import (
	"go/ast"
	"go/parser"
	"go/token"
	"maps"
	"os"
	"slices"
	"strconv"
	"strings"
	"testing"

	"go.yaml.in/yaml/v4"
)

// The keys that the reader knows are taken from the code in two ways, so that keyTable cannot fall behind it. The
// reader itself names them, in the error of a key that it does not know (askedKeys): that says where each is read. It
// reaches only what the files of the table write, so the names are also read off the source (sourceKeys), which has
// those of a mapping that no row writes yet.
func TestKeyTableIsWhole(t *testing.T) {
	have, names := map[string]bool{}, map[string]bool{}
	for _, row := range keyTable {
		file := "model"
		if strings.Contains(row.file, "rules:") {
			file = "rules"
		}
		have[file+" "+row.place+" "+row.key] = true
		names[row.key] = true
	}
	asked := map[string]bool{}
	for _, row := range keyTable {
		_, on := row.texts()
		maps.Copy(asked, askedKeys(t, on))
	}
	if len(asked) == 0 {
		t.Fatal("the reader named no key")
	}
	for _, k := range slices.Sorted(maps.Keys(asked)) {
		if !have[k] {
			t.Errorf("the reader reads %q (file, place, key), and keyTable has no row of it", k)
		}
	}
	source := sourceKeys(t)
	if len(source) == 0 {
		t.Fatal("the source has no key")
	}
	for _, k := range source {
		if !names[k] {
			t.Errorf("the source reads the key %q, and keyTable has no row of it", k)
		}
	}
}

// askedKeys are the keys that the reader asks each mapping of the file for, as `file place key`: each mapping in turn
// is given a key that is not known, and the error lists those that are.
func askedKeys(t *testing.T, text string) map[string]bool {
	t.Helper()
	const unknown = "zz_unknown"
	var doc yaml.Node
	if err := yaml.Unmarshal([]byte(text), &doc); err != nil {
		t.Fatalf("%s: %v", text, err)
	}
	file := "model"
	if strings.Contains(text, "rules:") {
		file = "rules"
	}
	out := map[string]bool{}
	var walk func(n *yaml.Node, place string)
	walk = func(n *yaml.Node, place string) {
		if n.Kind == yaml.MappingNode {
			place = itemPlace(place, n)
			n.Content = append(n.Content, &yaml.Node{Kind: yaml.ScalarNode, Value: unknown}, &yaml.Node{Kind: yaml.ScalarNode, Value: "1"})
			data, err := yaml.Marshal(&doc)
			n.Content = n.Content[:len(n.Content)-2]
			if err != nil {
				t.Fatal(err)
			}
			_, loadErr := Load([]File{{Name: "u.yaml", Data: data}})
			errs, _ := loadErr.(Errors)
			for _, e := range errs {
				if !strings.Contains(e.What, `"`+unknown+`"`) && !strings.Contains(e.What, "field "+strconv.Quote(unknown)) {
					continue
				}
				_, list, ok := strings.Cut(e.Fix, "the keys here are ")
				if !ok { // a condition
					_, list, ok = strings.Cut(e.Fix, " takes ")
				}
				// the items of `with` are refused in words of their own
				if !ok && place != "function.calls.with" {
					t.Errorf("no list of keys in the error at %q: %s; %s", place, e.What, e.Fix)
				}
				if ok {
					// what `add` of a model says is where a function row says it, but for value_from
					at := func(k string) string {
						if file == "model" && place == "extend.add" && k != "value_from" {
							return "function"
						}
						return place
					}
					for _, k := range strings.Split(list, ", ") {
						out[file+" "+at(k)+" "+k] = true
					}
					if e.Code == CodeConditionField {
						out[file+" "+place+" fact"] = true
					}
				}
			}
		}
		if n.Kind == yaml.MappingNode {
			for i := 0; i+1 < len(n.Content); i += 2 {
				walk(n.Content[i+1], keyPlace(file, place, n.Content[i].Value))
			}
			return
		}
		for _, c := range n.Content {
			walk(c, place)
		}
	}
	walk(&doc, "")
	return out
}

// keyPlace is the place of what is under key in the mapping v's parent at place: the keys from the top. An item of
// entries or of rules stands for its kind, a condition for its fact, and a pair of to_pair for `*`. What `add` of an
// `extend` of a model says is read as a function row is, but for value_from, which depends on the target.
func keyPlace(file, place, key string) string {
	switch {
	case place == "":
		return key
	case strings.HasSuffix(place, "to_pair"):
		return place + ".*"
	}
	out := place + "." + key
	if rest, ok := strings.CutPrefix(out, "extend.add."); ok && file == "model" && !strings.HasPrefix(rest, "value_from") {
		return "function." + rest
	}
	return out
}

// itemPlace is the place of a mapping that is an item: of entries and rules, its kind, which its keys say; of only_when
// and not_when, the place with its fact.
func itemPlace(place string, n *yaml.Node) string {
	for i := 0; i+1 < len(n.Content); i += 2 {
		switch k := n.Content[i].Value; {
		case (place == "entries" || place == "rules") && slices.Contains([]string{"function", "type", "field", "marker", "rule", "extend", "cancel"}, k):
			return k
		case (strings.HasSuffix(place, "only_when") || strings.HasSuffix(place, "not_when")) && k == "fact":
			return place + "(" + n.Content[i+1].Value + ")"
		}
	}
	return place
}

// sourceKeys are the names of keys that the reading functions of the package write as text, but for those of what only
// a bundled file has (libfact.go and checked), and those of the facts of a condition.
func sourceKeys(t *testing.T) []string {
	t.Helper()
	// the argument of each method that is the key
	key := map[string]int{"get": 0, "need": 0, "text": 0, "needText": 0, "flag": 0, "sideKey": 1, "refuse": 0}
	entries, err := os.ReadDir(".")
	if err != nil {
		t.Fatal(err)
	}
	var out []string
	add := func(e ast.Expr) {
		if l, ok := e.(*ast.BasicLit); ok && l.Kind == token.STRING {
			s, err := strconv.Unquote(l.Value)
			if err != nil {
				t.Fatal(err)
			}
			out = append(out, s)
		}
	}
	for _, f := range entries {
		name := f.Name()
		if !strings.HasSuffix(name, ".go") || strings.HasSuffix(name, "_test.go") || name == "libfact.go" {
			continue
		}
		file, err := parser.ParseFile(token.NewFileSet(), name, nil, 0)
		if err != nil {
			t.Fatal(err)
		}
		for _, d := range file.Decls {
			fn, ok := d.(*ast.FuncDecl)
			if !ok || fn.Name.Name == "checked" || fn.Recv == nil || !isReader(fn.Recv.List[0].Type) {
				continue
			}
			ast.Inspect(fn, func(n ast.Node) bool {
				switch n := n.(type) {
				case *ast.CallExpr:
					if s, ok := n.Fun.(*ast.SelectorExpr); ok {
						if i, ok := key[s.Sel.Name]; ok && i < len(n.Args) {
							add(n.Args[i])
						}
					}
				case *ast.CompositeLit: // the keys that a loop asks for
					if a, ok := n.Type.(*ast.ArrayType); ok {
						if id, ok := a.Elt.(*ast.Ident); ok && id.Name == "string" {
							for _, e := range n.Elts {
								add(e)
							}
						}
					}
				case *ast.IndexExpr: // vals["key"]
					if s, ok := n.X.(*ast.SelectorExpr); ok && s.Sel.Name == "vals" {
						add(n.Index)
					}
				case *ast.ValueSpec: // const key = "..."
					if len(n.Names) == 1 && n.Names[0].Name == "key" && len(n.Values) == 1 {
						add(n.Values[0])
					}
				}
				return true
			})
		}
	}
	for _, f := range conditionFields {
		out = append(out, f.need...)
		out = append(out, f.may...)
	}
	slices.Sort(out)
	return slices.Compact(out)
}

func isReader(e ast.Expr) bool {
	s, ok := e.(*ast.StarExpr)
	if !ok {
		return false
	}
	id, ok := s.X.(*ast.Ident)
	return ok && id.Name == "reader"
}
