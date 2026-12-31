// A list of the program read through a static type that has no `[]`: the model's move stays. Kept apart from elemreadown, whose
// own `iterator` stops the reading for every Iterable. (cmd/rivus/dart_elemread_test.go)
import 'dart:collection';

import 'lib.dart';

class R {
  String a, b;
  R(this.a, this.b);
}

// A list of the program keeps its elements where its own `[]` reads them, also where it is read as an Iterable, whose class
// has no `[]`.
class OwnList extends ListBase<R> {
  final List<R> inner;
  OwnList(this.inner);
  @override
  int get length => inner.length;
  @override
  set length(int n) {}
  @override
  R operator [](int i) => inner[i];
  @override
  void operator []=(int i, R v) {
    inner[i] = v;
  }
}

class MixedList with ListMixin<R> {
  final List<R> inner;
  MixedList(this.inner);
  @override
  int get length => inner.length;
  @override
  set length(int n) {}
  @override
  R operator [](int i) => inner[i];
  @override
  void operator []=(int i, R v) {
    inner[i] = v;
  }
}

Iterable<R> _listed() => OwnList([R(source(), 'x')]);

void listFirstF() {
  final Iterable<R> l = OwnList([R(source(), 'x')]);
  sink(l.first.a);
}

void listToListF() {
  final Iterable<R> l = OwnList([R(source(), 'x')]);
  sink(l.toList()[0].a);
}

void listOfF() {
  final Iterable<R> l = OwnList([R(source(), 'x')]);
  sink(List<R>.of(l)[0].a);
}

void listOrNullF() {
  sink(_listed().firstOrNull?.a ?? '');
}

void mixedLastF() {
  final Iterable<R> l = MixedList([R(source(), 'x')]);
  sink(l.last.a);
}
