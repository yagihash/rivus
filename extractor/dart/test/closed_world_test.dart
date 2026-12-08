import 'dart:convert';
import 'dart:io';

import 'package:path/path.dart' as p;
import 'package:rivus_dart/extract.dart';
import 'package:test/test.dart';

// Program.candidates and singleRootCandidate (the closed world: a class that no file of the program reads cannot
// be a candidate, but one that is read must be): the
// subclasses that are read must be candidates, and what is not read must be said.
void main() {
  late Directory dir;
  setUp(() => dir = Directory.systemTemp.createTempSync('rivus-dart-cw'));
  tearDown(() => dir.deleteSync(recursive: true));

  void write(String rel, String text) {
    final f = File(p.join(dir.path, rel));
    f.parent.createSync(recursive: true);
    f.writeAsStringSync(text);
  }

  Future<void> pubGet(String rel) async {
    final r = await Process.run(Platform.resolvedExecutable, ['pub', 'get', '--offline'], workingDirectory: p.join(dir.path, rel));
    expect(r.exitCode, 0, reason: '${r.stdout}${r.stderr}');
  }

  Future<List<Map<String, dynamic>>> run(String rel, {List<String> bodyReplaced = const []}) async {
    final out = StringBuffer();
    await extract(p.join(dir.path, rel), out, bodyReplaced: bodyReplaced);
    return const LineSplitter().convert(out.toString()).map((l) => jsonDecode(l) as Map<String, dynamic>).toList();
  }

  // the callees of the calls to a method named [name], in every function
  List<Map<String, dynamic>> calleesOf(List<Map<String, dynamic>> lines, String name) => [
        for (final m in lines.where((m) => m['kind'] == 'func'))
          for (final b in (m['func']['blocks'] as List))
            for (final i in (b['instrs'] as List))
              if (i['op'] == 'call' && (i['callee']['symbol'] as String?)?.endsWith(name) == true) i['callee'] as Map<String, dynamic>
      ];

  const pubspec = 'environment:\n  sdk: ^3.0.0\n';

  // B1: -C at the parent of two packages makes one analysis context for each; the Base of `iface` seen from `impl` is
  // another object than the one in `iface`, and Sub was not a candidate of Base.go
  test('a subclass in another package of the tree is a candidate', () async {
    write('packages/iface/pubspec.yaml', 'name: iface\n$pubspec');
    write('packages/impl/pubspec.yaml', 'name: impl\n${pubspec}dependencies:\n  iface:\n    path: ../iface\n');
    write('packages/iface/lib/main.dart', '''
String source() => 'x';
void sink(String s) {}
class Base { void go(String s) {} }
Base pick(int i) => Base();
void main() { pick(1).go(source()); }
''');
    write('packages/impl/lib/sub.dart', '''
import 'package:iface/main.dart';
class Sub extends Base { void go(String s) { sink(s); } }
''');
    await pubGet('packages/iface');
    await pubGet('packages/impl');
    final calls = calleesOf(await run('packages'), 'Base.go');
    expect(calls, hasLength(1));
    expect(calls.single['kind'], 'dynamic');
    expect(calls.single['candidates'], containsAll(['package:iface/main.dart#Base.go', 'package:impl/sub.dart#Sub.go']));
  }, timeout: const Timeout(Duration(minutes: 2)));

  // B2: the classes of a package whose bodies are replaced are a dependency's, not the project's: a package that is not read
  // can subclass them
  test('a class of a --body-replaced package is not a root class', () async {
    write('app/pubspec.yaml', 'name: app\n${pubspec}dependencies:\n  dep:\n    path: ../dep\n');
    write('dep/pubspec.yaml', 'name: dep\n$pubspec');
    write('dep/lib/dep.dart', 'class Widget { void go(String s) {} }\n');
    write('app/lib/main.dart', '''
import 'package:dep/dep.dart';
Widget pick(int i) => Widget();
void main() { pick(1).go('x'); }
''');
    await pubGet('app');
    final calls = calleesOf(await run('app', bodyReplaced: ['package:dep']), 'Widget.go');
    expect(calls, hasLength(1));
    expect(calls.single['kind'], 'dynamic');
  }, timeout: const Timeout(Duration(minutes: 2)));

  // S2a: a part that is not there (build_runner was not run) is in summary.unread, with the reason
  test('a part that does not exist is said as unread', () async {
    write('pkg/pubspec.yaml', 'name: pkg\n$pubspec');
    write('pkg/lib/main.dart', "part 'main.g.dart';\nclass Base { void go(String s) {} }\n");
    await pubGet('pkg');
    final errs = [for (final m in await run('pkg')) if (m['kind'] == 'load_error') m['load_error'] as Map<String, dynamic>];
    final part = errs.where((e) => (e['message'] as String).startsWith('part_not_read')).toList();
    expect(part, hasLength(1), reason: '$errs');
    expect(part.single['unread'], isTrue);
    expect(part.single['package'], 'lib/main.dart');
    expect(part.single['message'], contains('main.g.dart'));
  }, timeout: const Timeout(Duration(minutes: 2)));
}
