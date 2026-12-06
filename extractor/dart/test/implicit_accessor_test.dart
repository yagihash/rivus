import 'dart:convert';
import 'dart:io';

import 'package:rivus_dart/extract.dart';
import 'package:path/path.dart' as p;
import 'package:test/test.dart';

// The getter (and the setter) that a field makes implements the member of a supertype that it has the name of: it is a
// candidate of a call through the supertype, and it is a function that reads (writes) the field of `this`.
const _source = '''
abstract class Shape {
  int get n;
  set m(int v);
}

class Circle extends Shape {
  final int n;
  int m = 0;
  Circle(this.n);
}

class Plain {
  int x = 0;
}

class Shadow extends Plain {
  int x = 1;
}

int run(Shape s, Plain p) {
  s.m = 1;
  return s.n + p.x;
}
''';

void main() {
  test('a field is an implementation of the getter and the setter of a supertype', () async {
    final dir = Directory.systemTemp.createTempSync('rivus-dart-implicit-accessor');
    try {
      File(p.join(dir.path, 'pubspec.yaml')).writeAsStringSync('name: tmp_pkg\nenvironment:\n  sdk: ^3.0.0\n');
      Directory(p.join(dir.path, 'lib')).createSync();
      File(p.join(dir.path, 'lib', 'a.dart')).writeAsStringSync(_source);
      final out = StringBuffer();
      await extract(dir.path, out, deps: false);
      final lines = const LineSplitter().convert(out.toString()).map((l) => jsonDecode(l) as Map<String, dynamic>).toList();
      final fns = lines.map((m) => m['func']).whereType<Map<String, dynamic>>().toList();
      Map<String, dynamic>? fn(String end) {
        for (final f in fns) {
          if ((f['id'] as String).endsWith(end)) return f;
        }
        return null;
      }

      List<Map<String, dynamic>> instrs(Map<String, dynamic> f) => [
            for (final b in f['blocks'] as List)
              for (final i in (b as Map<String, dynamic>)['instrs'] as List) i as Map<String, dynamic>,
          ];

      final getter = fn('#Circle.n');
      final setter = fn('#Circle.m=');
      expect(getter, isNotNull, reason: 'the getter of the field n');
      expect(setter, isNotNull, reason: 'the setter of the field m');
      expect(instrs(getter!).any((i) => i['op'] == 'field_load' && i['field'] == 'n'), isTrue);
      expect(instrs(setter!).any((i) => i['op'] == 'field_store' && i['field'] == 'm'), isTrue);
      // a field that shadows a field is read by its name: no function
      expect(fn('#Shadow.x'), isNull);
      expect(fn('#Plain.x'), isNull);

      // the call through the abstract getter has the field as its only candidate (a static call, since it is one)
      final calls = {
        for (final i in instrs(fn('#run')!).where((i) => i['op'] == 'call'))
          ((i['callee']['func'] ?? i['callee']['symbol']) as String).split('#').last: i['callee'] as Map<String, dynamic>,
      };
      expect(calls['Circle.n']?['kind'], 'static', reason: '$calls');
      expect(calls['Circle.m=']?['kind'], 'static', reason: '$calls');
    } finally {
      dir.deleteSync(recursive: true);
    }
  }, timeout: const Timeout(Duration(minutes: 2)));
}
