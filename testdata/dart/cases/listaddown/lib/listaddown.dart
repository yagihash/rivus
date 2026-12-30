// A class of the program that is a List may keep something else than what `add` was given, so the model's move of what is added to the
// list as a whole stays where such a class may be the receiver: a read of another field of an element still has its finding.
// (cmd/rivus/dart_listadd_test.go)
import 'dart:collection';

import 'lib.dart';

class D {
  final String a, b;
  D(this.a, this.b);
}

class Swapped extends ListBase<D> {
  final items = <D>[];
  @override
  int get length => items.length;
  @override
  set length(int n) => items.length = n;
  @override
  D operator [](int i) => items[i];
  @override
  void operator []=(int i, D d) => items[i] = d;
  @override
  void add(D d) => items.add(D(d.b, d.a));
}

void swappedF() {
  final List<D> l = Swapped();
  l.add(D(source(), 'x'));
  sink(l[0].b);
}
