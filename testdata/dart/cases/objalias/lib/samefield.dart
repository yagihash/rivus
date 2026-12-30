// A result that holds one object in two of its fields: what is written through one is read through the other. A function whose
// name ends in F has a flow; one that ends in C has none (two objects).
import 'lib.dart';

class Tx {
  String log = '';
}

class Repo {
  final Tx tx;
  Repo(this.tx);
}

class Both {
  Tx a;
  Tx b;
  Both(this.a, this.b);
}

class World {
  final Tx tx;
  late final Repo users = Repo(tx);
  late Repo orders;
  World(this.tx);
}

Both pair() {
  final t = Tx();
  return Both(t, t);
}

Both apart() => Both(Tx(), Tx());

World open() {
  final w = World(Tx());
  w.orders = Repo(w.tx);
  return w;
}

World openApart() {
  final w = World(Tx());
  w.orders = Repo(Tx());
  return w;
}

(Repo, Tx) holdBoth() {
  final o = Tx();
  return (Repo(o), o);
}

void literalF() {
  final w = pair();
  w.a.log = source();
  sink(w.b.log);
}

void literalBackF() {
  final w = pair();
  w.b.log = source();
  sink(w.a.log);
}

void literalApartC() {
  final w = apart();
  w.a.log = source();
  sink(w.b.log);
}

void builtF() {
  final w = open();
  w.orders.tx.log = source();
  sink(w.tx.log);
}

void builtApartC() {
  final w = openApart();
  w.orders.tx.log = source();
  sink(w.tx.log);
}

void holdBothF() {
  final (c, o) = holdBoth();
  c.tx.log = source();
  sink(o.log);
}

void holdBothC() {
  final (c, o) = holdBoth();
  final (c2, o2) = holdBoth();
  c.tx.log = source();
  sink(o2.log);
}
