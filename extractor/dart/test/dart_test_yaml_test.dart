import 'dart:io';

import 'package:path/path.dart' as p;
import 'package:test/test.dart';
import 'package:yaml/yaml.dart';

// dart_test.yaml lists the tests that `dart test` runs (a directory would take in the test of test/sample, #204):
// a test file that is not listed does not run, here or in CI.
void main() {
  test('dart_test.yaml lists every test/*_test.dart', () {
    final listed = {for (final e in (loadYaml(File('dart_test.yaml').readAsStringSync())['paths'] as YamlList)) p.normalize(e as String)};
    final files = {
      for (final f in Directory('test').listSync())
        if (f is File && f.path.endsWith('_test.dart')) p.normalize(f.path)
    };
    expect(files.difference(listed), isEmpty, reason: 'add these to paths: in dart_test.yaml');
    expect(listed.difference(files), isEmpty, reason: 'these are listed in dart_test.yaml but are not files');
  });
}
