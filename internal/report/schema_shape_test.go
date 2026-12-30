package report

import (
	"encoding/json"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"reflect"
	"slices"
	"sort"
	"strconv"
	"strings"
	"testing"
)

// shapeRecord holds the shape of the result: its first line is the version of the schema, and each other line is a key that the JSON carries
// ("Type.key,options Go-type"), or a value of one of the enumerations in resultEnums ("kind global_var"). When SchemaVersion goes up is said at
// its declaration.
//
// Not in the record: the keys of the maps whose keys are free (the names are data, not a shape), and the wording of detail and of the other
// texts (the content, not the shape).
const shapeRecord = "testdata/result_shape.txt"

// shapeProblem says what to change when the record (its first line is its version) does not say the version and the shape, and "" when it does.
// A line of the record that the shape does not have any more is something a reader may look for, so the version goes up; a new line does not
// raise it, and is recorded so that its removal is seen later.
func shapeProblem(version string, record, shape []string) string {
	var recorded string
	if len(record) > 0 {
		recorded, record = record[0], record[1:]
	}
	only := func(a, b []string) (out []string) {
		for _, l := range a {
			if !slices.Contains(b, l) {
				out = append(out, "\t"+l)
			}
		}
		return out
	}
	removed, added := only(record, shape), only(shape, record)
	if recorded == version && len(removed) == 0 && len(added) == 0 {
		return ""
	}
	var msg []string
	next := version
	if recorded == version && len(removed) > 0 {
		if i := strings.LastIndex(version, "/"); i >= 0 {
			if n, err := strconv.Atoi(version[i+1:]); err == nil {
				next = fmt.Sprintf("%s/%d", version[:i], n+1)
			}
		}
		msg = append(msg, fmt.Sprintf("something that the result had is gone or changed: set SchemaVersion in internal/report/report.go to %q (not needed when only the name of a Go type changed and the JSON is the same)", next))
	}
	msg = append(msg, "edit internal/report/"+shapeRecord+":")
	if recorded != next {
		msg = append(msg, "set the first line to "+next)
	}
	if len(removed) > 0 {
		msg = append(msg, "delete the lines:\n"+strings.Join(removed, "\n"))
	}
	if len(added) > 0 {
		msg = append(msg, "add the lines:\n"+strings.Join(added, "\n"))
	}
	return strings.Join(msg, "\n")
}

var marshalerType = reflect.TypeOf((*json.Marshaler)(nil)).Elem()

// shapeLines describes, for every type that the result reaches from a Report, the keys that are written to the JSON and their types, and the
// values of the enumerations of resultEnums. It is the same whatever the order of the declarations.
func shapeLines() ([]string, error) {
	seen := map[reflect.Type]bool{}
	var lines []string
	var walk func(t reflect.Type)
	walk = func(t reflect.Type) {
		for t.Kind() == reflect.Ptr || t.Kind() == reflect.Slice || t.Kind() == reflect.Array {
			t = t.Elem()
		}
		if t.Kind() == reflect.Map {
			// the type of the key is a part of the shape; the keys themselves are data
			walk(t.Key())
			walk(t.Elem())
			return
		}
		if t.Kind() != reflect.Struct || seen[t] {
			return
		}
		seen[t] = true
		name, fields := t.String(), t
		if sh, ok := reflect.Zero(t).Interface().(interface{ JSONShape() any }); ok {
			// the JSON is written by hand but has a shape that the type says (taint.Path): it is read from that struct
			fields = reflect.TypeOf(sh.JSONShape())
		} else if t.Implements(marshalerType) || reflect.PointerTo(t).Implements(marshalerType) {
			// the JSON of this type is written by hand: its name is all that the shape can say
			lines = append(lines, t.String()+" {marshaler}")
			return
		}
		for i := 0; i < fields.NumField(); i++ {
			f := fields.Field(i)
			if !f.IsExported() && !f.Anonymous {
				continue
			}
			tag := f.Tag.Get("json")
			if tag == "-" {
				continue
			}
			if tag == "" {
				tag = f.Name
			}
			lines = append(lines, fmt.Sprintf("%s.%s %s", name, tag, f.Type.String()))
			walk(f.Type)
		}
	}
	walk(reflect.TypeOf(Report{}))
	enums, err := enumValues()
	if err != nil {
		return nil, err
	}
	lines = append(lines, enums...)
	sort.Strings(lines)
	return lines, nil
}

// enumSource is a file and the constants of it that are values of the result: the ones whose name begins with Prefix. Label says whose values.
type enumSource struct {
	File, Prefix, Label string
}

