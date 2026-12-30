package report

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"reflect"
	"sort"
	"strconv"
	"strings"
	"testing"
)

// resultShapes is the hash of the shape of the result (the names and the types of the keys that the JSON carries, the values of the enumerations in
// resultEnums: kind, attributable_to, confidence and so on) for each version of the schema. The version goes up for every change of the shape, a
// key, a kind or a value that is added too: a reader that was written for an older version does not look for what is new, and nothing in the result
// says so (as for the IR). To change the shape: raise SchemaVersion in internal/report/report.go and add a row with the new
// hash to this table (the failure message prints the hash). Do not replace the hash of a version that was released.
//
// Not in the hash: the keys of the maps whose keys are free (the names are data, not a shape), and the wording of detail and of the other
// texts (the content, not the shape).
var resultShapes = map[string]string{
	"rivus.result/2":  "615e46909f944ce9521908ce6a6a6bdcd1befbee027e28ca59ef759d23cdfc9c",
	"rivus.result/3":  "cca52e17fe7a7fe820adabfeb4a99059f67f0553f940d16dec0e14c514c218da",
	"rivus.result/4":  "9036c751e7b5aa8d9449e893f3927134a8340b5888728f2e61ad8c82e23d6fa2",
	"rivus.result/5":  "b23fca971b5847edc3c837f563887d8b33a1a9771c9699f94c6b7295c071f069",
	"rivus.result/6":  "7832a643ed1850ed5981b5a3f9d08493a8668f0da23665235010e51a15e4bb10",
	"rivus.result/7":  "7cc41b369105ce2082fab465c33048c131c6ec428fe1c821085c926443946ecc",
	"rivus.result/8":  "715550d28ad6bb397af4b22797a828b233e90d7e69e452e2ba4a9875972f21d9",
	"rivus.result/9":  "9134c510981bfa75867fdf60c0e9409161ef198a527be08f9007abcba459d4e0",
	"rivus.result/10": "09495247cf69ebaa077eee0e968d2e604e0e82f47606090c3703148d18c8ba1f",
	"rivus.result/11": "7569e681e0f2145f03a9e28e98028672b2f4728576dfd81cf027fbdf0b7944d0",
	"rivus.result/12": "a616b3c50a15705e8428c7441286dd606438249884fbc222ef0fbcea4b75ce7e",
	"rivus.result/13": "d58b39cc27f947d96a0f986831e283d4e155d78e6afdbf8f1cbad7da38a70ba9",
	"rivus.result/14": "d58b39cc27f947d96a0f986831e283d4e155d78e6afdbf8f1cbad7da38a70ba9",
	"rivus.result/15": "40a6e63ffcf141f658e550a69b26130ecaaa066e984f4afbf4faab7708aec8af",
	"rivus.result/16": "dada363d6dc84217896ea7fbfec1638d51d6449692ed33aa7cbc8db2ef8b74f9",
	"rivus.result/17": "9e789dac77619c9d27f28a7584aab005334959d75cfa14f9c3f657e0223ff1f7",
	"rivus.result/18": "c5ca01c10c75bcd4bd52678c866f438903f601b5e17903bdd2d371b5bcd47842",
	"rivus.result/19": "9477e70fe2615f71139ada2da11b4f0ef66fa2073f93aba5f17b89f4c0f07463",
	"rivus.result/20": "d11b36c98e0def5809051e775d26b2feb650f130b6fd3ec92a7124735de75471",
	"rivus.result/21": "90a9db04deed72bd9a4883e09e8a4365608a70dfb981a9a43746de168c556f4e",
	"rivus.result/22": "fd2dc69adc4601562502f6bcb9ea07dba318f4fee822c368626dd7bb6958fb75",
	"rivus.result/23": "cc9f7ebcc6367d2a27b08f072882898382b97753c404db4c08793bd5cf175435",
	"rivus.result/24": "26879378a51fba2618b2f50c039284f340f49d47a26cb8c9309e50adf6b693a5",
	"rivus.result/25": "a8eda9300e40731fd3245dac1ddc4c1ca835f4325c78dfac689722842cb93d86",
	"rivus.result/26": "c1710e5c5dd3d34c1c733a15c742c9ed040c2db1a07e613b38e733f8b711272f",
	"rivus.result/27": "95622576a008cc26fe0d16deb84f046e63542436c675c6381fb1625810c21a72",
	"rivus.result/28": "4a86728f4fc1408748e9fd4f04a0778b97b5adaaccd5fe496707c479e6b58cfa",
	"rivus.result/29": "42c203c5beca94b803ee291d1fbdbdcb7b1ebb8657548f05b68afcdecf2f0ce2",
	"rivus.result/30": "9a556ddd544b43cf4aa3387d6ae9db33061016da3bfd4f234082fe258ef464b0",
	"rivus.result/31": "d569c70f093ef022c403ead1a8326ed5b1eed475b1fb5f954c999c38c0a5a2bd",
	"rivus.result/32": "5a02452478a6bd56ee24483f304580dd64c690887b4cc16152ac40ecc7627ee3",
	"rivus.result/33": "7722f95ae69798b5775863e79c67a84973d9aeace4908ee2100e9dd9a6e5656a",
	"rivus.result/34": "40411d97155ea94c6751bfa1fde98b0070899d75ae1f6063fd9cdff7eadd0e07",
	"rivus.result/35": "66ec7677f78644e25c5b7d37e2ed6fd5ebd944865a0a7ba2f1663864b3cd56da",
	"rivus.result/36": "91cb08c5a412d405bf9ec10b2a78f5ec3b09331a8c77fe2e1a2a78d2e80ddf97",
	"rivus.result/37": "604566544a54fbbc428d2cbb587142726ebcb24c04d88bb3285377c679624d91",
	"rivus.result/38": "1a5ab3f911b26ea83e622f0ef313ae287f5b0aacbbc2e91c9ec530d62f97118e",
	"rivus.result/39": "638d729624b988538ad570e94dca96eb38251831d2b3796d1f22f09e0d1fbdc3",
	"rivus.result/40": "2911fb65bd9462f326fd108557f8b3314c76ab5b1e6ed7d0c85cc646bf427d35",
	"rivus.result/41": "a5bb865123afb462495c50ace4af7c9605d53a54fe3781371b9a9b174fa00650",
	"rivus.result/42": "791317dbfba55526cab581ab2f2101a57da893ffe6202ebf10eb7aa8e537b0fd",
	"rivus.result/43": "4773a91c421a924219b23c4f5d94100b565f3ca55b9735b578970e900bf9ae12",
	"rivus.result/44": "70aa514faa63618332bcc9b9d424f39cef07223735f04be14696cadcb6da72d3",
	"rivus.result/45": "69619b8b4655a7a988437f4677993ae25382c53eb30f165b35e9514adc108b51",
	"rivus.result/46": "a7b28393a81ca66494f5c4235940eee474e39e2b6b9097b9de9bb0c7150f2322",
	"rivus.result/47": "cd3c141c9df6a38654c6a7348b506286efab03f5155327802e194ec4b188ea57",
	"rivus.result/48": "fca2441c380ebfcee5f3693ecfbe390600db6c331bdfd02c949fcd32376ec41e",
	"rivus.result/49": "596ad87a4ab9c5264bbb17216ec61442f2e660607f4e0a9b6d3afce2079c73e7",
	"rivus.result/50": "9a69a43e2af7cdf65bf4f531533fdf89d66ca9253ffd687735d06d0b3780dc3a",
	"rivus.result/51": "c372a638f4b93c41ba56a382329df953098fa45844ec000dd0245780a1e33f1c",
	"rivus.result/52": "a5245c2e6cc1fdda094d5eb3c12fc433ccbf41832eda1217f36e28e58144d2d8",
	"rivus.result/53": "11f65f3354252321e40fc96ddfa63291a3c5d03ae915ffc41554afadf2f0a2f0",
	"rivus.result/54": "e4f46b62901dda3ac94d243dcf3ef5b812713c0a6c9d5e5be58c2c2350de7492",
	"rivus.result/55": "6b0d830bc4167f93e567fae9ab4dbd58ee1df682d496421dede8de9bec9d504b",
	"rivus.result/56": "82e1e657fc1444418e130b5e7df5132aecc964066fcf78419f89649133cf01ab",
	"rivus.result/57": "264d1f7dd8d7d7262a0fe8ab0e145ae2d8b21cb789672efdc4a4cb0da6343538",
	"rivus.result/58": "c901bcb8eea6c08f288f2256350232439f0ef8e09097eb62398fe5a495a9a2df",
	"rivus.result/59": "3d045fc5cfb3a602f499a4f291ea6c6e69498d216750452d0a9c319e75bec60a",
	"rivus.result/60": "1fc5958adea5042cfe243f8a06e80a486ac322ce5610a9e945d1fe8356bc1955",
}

