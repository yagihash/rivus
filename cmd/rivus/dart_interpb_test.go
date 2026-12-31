package main

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// What the `toString` of an interpolated value returns goes into the string, and the value does beside it unless that is
// surely all that is printed (testdata/dart/cases/interpb): a function that ends in Y has the finding, one that ends in N
// has none. Both without and with -numeric-taint.
func TestDartInterpolationToStringResult(t *testing.T) {
	t.Parallel()
	fx := dartFixture(t, "interpb", "--dep-dir", "packages")
	names := regexp.MustCompile(`(?m)^void ([a-z]\w*[YN])\(`).FindAllStringSubmatch(fx.read(t, "interpb.dart"), -1)
	if len(names) != 25 {
		t.Fatalf("%d cases read from the fixture, want 25", len(names))
	}
	for _, flags := range [][]string{nil, {"-numeric-taint"}} {
		seen := sinkFuncs(fx.analyze(t, flags))
		for _, m := range names {
			if want := strings.HasSuffix(m[1], "Y"); seen[m[1]] != want {
				t.Errorf("%v: %s: finding = %v, want %v", flags, m[1], seen[m[1]], want)
			}
		}
	}
}

// With a part file that is not there, not every subclass is read (closed_world_doubt): the value stays in the string.
func TestDartInterpolationKeepsValueWhenClassesAreUnread(t *testing.T) {
	t.Parallel()
	dart := os.Getenv("RIVUS_DART")
	if dart == "" {
		skipOrFail(t, "RIVUS_DART")
	}
	dir := t.TempDir()
	for name, text := range map[string]string{
		"pubspec.yaml": "name: interpdoubt\npublish_to: none\nenvironment:\n  sdk: ^3.10.0\n",
		"rules.yaml": `model: migrated/testdata/dart/cases/interpdoubt/rules
language: dart
entries:
  - function: package:interpdoubt/a.dart#source
    value_from:
      - {at: result, label: http.request}
  - function: package:interpdoubt/a.dart#sink
    used_as:
      - {at: args, label: migrated/sink.test}
labels:
  used_as:
    - means: a sink of test
      name: migrated/sink.test
`,
		"rules.rules.yaml": `rules:
  - rule: test
    pairs:
      - pair: input
        value_from:
          - {label: '*'}
        used_as:
          - {label: migrated/sink.test}
`,
		"lib/a.dart": `part 'gone.g.dart';

class Plain {
  Plain(this.f);
  final String f;
}

String source() => '';
void sink(Object? s) {}

void plain() {
  sink('${Plain(source())}');
}
`,
	} {
		path := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if !sinkFuncs(dartPackage(t, dart, dir).analyze(t, nil))["plain"] {
		t.Error("no finding: a class that is not read may print the field")
	}
}

// A project file with an error that is read the way a dependency is (a package outside -C that --allow-deps-under makes
// project code, a file in a hidden directory of the project) keeps the value too: `new Box.nope2(a)` gives back `a`, typed Box.
func TestDartInterpolationKeepsValueWhenImportedCodeHasErrors(t *testing.T) {
	t.Parallel()
	dart := os.Getenv("RIVUS_DART")
	if dart == "" {
		skipOrFail(t, "RIVUS_DART")
	}
	const box = "class Box { Box(this.f); final String f; }\n"
	const show = "String show(String a) => '${new Box.nope2(a)}';\n"
	for _, c := range []struct{ name, file, text, uri, deps string }{
		{"allow-deps-under", "shared/lib/s.dart", box + show, "package:shared/s.dart", "dependencies:\n  shared:\n    path: ../shared\n"},
		// the class is one of lib/, so that only the error of the file that makes it can keep the value
		{"hidden directory", "app/lib/.gen/s.dart", "import '../box.dart';\n" + show, ".gen/s.dart", ""},
	} {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			root := t.TempDir()
			for name, text := range map[string]string{
				c.file:             c.text,
				"app/lib/box.dart": box,
				"app/pubspec.yaml": "name: interpshared\npublish_to: none\nenvironment:\n  sdk: ^3.10.0\n" + c.deps,
				"app/rules.yaml": `model: migrated/testdata/dart/cases/interpshared/rules
language: dart
entries:
  - function: package:interpshared/a.dart#source
    value_from:
      - {at: result, label: http.request}
  - function: package:interpshared/a.dart#sink
    used_as:
      - {at: args, label: migrated/sink.test}
labels:
  used_as:
    - means: a sink of test
      name: migrated/sink.test
`,
				"app/rules.rules.yaml": `rules:
  - rule: test
    pairs:
      - pair: input
        value_from:
          - {label: '*'}
        used_as:
          - {label: migrated/sink.test}
`,
				"app/lib/a.dart":      "import '" + c.uri + "';\n\nString source() => '';\nvoid sink(Object? s) {}\n\nvoid sharedY() {\n  sink(show(source()));\n}\n",
				"shared/pubspec.yaml": "name: shared\npublish_to: none\nenvironment:\n  sdk: ^3.10.0\n",
			} {
				path := filepath.Join(root, name)
				if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
					t.Fatal(err)
				}
			}
			fx := dartPackage(t, dart, filepath.Join(root, "app"), "--allow-deps-under", filepath.Join(root, "shared"))
			if !sinkFuncs(fx.analyze(t, nil))["sharedY"] {
				t.Error("no finding: the value is the source, whatever its type says")
			}
		})
	}
}
