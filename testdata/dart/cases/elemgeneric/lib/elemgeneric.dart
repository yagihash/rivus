// An element whose static type names no class (a type variable, `dynamic`, `Object`) keeps its fields where a member of the
// library, a loop or a function that is given the element takes it out of a list: a function whose name ends in F has a
// finding, one that ends in C has none. (cmd/rivus/dart_elemgeneric_test.go)
import 'lib.dart';

class P {
  String a, b;
  P(this.a, this.b);
}

List<P> made() => [P(source(), 'x')];

void loop<T>(List<T> l, void Function(T) cb) {
  for (final x in l) {
    cb(x);
  }
}

void loopF() {
  loop(made(), (x) {
    sink((x as P).a);
  });
}

void loopC() {
  loop(made(), (x) {
    sink((x as P).b);
  });
}

void loopVar<T>(List<T> l, void Function(T) cb) {
  for (var x in l) {
    cb(x);
  }
}

void loopVarF() {
  loopVar(made(), (x) {
    sink((x as P).a);
  });
}

void loopVarC() {
  loopVar(made(), (x) {
    sink((x as P).b);
  });
}

void first<T>(List<T> l, void Function(T) cb) {
  cb(l.first);
}

void firstF() {
  first(made(), (x) {
    sink((x as P).a);
  });
}

void firstC() {
  first(made(), (x) {
    sink((x as P).b);
  });
}

void removeLast<T>(List<T> l, void Function(T) cb) {
  cb(l.removeLast());
}

void removeLastF() {
  removeLast(made(), (x) {
    sink((x as P).a);
  });
}

void removeLastC() {
  removeLast(made(), (x) {
    sink((x as P).b);
  });
}

void firstWhere<T>(List<T> l, void Function(T) cb) {
  cb(l.firstWhere((_) => true));
}

void firstWhereF() {
  firstWhere(made(), (x) {
    sink((x as P).a);
  });
}

void firstWhereC() {
  firstWhere(made(), (x) {
    sink((x as P).b);
  });
}

void elementAt<T>(List<T> l, void Function(T) cb) {
  cb(l.elementAt(0));
}

void elementAtF() {
  elementAt(made(), (x) {
    sink((x as P).a);
  });
}

void elementAtC() {
  elementAt(made(), (x) {
    sink((x as P).b);
  });
}

void forEach<T>(List<T> l, void Function(T) cb) {
  l.forEach((x) {
    cb(x);
  });
}

void forEachF() {
  forEach(made(), (x) {
    sink((x as P).a);
  });
}

void forEachC() {
  forEach(made(), (x) {
    sink((x as P).b);
  });
}

void reduce<T>(List<T> l, void Function(T) cb) {
  cb(l.reduce((x, y) => x));
}

void reduceF() {
  reduce(made(), (x) {
    sink((x as P).a);
  });
}

void reduceC() {
  reduce(made(), (x) {
    sink((x as P).b);
  });
}

void readInsideF() {
  void run<T>(List<T> l) {
    sink((l.first as P).a);
  }

  run(made());
}

T head<T>(List<T> l) => l.first;

void returnedF() {
  sink((head(made()) as P).a);
}

void dynamicFirstF() {
  final List<dynamic> l = made();
  sink((l.first as P).a);
}

void dynamicParamF(List<dynamic> l, void Function(dynamic) cb) => cb(l.first);

void dynamicCallF() {
  dynamicParamF(made(), (x) {
    sink((x as P).a);
  });
}

void objectLoopF(List<Object> l, void Function(Object) cb) {
  for (final x in l) {
    cb(x);
  }
}

void objectCallF() {
  objectLoopF(made(), (x) {
    sink((x as P).a);
  });
}

void readInsideC() {
  void run<T>(List<T> l) {
    sink((l.first as P).b);
  }

  run(made());
}

void dynamicParamC(List<dynamic> l, void Function(dynamic) cb) => cb(l.first);

void dynamicCallC() {
  dynamicParamC(made(), (x) {
    sink((x as P).b);
  });
}

void objectLoopC(List<Object> l, void Function(Object) cb) {
  for (final x in l) {
    cb(x);
  }
}

void objectCallC() {
  objectLoopC(made(), (x) {
    sink((x as P).b);
  });
}
