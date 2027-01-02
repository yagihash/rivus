// The same branches in a library, with a program beside it (bin/tool.dart): code that uses it may set a public field, or call a public constructor with any
// value, so only an object made right at the call says what its fields hold. A case is a function with a source; its name
// ends in F (a finding) or C (none). (cmd/rivus/dart_fieldbranch_test.go)
import 'lib.dart';

class Options {
  final bool slow;
  Options({this.slow = false});
}

void search(Options opt, String s) {
  if (opt.slow) sink(s);
}

void madeHereC() => search(Options(), source());

void writtenHereC() => search(Options(slow: false), source());

void turnedOnF() => search(Options(slow: true), source());

class Flags {
  final bool _raw;
  Flags(this._raw);
}

// the API of the library: nothing here calls it with true, its users may
void apiRun(Flags o, String s) => _inner(o, s);

void _inner(Flags o, String s) {
  if (o._raw) sink(s);
}

void constructorF() => apiRun(Flags(false), source());

class Index {
  bool verbose = false;
}

void add(Index x, String s) {
  if (x.verbose) sink(s);
}

// the object is made before the call: the code that uses the library may set its field
void publicFieldF(Index x) => add(x, source());

class Kept {
  final Options opt;
  Kept(this.opt);
  void add(String s) {
    if (opt.slow) sink(s);
  }
}

// the field of the field of a public class: its constructor is called by the code that uses the library too
void storedF() => Kept(Options()).add(source());
