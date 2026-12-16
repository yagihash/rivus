// A list of records whose element is read at a constant index through a supertype of the records (Object): the cells of the keys
// are given up for the whole program (taint/keyedelem.go), so the loop that the key "b" does not match still finds the flow of "a" (a
// false positive that is the price of not missing `es[0]`), and the read at the index finds it. (cmd/rivus/dart_keyedelem_test.go)
import 'lib.dart';

void objectIndexF() {
  final List<Object> es = [('a', source()), ('b', 'x')];
  final r = es[0] as (String, String);
  sink(r.$2);
}

void scanF() {
  final es = [('a', source()), ('b', 'x')];
  var out = 'y';
  for (final e in es) {
    if (e.$1 == 'b') {
      out = e.$2;
    }
  }
  sink(out);
}
