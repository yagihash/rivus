// What the extraction cost, for the line that the program writes on stderr (the core reads it into stats.extract).
import 'dart:convert';

/// The marker of the line. The core takes the last line of stderr that starts with it.
const statsPrefix = 'rivus-extract-stats: ';

class PackageStats {
  PackageStats(this.package, this.dep);
  final String package;
  final bool dep;
  int files = 0, functions = 0, irBytes = 0;
}

/// The time of each stage and, for each package, the files that were read, the functions that were written and the bytes
/// of the stream that they took. The records that are written after the functions (the types, the texts) are of no package.
class ExtractStats {
  final _watch = Stopwatch()..start();
  final stageMs = <String, int>{};
  final packages = <String, PackageStats>{};

  /// Ends the stage [name], which began where the one before it ended.
  void stage(String name) {
    stageMs[name] = _watch.elapsedMilliseconds;
    _watch.reset();
  }

  PackageStats package(String name, {required bool dep}) => packages.putIfAbsent('$dep $name', () => PackageStats(name, dep));

  String line() => statsPrefix +
      jsonEncode({
        'stage_ms': stageMs,
        'packages': [
          for (final k in packages.values)
            {'package': k.package, if (k.dep) 'dep': true, 'files': k.files, 'functions': k.functions, 'ir_bytes': k.irBytes}
        ],
      });
}
