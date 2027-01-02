package ir

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"reflect"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"testing"
)

// schemaShapes is the hash of the shape of the stream (the names and the types of the fields that the JSON carries) for each version of the
// schema. The version goes up for every change of the shape, an added field too: an extractor that is older than the reader does not write
// what the reader now expects, and nothing in the stream says so. To change the shape: raise SchemaVersion here (internal/ir/ir.go),
// in extractor/rust/src/irjson.rs, in extractor/dart/lib/irjson.dart and in extractor/dart/bin/rivus_dart.dart, change the first line of the
// fixtures that hold a stream, and add the new hash to this table (the failure message prints it). Do not replace the hash of a version
// that was released.
var schemaShapes = map[string]string{
	"rivus.ir/1":  "161646c54971d05b4ec68eb1fc35cd605d4aca0f7a7d8ce8a3cb6c026d7f7fa7",
	"rivus.ir/2":  "1b60efdbcef52d7d7610c9cd493ab5c9228d3efec9c7effd9f41611015944301",
	"rivus.ir/3":  "fc0b4cbb6d6a6834c59224b22644767dd9efb8acc07ee292d9362749b77e2ad6",
	"rivus.ir/4":  "082689d187da98bf71e33de7e4ade8dc5a2cc6b2087b2e7eeb87982546894222",
	"rivus.ir/5":  "b27513dc8e5b230011e68e3b11b14162c9148a5e232b5a3656fb70047cb1bb84",
	"rivus.ir/6":  "560e2e468aace786924d2c01f0581982a32815f746f76e45f87d7686af11af56",
	"rivus.ir/7":  "45c69593ae3f8ff8e173b26173967b473e0e1ef37fc038be9215eb39b6c0f074",
	"rivus.ir/8":  "1e80a2c1493b8a623561df333c76bdd0b749bf37959543a451084ad48bee4dfc",
	"rivus.ir/9":  "54d68ac2835859acd6db45705b88bbcab8afe50d7eed4a4452ddb22a57b9a786",
	"rivus.ir/10": "77113bf5af74590bd31cf73e2e4a56f22edb1bdbd2c8d836f15bd3e42159f765",
	"rivus.ir/11": "599f563a903bc77af2ffdd584fe1f126fd5ff2d7fece9896ffc335696bb397a1",
	"rivus.ir/12": "f65d39e4f9d8f21f7ff046f78e67336ca2c0b0d5331edb814a180b6805436f58",
	"rivus.ir/13": "6ff553b329be56e258bcfe32e289935764cd9232480c13c1587d62c6214ddd8f",
	"rivus.ir/14": "fe285bc415994fe8466069bf134d03eb3a295d2509d22164ad8b338723d04d9b",
	"rivus.ir/15": "537a8aac45d155d38dfd16330a6fc104b8d3b4617cf4b206ca2ba7fe303b3c73",
	"rivus.ir/16": "f0f019636198f956cdd2affddc2103e75b7fc9a4f2d407ddc804fd7597c542ec",
	"rivus.ir/17": "c8b121eb17cc16e19174ad37a42cda3c3fd6cd09279421d37423d591b69ea496",
	"rivus.ir/18": "e965525782fc0c7f579ada685b9ab8ffad9b492decad393cb9f63142f95545f8",
}

// shapeOf describes, for every type that the stream reaches from a record, the fields that are written to the JSON: the name of the key and the
// type. It is the same whatever the order of the declarations.
func shapeOf() string {
	seen := map[reflect.Type]bool{}
	var lines []string
	var walk func(t reflect.Type)
	walk = func(t reflect.Type) {
		for t.Kind() == reflect.Ptr || t.Kind() == reflect.Slice || t.Kind() == reflect.Array {
			t = t.Elem()
		}
		if t.Kind() == reflect.Map {
			walk(t.Key())
			walk(t.Elem())
			return
		}
		if t.Kind() != reflect.Struct || seen[t] {
			return
		}
		seen[t] = true
		var fs []string
		for i := 0; i < t.NumField(); i++ {
			f := t.Field(i)
			tag := f.Tag.Get("json")
			if tag == "-" {
				continue
			}
			if tag == "" {
				tag = f.Name
			}
			fs = append(fs, fmt.Sprintf("%s %s", tag, f.Type.String()))
			walk(f.Type)
		}
		lines = append(lines, t.String()+" {"+strings.Join(fs, "; ")+"}")
	}
	walk(reflect.TypeOf(header{}))
	walk(reflect.TypeOf(record{}))
	enums, err := enumValues()
	if err != nil {
		panic(err)
	}
	lines = append(lines, enums...)
	sort.Strings(lines)
	sum := sha256.Sum256([]byte(strings.Join(lines, "\n")))
	return hex.EncodeToString(sum[:])
}

