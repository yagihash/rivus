import 'dart:convert';
import 'dart:io';

import 'package:path/path.dart' as p;
import 'package:rivus_dart/extract.dart';
import 'package:test/test.dart';

// A call's candidates come from the static type of the receiver (G17), not from the class that declares the method:
// `ma.who()` with `MA = Mid with A` does not reach `B.who`.
void main() {
  late Directory dir;
  setUp(() => dir = Directory.systemTemp.createTempSync('rivus-dart-recv'));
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
          for (final i in (b['instrs'] as List))
            if (i['op'] == 'call' && (i['callee']['symbol'] as String?)?.endsWith('.$member') == true) i['callee'] as Map<String, dynamic>
    ];
  }

  String id(String s) => 'package:app/main.dart#$s';

  test('a mixin method called on a class that applies it: the subtypes of the receiver type only', () async {
    final calls = await callsIn('''
class Base { String who() => 'base'; }
class Mid extends Base { String who() => 'mid'; }
mixin A on Base { String who() => 'a'; }
mixin B on Base { String who() => 'b'; }
class MA = Mid with A;
class MB = Mid with B;
class AB = Base with A, B;
String run(MA ma) => ma.who();
void main() { print(run(MA()) + MB().who() + AB().who()); }
''', 'run', 'who');
    expect(calls, hasLength(1));
    final names = calls.single['kind'] == 'static' ? [calls.single['func']] : calls.single['candidates'];
    expect(names, [id('A.who')]);
  }, timeout: const Timeout(Duration(minutes: 2)));

  test('a receiver typed by the base class keeps every override', () async {
    final calls = await callsIn('''
class Base { String who() => 'base'; }
class Mid extends Base { String who() => 'mid'; }
mixin A on Base { String who() => 'a'; }
class MA = Mid with A;
String run(Base b) => b.who();
void main() { print(run(MA())); }
''', 'run', 'who');
    expect(calls.single['candidates'], [id('A.who'), id('Base.who'), id('Mid.who')]);
  }, timeout: const Timeout(Duration(minutes: 2)));

  test('a method that the SDK declares, on a receiver of a class of the project: not a direct call', () async {
    final calls = await callsIn('''
class Mine {}
class Sub extends Mine { String toString() => 'sub'; }
String run(Mine m) => m.toString();
void main() { print(run(Sub()) + run(Mine())); }
''', 'run', 'toString');
    expect(calls, hasLength(1));
    // a Mine runs Object.toString, which is not read: one candidate here is not the one callee
    expect(calls.single['kind'], 'dynamic');
    expect(calls.single.containsKey('closed_world'), isFalse);
    expect(calls.single['candidates'], [id('Sub.toString')]);
  }, timeout: const Timeout(Duration(minutes: 2)));
}
