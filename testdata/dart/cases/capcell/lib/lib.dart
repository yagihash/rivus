// Closures that are called in another function than the one that made them: returned, passed as an argument, a local
// function passed as an argument (G18, scripts/bench/capture-unbound.md). The values they captured are carried by the
// closure value (internal/taint/capcells.go). A function whose name ends in F has a flow; one that ends in C has none.

String source() => 'tainted';
void sink(String s) {}

String Function() makeReader(String s) {
  return () => s;
}

String Function() makeTwice(String s) => makeReader(s + '');

String apply(String Function() f) => f();
String twice(String Function() f) => apply(f);

void returnedF() {
  final x = source();
  final f = makeReader(x);
  sink(f());
}

void returnedTwiceF() {
  final x = source();
  sink(makeTwice(x)());
}

void argApplyF() {
  final x = source();
  sink(apply(() => x));
}

void argTwiceF() {
  final x = source();
  sink(twice(() => x));
}

void localFnArgF() {
  final x = source();
  String g() => x;
  sink(apply(g));
}

void returnedC() {
  final x = source();
  final f = makeReader('constant');
  sink(f() + x.length.toString());
}

void argApplyC() {
  final x = source();
  final y = x.isEmpty ? 'a' : 'b';
  sink(apply(() => 'constant') + y.length.toString());
}

void run(void Function() f) => f();

// One local function writes the variable it captured, another reads it; both are passed to a helper that calls them.
// What the first writes through the closure value is written to the variable (every capture of Dart is the variable
// itself), and the second reads it.
void writeByRefF() {
  var x = '';
  void set() {
    x = source();
  }

  void read() {
    sink(x);
  }

  run(set);
  run(read);
}
