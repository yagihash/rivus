// The row of Iterable.forEach hands an element to the function (`with: [recv[]]`): the fields of the object are read and written
// as a loop over the list does. Each shape is written through forEach (M) and as a loop (L). A function whose name ends in F
// has a finding, one that ends in C has none. (cmd/rivus/dart_callelemfield_test.go)
import 'lib.dart';

class T {
  String f;
  String g;
  T(this.f, this.g);
}

void literalMReadF() {
  final l = [T(source(), 'x')];
  l.forEach((v) {
    sink(v.f);
  });
}

void literalMReadOtherC() {
  final l = [T(source(), 'x')];
  l.forEach((v) {
    sink(v.g);
  });
}

void literalMWriteF() {
  final l = [T('a', 'x')];
  l.forEach((v) {
    v.f = source();
  });
  sink(l[0].f);
}

void literalMWriteOtherC() {
  final l = [T('a', 'x')];
  l.forEach((v) {
    v.f = source();
  });
  sink(l[0].g);
}

void literalLReadF() {
  final l = [T(source(), 'x')];
  for (final v in l) {
    sink(v.f);
  }
}

void literalLReadOtherC() {
  final l = [T(source(), 'x')];
  for (final v in l) {
    sink(v.g);
  }
}

void literalLWriteF() {
  final l = [T('a', 'x')];
  for (final v in l) {
    v.f = source();
  }
  sink(l[0].f);
}

void literalLWriteOtherC() {
  final l = [T('a', 'x')];
  for (final v in l) {
    v.f = source();
  }
  sink(l[0].g);
}

void addedMReadF() {
  final l = <T>[];
  l.add(T(source(), 'x'));
  l.forEach((v) {
    sink(v.f);
  });
}

void addedMReadOtherC() {
  final l = <T>[];
  l.add(T(source(), 'x'));
  l.forEach((v) {
    sink(v.g);
  });
}

void addedMWriteF() {
  final l = <T>[];
  l.add(T('a', 'x'));
  l.forEach((v) {
    v.f = source();
  });
  sink(l[0].f);
}

void addedMWriteOtherC() {
  final l = <T>[];
  l.add(T('a', 'x'));
  l.forEach((v) {
    v.f = source();
  });
  sink(l[0].g);
}

void addedLReadF() {
  final l = <T>[];
  l.add(T(source(), 'x'));
  for (final v in l) {
    sink(v.f);
  }
}

void addedLReadOtherC() {
  final l = <T>[];
  l.add(T(source(), 'x'));
  for (final v in l) {
    sink(v.g);
  }
}

void addedLWriteF() {
  final l = <T>[];
  l.add(T('a', 'x'));
  for (final v in l) {
    v.f = source();
  }
  sink(l[0].f);
}

void addedLWriteOtherC() {
  final l = <T>[];
  l.add(T('a', 'x'));
  for (final v in l) {
    v.f = source();
  }
  sink(l[0].g);
}

void nestedMReadF() {
  final l = [
    [T(source(), 'x')]
  ];
  l.forEach((v) {
    sink(v[0].f);
  });
}

void nestedMReadOtherC() {
  final l = [
    [T(source(), 'x')]
  ];
  l.forEach((v) {
    sink(v[0].g);
  });
}

void nestedMWriteF() {
  final l = [
    [T('a', 'x')]
  ];
  l.forEach((v) {
    v[0].f = source();
  });
  sink(l[0][0].f);
}

void nestedMWriteOtherC() {
  final l = [
    [T('a', 'x')]
  ];
  l.forEach((v) {
    v[0].f = source();
  });
  sink(l[0][0].g);
}

void nestedLReadF() {
  final l = [
    [T(source(), 'x')]
  ];
  for (final v in l) {
    sink(v[0].f);
  }
}

void nestedLReadOtherC() {
  final l = [
    [T(source(), 'x')]
  ];
  for (final v in l) {
    sink(v[0].g);
  }
}

void nestedLWriteF() {
  final l = [
    [T('a', 'x')]
  ];
  for (final v in l) {
    v[0].f = source();
  }
  sink(l[0][0].f);
}

void nestedLWriteOtherC() {
  final l = [
    [T('a', 'x')]
  ];
  for (final v in l) {
    v[0].f = source();
  }
  sink(l[0][0].g);
}
