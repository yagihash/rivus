// rivus_dart [--no-deps] [--own-packages-only [--read-dep PACKAGE]...] [--include-tests] [--allow-deps-under DIR]... [--dep-dir DIR]... [--body-replaced PACKAGE]... [--body-rowed PACKAGE]... [--row-signature SYMBOL SIGNATURE]... [directory]: writes the neutral IR of the Dart code under the
// directory (the current one by default) to the standard output, as JSON
// Lines (--no-deps leaves out the dependencies).
// What the program says of each --row-signature is written on the standard error, one line each.
import 'dart:convert';
import 'dart:io';

import 'package:rivus_dart/extract.dart';
import 'package:rivus_dart/stats.dart';

Future<void> main(List<String> args) async {
  if (args.contains('--version')) {
    stdout.writeln('rivus_dart rivus.ir/16 source=${const String.fromEnvironment('RIVUS_SRC_HASH', defaultValue: 'unknown')}');
    return;
  }
  final deps = !args.contains('--no-deps');
  final includeTests = args.contains('--include-tests');
  // --allow-deps-under DIR (repeatable): the dependencies under DIR may be read, though the project does not hold them
  final allow = <String>[];
  // --body-replaced PACKAGE (repeatable): package:name whose models stand for its code: it is not resolved or lowered
  final replaced = <String>[];
  // --body-rowed PACKAGE (repeatable): package:name whose functions the caller's rows may stand for: it is read, and a
  // function without a body that can be read stays without one
  final rowed = <String>[];
  // --row-signature SYMBOL SIGNATURE (repeatable): the function type that a row of the caller writes for a symbol
  final rowSignatures = <(String, String)>[];
  // --own-packages-only: the dependencies are not read; --read-dep PACKAGE (repeatable): package:name, read all the same
  final ownOnly = args.contains('--own-packages-only');
  final readDeps = <String>[];
  // --dep-dir DIR (repeatable): a directory of the project (relative to the root, or absolute) whose files are read as dependencies
  final depDirs = <String>[];
  final rest = <String>[];
  // An option that takes a value and is the last argument has none, and an option that is not known is not a directory:
  // both stop with the status 2 (the usage), not read as the directory to analyse.
  Never usage(String why) {
    stderr.writeln('rivus_dart: $why');
    stderr.writeln('usage: rivus_dart [--no-deps] [--own-packages-only [--read-dep PACKAGE]...] [--include-tests] [--allow-deps-under DIR]... [--dep-dir DIR]... [--body-replaced PACKAGE]... [--body-rowed PACKAGE]... [--row-signature SYMBOL SIGNATURE]... [directory]');
    exit(2);
  }

  for (var i = 0; i < args.length; i++) {
    if (args[i] == '--no-deps' || args[i] == '--include-tests' || args[i] == '--own-packages-only') continue;
    if (args[i] == '--row-signature') {
      if (i + 2 >= args.length) usage('${args[i]} needs two values');
      rowSignatures.add((args[i + 1], args[i + 2]));
      i += 2;
      continue;
    }
    if (args[i] == '--allow-deps-under' || args[i] == '--dep-dir' || args[i] == '--body-replaced' || args[i] == '--body-rowed' || args[i] == '--read-dep') {
      if (i + 1 >= args.length) usage('${args[i]} needs a value');
      final v = args[++i];
      if (args[i - 1] == '--allow-deps-under') {
        allow.add(v);
      } else if (args[i - 1] == '--dep-dir') {
        depDirs.add(v);
      } else if (args[i - 1] == '--read-dep') {
        readDeps.add(v);
      } else if (args[i - 1] == '--body-rowed') {
        rowed.add(v);
      } else {
        replaced.add(v);
      }
      continue;
    }
    if (args[i].startsWith('--')) usage('unknown option ${args[i]}');
    rest.add(args[i]);
  }
  if (readDeps.isNotEmpty && !ownOnly) usage('--read-dep needs --own-packages-only');
  final root = rest.isEmpty ? '.' : rest.first;
  final sink = _Stdout();
  final stats = ExtractStats();
  try {
    await extract(root, sink, deps: deps, includeTests: includeTests, allowDepsUnder: allow, bodyReplaced: replaced, bodyRowed: rowed, rowSignatures: rowSignatures, onSignature: (symbol, signature, result, actual) => stderr.writeln('rivus-row-signature: ${jsonEncode({'symbol': symbol, 'signature': signature, 'result': result.name, 'actual': actual})}'), ownPackagesOnly: ownOnly, readDeps: readDeps, depDirs: depDirs, drain: sink.drain, stats: stats, written: () => sink.written, failIn: Platform.environment['RIVUS_DART_FAIL_IN'], cacheDir: Platform.environment['RIVUS_DART_CACHE_DIR']); // RIVUS_DART_FAIL_IN: for the tests only (a function that fails)
  } on ReadDepError catch (e) {
    stderr.writeln('rivus_dart: --read-dep ${e.message}');
    exit(2);
  }
  await sink.drain();
  stderr.writeln(stats.line());
}

/// The stream goes to the standard output as it is made, a unit at a time (not all at the end).
class _Stdout implements StringSink {
  final _buffer = StringBuffer();
  /// The bytes that have gone to the standard output.
  int written = 0;

  @override
  void write(Object? object) => _buffer.write(object);
  @override
  void writeAll(Iterable<dynamic> objects, [String separator = '']) => _buffer.writeAll(objects, separator);
  @override
  void writeCharCode(int charCode) => _buffer.writeCharCode(charCode);
  @override
  void writeln([Object? object = '']) => _buffer.writeln(object);

  Future<void> drain() async {
    if (_buffer.isEmpty) return;
    final bytes = stdout.encoding.encode(_buffer.toString());
    written += bytes.length;
    stdout.add(bytes);
    _buffer.clear();
    await stdout.flush();
  }
}
