import 'dart:convert';
import 'dart:io';

import 'package:path/path.dart' as p;
import 'package:rivus_dart/extract.dart';
import 'package:test/test.dart';

// The calls in the body of a `for` that declares a pattern (`for (var (i, j) = ...; ...)`), of a statement and of a
// collection element, and in the branch of an `if` element with a `case` (a call there was dropped from the graph, and a flow through it was lost).
void main() {
  late Directory dir;
  setUp(() => dir = Directory.systemTemp.createTempSync('rivus-dart-forpat'));
  tearDown(() => dir.deleteSync(recursive: true));

  Future<Map<String, Set<String>>> calls(String source) async {
    File(p.join(dir.path, 'pubspec.yaml')).writeAsStringSync('name: app\nenvironment:\n  sdk: ^3.0.0\n');
    final f = File(p.join(dir.path, 'lib/main.dart'));
    f.parent.createSync(recursive: true);
    f.writeAsStringSync(source);
    final r = await Process.run(Platform.resolvedExecutable, ['pub', 'get', '--offline'], workingDirectory: dir.path);
    expect(r.exitCode, 0, reason: '${r.stdout}${r.stderr}');
    final out = StringBuffer();
    await extract(dir.path, out);
    final lines = const LineSplitter().convert(out.toString()).map((l) => jsonDecode(l) as Map<String, dynamic>);
    final res = <String, Set<String>>{};
    for (final m in lines.where((m) => m['kind'] == 'func')) {
      for (final b in (m['func']['blocks'] as List)) {
        for (final i in ((b['instrs'] ?? []) as List)) {
          if (i['op'] == 'call' && i['callee']['kind'] == 'static' && i['callee']['func'] != null) {
            (res[(m['func']['id'] as String).split('#').last] ??= {}).add((i['callee']['func'] as String).split('#').last);
          }
        }
      }
    }
    return res;
  }

  const defs = 'int m2(int x) => x;\nint m3(int x) => x;\nint g() => 0;\n';

  test('the body, the condition and the update of a for element with a pattern', () async {
    final c = await calls('$defs'
        'List<int> f() => [for (var (i, j) = (0, 3); i < j && g() == 0; i++) m2(i), m3(j2())];\n'
        'int j2() => 1;\n'
        'void main() { f(); }\n');
    expect(c['f'], containsAll(['m2', 'g', 'm3', 'j2']));
  }, timeout: const Timeout(Duration(minutes: 2)));

  test('the body of a for statement with a pattern', () async {
    final c = await calls('$defs'
        'void f() { for (var (i, j) = (0, 3); i < j; i++) { m2(i); } }\n'
        'void main() { f(); }\n');
    expect(c['f'], contains('m2'));
  }, timeout: const Timeout(Duration(minutes: 2)));

  test('a nested for element, and the branches and the guard of an if element with a case', () async {
    final c = await calls('$defs'
        'List<int> f(List<int> xs) => [for (var (a, b) = (0, 1); a < b; a++) for (var (c, d) in [(a, b)]) m2(c)];\n'
        'List<int> h(Object o) => [if (o case [int a] when g() == a) m2(a) else m3(1)];\n'
        'void main() { f([]); h(1); }\n');
    expect(c['f'], contains('m2'));
    expect(c['h'], containsAll(['m2', 'm3', 'g']));
  }, timeout: const Timeout(Duration(minutes: 2)));

  test('a for with a pattern after a return (not reached): nothing is emitted, the extraction goes on', () async {
    final c = await calls('$defs'
        'void f() { return; for (var (i, j) = (m3(0), 3); i < j; i++) { m2(i); } }\n'
        'void h(List<(int, int)> xs) { return; for (var (a, b) in xs) { m2(a); } }\n'
        'enum E { a(), b(1); const E([int x = 0]); }\n'
        'void main() { f(); h([]); print(E.a); }\n');
    expect(c['f'] ?? {}, isNot(contains('m2')));
    expect(c['f'] ?? {}, isNot(contains('m3')));
    expect(c['h'] ?? {}, isNot(contains('m2')));
  }, timeout: const Timeout(Duration(minutes: 2)));
}
