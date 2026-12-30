// A class of the program that is a List and inherits `add` keeps what is added through its `[]=`, so the model's move of what is
// added to the list as a whole stays where such a class may be the receiver. (cmd/rivus/dart_listadd_test.go)
import 'dart:collection';

import 'lib.dart';

class D {
  final String a, b;
  D(this.a, this.b);
}

D made() => D(source(), 'x');

// inherits `add`: only the members that read and write the elements have a body
class Own extends ListBase<D?> {
  final items = <D?>[];
  @override
  int get length => items.length;
  @override
  set length(int n) => items.length = n;
  @override
  D? operator [](int i) => items[i];
  @override
  void operator []=(int i, D? d) => items[i] = d;
}

void _addTo(List<D?> l) {
  l.add(made());
}

void ownHelperF() {
  final o = Own();
  _addTo(o);
  sink(o[0]!.a);
}