// resultShape describes, for every type that the result reaches from a Report, the keys that are written to the JSON and their types, and the
// values of the enumerations of internal/taint/result.go. It is the same whatever the order of the declarations.
func resultShape() string {
	lines, err := shapeLines()
	if err != nil {
		panic(err)
	}
	sum := sha256.Sum256([]byte(strings.Join(lines, "\n")))
	return hex.EncodeToString(sum[:])
}

var marshalerType = reflect.TypeOf((*json.Marshaler)(nil)).Elem()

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
		var fs []string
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
			fs = append(fs, fmt.Sprintf("%s %s", tag, f.Type.String()))
			walk(f.Type)
		}
		sort.Strings(fs) // the order of the keys is not a shape
		lines = append(lines, name+" {"+strings.Join(fs, "; ")+"}")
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
	want, ok := resultShapes[SchemaVersion]
	got := resultShape()
	if !ok {
		t.Fatalf("SchemaVersion %q has no row in resultShapes. Add this row to resultShapes in internal/report/schema_shape_test.go:\n\t%q: %q,", SchemaVersion, SchemaVersion, got)
	}
	if got != want {
		next := SchemaVersion
		if i := strings.LastIndex(SchemaVersion, "/"); i >= 0 {
			if n, err := strconv.Atoi(SchemaVersion[i+1:]); err == nil {
				next = fmt.Sprintf("%s/%d", SchemaVersion[:i], n+1)
			}
		}
		t.Fatalf("the shape of the result changed (now %s, the row of %q has %s), and SchemaVersion is still %q. Change two places:\n"+
			"  1. internal/report/report.go: const SchemaVersion = %q\n"+
			"  2. internal/report/schema_shape_test.go: add this row to resultShapes (keep the row of %q):\n\t%q: %q,",
			got, SchemaVersion, want, SchemaVersion, next, SchemaVersion, next, got)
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
