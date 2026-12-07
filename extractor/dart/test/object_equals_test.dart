import 'dart:convert';
import 'dart:io';

import 'package:path/path.dart' as p;
import 'package:rivus_dart/extract.dart';
import 'package:test/test.dart';

// `o == p` on a receiver whose static type is `Object`, `dynamic` or a type parameter runs the `==` that the class of `o`
// overrides (G17): a call with the overrides of the program as its candidates, not a `binop`.
void main() {
  late Directory dir;
  setUp(() => dir = Directory.systemTemp.createTempSync('rivus-dart-objeq'));
  tearDown(() => dir.deleteSync(recursive: true));

  /// The `==` calls of [fn], and its `binop`s by operator.
  Future<(List<Map<String, dynamic>>, List<String>)> opsIn(String source, String fn) async {
    File(p.join(dir.path, 'pubspec.yaml')).writeAsStringSync('name: app\nenvironment:\n  sdk: ^3.0.0\n');
    final f = File(p.join(dir.path, 'lib/main.dart'));
    f.parent.createSync(recursive: true);
    f.writeAsStringSync(source);
    final r = await Process.run(Platform.resolvedExecutable, ['pub', 'get', '--offline'], workingDirectory: dir.path);
    expect(r.exitCode, 0, reason: '${r.stdout}${r.stderr}');
    final out = StringBuffer();
    await extract(dir.path, out);
    final lines = const LineSplitter().convert(out.toString()).map((l) => jsonDecode(l) as Map<String, dynamic>);
    final calls = <Map<String, dynamic>>[];
    final binops = <String>[];
    for (final m in lines.where((m) => m['kind'] == 'func' && m['func']['id'] == 'package:app/main.dart#$fn')) {
      for (final b in (m['func']['blocks'] as List)) {
        for (final i in ((b['instrs'] ?? []) as List)) {
          if (i['op'] == 'call' && (i['callee']['symbol'] as String?)?.endsWith('.==') == true) calls.add(i['callee'] as Map<String, dynamic>);
          if (i['op'] == 'binop') binops.add(i['operator'] as String);
        }
      }
    }
    return (calls, binops);
  }

  String id(String s) => 'package:app/main.dart#$s';

  const classes = '''
class P { final int v; P(this.v); bool operator ==(Object o) => o is P && o.v == v; int get hashCode => v; }
class Q extends P { Q(super.v); bool operator ==(Object o) => o is Q; int get hashCode => 0; }
class R {}
''';

  for (final (name, fn, expr) in [
    ('Object', 'bool run(Object o, P p) => o == p;', 'o == p'),
    ('Object, !=', 'bool run(Object o, P p) => o != p;', 'o != p'),
    ('Object?', 'bool run(Object? o, P p) => o == p;', 'o == p'),
    ('dynamic', 'bool run(dynamic o, P p) => o == p;', 'o == p'),
    ('dynamic, !=', 'bool run(dynamic o, P p) => o != p;', 'o != p'),
    ('a type parameter', 'bool run<T>(T o, P p) => o == p;', 'o == p'),
  ]) {
    test('$name: `$expr` is a call of every override of ==', () async {
      final (calls, binops) = await opsIn('$classes$fn\nvoid main() { print(run(Q(1), P(1))); print(run(R(), P(1))); }\n', 'run');
      expect(calls, hasLength(1));
      expect(calls.single['kind'], 'dynamic');
      expect(calls.single['symbol'], 'dart:core#Object.==');
      expect(calls.single['candidates'], [id('P.=='), id('Q.==')]);
      expect(binops, isNot(contains(expr.contains('!=') ? '!=' : '==')));
    }, timeout: const Timeout(Duration(minutes: 2)));
  }

  test('a receiver typed by a class of the program reaches its overrides only', () async {
    final (calls, _) = await opsIn('${classes}bool run(Q q, Object p) => q == p;\nvoid main() { print(run(Q(1), P(1))); }\n', 'run');
    expect(calls.single['candidates'] ?? [calls.single['func']], [id('Q.==')]);
  }, timeout: const Timeout(Duration(minutes: 2)));

  test('a comparison to null calls no ==', () async {
    final (calls, binops) = await opsIn('${classes}bool run(Object? o, dynamic d) => o == null || null != d;\nvoid main() { print(run(P(1), Q(1))); }\n', 'run');
    expect(calls, isEmpty);
    expect(binops, containsAll(['==', '!=']));
  }, timeout: const Timeout(Duration(minutes: 2)));

  test('no override of == in the program: a binop', () async {
    final (calls, binops) = await opsIn('class R {}\nbool run(Object o, R r) => o == r;\nvoid main() { print(run(R(), R())); }\n', 'run');
    expect(calls, isEmpty);
    expect(binops, contains('=='));
  }, timeout: const Timeout(Duration(minutes: 2)));

  test('a String receiver: no class of the program is a String, a binop', () async {
    final (calls, binops) = await opsIn('${classes}bool run(String s, P p) => s == p;\nvoid main() { print(run("", P(1))); }\n', 'run');
    expect(calls, isEmpty);
    expect(binops, contains('=='));
  }, timeout: const Timeout(Duration(minutes: 2)));
}
