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

class ZHold {
  final Tx u;
  ZHold(this.u);
}

class ZWide {
  Tx? f00;
  Tx? f01;
  Tx? f02;
  Tx? f03;
  Tx? f04;
  Tx? f05;
  Tx? f06;
  Tx? f07;
  Tx? f08;
  Tx? f09;
  Tx? f10;
  Tx? f11;
  Tx? f12;
  Tx? f13;
  Tx? f14;
  Tx? f15;
  Tx? f16;
  Tx? f17;
  Tx? f18;
  Tx? f19;
  Tx? f20;
  Tx? f21;
  Tx? f22;
  Tx? f23;
  Tx? f24;
  Tx? f25;
  Tx? f26;
  Tx? f27;
  Tx? f28;
  Tx? f29;
  Tx? f30;
  Tx? f31;
  Tx? f32;
  Tx? f33;
  ZHold? h;
}

// More cells hold one object than a summary has places: the entries for them leave the alias of what the result was given in.
ZWide wide(Tx q) {
  final o = Tx();
  final w = ZWide();
  w.f00 = o;
  w.f01 = o;
  w.f02 = o;
  w.f03 = o;
  w.f04 = o;
  w.f05 = o;
  w.f06 = o;
  w.f07 = o;
  w.f08 = o;
  w.f09 = o;
  w.f10 = o;
  w.f11 = o;
  w.f12 = o;
  w.f13 = o;
  w.f14 = o;
  w.f15 = o;
  w.f16 = o;
  w.f17 = o;
  w.f18 = o;
  w.f19 = o;
  w.f20 = o;
  w.f21 = o;
  w.f22 = o;
  w.f23 = o;
  w.f24 = o;
  w.f25 = o;
  w.f26 = o;
  w.f27 = o;
  w.f28 = o;
  w.f29 = o;
  w.f30 = o;
  w.f31 = o;
  w.f32 = o;
  w.f33 = o;
  w.h = ZHold(q);
  return w;
}

void manyF() {
  final q = Tx();
  final w = wide(q);
  w.h!.u.log = source();
  sink(q.log);
}

// The relation of the two fields is kept by each function that hands the result on.

Both wrap() => pair();

Both wrapTwice() => wrap();

Both wrapApart() => apart();

class Outer {
  final Both p;
  Outer(this.p);
}

Outer outer() => Outer(pair());

Outer outerKept() {
  final x = wrap();
  return Outer(x);
}

Outer outerTwice() => outerKept();

Outer outerApart() => Outer(apart());

Both again(int n) => n > 0 ? again(n - 1) : pair();

void wrapF() {
  final w = wrap();
  w.a.log = source();
  sink(w.b.log);
}

void wrapTwiceF() {
  final w = wrapTwice();
  w.b.log = source();
  sink(w.a.log);
}

void outerF() {
  final w = outer();
  w.p.a.log = source();
  sink(w.p.b.log);
}

void outerTwiceF() {
  final w = outerTwice();
  w.p.a.log = source();
  sink(w.p.b.log);
}

void againF() {
  final w = again(2);
  w.a.log = source();
  sink(w.b.log);
}

void wrapApartC() {
  final w = wrapApart();
  w.a.log = source();
  sink(w.b.log);
}

void outerApartC() {
  final w = outerApart();
  w.p.a.log = source();
  sink(w.p.b.log);
}

void wrapCallsC() {
  final w = wrap();
  final v = wrap();
  w.a.log = source();
  sink(v.b.log);
}

void outerCallsC() {
  final w = outer();
  final v = outer();
  w.p.a.log = source();
  sink(v.p.b.log);
}
