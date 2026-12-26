package modelfile

import (
	"slices"
	"testing"

	"github.com/yagihash/rivus/internal/model"
)

const otelHead = "model: a/b\nlanguage: go\nlibrary: {module: example.com/v}\n" +
	"checked: [{package: example.com/v, versions: \">=1.0.0\", checked_with: \"1.0.0\", how: compared_with_bodies, on: 2026-01-01}]\n"

func packagesModel(packages string) codeCase {
	return codeCase{"bundled.yaml", otelHead + "bodies: {default: replaced_by_rows, reason: r, packages: " + packages + "}\nentries: []\n"}
}

func TestBodiesPackagesSayTheSameAsBodyReplacedPackages(t *testing.T) {
	for _, packages := range [][]string{{"example.com/v", "example.com/v/attribute"}, {"example.com/v/attribute/..."}} {
		list, rows := packages[0], "{package: \""+packages[0]+"\", reason: r}"
		for _, p := range packages[1:] {
			list, rows = list+", "+p, rows+", {package: \""+p+"\", reason: r}"
		}
		same(t, packagesModel("["+list+"]"), "ruleset: a/b\npack: {name: b, lang: go, dependencies: [example.com/v]}\n"+
			"verified_versions: [{package: example.com/v, versions: \">=1.0.0\", checked_with: \"1.0.0\", checked: 2026-01-01}]\n"+
			"body_replaced_packages: ["+rows+"]\n")
	}
}

func TestBodiesOfPackagesThatAreNotListed(t *testing.T) {
	bundled := packagesModel("[example.com/v, example.com/v/attribute/...]")
	user := func(bodies string) codeCase {
		return append(codeCase(bundled), "m.yaml", "model: c/d\nlanguage: go\nlibrary: {module: example.com/v}\nbodies: "+bodies+"\nentries: []\n")
	}
	ask := func(l *Layered, pkg string) string {
		return l.BodiesOf(BodyQuery{Language: "go", Module: "example.com/v", Package: pkg, Function: pkg + ".F"}).Value
	}
	for _, c := range []struct {
		name     string
		files    codeCase
		replaced map[string]bool
	}{
		{"bundled", bundled, map[string]bool{"example.com/v": true, "example.com/v/attribute/x": true, "example.com/v/trace": false}},
		{"the user reads them", user("{default: read}"), map[string]bool{"example.com/v": false, "example.com/v/attribute": false}},
		{"the user lists others", user("{default: replaced_by_rows, packages: [example.com/v/trace]}"), map[string]bool{"example.com/v": false, "example.com/v/trace": true}},
		{"the user replaces all", user("{default: replaced_by_rows}"), map[string]bool{"example.com/v": true, "example.com/v/trace": true}},
	} {
		t.Run(c.name, func(t *testing.T) {
			l := layered(t, c.files, Options{})
			for pkg, replaced := range c.replaced {
				if got := ask(l, pkg); (got == BodiesReplaced) != replaced {
					t.Errorf("BodiesOf %s = %s", pkg, got)
				}
				if got := l.underReplaced("go", pkg+".F"); got != replaced {
					t.Errorf("underReplaced %s = %v", pkg, got)
				}
			}
		})
	}
}