func TestIRSchemaVersionMatchesShape(t *testing.T) {
	want, ok := schemaShapes[SchemaVersion]
	got := shapeOf()
	if !ok {
		t.Fatalf("SchemaVersion %q has no row in schemaShapes; its shape is %q", SchemaVersion, got)
	}
	if got != want {
		t.Fatalf("the shape of the stream changed (%s, want %s) and SchemaVersion is still %q: raise it (see schemaShapes), so that an older extractor is stopped and not read", got, want, SchemaVersion)
	}
}

// The extractors write their own copy of the version; one that was not raised with the reader would stop every run, or, if only the reader were
// raised, the stale extractor would be taken for a current one.
func TestExtractorsWriteTheSchemaVersion(t *testing.T) {
	for _, c := range []struct{ file, re string }{
		{"../../extractor/rust/src/irjson.rs", `SCHEMA_VERSION: &str = "([^"]+)"`},
		{"../../extractor/dart/lib/irjson.dart", `schemaVersion = '([^']+)'`},
		{"../../extractor/dart/bin/rivus_dart.dart", `rivus_dart (rivus\.ir/\d+)`},
	} {
		b, err := os.ReadFile(c.file)
		if err != nil {
			t.Fatal(err)
		}
		m := regexp.MustCompile(c.re).FindSubmatch(b)
		if m == nil || string(m[1]) != SchemaVersion {
			t.Errorf("%s does not write %q (found %q)", c.file, SchemaVersion, m)
		}
	}
}

func TestReadStopsAtAnOlderExtractor(t *testing.T) {
	in := `{"schema_version":"rivus.ir/0"}` + "\n"
	_, err := Read(strings.NewReader(in))
	if err == nil {
		t.Fatal("a stream of an older schema was read")
	}
	for _, w := range []string{"rivus.ir/0", SchemaVersion, "older"} {
		if !strings.Contains(err.Error(), w) {
			t.Errorf("the message does not say %q: %v", w, err)
		}
	}
}

// stringEnums are the string types of ir.go whose constants are the values of the stream (the kinds of the instructions, the edges, ...): a
// value added to one is a change of the shape, and an extractor that is older never writes it. A string type of ir.go that is in neither list
// fails the test, so that a new enumeration cannot stay out of the hash.
var (
	stringEnums    = []string{"TypeClass", "EdgeKind", "TermKind", "Op", "ConstKind", "StepKind", "CalleeKind", "Elems"}
	notEnumStrings = []string{"FuncID", "TypeID"}
)

// enumValues lists "Type=value" for the constants of the enumerations of ir.go, and fails for a string type that is not in the lists above.
func enumValues() ([]string, error) {
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, "ir.go", nil, 0)
	if err != nil {
		return nil, err
	}
	known := map[string]bool{}
	for _, n := range append(append([]string{}, stringEnums...), notEnumStrings...) {
		known[n] = true
	}
	isEnum := map[string]bool{}
	for _, n := range stringEnums {
		isEnum[n] = true
	}
	var out []string
	for _, d := range f.Decls {
		g, ok := d.(*ast.GenDecl)
		if !ok {
			continue
		}
		for _, sp := range g.Specs {
			switch sp := sp.(type) {
			case *ast.TypeSpec:
				if id, ok := sp.Type.(*ast.Ident); ok && id.Name == "string" && !known[sp.Name.Name] {
					return nil, fmt.Errorf("ir.go: the string type %s is in neither stringEnums nor notEnumStrings (schema_shape_test.go)", sp.Name.Name)
				}
			case *ast.ValueSpec:
				id, ok := sp.Type.(*ast.Ident)
				if g.Tok != token.CONST || !ok || !isEnum[id.Name] {
					continue
				}
				for i, v := range sp.Values {
					lit, ok := v.(*ast.BasicLit)
					if !ok || lit.Kind != token.STRING {
						return nil, fmt.Errorf("ir.go: %s is not a string literal", sp.Names[i].Name)
					}
					u, _ := strconv.Unquote(lit.Value)
					out = append(out, "enum "+id.Name+"="+u)
				}
			}
		}
	}
	// the type specs inside "type ( ... )" are visited too (Decls hold the group), so the list above is complete
	return out, nil
}

func TestEnumListCoversIR(t *testing.T) {
	vals, err := enumValues()
	if err != nil {
		t.Fatal(err)
	}
	seen := map[string]bool{}
	for _, v := range vals {
		seen[strings.SplitN(strings.TrimPrefix(v, "enum "), "=", 2)[0]] = true
	}
	for _, n := range stringEnums {
		if !seen[n] {
			t.Errorf("%s has no constants in ir.go", n)
		}
	}
}
