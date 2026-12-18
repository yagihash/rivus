import 'dart:convert';
import 'dart:io';

import 'package:rivus_dart/extract.dart';
import 'package:path/path.dart' as p;
import 'package:test/test.dart';

// A final field and a setter of the same name make one FieldElement whose setter is the explicit one: it has a body of
// its own and is lowered as a method, so the field must not make a function of the same id for it.
const _source = '''
abstract class B {
  set name(String v);
}

class A implements B {
  final String name = 'a';

  @override
  set name(String v) {
    sink(v);
  }
}

mixin M {
  final int n = 0;
  set n(int v) {
    sink(v);
  }
  static final int s = 0;
  static set s(int v) {
    sink(v);
  }
}

void sink(Object o) {}

void run(B b) {
  b.name = 'x';
}
''';

void main() {
  test('a final field with a setter of the same name defines each function once', () async {
    final dir = Directory.systemTemp.createTempSync('rivus-dart-final-setter');
    try {
      File(p.join(dir.path, 'pubspec.yaml')).writeAsStringSync('name: tmp_pkg\nenvironment:\n  sdk: ^3.0.0\n');
      Directory(p.join(dir.path, 'lib')).createSync();
      File(p.join(dir.path, 'lib', 'a.dart')).writeAsStringSync(_source);
      final out = StringBuffer();
      await extract(dir.path, out, deps: false);
      final lines = const LineSplitter().convert(out.toString()).map((l) => jsonDecode(l) as Map<String, dynamic>).toList();
      final fns = lines.map((m) => m['func']).whereType<Map<String, dynamic>>().toList();
      final ids = [for (final f in fns) (f['id'] as String).split('#').last];
      expect(ids.toSet().length, ids.length, reason: 'a function is defined twice: $ids');
      Map<String, dynamic> fn(String end) => fns.firstWhere((f) => (f['id'] as String).endsWith('#$end'));
      List<Map<String, dynamic>> instrs(Map<String, dynamic> f) => [
            for (final b in f['blocks'] as List)
              for (final i in (b as Map<String, dynamic>)['instrs'] as List) i as Map<String, dynamic>,
          ];
      // the explicit setters keep their bodies (a call of sink), not a field_store
      for (final name in ['A.name=', 'M.n=', 'M.s=']) {
        final is_ = instrs(fn(name));
        expect(is_.any((i) => i['op'] == 'field_store'), isFalse, reason: name);
        expect(is_.any((i) => i['op'] == 'call'), isTrue, reason: name);
      }
      // a call through the supertype reaches the explicit setter
      final calls = [
        for (final i in instrs(fn('run')).where((i) => i['op'] == 'call'))
          ((i['callee']['func'] ?? i['callee']['symbol']) as String).split('#').last,
      ];
      expect(calls, contains('A.name='));
    } finally {
      dir.deleteSync(recursive: true);
    }
  }, timeout: const Timeout(Duration(minutes: 2)));
}
