import 'dart:convert';
import 'dart:io';

import 'package:path/path.dart' as p;
import 'package:rivus_dart/extract.dart';
import 'package:rivus_dart/stats.dart';
import 'package:test/test.dart';

// The line of stats says the time of each stage and, for each package, the files, the functions and the bytes of IR.
void main() {
  late Directory dir;
  setUp(() => dir = Directory.systemTemp.createTempSync('rivus-dart-stats'));
  tearDown(() => dir.deleteSync(recursive: true));

  test('the stages and the packages of an extraction', () async {
    File(p.join(dir.path, 'pubspec.yaml')).writeAsStringSync('name: app\nenvironment:\n  sdk: ^3.0.0\n');
    final f = File(p.join(dir.path, 'lib/main.dart'));
    f.parent.createSync(recursive: true);
    f.writeAsStringSync('void a() {}\nvoid main() { a(); }\n');
    final r = await Process.run(Platform.resolvedExecutable, ['pub', 'get', '--offline'], workingDirectory: dir.path);
    expect(r.exitCode, 0, reason: '${r.stdout}${r.stderr}');
    final stats = ExtractStats();
    await extract(dir.path, StringBuffer(), stats: stats);
    final line = stats.line();
    expect(line, startsWith(statsPrefix));
    final m = jsonDecode(line.substring(statsPrefix.length)) as Map<String, dynamic>;
    expect((m['stage_ms'] as Map).keys, containsAll(['list', 'resolve', 'deps', 'index', 'lower', 'finish']));
    final app = (m['packages'] as List).cast<Map<String, dynamic>>().singleWhere((x) => x['package'] == 'app');
    expect(app['files'], 1);
    expect(app['functions'], 2);
    expect(app.containsKey('dep'), isFalse);
  });
}
