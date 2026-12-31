// A class of the program that is an Iterable hands out what its own members say: the model's move stays.
// (cmd/rivus/dart_elemread_test.go)
import 'dart:collection';

import 'lib.dart';

class R {
  String a, b;
  R(this.a, this.b);
}

class Own extends IterableBase<R> {
  final R kept;
  Own(this.kept);
  @override
  Iterator<R> get iterator => [kept].iterator;
}

void ownFirstF() {
  sink(Own(R(source(), 'x')).first.a);
}

void ownToListF() {
  sink(Own(R(source(), 'x')).toList()[0].a);
}

void ownOfF() {
  sink(List<R>.of(Own(R(source(), 'x')))[0].a);
}

// an Iterable of the program: its `map` is the library's, and what the closure returns is an element of the result
void ownMapF() {
  for (final e in Own(R('x', 'x')).map((k) => R(source(), 'x'))) {
    sink(e.a);
  }
}

// a `map` of the program's own runs its body: what it returns is what it says
class Mapping extends Own {
  Mapping() : super(R('x', 'x'));
  @override
  Iterable<T> map<T>(T Function(R) f) => [f(R(source(), 'x'))];
}

void overriddenMapF() {
  for (final e in Mapping().map((k) => k)) {
    sink(e.a);
  }
}
