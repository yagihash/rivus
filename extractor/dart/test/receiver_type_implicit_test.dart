import 'dart:convert';
import 'dart:io';

import 'package:path/path.dart' as p;
import 'package:rivus_dart/extract.dart';
import 'package:test/test.dart';

// The calls whose receiver the source does not write as an expression take their candidates from the static type of the
// receiver too (G17): the operator of a compound assignment (the type that the left side reads), the operator of a relational
// pattern (the matched value type) and the getter of a field of an object pattern (the type of the pattern).
void main() {
  late Directory dir;
  setUp(() => dir = Directory.systemTemp.createTempSync('rivus-dart-recv-implicit'));
  tearDown(() => dir.deleteSync(recursive: true));

  Future<List<Map<String, dynamic>>> callsIn(String source, String fn, String member) async {
    File(p.join(dir.path, 'pubspec.yaml')).writeAsStringSync('name: app\nenvironment:\n  sdk: ^3.0.0\n');
    final f = File(p.join(dir.path, 'lib/main.dart'));
    f.parent.createSync(recursive: true);
    f.writeAsStringSync(source);
    final r = await Process.run(Platform.resolvedExecutable, ['pub', 'get', '--offline'], workingDirectory: dir.path);
    expect(r.exitCode, 0, reason: '${r.stdout}${r.stderr}');
    final out = StringBuffer();
    await extract(dir.path, out);
    final lines = const LineSplitter().convert(out.toString()).map((l) => jsonDecode(l) as Map<String, dynamic>);
    return [
      for (final m in lines.where((m) => m['kind'] == 'func' && m['func']['id'] == 'package:app/main.dart#$fn'))
        for (final b in (m['func']['blocks'] as List))
          for (final i in ((b['instrs'] ?? []) as List))
            if (i['op'] == 'call' && (i['callee']['symbol'] as String?)?.endsWith('.$member') == true) i['callee'] as Map<String, dynamic>
    ];
  }

  String id(String s) => 'package:app/main.dart#$s';
  List<Object?> names(Map<String, dynamic> c) => c['kind'] == 'static' ? [c['func']] : c['candidates'] as List;

  // `MA = Mid with A`: a call on an MA reaches A's member, not B's that AB (which applies A too) has
  const classes = '''
class Base {
  dynamic operator +(int x) => this;
  bool operator <(int x) => true;
  bool operator ==(Object o) => true;
  int get hashCode => 0;
  String get name => 'base';
}
class Mid extends Base {}
mixin A on Base {
  dynamic operator +(int x) => this;
  bool operator <(int x) => false;
  bool operator ==(Object o) => false;
  int get hashCode => 1;
  String get name => 'a';
}
mixin B on Base {
  dynamic operator +(int x) => this;
  bool operator <(int x) => false;
  bool operator ==(Object o) => false;
  int get hashCode => 2;
  String get name => 'b';
}
class MA = Mid with A;
class AB = Base with A, B;
class Holder { MA ma = MA(); }
''';
  const main = 'void main() { print(run(MA(), Holder(), AB())); }\n';

  for (final (name, member, body) in [
    ('a compound assignment of a local', '+', 'MA m = ma; m += 1; return m;'),
    ('a compound assignment of a field', '+', 'h.ma += 1; return h;'),
    ('a relational pattern', '<', 'return switch (ma) { < 3 => 1, _ => 2 };'),
    ('a relational pattern ==', '==', 'return switch (ma) { == 3 => 1, _ => 2 };'),
    ('a relational pattern !=', '==', 'if (ma case != 3) return 1; return 2;'),
    ('a field of an object pattern', 'name', 'if (x case MA(name: var n)) return n; return null;'),
  ]) {
    test('$name: the members of the receiver type only', () async {
      final calls = await callsIn('${classes}Object? run(MA ma, Holder h, Base x) { $body }\n$main', 'run', member);
      expect(calls, isNotEmpty);
      for (final c in calls) {
        expect(names(c), [id('A.$member')]);
      }
    }, timeout: const Timeout(Duration(minutes: 2)));
  }

  test('a relational pattern on an Object: every override of ==', () async {
    final calls = await callsIn(
        '${classes}class P { const P(); bool operator ==(Object o) => true; int get hashCode => 0; }\n'
        'Object? run(Object o, Holder h, Base x) { return switch (o) { == const P() => 1, != null => 2, _ => 3 }; }\n$main',
        'run',
        '==');
    expect(calls, hasLength(1));
    expect(calls.single['candidates'], [id('A.=='), id('B.=='), id('Base.=='), id('P.==')]);
  }, timeout: const Timeout(Duration(minutes: 2)));
}
