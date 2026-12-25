// A write through a view of a list or of a map reaches it however many copies, `toList()` or other methods that keep the objects
// are between them (internal/taint/chainwalk.go). A function whose name ends in N has the finding, one that ends in C has none.
// (cmd/rivus/dart_viewchain_test.go)
import 'lib.dart';

class B {
  String f = '';
}

void listShortN() {
  final l = [B()];
  l.toList()[0].f = source();
  sink(l[0].f);
}

void mapValuesShortN() {
  final m = <String, B>{'k': B()};
  m.values.toList()[0].f = source();
  sink(m['k']!.f);
}

void entryShortN() {
  final m = <String, B>{'k': B()};
  for (final e0 in m.entries) {
    e0.value.f = source();
  }
  sink(m['k']!.f);
}

void listSixN() {
  final l = [B()];
  l.toList().toList().toList().toList().toList().toList()[0].f = source();
  sink(l[0].f);
}

void mapValuesSixN() {
  final m = <String, B>{'k': B()};
  m.values.toList().toList().toList().toList().toList().toList()[0].f = source();
  sink(m['k']!.f);
}

void entrySixN() {
  final m = <String, B>{'k': B()};
  for (final e0 in m.entries) {
    final e1 = e0;
    final e2 = e1;
    final e3 = e2;
    final e4 = e3;
    final e5 = e4;
    e5.value.f = source();
  }
  sink(m['k']!.f);
}

void listLongN() {
  final l = [B()];
  l.toList().toList().toList().toList().toList().toList().toList().toList().toList().toList().toList().toList().toList().toList().toList().toList().toList().toList().toList().toList()[0].f = source();
  sink(l[0].f);
}

void mapValuesLongN() {
  final m = <String, B>{'k': B()};
  m.values.toList().toList().toList().toList().toList().toList().toList().toList().toList().toList().toList().toList().toList().toList().toList().toList().toList().toList().toList().toList()[0].f = source();
  sink(m['k']!.f);
}

void entryLongN() {
  final m = <String, B>{'k': B()};
  for (final e0 in m.entries) {
    final e1 = e0;
    final e2 = e1;
    final e3 = e2;
    final e4 = e3;
    final e5 = e4;
    final e6 = e5;
    final e7 = e6;
    final e8 = e7;
    final e9 = e8;
    final e10 = e9;
    final e11 = e10;
    final e12 = e11;
    final e13 = e12;
    final e14 = e13;
    final e15 = e14;
    final e16 = e15;
    final e17 = e16;
    final e18 = e17;
    final e19 = e18;
    e19.value.f = source();
  }
  sink(m['k']!.f);
}

// a variable that keeps each step
void listVariablesN() {
  final l = [B()];
  final a = l.toList().where((e) => true).toList();
  final b = a.toSet().toList();
  final c = b.take(1).skip(0).toList();
  final d = c.toList().toList().toList().toList();
  d[0].f = source();
  sink(l[0].f);
}

// the controls: the other collection, and copies that hold other objects, have nothing
void listOtherC() {
  final l = [B()];
  final other = [B()];
  other.toList().toList().toList().toList().toList().toList().toList().toList().toList().toList().toList().toList().toList().toList().toList().toList().toList().toList().toList().toList()[0].f = source();
  sink(l[0].f);
}

void listNewObjectsC() {
  final l = [B()];
  l.map((e) => B()).toList().toList().toList().toList().toList().toList().toList().toList().toList().toList().toList().toList().toList().toList().toList().toList().toList().toList().toList().toList()[0].f = source();
  sink(l[0].f);
}

void mapValuesOtherC() {
  final m = <String, B>{'k': B()};
  final other = <String, B>{'k': B()};
  other.values.toList().toList().toList().toList().toList().toList().toList().toList().toList().toList().toList().toList().toList().toList().toList().toList().toList().toList().toList().toList()[0].f = source();
  sink(m['k']!.f);
}

void entryOtherC() {
  final m = <String, B>{'k': B()};
  final other = <String, B>{'k': B()};
  for (final e0 in other.entries) {
    final e1 = e0;
    final e2 = e1;
    final e3 = e2;
    final e4 = e3;
    final e5 = e4;
    final e6 = e5;
    final e7 = e6;
    final e8 = e7;
    e8.value.f = source();
  }
  sink(m['k']!.f);
}
