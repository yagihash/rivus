import 'dart:convert';
import 'dart:io';

import 'package:path/path.dart' as p;
import 'package:rivus_dart/extract.dart';
import 'package:test/test.dart';

// `super.m()` in the body of a mixin reaches what comes next in the order in which each class applies the mixin
// (a mixin can be applied after another), not only the member of the `on` type.
void main() {
  late Directory dir;
  setUp(() => dir = Directory.systemTemp.createTempSync('rivus-dart-mixsuper'));
  tearDown(() => dir.deleteSync(recursive: true));

  Future<List<Map<String, dynamic>>> superCalls(String source, {String member = 'who'}) async {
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
      for (final m in lines.where((m) => m['kind'] == 'func'))
        for (final b in (m['func']['blocks'] as List))
          for (final i in (b['instrs'] as List))
            if (i['op'] == 'call' && (i['callee']['symbol'] as String?)?.endsWith('.$member') == true && RegExp(r'#[MN]\d?\.').hasMatch(m['func']['id'] as String))
              i['callee'] as Map<String, dynamic>
    ];
  }

  String id(String s) => 'package:app/main.dart#$s';

  test('with M1, M2: the super of each mixin is the one applied before it, or the superclass', () async {
    final calls = await superCalls('''
class Base { String who() => 'base'; }
mixin M1 on Base { String who() => 'm1 \${super.who()}'; }
mixin M2 on Base { String who() => 'm2 \${super.who()}'; }
class C extends Base with M1, M2 {}
void main() { print(C().who()); }
''');
    // M1's super: Base.who; M2's super: M1.who (M1 is applied before M2)
    // one next member in each: a direct call (the applications of a mixin of the project are all read)
    expect(calls.map((c) => c['kind']), everyElement('static'));
    expect(calls.map((c) => c['closed_world']), everyElement(true));
    expect(calls.map((c) => c['func']).toList()..sort(), [id('Base.who'), id('M1.who')]);
  }, timeout: const Timeout(Duration(minutes: 2)));

  test('a mixin applied in two places, and by a class type alias: every application is a candidate', () async {
    final calls = await superCalls('''
class Base { String who() => 'base'; }
class Other extends Base { String who() => 'other'; }
mixin N on Base { String who() => super.who(); }
class X extends Base with N {}
class Y = Other with N;
void main() { print(X().who() + Y().who()); }
''');
    expect(calls, hasLength(1));
    expect(calls.single['kind'], 'dynamic');
    expect(calls.single['candidates'], [id('Base.who'), id('Other.who')]);
  }, timeout: const Timeout(Duration(minutes: 2)));

  test('a mixin that nothing applies keeps the member of the on type', () async {
    final calls = await superCalls('''
class Base { String who() => 'base'; }
mixin N on Base { String who() => super.who(); }
void main() { print(Base().who()); }
''');
    expect(calls, hasLength(1));
    expect(calls.single['kind'], 'static');
    expect(calls.single['func'], id('Base.who'));
  }, timeout: const Timeout(Duration(minutes: 2)));

  test('an application whose next member is not read (the SDK superclass): not a direct call', () async {
    final calls = await superCalls('''
class Base { String toString() => 'base'; }
mixin N { String toString() => 'n \${super.toString()}'; }
class X extends Base with N {}
class Y with N {}
void main() { print(X().toString() + Y().toString()); }
''', member: 'toString');
    expect(calls, hasLength(1));
    // Y's next member is Object.toString, which is not read: the one candidate that is left is not certain
    expect(calls.single['kind'], 'dynamic');
    expect(calls.single.containsKey('closed_world'), isFalse);
    expect(calls.single['candidates'], [id('Base.toString')]);
  }, timeout: const Timeout(Duration(minutes: 2)));
}
