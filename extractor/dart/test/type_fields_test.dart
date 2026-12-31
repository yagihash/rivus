import 'dart:convert';
import 'dart:io';

import 'package:path/path.dart' as p;
import 'package:rivus_dart/extract.dart';
import 'package:test/test.dart';

// A `type` record lists the instance fields that the class declares itself, in the order of the source: not the static
// ones, not the accessors that no field stands behind, not the fields of a supertype. `final` is on the `final` fields that are
// not `late`.
void main() {
  late Directory dir;
  setUp(() => dir = Directory.systemTemp.createTempSync('rivus-dart-typefields'));
  tearDown(() => dir.deleteSync(recursive: true));

  test('the fields of a class, in the order of the source, with their types', () async {
    File(p.join(dir.path, 'pubspec.yaml')).writeAsStringSync('name: app\nenvironment:\n  sdk: ^3.0.0\n');
    final f = File(p.join(dir.path, 'lib/main.dart'));
    f.parent.createSync(recursive: true);
    f.writeAsStringSync('''
class Base { final int id; Base(this.id); }
class User extends Base {
  static int count = 0;
  final String name;
  List<int> tags = [];
  late final int age = 1;
  int get derived => 1;
  User(super.id, this.name);
}
class Empty {}
void main() { print(User(1, 'a').name); }
''');
    final r = await Process.run(Platform.resolvedExecutable, ['pub', 'get', '--offline'], workingDirectory: dir.path);
    expect(r.exitCode, 0, reason: '${r.stdout}${r.stderr}');
    final out = StringBuffer();
    await extract(dir.path, out);
    final types = {
      for (final m in const LineSplitter().convert(out.toString()).map((l) => jsonDecode(l) as Map<String, dynamic>))
        if (m['kind'] == 'type') (m['type']['id'] as String): m['type'] as Map<String, dynamic>
    };
    expect(types['package:app/main.dart#User']!['fields'], [
      {'name': 'name', 'type': 'dart:core#String', 'final': true},
      {'name': 'tags', 'type': 'dart:core#List'},
      {'name': 'age', 'type': 'dart:core#int'},
    ]);
    expect(types['package:app/main.dart#Base']!['fields'], [
      {'name': 'id', 'type': 'dart:core#int', 'final': true},
    ]);
    expect(types['package:app/main.dart#Empty']!.containsKey('fields'), false);
  }, timeout: const Timeout(Duration(minutes: 2)));
}
