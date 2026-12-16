// The records of a list that a branch tells apart by a constant in their first field have a cell for each constant (taint/keyedelem.go):
// the loop that reads the element of the key "a" does not read the one of "b". A function whose name ends in F has a finding, one that
// ends in C has none (the flow would be a false positive). (cmd/rivus/dart_keyedelem_test.go)
import 'lib.dart';

// a loop that tells the keys apart by a constant
void scanF() {
  final es = [('a', source()), ('b', 'x')];
  var out = 'y';
  for (final e in es) {
    if (e.$1 == 'a') {
      out = e.$2;
    }
  }
  sink(out);
}

void scanC() {
  final es = [('a', source()), ('b', 'x')];
  var out = 'y';
  for (final e in es) {
    if (e.$1 == 'b') {
      out = e.$2;
    }
  }
  sink(out);
}

// a search whose key is a parameter: the constant that the caller gives it
String find(List<(String, String)> es, String want) {
  for (final e in es) {
    if (e.$1 == want) {
      return e.$2;
    }
  }
  return 'y';
}

void findF() {
  final es = [('a', source()), ('b', 'x')];
  sink(find(es, 'a'));
}

void findC() {
  final es = [('a', source()), ('b', 'x')];
  sink(find(es, 'b'));
}

// a key that is not a constant is any key
void unknownKeyF(String k) {
  final es = [('a', source()), ('b', 'x')];
  sink(find(es, k));
}

// an element that is not a literal, or is added later, is any key: every loop reads it
void addedF() {
  final es = [('a', 'x')];
  es.add(('b', source()));
  var out = 'y';
  for (final e in es) {
    if (e.$1 == 'b') {
      out = e.$2;
    }
  }
  sink(out);
}

void variableElementF() {
  final r = ('a', source());
  final es = [r, ('b', 'x')];
  var out = 'y';
  for (final e in es) {
    if (e.$1 == 'a') {
      out = e.$2;
    }
  }
  sink(out);
}

// the loop reads the whole list (no branch on the key)
void wholeF() {
  final es = [('a', source()), ('b', 'x')];
  var out = 'y';
  for (final e in es) {
    out = e.$2;
  }
  sink(out);
}