// A module of a Dart library is written by its name, and its package is `package:name`.
func TestBodiesOfADartLibrary(t *testing.T) {
	const head = "model: a/b\nlanguage: dart\nlibrary: {module: tele}\n" +
		"checked: [{package: tele, versions: \">=1.0.0\", checked_with: \"1.0.0\", how: compared_with_bodies, on: 2026-01-01}]\n"
	for _, c := range []struct{ name, packages, declared string }{
		{"all of it", "", "package:tele"},
		{"the package", "packages: [\"package:tele\"], ", "package:tele"},
		{"the package and what is under it", "packages: [\"package:tele/...\"], ", "package:tele/..."},
	} {
		t.Run(c.name, func(t *testing.T) {
			files := codeCase{"bundled.yaml", head + "bodies: {default: replaced_by_rows, " + c.packages + "reason: r}\nentries: []\n"}
			same(t, files, "ruleset: a/b\npack: {name: b, lang: dart, dependencies: [tele]}\n"+
				"verified_versions: [{package: tele, versions: \">=1.0.0\", checked_with: \"1.0.0\", checked: 2026-01-01}]\n"+
				"body_replaced_packages: [{package: \""+c.declared+"\", reason: r}]\n")
			l := layered(t, files, Options{})
			if got := l.BodiesOf(BodyQuery{Language: "dart", Module: "tele", Package: "package:tele"}).Value; got != BodiesReplaced {
				t.Errorf("BodiesOf = %s", got)
			}
			for pkg, replaced := range map[string]bool{"package:tele": true, "package:tele_x": false} {
				if got := l.underReplaced("dart", pkg+"/a.dart#f"); got != replaced {
					t.Errorf("underReplaced %s = %v", pkg, got)
				}
			}
		})
	}
	// a name that no package of the library has would declare nothing
	for _, pkg := range []string{"tele", "package:other", "package:tel", "package:tele_x", "package:tele_x/...", "package:tele/src"} {
		t.Run(pkg, func(t *testing.T) {
			got := loadText(t, codeCase{"bundled.yaml", head + "bodies: {default: replaced_by_rows, packages: [\"" + pkg + "\"]}\nentries: []\n"})
			want := "bundled.yaml:5: E-value: \"" + pkg + "\" is not in the library of this file; name a package of `library`, or add its module there"
			if got != want {
				t.Errorf("got  %q\nwant %q", got, want)
			}
		})
	}
}

func TestDartLibraryIsWrittenByItsName(t *testing.T) {
	for _, library := range []string{"{module: \"package:tele\"}", "{modules: [other, \"package:tele\"]}"} {
		got := loadText(t, codeCase{"m.yaml", "model: a/b\nlanguage: dart\nlibrary: " + library + "\nentries: []\n"})
		want := "m.yaml:3: E-value: \"package:tele\" is not the name of a library; write \"tele\""
		if got != want {
			t.Errorf("got  %q\nwant %q", got, want)
		}
	}
}

// A Go file names its packages by their import paths.
func TestBodiesPackagesOfGoTakeNoDartName(t *testing.T) {
	got := loadText(t, codeCase{"bundled.yaml", otelHead + "bodies: {default: replaced_by_rows, packages: [\"package:example.com/v\"]}\nentries: []\n"})
	want := "bundled.yaml:5: E-value: \"package:example.com/v\" is not in the library of this file; name a package of `library`, or add its module there"
	if got != want {
		t.Errorf("got  %q\nwant %q", got, want)
	}
}

// A listed tree also holds the modules of the library that are under it, and a package belongs to the longest module.
func TestBodiesPackagesOfNestedModules(t *testing.T) {
	const v, sdk, metric = "example.com/v", "example.com/v/sdk", "example.com/v/sdk/metric"
	for _, c := range []struct {
		packages string
		replaced map[string]bool // a module of the library, asked of the package of the same path
		declared []string
	}{
		{v + "/...", map[string]bool{v: true, sdk: true, metric: true}, []string{v + "/...", sdk + "/...", metric + "/..."}},
		{sdk + "/...", map[string]bool{v: false, sdk: true, metric: true}, []string{sdk + "/...", metric + "/..."}},
		{sdk, map[string]bool{v: false, sdk: true, metric: false}, []string{sdk}},
		{sdk + "/..., " + metric, map[string]bool{v: false, sdk: true, metric: true}, []string{sdk + "/...", metric + "/..."}},
	} {
		t.Run(c.packages, func(t *testing.T) {
			files := codeCase{"m.yaml", "model: a/b\nlanguage: go\nlibrary: {modules: [" + v + ", " + sdk + ", " + metric + "]}\n" +
				"bodies: {default: replaced_by_rows, packages: [" + c.packages + "]}\nentries: []\n"}
			l := layered(t, files, Options{})
			for module, replaced := range c.replaced {
				got := l.BodiesOf(BodyQuery{Language: "go", Module: module, Package: module, Function: module + ".F"}).Value
				if (got == BodiesReplaced) != replaced {
					t.Errorf("BodiesOf %s = %s", module, got)
				}
				if got := l.underReplaced("go", module+".F"); got != replaced {
					t.Errorf("underReplaced %s = %v", module, got)
				}
			}
			rs, err := lower(t, files, "m.yaml", Options{})
			if err != nil {
				t.Fatal(err)
			}
			var declared []string
			for _, b := range rs.BodyReplaced {
				declared = append(declared, b.Package)
			}
			slices.Sort(declared)
			if slices.Sort(c.declared); !slices.Equal(declared, c.declared) {
				t.Errorf("declared %v, want %v", declared, c.declared)
			}
		})
	}
}

