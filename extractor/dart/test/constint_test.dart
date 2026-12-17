import 'dart:convert';
import 'dart:io';

import 'package:path/path.dart' as p;
import 'package:rivus_dart/extract.dart';
import 'package:test/test.dart';

// What `_constInt` folds into a fixed element: `~` only where the VM and the web agree, and a local variable whatever the order it is reached in.
void main() {
  late Directory dir;
  setUp(() => dir = Directory.systemTemp.createTempSync('rivus-dart-constint'));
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

  // The `index` of each index_load of the function, in order (0 when the element is any element).
  List<int> idxs(Map<String, dynamic> f) => [
    for (final b in f['blocks'] as List)
      for (final i in (b['instrs'] ?? []) as List)
        if (i['op'] == 'index_load') (i['index'] ?? 0) as int,
  ];

  test('~ is folded only when its result is not negative', () async {
    final fs = await funcs(
      'int f(List<int> l) { return l[~(-2)] + l[~1] + l[-~1] + l[~(-1)]; }\n'
      'void main() { f([1]); }\n',
    );
    // ~(-2) = 1 (cell 2); ~1 = -2 and -~1 = 2 are not the same on the web: any element; ~(-1) = 0 (cell 1)
    expect(idxs(fs['f']), [2, 0, 0, 1]);
  });

  // each row: the expression, and the cell it gets (0 = any element: not folded; a folded value v is cell v+1)
  const bitRows = <(String, int)>[
    ('5 & 3', 2), // 1: both operands and the result are in range
    ('5 | 2', 8), // 7 (the last cell: maxFixedElem is 8)
    ('5 ^ 1', 5), // 4
    ('1 << 2', 5), // 4
    ('48 >> 4', 4), // 3 (a shift right of a large operand, in range)
    ('-1 & 3', 0), // a negative operand: another number on the web
    ('3 & -1', 0),
    ('-1 | 0', 0),
    ('-4 >> 1', 0),
    ('-1 ^ -1', 0),
    ('1 << 31', 0), // 2^31: out of range
    ('3 << 30', 0), // past 2^31
    ('1 << 32', 0), // a shift count past 31
    ('1 << -1', 0), // a negative shift count
    ('0 << 31', 1), // 0: the largest count, result in range
    ('8 >> 32', 0),
    ('8 >> -1', 0),
  ];
  for (final (expr, cell) in bitRows) {
    test('bit operation `$expr` gives cell $cell', () async {
      final fs = await funcs('int f(List<int> l) { return l[$expr]; }\nvoid main() { f([1]); }\n');
      expect(idxs(fs['f']), [cell]);
    });
  }

  test('a local variable folds from a shallow place even when a deep place asked first', () async {
    final fs = await funcs(
      'int f(List<int> l) { final x = (((2))); return l[((((((((x))))))))] + l[x]; }\n'
      'void main() { f([1, 2, 3]); }\n',
    );
    // the first read is cut by the depth limit (any element); the second is not, and it is cell 3
    expect(idxs(fs['f']), [0, 3]);
  });
}
