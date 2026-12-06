import 'dart:convert';
import 'dart:io';

import 'package:rivus_dart/extract.dart';
import 'package:path/path.dart' as p;
import 'package:test/test.dart';

// A primary constructor (`class Q(final int x)`, `class R.make(...)`, and its body `this : ... { }`) is written out as a
// constructor: the declaring parameters set the fields, the initializer list and the body run. Without it, a call is
// "a function without a body".
const _source = '''
class Q(final int x) {
  final int y;
  this : y = x + 1 { print(y); }
}

class R.make(final int x) {
  final int y;
  this : y = x;
}

class P(final int x, var int y) {
  int z = 2;
  this { print(z); }
}

class N(final int x);

void main() {
  Q(1);
  R.make(2);
  P(1, 2);
  N(3);
}
''';

void main() {
  test('a primary constructor is a function that sets the fields of its declaring parameters', () async {
    final dir = Directory.systemTemp.createTempSync('rivus-dart-primary');
    try {
      File(p.join(dir.path, 'pubspec.yaml')).writeAsStringSync('name: tmp_pkg\nenvironment:\n  sdk: ^3.13.0\n');
      Directory(p.join(dir.path, 'lib')).createSync();
      File(p.join(dir.path, 'lib', 'a.dart')).writeAsStringSync(_source);
      final out = StringBuffer();
      await extract(dir.path, out, deps: false);
      final lines = const LineSplitter().convert(out.toString()).map((l) => jsonDecode(l) as Map<String, dynamic>).toList();
      final fns = {
        for (final f in lines.map((m) => m['func']).whereType<Map<String, dynamic>>()) (f['id'] as String).split('#').last: f,
      };
      List<String> stores(String name) => [
            for (final b in fns[name]!['blocks'] as List)
              for (final i in (b as Map<String, dynamic>)['instrs'] as List)
                if (i['op'] == 'field_store') i['field'] as String,
          ];
      for (final name in ['Q.new', 'R.make', 'P.new', 'N.new']) {
        expect(fns.containsKey(name), isTrue, reason: '$name is written out: ${fns.keys}');
      }
      expect(stores('Q.new'), containsAll(['x', 'y']));
      expect(stores('R.make'), containsAll(['x', 'y']));
      expect(stores('P.new'), containsAll(['x', 'y', 'z']));
      expect(stores('N.new'), ['x']);
      expect((fns['P.new']!['params'] as List).length, 2);
    } finally {
      dir.deleteSync(recursive: true);
    }
  }, timeout: const Timeout(Duration(minutes: 2)));
}
