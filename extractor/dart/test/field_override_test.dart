import 'dart:convert';
import 'dart:io';

import 'package:rivus_dart/extract.dart';
import 'package:path/path.dart' as p;
import 'package:test/test.dart';

// A field that a subclass overrides with a getter (a setter) is read (written) by a call that may reach either; a field
// that nothing overrides stays a field_load (field_store).
const _source = '''
String source() => 'x';
void sink(String s) {}

class A {
  String f = '';
  String g = '';
  String h = '';
}

class B extends A {
  String get f => source();
  set h(String v) {}
}

void run(A a) {
  sink(a.f);
  sink(a.g);
  a.h = 'v';
  a.g = 'w';
}
''';

void main() {
  test('a field that a subclass overrides is a call', () async {
    final dir = Directory.systemTemp.createTempSync('rivus-dart-field-override');
    try {
      File(p.join(dir.path, 'pubspec.yaml')).writeAsStringSync('name: tmp_pkg\nenvironment:\n  sdk: ^3.0.0\n');
      Directory(p.join(dir.path, 'lib')).createSync();
      File(p.join(dir.path, 'lib', 'a.dart')).writeAsStringSync(_source);
      final out = StringBuffer();
      await extract(dir.path, out, deps: false);
      final lines = const LineSplitter().convert(out.toString()).map((l) => jsonDecode(l) as Map<String, dynamic>).toList();
      final fns = lines.map((m) => m['func']).whereType<Map<String, dynamic>>().toList();
      Map<String, dynamic> fn(String end) => fns.firstWhere((f) => (f['id'] as String).endsWith(end), orElse: () => <String, dynamic>{});
      List<Map<String, dynamic>> instrs(Map<String, dynamic> f) => [
            for (final b in (f['blocks'] ?? []) as List)
              for (final i in (b as Map<String, dynamic>)['instrs'] as List) i as Map<String, dynamic>,
          ];
      final run = instrs(fn('#run'));
      final loads = run.where((i) => i['op'] == 'field_load').map((i) => i['field']).toList();
      final stores = run.where((i) => i['op'] == 'field_store').map((i) => i['field']).toList();
      expect(loads, ['g'], reason: 'only the field nothing overrides');
      expect(stores, ['g']);
      final calls = {
        for (final i in run.where((i) => i['op'] == 'call'))
          ((i['callee']['symbol'] ?? i['callee']['func']) as String).split('#').last: i['callee'] as Map<String, dynamic>,
      };
      final f = calls.entries.firstWhere((e) => e.key.endsWith('A.f')).value;
      expect(f['kind'], 'dynamic');
      expect((f['candidates'] as List).map((c) => (c as String).split('#').last).toList(), ['A.f', 'B.f']);
      final h = calls.entries.firstWhere((e) => e.key.endsWith('A.h')).value;
      expect((h['candidates'] as List).map((c) => (c as String).split('#').last).toList(), ['A.h=', 'B.h=']);
      expect(instrs(fn('#A.f')).any((i) => i['op'] == 'field_load' && i['field'] == 'f'), isTrue);
    } finally {
      dir.deleteSync(recursive: true);
    }
  }, timeout: const Timeout(Duration(minutes: 2)));
}
