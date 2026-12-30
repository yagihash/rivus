// An extension type that implements List keeps its elements in the list that it wraps, which is not where `add` on the type
// puts them, so the model's move of what is added to the list as a whole stays where such a type may be the receiver.
// (cmd/rivus/dart_listadd_test.go)
import 'lib.dart';

class D {
  final String a, b;
  D(this.a, this.b);
}

D made() => D(source(), 'x');

extension type Own(List<D> items) implements List<D> {
  D at(int i) => items[i];
  void push(D d) {
    this.add(d);
  }
}

void extFieldF() {
  final o = Own(<D>[]);
  o.add(made());
  sink(o.items[0].a);
}

void extMemberF() {
  final o = Own(<D>[]);
  o.add(made());
  sink(o.at(0).a);
}

void extThisF() {
  final o = Own(<D>[]);
  o.push(made());
  sink(o.at(0).a);
}

void _addTo(List<D> l) {
  l.add(made());
}

void extHelperF() {
  final o = Own(<D>[]);
  _addTo(o);
  sink(o.items[0].a);
}
