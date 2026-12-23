import 'dart:async';

import 'lib.dart';

class Mut {
  String a = '';
  String b = '';
}

class Pg<T> {
  Pg(this.n);
  final T n;
}

class Held<T> {
  T? v;
  void set(T x) {
    v = x;
  }
}

void typeParamWriteN() {
  final m = Mut();
  final g = Pg<Mut>(m);
  g.n.a = source();
  sink(m.a);
}

void typeParamSetterN() {
  final m = Mut();
  final h = Held<Mut>();
  h.set(m);
  h.v!.a = source();
  sink(m.a);
}

void typeParamListN() {
  final l = <String>[];
  final g = Pg<List<String>>(l);
  g.n.add(source());
  sink(l);
}

void typeParamOtherObjectC() {
  final m = Mut();
  final other = Mut();
  final g = Pg<Mut>(m);
  g.n.a = source();
  sink(other.a);
}

void typeParamOtherHolderC() {
  final m1 = Mut();
  final m2 = Mut();
  final g1 = Pg<Mut>(m1);
  final g2 = Pg<Mut>(m2);
  g1.n.a = source();
  sink(m2.a);
  sink(g2.n.a);
}

void typeParamOtherFieldC() {
  final m = Mut();
  final g = Pg<Mut>(m);
  g.n.a = source();
  sink(m.b);
}

void typeParamSetterC() {
  final m1 = Mut();
  final m2 = Mut();
  final h1 = Held<Mut>();
  final h2 = Held<Mut>();
  h1.set(m1);
  h2.set(m2);
  h1.v!.a = source();
  sink(m2.a);
}

// Each case has its own globals: what is written into one is seen by every function that reads it.
final gs = [StreamController<String>(), StreamController<String>()];
final gsOther = [StreamController<String>(), StreamController<String>()];
final gm = {'a': StreamController<String>(), 'b': StreamController<String>()};
final gmOther = {'a': StreamController<String>(), 'b': StreamController<String>()};
final gc = StreamController<String>();
final gcWritten = StreamController<String>();
final gcOther = StreamController<String>();

void listN() {
  gs[0].add(source());
  gs[0].stream.listen((v) {
    sink(v);
  });
}

void listOtherElementC() {
  gsOther[0].add(source());
  gsOther[1].stream.listen((v) {
    sink(v);
  });
}

void mapN() {
  gm['a']!.add(source());
  gm['a']!.stream.listen((v) {
    sink(v);
  });
}

void mapOtherKeyC() {
  gmOther['a']!.add(source());
  gmOther['b']!.stream.listen((v) {
    sink(v);
  });
}

void localListN() {
  final l = [StreamController<String>(), StreamController<String>()];
  l[0].add(source());
  l[0].stream.listen((v) {
    sink(v);
  });
}

void localListOtherElementC() {
  final l = [StreamController<String>(), StreamController<String>()];
  l[0].add(source());
  l[1].stream.listen((v) {
    sink(v);
  });
}

void sinkAddN() {
  final c = StreamController<String>();
  c.sink.add(source());
  c.stream.listen((v) {
    sink(v);
  });
}

void sinkOtherControllerC() {
  final c = StreamController<String>();
  final d = StreamController<String>();
  c.sink.add(source());
  d.stream.listen((v) {
    sink(v);
  });
}

void globalSinkAddN() {
  gc.sink.add(source());
  gc.stream.listen((v) {
    sink(v);
  });
}

void globalSinkOtherControllerC() {
  gcWritten.sink.add(source());
  gcOther.stream.listen((v) {
    sink(v);
  });
}
