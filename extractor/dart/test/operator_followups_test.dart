import 'dart:convert';
import 'dart:io';

import 'package:path/path.dart' as p;
import 'package:rivus_dart/extract.dart';
import 'package:test/test.dart';

// Follow-ups of the review of the operators (#974): which operator is a call of a body of the program, and which stays an
// instruction of its own (`binop`, `unop`).
void main() {
  late Directory dir;
  setUp(() => dir = Directory.systemTemp.createTempSync('rivus-dart-opfollow'));
  tearDown(() => dir.deleteSync(recursive: true));

  /// The instructions of the function [fn] (its ids as `package:app/main.dart#fn`) as `call <symbol>`, `binop <op>` and `unop <op>`.
  Future<List<String>> opsIn(String source, String fn) async {
    File(p.join(dir.path, 'pubspec.yaml')).writeAsStringSync('name: app\nenvironment:\n  sdk: ^3.0.0\n');
    final f = File(p.join(dir.path, 'lib/main.dart'));
    f.parent.createSync(recursive: true);
    f.writeAsStringSync(source);
    final r = await Process.run(Platform.resolvedExecutable, ['pub', 'get', '--offline'], workingDirectory: dir.path);
    expect(r.exitCode, 0, reason: '${r.stdout}${r.stderr}');
    final out = StringBuffer();
    await extract(dir.path, out);
    final lines = const LineSplitter().convert(out.toString()).map((l) => jsonDecode(l) as Map<String, dynamic>);
    final ops = <String>[];
    for (final m in lines.where((m) => m['kind'] == 'func' && m['func']['id'] == 'package:app/main.dart#$fn')) {
      for (final b in (m['func']['blocks'] as List)) {
        for (final i in ((b['instrs'] ?? []) as List)) {
          if (i['op'] == 'call') ops.add('call ${i['callee']['symbol'] ?? i['callee']['func']}');
          if (i['op'] == 'binop') ops.add('binop ${i['operator']}');
          if (i['op'] == 'unop') ops.add('unop ${i['operator']}');
        }
      }
    }
    return ops;
  }

  const slow = Timeout(Duration(minutes: 2));

  const p1 = '''
class P {
  final int v;
  P(this.v);
  P operator +(int n) => P(v + n);
  P operator -(int n) => P(v - n);
  bool operator ==(Object o) => o is P && o.v == v;
  int get hashCode => v;
}
''';

  test('an SDK operator other than == that a class of the program overrides stays a binop (the SDK has no row for a call)', () async {
    final ops = await opsIn('''
import 'dart:collection';
class L extends ListBase<int> {
  final _l = <int>[];
  int get length => _l.length;
  set length(int n) { _l.length = n; }
  int operator [](int i) => _l[i];
  void operator []=(int i, int v) { _l[i] = v; }
  List<int> operator +(List<int> o) => o;
}
List<int> run(List<int> a, List<int> b) => a + b;
void main() { print(run(L(), [1])); }
''', 'run');
    expect(ops, contains('binop +'));
    expect(ops.where((o) => o.startsWith('call')), isEmpty);
  }, timeout: slow);

  test('a != of a class that defines == is the negation of the call of ==', () async {
    final ops = await opsIn('${p1}bool run(P a, P b) => a != b;\nvoid main() { print(run(P(1), P(2))); }\n', 'run');
    expect(ops, hasLength(2));
    expect(ops.first, startsWith('call '));
    expect(ops.first, contains('=='));
    expect(ops.last, 'unop !');
    expect(ops, isNot(contains('binop !=')));
  }, timeout: slow);

  test('a == without negation stays the call alone', () async {
    final ops = await opsIn('${p1}bool run(P a, P b) => a == b;\nvoid main() { print(run(P(1), P(2))); }\n', 'run');
    expect(ops.where((o) => o.startsWith('unop')), isEmpty);
    expect(ops.where((o) => o.startsWith('call')), hasLength(1));
  }, timeout: slow);

  test('a comparison to null of a class that defines == is no call of it', () async {
    final ops = await opsIn('${p1}bool run(P a) => a == null || null != a;\nvoid main() { print(run(P(1))); }\n', 'run');
    expect(ops.where((o) => o.startsWith('call')), isEmpty);
    expect(ops, containsAll(['binop ==', 'binop !=']));
  }, timeout: slow);

  for (final (name, expr) in [('p++', 'p++'), ('++p', '++p'), ('p--', 'p--'), ('--p', '--p')]) {
    test('$name on a class that defines the operator is a call of its body', () async {
      final ops = await opsIn('${p1}P run(P p) { $expr; return p; }\nvoid main() { print(run(P(1))); }\n', 'run');
      expect(ops.where((o) => o.startsWith('call')), hasLength(1));
      expect(ops.join(' '), contains(expr.contains('+') ? 'P.+' : 'P.-'));
      expect(ops, isNot(contains('binop +')));
      expect(ops, isNot(contains('binop -')));
    }, timeout: slow);
  }

  test('++ on an int stays a binop', () async {
    final ops = await opsIn('int run(int i) { i++; return i; }\nvoid main() { print(run(1)); }\n', 'run');
    expect(ops, contains('binop +'));
    expect(ops.where((o) => o.startsWith('call')), isEmpty);
  }, timeout: slow);
}