// resultEnums are the enumerations of the result that the shape holds, with the constants that name their values. A value that is added is
// a change of the shape (a reader branches on the value). The enumerations that are not here are: a string whose values are not constants, or are texts.
var resultEnums = []enumSource{
	{"../taint/result.go", "Kind", "kind "},
	{"../taint/result.go", "Attributable", "attributable_to "},
	{"../taint/result.go", "Confidence", "confidence "},
	{"../taint/result.go", "Reach", "reachability "},
	{"../taint/result.go", "Cond", "conditional_node.kind "},
	{"report.go", "Reason", "summary.incomplete_reasons "},
	{"report.go", "Go", "summary.go_version.match "},
	{"report.go", "Dart", "summary.dart_version.match "},
	{"../../cmd/rivus/extractorcheck.go", "match", "summary.extractor.match "},
	{"../model/model.go", "Role", "model.role "},
	{"../sites/sites.go", "Role", "sites.role "},
	{"../model/model.go", "Origin", "model.origin "},
}

// enumValues lists "label value" for the constants of resultEnums: the kinds of the uncertainties (Kind...), the values of attributable_to
// (Attributable...), of confidence, of reachability, of the kind of a conditional node, of the reasons of incomplete, of
// summary.go_version.match and of summary.extractor.match. It fails for a constant of these names that is not a string literal.
func enumValues() ([]string, error) {
	var out []string
	for _, src := range resultEnums {
		f, err := parser.ParseFile(token.NewFileSet(), src.File, nil, 0)
		if err != nil {
			return nil, err
		}
		var n int
		for _, d := range f.Decls {
			g, ok := d.(*ast.GenDecl)
			if !ok || g.Tok != token.CONST {
				continue
			}
			for _, sp := range g.Specs {
				vs := sp.(*ast.ValueSpec)
				for i, name := range vs.Names {
					if !strings.HasPrefix(name.Name, src.Prefix) {
						continue
					}
					if i >= len(vs.Values) {
						return nil, fmt.Errorf("%s: %s has no value", src.File, name.Name)
					}
					lit, ok := vs.Values[i].(*ast.BasicLit)
					if !ok || lit.Kind != token.STRING {
						return nil, fmt.Errorf("%s: %s is not a string literal", src.File, name.Name)
					}
					u, _ := strconv.Unquote(lit.Value)
					out = append(out, src.Label+u)
					n++
				}
			}
		}
		if n == 0 {
			return nil, fmt.Errorf("%s: no constant begins with %s", src.File, src.Prefix)
		}
	}
	return out, nil
}

func TestResultSchemaVersionMatchesShape(t *testing.T) {
	record, err := os.ReadFile(shapeRecord)
	if err != nil {
		t.Fatal(err)
	}
	shape, err := shapeLines()
	if err != nil {
		t.Fatal(err)
	}
	if p := shapeProblem(SchemaVersion, strings.Split(strings.TrimRight(string(record), "\n"), "\n"), shape); p != "" {
		t.Fatal(p)
	}
}

func TestShapeProblem(t *testing.T) {
	record := []string{"rivus.result/7", "A.x int", "kind a"}
	for name, c := range map[string]struct {
		version string
		shape   []string
		want    []string
		not     string
	}{
		"same":             {"rivus.result/7", []string{"kind a", "A.x int"}, nil, ""},
		"added":            {"rivus.result/7", []string{"A.x int", "kind a", "kind b"}, []string{"add the lines:\n\tkind b"}, "SchemaVersion"},
		"removed":          {"rivus.result/7", []string{"A.x int"}, []string{`"rivus.result/8"`, "first line to rivus.result/8", "delete the lines:\n\tkind a"}, ""},
		"type changed":     {"rivus.result/7", []string{"A.x string", "kind a"}, []string{`"rivus.result/8"`, "\tA.x int", "\tA.x string"}, ""},
		"raised":           {"rivus.result/8", []string{"A.x int"}, []string{"first line to rivus.result/8", "\tkind a"}, "SchemaVersion"},
		"raised for sense": {"rivus.result/8", []string{"A.x int", "kind a"}, []string{"first line to rivus.result/8"}, "the lines"},
	} {
		got := shapeProblem(c.version, record, c.shape)
		if (got == "") != (c.want == nil) || c.not != "" && strings.Contains(got, c.not) {
			t.Errorf("%s: %q", name, got)
		}
		for _, w := range c.want {
			if !strings.Contains(got, w) {
				t.Errorf("%s: no %q in %q", name, w, got)
			}
		}
	}
}

func TestResultShapeCoversKinds(t *testing.T) {
	vals, err := enumValues()
	if err != nil {
		t.Fatal(err)
	}
	count := map[string]int{}
	for _, v := range vals {
		count[strings.SplitN(v, " ", 2)[0]]++
	}
	// every enumeration is read from the files: a constant that is added to one of them is a change of the shape, and the table above
	// says so, so the counts are not pinned here, only that each label was found at all
	if count["kind"] < 20 {
		t.Errorf("the kinds were not read as expected: %v", count)
	}
	for _, label := range []string{"attributable_to", "confidence", "reachability", "conditional_node.kind", "summary.incomplete_reasons",
		"summary.go_version.match", "summary.dart_version.match", "summary.extractor.match", "model.role", "sites.role", "model.origin"} {
		if count[label] == 0 {
			t.Errorf("no constant was read for %s: %v", label, count)
		}
	}
}
