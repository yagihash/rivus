// An object that is put into another object (by a constructor or a setter) and taken out of it by a getter or a method is the
// same object: a write through what was taken out is a write to the object that was put in (internal/taint/retalias_dart.go).
// A function whose name ends in F has a flow; one that ends in C has none (a copy, or a different object).
import 'lib.dart';

class Holder {
  final Stats st;
  Holder(this.st);
  Stats get block {
    return st;
  }

  Stats get arrow => st;
  Stats method() {
    return st;
  }

  Stats get copy => Stats()..last = st.last;
}

class Pair {
  final Stats a;
  final Stats b;
  Pair(this.a, this.b);
  Stats get first => a;
}

class Settable {
  late Stats st;
  Stats get current => st;
  set current(Stats s) {
    st = s;
  }
}

class Outer {
  final Holder h;
  Outer(this.h);
  Holder get inner => h;
  Stats get deep => h.st;
}

void getterBlockF() {
  final st = Stats();
  final q = Holder(st).block;
  q.last = source();
  sink(st.last);
}

void getterArrowF() {
  final st = Stats();
  final q = Holder(st).arrow;
  q.last = source();
  sink(st.last);
}

void getterMethodF() {
  final st = Stats();
  final q = Holder(st).method();
  q.last = source();
  sink(st.last);
}

void getterSetterF() {
  final st = Stats();
  final b = Settable();
  b.current = st;
  b.current.last = source();
  sink(st.last);
}

void getterChainF() {
  final st = Stats();
  final q = Outer(Holder(st)).inner.arrow;
  q.last = source();
  sink(st.last);
}

void getterDeepF() {
  final st = Stats();
  final q = Outer(Holder(st)).deep;
  q.last = source();
  sink(st.last);
}

void getterCopyC() {
  final st = Stats();
  final q = Holder(st).copy;
  q.last = source();
  sink(st.last);
}

void getterOtherC() {
  final st = Stats();
  final q = Holder(Stats()).arrow;
  q.last = source();
  sink(st.last);
}

void getterSecondC() {
  final st = Stats();
  final other = Stats();
  final q = Pair(other, st).first;
  q.last = source();
  sink(st.last);
}

void getterChainC() {
  final st = Stats();
  final q = Outer(Holder(Stats())).inner.arrow;
  q.last = source();
  sink(st.last);
}
