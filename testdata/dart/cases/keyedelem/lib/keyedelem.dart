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

// The elements that are instances of a class have no cells of keys: a store of one is not to a cell, so the read of its field is
// left as it is, whatever picks the element.
class N {
  String n;
  String v;
  N(this.n, this.v);
}

void classIndexF() {
  final t = [N('a', source())];
  for (var i = 0; i < t.length; i++) {
    final e = t[i];
    if (e.n == 'a') sink(e.v);
  }
}

void classIndexC() {
  final t = [N('a', 'x')];
  for (var i = 0; i < t.length; i++) {
    final e = t[i];
    if (e.n == 'a') sink(e.v);
  }
}

void classParamF(List<N> t) {
  for (var i = 0; i < t.length; i++) {
    final e = t[i];
    if (e.n == 'a') sink(e.v);
  }
}

void classParamRun() {
  classParamF([N('a', source())]);
}

String classFind(List<N> t) {
  for (var i = 0; i < t.length; i++) {
    final e = t[i];
    if (e.n == 'a') return e.v;
  }
  return 'y';
}

void classReturnF() {
  sink(classFind([N('a', source())]));
}

class Holder {
  final List<N> t;
  Holder(String v) : t = [N('a', v)];
}

void classFieldF(Holder h) {
  for (var i = 0; i < h.t.length; i++) {
    final e = h.t[i];
    if (e.n == 'a') sink(e.v);
  }
}

void classFieldRun() {
  classFieldF(Holder(source()));
}

void classIndexParamF(List<N> t, int i) {
  final e = t[i];
  if (e.n == 'a') sink(e.v);
}

void classIndexParamRun() {
  classIndexParamF([N('a', source())], 0);
}

void classWhileF() {
  final t = [N('b', 'c'), N('a', source())];
  var i = 0;
  while (i < t.length) {
    final e = t[i];
    if (e.n == 'a') sink(e.v);
    i++;
  }
}

void classVariableF() {
  final n = N('a', source());
  final t = [n];
  for (var i = 0; i < t.length; i++) {
    final e = t[i];
    if (e.n == 'a') sink(e.v);
  }
}

class M {
  final int k;
  final String v;
  const M({required this.k, required this.v});
}

void classIntF() {
  final t = [M(k: 1, v: source())];
  for (var i = 0; i < t.length; i++) {
    final e = t[i];
    if (e.k == 1) sink(e.v);
  }
}

void classSwitchF() {
  final t = [N('a', source())];
  for (var i = 0; i < t.length; i++) {
    final e = t[i];
    switch (e.n) {
      case 'a':
        sink(e.v);
    }
  }
}
