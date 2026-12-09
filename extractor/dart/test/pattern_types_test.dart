import 'dart:convert';
import 'dart:io';

import 'package:path/path.dart' as p;
import 'package:rivus_dart/extract.dart';
import 'package:test/test.dart';

// The value that a pattern reads out of a record, a list or a map has the type of what the pattern matches, not `dynamic`: a value of
// `dynamic` is of class "other", which holds no object, so what the fields of an object held in a record
// (`final (fs, n) = world()`) hold was lost where the destructured variable is read.
void main() {
  late Directory dir;
  setUp(() => dir = Directory.systemTemp.createTempSync('rivus-dart-pattypes'));
  tearDown(() => dir.deleteSync(recursive: true));

  /// The class of the local that each field_load / index_load of the function `f` writes, by the field or the index.
  Future<List<String>> loadClasses(String source) async {
    File(p.join(dir.path, 'pubspec.yaml')).writeAsStringSync('name: app\nenvironment:\n  sdk: ^3.0.0\n');
    final f = File(p.join(dir.path, 'lib/main.dart'));
    f.parent.createSync(recursive: true);
    f.writeAsStringSync(source);
    final r = await Process.run(Platform.resolvedExecutable, ['pub', 'get', '--offline'], workingDirectory: dir.path);
    expect(r.exitCode, 0, reason: '${r.stdout}${r.stderr}');
    final out = StringBuffer();
    await extract(dir.path, out);
    final lines = const LineSplitter().convert(out.toString()).map((l) => jsonDecode(l) as Map<String, dynamic>);
    final res = <String>[];
    for (final m in lines.where((m) => m['kind'] == 'func' && (m['func']['id'] as String).endsWith('#f'))) {
      final locals = m['func']['locals'] as List;
      for (final b in (m['func']['blocks'] as List)) {
        for (final i in ((b['instrs'] ?? []) as List)) {
          if (i['op'] == 'field_load' || i['op'] == 'index_load') {
            res.add('${i['op']} ${locals[(i['dsts'] as List).first]['class']}');
          }
        }
      }
    }
    return res;
  }

  test('a record, a list and a map pattern type what they read by what the pattern matches', () async {
    final c = await loadClasses('class B { String v = \'\'; }\n'
        '(B, int) g() => (B(), 1);\n'
        'void f(List<B> xs, Map<String, B> m) {\n'
        '  final (b, n) = g();\n'
        '  final [x, y] = xs;\n'
        '  final {\'k\': z} = m;\n'
        '}\n'
        'void main() { f([], {}); }\n');
    expect(c, containsAll(['field_load pointer', 'field_load number', 'index_load pointer']));
    expect(c.where((s) => s.endsWith('other')), isEmpty);
  }, timeout: const Timeout(Duration(minutes: 2)));
}
