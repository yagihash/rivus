import 'dart:convert';
import 'dart:io';

import 'package:rivus_dart/extract.dart';
import 'package:path/path.dart' as p;
import 'package:test/test.dart';

// `await` is transparent in the IR: what it gives is the value that was waited for. A Future therefore has the class of what
// it holds, so that a value that refers to storage keeps its fields wherever it is put. Where the type argument says nothing
// (dynamic) it stands for itself.
const _source = '''
class P {}

class H {
  P? call;
  P? variable;
  dynamic unknown;
}

Future<P> make() async => P();

Future<void> run(H h, Future<dynamic> d) async {
  h.call = await make();
  final f = make();
  h.variable = await f;
  h.unknown = await d;
}
''';

void main() {
  test('a Future has the class of what it holds', () async {
    final dir = Directory.systemTemp.createTempSync('rivus-dart-await-type');
    try {
      File(p.join(dir.path, 'pubspec.yaml')).writeAsStringSync('name: tmp_pkg\nenvironment:\n  sdk: ^3.0.0\n');
      Directory(p.join(dir.path, 'lib')).createSync();
      File(p.join(dir.path, 'lib', 'a.dart')).writeAsStringSync(_source);
      final out = StringBuffer();
      await extract(dir.path, out, deps: false);
      final run = const LineSplitter()
          .convert(out.toString())
          .map((l) => (jsonDecode(l) as Map<String, dynamic>)['func'])
          .whereType<Map<String, dynamic>>()
          .firstWhere((f) => (f['id'] as String).endsWith('#run'));
      final locals = run['locals'] as List;
      // the local that each field is given
      final stored = {
        for (final b in run['blocks'] as List)
          for (final i in (b as Map<String, dynamic>)['instrs'] as List)
            if ((i as Map<String, dynamic>)['op'] == 'field_store')
              i['field'] as String: locals[(i['args'] as List)[1] as int] as Map<String, dynamic>,
      };
      for (final field in ['call', 'variable']) {
        expect(stored[field]?['class'], 'pointer', reason: '$field: $stored');
      }
      expect(stored['unknown']?['class'], 'other', reason: '$stored');
    } finally {
      dir.deleteSync(recursive: true);
    }
  }, timeout: const Timeout(Duration(minutes: 2)));
}
