// A function that keeps the object it makes in a field or a container of its own side and hands the same object back: a
// write through either way is read through the other. A function whose name ends in F has a finding, one that ends in C
// has none.
import 'lib.dart';

class O {
  String a = '';
  String b = '';
}

class Q {
  O? c;
  O? d;
  O mk() {
    final x = O();
    c = x;
    return x;
  }

  O through() => mk();

  // the result is the argument: the cell adds nothing to what the summary says of it
  O keep(O x) {
    c = x;
    return x;
  }
}

class N {
  N? inner;
  String a = '';
}

class R {
  N? part;
  N? whole;
  N keepsPart() {
    final x = N();
    x.inner = N();
    part = x.inner;
    return x;
  }

  N returnsPart() {
    final x = N();
    x.inner = N();
    whole = x;
    return x.inner!;
  }
}

class M {
  final m = <String, O>{};
  O mk(String k) {
    final x = O();
    m[k] = x;
    return x;
  }
}

class L {
  final l = <O>[];
  O mk() {
    final x = O();
    l.add(x);
    return x;
  }

  O reg(O x) {
    l.add(x);
    return x;
  }
}

O keepIn(Q q) {
  final x = O();
  q.c = x;
  return x;
}

void fieldF() {
  final q = Q();
  final o = q.mk();
  q.c!.a = source();
  sink(o.a);
}

void returnedF() {
  final q = Q();
  q.mk().a = source();
  sink(q.c!.a);
}

void mapF() {
  final q = M();
  q.mk('a').a = source();
  sink(q.m['a']!.a);
}

void listF() {
  final q = L();
  q.mk().a = source();
  sink(q.l.first.a);
}

void throughF() {
  final q = Q();
  q.through().a = source();
  sink(q.c!.a);
}

void parameterF() {
  final q = Q();
  keepIn(q).a = source();
  sink(q.c!.a);
}

void otherObjectC() {
  final q = Q();
  final q2 = Q();
  q.mk().a = source();
  q2.mk();
  sink(q2.c!.a);
}

void otherFieldC() {
  final q = Q();
  q.d = O();
  q.mk().a = source();
  sink(q.d!.a);
}

void otherMemberC() {
  final q = Q();
  q.mk().a = source();
  sink(q.c!.b);
}

// the cell holds a part of what is returned, or the other way round: they are not one object
void partKeptC() {
  final q = R();
  q.keepsPart().a = source();
  sink(q.part!.a);
}

void partReturnedC() {
  final q = R();
  q.returnsPart().a = source();
  sink(q.whole!.a);
}