// Each file declares what it lists, so two files of one library replace both lists.
func TestBodiesPackagesOfTwoFiles(t *testing.T) {
	file := func(name, pkg string) []string {
		return []string{name, "model: a/" + name[:1] + "\nlanguage: go\nlibrary: {module: example.com/v}\nbodies: {default: replaced_by_rows, packages: [" + pkg + "]}\nentries: []\n"}
	}
	files := codeCase(append(file("m.yaml", "example.com/v/x"), file("n.yaml", "example.com/v/y")...))
	l := layered(t, files, Options{})
	for name, pkg := range map[string]string{"m.yaml": "example.com/v/x", "n.yaml": "example.com/v/y"} {
		if s := l.BodiesOf(BodyQuery{Language: "go", Module: "example.com/v", Package: pkg}); s.Value != BodiesReplaced || s.Ref.File != files.id(name) {
			t.Errorf("BodiesOf %s = %+v", pkg, s)
		}
		rs, err := lower(t, files, name, Options{})
		if err != nil {
			t.Fatal(err)
		}
		if len(rs.BodyReplaced) != 1 || rs.BodyReplaced[0] != (model.BodyReplaced{Package: pkg, OwnCode: true, Reason: rs.BodyReplaced[0].Reason}) {
			t.Errorf("%s declares %+v", name, rs.BodyReplaced)
		}
	}
}

func TestBodiesPackagesThatCannotBeWritten(t *testing.T) {
	const noDefault = "bundled.yaml:6: E-value: `packages` says what `default: replaced_by_rows` replaces, and the file does not say that; add `default: replaced_by_rows`, or leave `packages` out"
	const outside = " is not in the library of this file; name a package of `library`, or add its module there"
	for _, c := range []struct{ name, bodies, want string }{
		{"no default", "bodies:\n  packages: [example.com/v]\n", noDefault},
		{"default read", "bodies: {default: read,\n  packages: [example.com/v]}\n", noDefault},
		{"an empty list", "bodies:\n  default: replaced_by_rows\n  packages: []\n", "bundled.yaml:7: E-empty-list: \"packages\" is an empty list; write at least one item, or leave the key out"},
		{"another library", "bodies:\n  default: replaced_by_rows\n  packages:\n  - example.com/other\n", "bundled.yaml:8: E-value: \"example.com/other\"" + outside},
		{"a longer name", "bodies:\n  default: replaced_by_rows\n  packages:\n  - example.com/vv/...\n", "bundled.yaml:8: E-value: \"example.com/vv/...\"" + outside},
		{"above the library", "bodies:\n  default: replaced_by_rows\n  packages:\n  - example.com/...\n", "bundled.yaml:8: E-value: \"example.com/...\"" + outside},
		{"twice", "bodies:\n  default: replaced_by_rows\n  packages:\n  - example.com/v\n  - example.com/v\n", "bundled.yaml:9: E-value: \"example.com/v\" is in `packages` twice; write each name once"},
		{"a pattern", "bodies:\n  default: replaced_by_rows\n  packages:\n  - example.com/v/*\n", "bundled.yaml:8: E-value: \"example.com/v/*\" is not the name of a package (no spaces, and no pattern other than a /... ending); write a package, or a package followed by /..."},
	} {
		t.Run(c.name, func(t *testing.T) {
			if got := loadText(t, codeCase{"bundled.yaml", otelHead + c.bodies + "entries: []\n"}); got != c.want {
				t.Errorf("got  %q\nwant %q", got, c.want)
			}
		})
	}
}
