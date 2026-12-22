import 'dart:convert';
import 'dart:io';

import 'package:path/path.dart' as p;
import 'package:rivus_dart/extract.dart';
import 'package:test/test.dart';

// The texts of the calls in a cascade section. The ranges of the nodes come from the analyzer, and a version of it can move
// where a section begins (with or without its `..`), which changes what the core is given to match and to show.
void main() {
  late Directory dir;
  setUp(() => dir = Directory.systemTemp.createTempSync('rivus-dart-cascade'));
  tearDown(() => dir.deleteSync(recursive: true));

  test('the expr and the call texts of the calls in a cascade section', () async {
    File(p.join(dir.path, 'pubspec.yaml')).writeAsStringSync('name: app\nenvironment:\n  sdk: ^3.0.0\n');
    final f = File(p.join(dir.path, 'lib/main.dart'));
    f.parent.createSync(recursive: true);
    f.writeAsStringSync('class B { int c = 0; void m(int x) {} }\n'
        'class A { B? b; void Function(int) f(int x) => (y) {}; }\n'
        'void g(A a) {\n'
        '  a..f(0)(1);\n'
        '  a..b!.m(2);\n'
        '  a..b!.c;\n'
        '  a?..f(3)(4);\n'
        '}\n'
        'void main() { g(A()); }\n');
    final r = await Process.run(Platform.resolvedExecutable, ['pub', 'get', '--offline'], workingDirectory: dir.path);
    expect(r.exitCode, 0, reason: '${r.stdout}${r.stderr}');
    final out = StringBuffer();
    await extract(dir.path, out);
    final lines = const LineSplitter().convert(out.toString()).map((l) => jsonDecode(l) as Map<String, dynamic>).toList();
    final exprs = <String>{
      for (final m in lines.where((m) => m['kind'] == 'text' && m['text']['kind'] == 'expr')) m['text']['text'] as String,
    };
    final calls = <String>[
      for (final m in lines.where((m) => m['kind'] == 'call_text'))
        '${m['call_text']['call']} ${(m['call_text']['args'] as List?)?.join(',') ?? ''}',
    ];
    // Each section begins at its cascade operator, not at the target of the cascade and not after the operator. A field
    // read (`a..b!.c`) has the text of its statement.
    expect(calls, containsAll(['..f(0) 0', '..f(0)(1) 1', '..b!.m(2) 2', '?..f(3) 3', '?..f(3)(4) 4']));
    expect(exprs, containsAll(['.. f ( 0 )', '.. f ( 0 ) ( 1 )', '.. b ! . m ( 2 )', '?.. f ( 3 )', '?.. f ( 3 ) ( 4 )']));
    expect(exprs, contains('a .. b ! . c ;'));
  }, timeout: const Timeout(Duration(minutes: 2)));
}
