// The elements of a List are references: a write to a field of an element, through a closure of `forEach`, a for-in over a copy
// (`toList()`), a variable or a callee, reaches the object that the list holds, and so what is read back through the list (or the
// variable that the object was put in). A function whose name ends in F has a flow; one that ends in C has none.
import 'lib.dart';

void listForInF() {
  final l = <Stats>[Stats()];
  for (final e in l) {
    e.last = source();
  }
  sink(l[0].last);
}

void listForEachF() {
  final l = <Stats>[Stats()];
  l.forEach((e) {
    e.last = source();
  });
  sink(l[0].last);
}

void listForEachC() {
  final l = <Stats>[Stats()];
  final other = <Stats>[Stats()];
  other.forEach((e) {
    e.last = source();
  });
  sink(l[0].last);
}

void listToListForInF() {
  final l = <Stats>[Stats()];
  for (final e in l.toList()) {
    e.last = source();
  }
  sink(l[0].last);
}

void listToListForInC() {
  final l = <Stats>[Stats()];
  final other = <Stats>[Stats()];
  for (final e in other.toList()) {
    e.last = source();
  }
  sink(l[0].last);
}

void listToListVarF() {
  final l = <Stats>[Stats()];
  final c = l.toList();
  for (final e in c) {
    e.last = source();
  }
  sink(l[0].last);
}

void listToListForEachF() {
  final l = <Stats>[Stats()];
  l.toList().forEach((e) {
    e.last = source();
  });
  sink(l[0].last);
}

void listWhereForEachF() {
  final l = <Stats>[Stats()];
  l.where((e) => true).forEach((e) {
    e.last = source();
  });
  sink(l[0].last);
}

void listMapF() {
  final l = <Stats>[Stats()];
  l.map((e) {
    e.last = source();
    return 0;
  }).toList();
  sink(l[0].last);
}

void listMapC() {
  final l = <Stats>[Stats()];
  final other = <Stats>[Stats()];
  other.map((e) {
    e.last = source();
    return 0;
  }).toList();
  sink(l[0].last);
}

void listIdxF() {
  final l = <Stats>[Stats()];
  l[0].last = source();
  sink(l[0].last);
}

// the object put into the list is read back through the variable it was held in
void listVarHeldF() {
  final s = Stats();
  final l = <Stats>[s];
  l.forEach((e) {
    e.last = source();
  });
  sink(s.last);
}

void listVarHeldC() {
  final s = Stats();
  final l = <Stats>[Stats()];
  l.forEach((e) {
    e.last = source();
  });
  sink(s.last);
}

void listVarHeldToListF() {
  final s = Stats();
  final l = <Stats>[s];
  for (final e in l.toList()) {
    e.last = source();
  }
  sink(s.last);
}

void writeEach(Iterable<Stats> xs) {
  xs.forEach((x) {
    x.last = source();
  });
}

void listPassF() {
  final l = <Stats>[Stats()];
  writeEach(l);
  sink(l[0].last);
}

void listPassToListF() {
  final l = <Stats>[Stats()];
  writeEach(l.toList());
  sink(l[0].last);
}

void listPassC() {
  final l = <Stats>[Stats()];
  final other = <Stats>[Stats()];
  writeEach(other);
  sink(l[0].last);
}

List<Stats> copyOf(List<Stats> l) => l.toList();

void listRetF() {
  final l = <Stats>[Stats()];
  for (final e in copyOf(l)) {
    e.last = source();
  }
  sink(l[0].last);
}

void listRetC() {
  final l = <Stats>[Stats()];
  final other = <Stats>[Stats()];
  for (final e in copyOf(other)) {
    e.last = source();
  }
  sink(l[0].last);
}

// the copy is a list of its own: what is added to it is not in the original
void listToListAddC() {
  final l = <Stats>[Stats()];
  final c = l.toList();
  final s = Stats();
  s.last = source();
  c.add(s);
  sink(l[0].last);
}
