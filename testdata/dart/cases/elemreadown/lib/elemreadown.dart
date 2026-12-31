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
