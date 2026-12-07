import 'dart:convert';
import 'dart:io';

import 'package:path/path.dart' as p;
import 'package:rivus_dart/extract.dart';
import 'package:test/test.dart';

// A `!=` pattern in code that is not reached (the value it matches is a `throw` expression) makes no block and no instruction, as the pattern `==`, which is the same but for the guard.
void main() {
  late Directory dir;
  setUp(() => dir = Directory.systemTemp.createTempSync('rivus-dart-nepat'));
  tearDown(() => dir.deleteSync(recursive: true));

  Future<Map<String, dynamic>> funcs(String source) async {
    File(p.join(dir.path, 'pubspec.yaml'))
        .writeAsStringSync('name: app\nenvironment:\n  sdk: ^3.0.0\n');
    final f = File(p.join(dir.path, 'lib/main.dart'));
    f.parent.createSync(recursive: true);
    f.writeAsStringSync(source);
    final r = await Process.run(Platform.resolvedExecutable, [
      'pub',
      'get',
      '--offline',
    ], workingDirectory: dir.path);
    expect(r.exitCode, 0, reason: '${r.stdout}${r.stderr}');
    final out = StringBuffer();
    await extract(dir.path, out);
    final res = <String, dynamic>{};
    for (final l in const LineSplitter().convert(out.toString())) {
      final m = jsonDecode(l) as Map<String, dynamic>;
      if (m['kind'] == 'func')
        res[(m['func']['id'] as String).split('#').last] = m['func'];
    }
    return res;
  }

  test('a != pattern in a position that is not reached makes no block and no instruction, as a == pattern', () async {
    final fs = await funcs(
      'class A {\n'
      '  const A();\n'
      '  @override\n'
      '  bool operator ==(Object o) => true;\n'
      '  @override\n'
      '  int get hashCode => 0;\n'
      '}\n'
      'int e1(A a) { if ((throw 1) case == const A()) { return 1; } return 2; }\n'
      'int n1(A a) { if ((throw 1) case != const A()) { return 1; } return 2; }\n'
      'int e2(A a) { var r = switch (throw 1) { == const A() => 1, _ => 2 }; return r; }\n'
      'int n2(A a) { var r = switch (throw 1) { != const A() => 1, _ => 2 }; return r; }\n'
      'int e3(A a) { var [== const A()] = [throw 1]; return 2; }\n'
      'int n3(A a) { var [!= const A()] = [throw 1]; return 2; }\n'
      'void main() { for (final f in [e1, n1, e2, n2, e3, n3]) { f(const A()); } }\n',
    );
    int blocks(String n) => (fs[n]['blocks'] as List).length;
    int instrs(String n) => (fs[n]['blocks'] as List).fold<int>(
      0,
      (s, b) => s + ((b['instrs'] ?? []) as List).length,
    );
    for (final i in ['1', '2', '3']) {
      expect(fs['n$i'], isNotNull);
      expect(blocks('n$i'), blocks('e$i'), reason: 'blocks of $i');
      expect(instrs('n$i'), instrs('e$i'), reason: 'instrs of $i');
    }
  }, timeout: const Timeout(Duration(minutes: 2)));
}
