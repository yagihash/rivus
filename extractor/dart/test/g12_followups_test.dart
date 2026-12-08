import 'dart:convert';
import 'dart:io';

import 'package:path/path.dart' as p;
import 'package:rivus_dart/extract.dart';
import 'package:test/test.dart';

// The follow-ups of #884 and #896: a factory of a dependency that redirects, the `!=` pattern, and a mixin's `super` that no application resolves.
void main() {
  late Directory dir;
  setUp(() => dir = Directory.systemTemp.createTempSync('rivus-dart-g12'));
  tearDown(() => dir.deleteSync(recursive: true));

  void write(String path, String text) {
    final f = File(p.join(dir.path, path));
    f.parent.createSync(recursive: true);
    f.writeAsStringSync(text);
  }

  /// The `callee` maps of the calls in each function (short name -> callees).
  /// [app] is the directory of the project under the temporary one ('' for the temporary one itself).
  Future<Map<String, List<Map<String, dynamic>>>> run({List<String> depDirs = const [], String app = ''}) async {
    final root = p.join(dir.path, app);
    final r = await Process.run(Platform.resolvedExecutable, ['pub', 'get', '--offline'], workingDirectory: root);
    expect(r.exitCode, 0, reason: '${r.stdout}${r.stderr}');
    final out = StringBuffer();
    await extract(root, out, depDirs: depDirs);
    final res = <String, List<Map<String, dynamic>>>{};
    for (final m in const LineSplitter().convert(out.toString()).map((l) => jsonDecode(l) as Map<String, dynamic>).where((m) => m['kind'] == 'func')) {
      final id = (m['func']['id'] as String).split('#').last;
      for (final b in ((m['func']['blocks'] ?? []) as List)) {
        for (final i in ((b['instrs'] ?? []) as List)) {
          if (i['op'] == 'call') (res[id] ??= []).add(i['callee'] as Map<String, dynamic>);
        }
      }
    }
    return res;
  }

  test('a factory of a dependency that redirects stays the call of the factory (the models name it)', () async {
    write('pubspec.yaml', 'name: app\nenvironment:\n  sdk: ^3.0.0\ndependencies:\n  dep:\n    path: dep\n');
    write('dep/pubspec.yaml', 'name: dep\nenvironment:\n  sdk: ^3.0.0\n');
    write('dep/lib/dep.dart', 'abstract class Foo { factory Foo(int n) = _FooImpl; }\nclass _FooImpl implements Foo { _FooImpl(this.n); final int n; }\n');
    write('lib/main.dart', "import 'package:dep/dep.dart';\nFoo f() => Foo(1);\nvoid main() { f(); }\n");
    final c = await run(depDirs: ['dep']);
    final syms = [for (final k in c['f']!) k['func'] as String];
    expect(syms, contains('package:dep/dep.dart#Foo.new'));
    expect(syms.where((s) => s.contains('_FooImpl')), isEmpty);
  }, timeout: const Timeout(Duration(minutes: 2)));

  test('a != pattern calls the == that the element names (and the branch is negated)', () async {
    write('pubspec.yaml', 'name: app\nenvironment:\n  sdk: ^3.0.0\n');
    write('lib/main.dart', 'class N { const N(); @override bool operator ==(Object o) => true; @override int get hashCode => 0; }\n'
        'int f(Object o) => switch (o) { != 1 => 1, _ => 0 };\n'
        'bool g(N n) => switch (n) { != const N() => true, _ => false };\n'
        'void main() { f(1); g(const N()); }\n');
    final c = await run();
    expect([for (final k in c['g'] ?? <Map<String, dynamic>>[]) (k['func'] ?? k['symbol']) as String?], contains(endsWith('N.==')));
    // `!= 1` on an Object calls the == of the matched value (G17): N's, when o is an N (the int's is not read)
    expect([for (final k in c['f'] ?? <Map<String, dynamic>>[]) k['candidates']], [
      ['package:app/main.dart#N.==']
    ]);
  }, timeout: const Timeout(Duration(minutes: 2)));

  test('a mixin super that no application resolves is not a static edge to the `on` type', () async {
    // `Base` is a class of a dependency that is not read, so no application of `M` that the program has resolves the `super`.
    // The dependency lies outside the project's directory: one under it (`path: dep`) is the project's own code, and is read.
    write('app/pubspec.yaml', 'name: app\nenvironment:\n  sdk: ^3.0.0\ndependencies:\n  dep:\n    path: ../dep\n');
    write('dep/pubspec.yaml', 'name: dep\nenvironment:\n  sdk: ^3.0.0\n');
    write('dep/lib/dep.dart', 'class Base { String who() => "b"; }\n');
    write('app/lib/main.dart', "import 'package:dep/dep.dart';\n"
        'mixin M on Base { String who() => super.who(); }\n'
        'class A extends Base with M {}\n'
        'void main() {}\n');
    final c = await run(app: 'app');
    final k = c['M.who']!.single;
    expect(k['kind'], 'dynamic');
  }, timeout: const Timeout(Duration(minutes: 2)));
}
