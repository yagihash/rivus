import 'dart:io';

import 'package:rivus_dart/extract.dart';
import 'package:path/path.dart' as p;
import 'package:test/test.dart';

// The disk cache of the analyzer (cacheDir) is for speed only: the IR is the same bytes without it, with an empty one and with a warm one.
void main() {
  test('the IR is the same without a cache, with an empty cache and with a warm cache', () async {
    final dir = Directory.systemTemp.createTempSync('rivus-dart-cache');
    try {
      Future<String> run(String? cacheDir) async {
        final out = StringBuffer();
        await extract('test/sample', out, deps: false, cacheDir: cacheDir);
        return out.toString();
      }

      final cache = p.join(dir.path, 'cache');
      final none = await run(null);
      final cold = await run(cache);
      expect(Directory(cache).existsSync() && Directory(cache).listSync().isNotEmpty, isTrue, reason: 'the cache was written');
      final warm = await run(cache);
      expect(none, isNotEmpty);
      expect(cold, none);
      expect(warm, none);
    } finally {
      dir.deleteSync(recursive: true);
    }
  }, timeout: const Timeout(Duration(minutes: 3)));
}
