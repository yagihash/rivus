// A `yield*` of a sync* generator that a loop runs: the path shows the hop into the inner generator at the loop that runs it.
import 'lib.dart';

// two loops run the same generator, each over the Iterable of its own call: the hop of each path is at its own loop
void twoLoops() {
  Iterable<String> inner(String v) sync* {
    yield v;
  }

  Iterable<String> outer(String v) sync* {
    yield* inner(v);
  }

  for (final x in outer('a')) {
    sink(x);
  }
  for (final y in outer(source())) {
    sink(y);
  }
}
