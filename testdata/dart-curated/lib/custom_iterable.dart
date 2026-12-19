import 'dart:collection';

import 'lib.dart';

// A for-in over a class of the project that writes its own `iterator` (and, for a hand-written Iterator, `moveNext` and
// `current`): the loop calls them, so what the class holds comes out of the loop variable.

class ListIt extends IterableBase<String> {
  final List<String> v;
  ListIt(this.v);
  @override
  Iterator<String> get iterator => v.iterator;
}

class HandIter implements Iterator<String> {
  final List<String> v;
  int i = -1;
  HandIter(this.v);
  @override
  bool moveNext() => ++i < v.length;
  @override
  String get current => v[i];
}

class HandIt extends IterableBase<String> {
  final List<String> v;
  HandIt(this.v);
  @override
  Iterator<String> get iterator => HandIter(v);
}

void forin_custom_iterable() {
  final t = source(); // @source(ci-forin)
  for (final p in ListIt([t])) {
    sink(p); // @sink(ci-forin)
  }
}

void forin_custom_iterator() {
  final t = source(); // @source(ci-hand)
  for (final p in HandIt([t])) {
    sink(p); // @sink(ci-hand)
  }
}

void forin_static_iterable_type() {
  final t = source(); // @source(ci-static)
  Iterable<String> xs = ListIt([t]);
  for (final p in xs) {
    sink(p); // @sink(ci-static)
  }
}

void forin_custom_other() {
  final t = source(); // @source(ci-other)
  for (final p in ListIt(['const'])) {
    sink(p); // @sink(none)
  }
  sink(t); // @sink(ci-other)
}

void control_first() {
  final t = source(); // @source(ci-first)
  sink(ListIt([t]).first); // @sink(ci-first)
}

void control_to_list() {
  final t = source(); // @source(ci-tolist)
  sink(ListIt([t]).toList()[0]); // @sink(ci-tolist)
}

void control_manual_iterator() {
  final t = source(); // @source(ci-manual)
  final it = ListIt([t]).iterator;
  while (it.moveNext()) {
    sink(it.current); // @sink(ci-manual)
  }
}

void control_direct_iterator() {
  final t = source(); // @source(ci-direct)
  final it = HandIter([t]);
  while (it.moveNext()) {
    sink(it.current); // @sink(ci-direct)
  }
}

void control_manual_static() {
  final t = source(); // @source(ci-manual-static)
  Iterable<String> xs = ListIt([t]);
  final it = xs.iterator;
  while (it.moveNext()) {
    sink(it.current); // @sink(ci-manual-static)
  }
}

void control_manual_list() {
  final t = source(); // @source(ci-manual-list)
  Iterable<String> xs = [t];
  final it = xs.iterator;
  while (it.moveNext()) {
    sink(it.current); // @sink(ci-manual-list)
  }
}

// The class of the project makes a for-in over a static `Iterable` take the path of its own `iterator`; a list behind that type
// must still come out of the loop (the model of `iter.next` stays beside the calls).
void forin_static_iterable_list() {
  final t = source(); // @source(ci-static-list)
  Iterable<String> xs = [t];
  for (final p in xs) {
    sink(p); // @sink(ci-static-list)
  }
}

void forin_static_iterable_where() {
  final t = source(); // @source(ci-static-where)
  for (final p in [t].where((s) => s.isNotEmpty)) {
    sink(p); // @sink(ci-static-where)
  }
}
