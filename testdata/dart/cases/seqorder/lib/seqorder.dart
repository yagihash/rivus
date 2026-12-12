// The order of the elements of a collection that a `for`, an `await for` and a `yield` read or write is not followed (the elements
// are not told apart). The finding of a flow through it has the note container_element_imprecision on its path, except where the
// shape of the function says that the order cannot matter (internal/taint/seqdart.go): a collection of one element.
// A function whose name ends in U is a shape that keeps the note, one that ends in N is not. (cmd/rivus/dart_seqorder_test.go)
import 'lib.dart';

// a generator that yields once
void yieldOnceN() {
  Iterable<String> gen(String v) sync* {
    yield v;
  }

  var r = '';
  for (final x in gen(source())) {
    r = x;
  }
  sink(r);
}

// the same for a stream
Future<void> awaitForOnceN() async {
  Stream<String> gen(String v) async* {
    yield v;
  }

  var r = '';
  await for (final x in gen(source())) {
    r = x;
  }
  sink(r);
}

// a list literal of one element
void listOneN() {
  var r = '';
  for (final x in [source()]) {
    r = x;
  }
  sink(r);
}

// the same, the list is held by a variable first
void listVarOneN() {
  final l = [source()];
  var r = '';
  for (final x in l) {
    r = x;
  }
  sink(r);
}

// two yields: which one is kept in r depends on the order
void yieldTwiceU() {
  Iterable<String> gen(String v) sync* {
    yield 'a';
    yield v;
  }

  var r = '';
  for (final x in gen(source())) {
    r = x;
  }
  sink(r);
}

// a yield in a loop
void yieldLoopU(int n) {
  Iterable<String> gen(String v, int n) sync* {
    for (var i = 0; i < n; i++) {
      yield v;
    }
  }

  var r = '';
  for (final x in gen(source(), n)) {
    r = x;
  }
  sink(r);
}

// the generator gives what another generator gives (yield*), and that one gives one value: one element
void yieldStarN() {
  Iterable<String> inner(String v) sync* {
    yield v;
  }

  Iterable<String> outer(String v) sync* {
    yield* inner(v);
  }

  var r = '';
  for (final x in outer(source())) {
    r = x;
  }
  sink(r);
}

// a yield and a yield* of a generator of one yield: two elements
void yieldAndStarU() {
  Iterable<String> inner(String v) sync* {
    yield v;
  }

  Iterable<String> outer(String v) sync* {
    yield 'a';
    yield* inner(v);
  }

  var r = '';
  for (final x in outer(source())) {
    r = x;
  }
  sink(r);
}

// a yield* of a generator that yields in a loop
void yieldStarLoopU(int n) {
  Iterable<String> inner(String v, int n) sync* {
    for (var i = 0; i < n; i++) {
      yield v;
    }
  }

  Iterable<String> outer(String v, int n) sync* {
    yield* inner(v, n);
  }

  var r = '';
  for (final x in outer(source(), n)) {
    r = x;
  }
  sink(r);
}

// a yield* of the generator itself
void yieldStarRecursiveU() {
  Iterable<String> outer(String v, int n) sync* {
    if (n > 0) {
      yield* outer(v, n - 1);
    } else {
      yield v;
    }
  }

  var r = '';
  for (final x in outer(source(), 2)) {
    r = x;
  }
  sink(r);
}

// a yield* of a collection that is not the result of a call that is known
void yieldStarUnknownU(Iterable<String> Function(String) f) {
  Iterable<String> outer(String v) sync* {
    yield* f(v);
  }

  var r = '';
  for (final x in outer(source())) {
    r = x;
  }
  sink(r);
}

// two yields of a stream
Future<void> awaitForTwiceU() async {
  Stream<String> gen(String v) async* {
    yield 'a';
    yield v;
  }

  var r = '';
  await for (final x in gen(source())) {
    r = x;
  }
  sink(r);
}

// a list literal of two elements
void listTwoU() {
  var r = '';
  for (final x in [source(), 'b']) {
    r = x;
  }
  sink(r);
}

// one element, and another is added
void listAddU() {
  final l = [source()];
  l.add('b');
  var r = '';
  for (final x in l) {
    r = x;
  }
  sink(r);
}

// the list is given to a function that may write to it
void grow(List<String> l) {
  l.add('b');
}

void listPassedU() {
  final l = [source()];
  grow(l);
  var r = '';
  for (final x in l) {
    r = x;
  }
  sink(r);
}

// the list is written in the loop that reads it
void listWrittenInLoopU() {
  final l = [source()];
  var r = '';
  for (final x in l) {
    l[0] = 'b';
    r = x;
  }
  sink(r);
}

// a stream of a list of one element, read here by an await for
Future<void> streamFromListOneN() async {
  final s = Stream<String>.fromIterable(<String>[source()]);
  var r = '';
  await for (final x in s) {
    r = x;
  }
  sink(r);
}

// the same stream, the list held by a variable first
Future<void> streamFromListVarOneN() async {
  final l = <String>[source()];
  final s = Stream<String>.fromIterable(l);
  var r = '';
  await for (final x in s) {
    r = x;
  }
  sink(r);
}

// a stream of a list of two elements
Future<void> streamFromListTwoU() async {
  final s = Stream<String>.fromIterable(<String>[source(), 'b']);
  var r = '';
  await for (final x in s) {
    r = x;
  }
  sink(r);
}

// one element, and another is added after the stream is made
Future<void> streamFromListAddU() async {
  final l = <String>[source()];
  final s = Stream<String>.fromIterable(l);
  l.add('b');
  var r = '';
  await for (final x in s) {
    r = x;
  }
  sink(r);
}

// the stream is given to another function, the sink is there
Future<void> readStreamPassedU(Stream<String> s) async {
  var r = '';
  await for (final x in s) {
    r = x;
  }
  sink(r);
}

Future<void> streamFromListPass() async {
  await readStreamPassedU(Stream<String>.fromIterable(<String>[source()]));
}

// the stream is made here, read here by an await for, and also given to another function: the other one may read it too
Future<void> streamPassedAndReadU() async {
  final s = Stream<String>.fromIterable(<String>[source()]);
  readStreamPassedU(s);
  var r = '';
  await for (final x in s) {
    r = x;
  }
  sink(r);
}

// a stream of the result of a generator that yields once
Future<void> streamFromGeneratorOneN() async {
  Iterable<String> gen(String v) sync* {
    yield v;
  }

  final s = Stream<String>.fromIterable(gen(source()));
  var r = '';
  await for (final x in s) {
    r = x;
  }
  sink(r);
}
