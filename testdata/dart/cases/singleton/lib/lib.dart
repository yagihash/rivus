// A singleton that is taken out again at each use, through a static getter, a factory or a static method, is one object: what is
// written through what one call hands back is read through what another hands back. A function whose name ends in F has a flow that
// is found, one that ends in C has none (cmd/rivus/dart_singleton_test.go).

String source() => 'tainted';
void sink(String s) {}

class Child {
  String s = '';
  void put(String v) => s = v;
  String take() => s;
}

// a static getter
class P {
  static final P _i = P();
  static P get I => _i;
  String s = '';
  final Child child = Child();
  void put(String v) => s = v;
  String take() => s;
}

class Q {
  static final Q _i = Q();
  static Q get I => _i;
  String s = '';
}

// a factory
class S {
  static final S _i = S._();
  S._();
  factory S() => _i;
  String s = '';
  void put(String v) => s = v;
  String take() => s;
}

// a static method
class T {
  static final T _i = T();
  static T inst() => _i;
  String s = '';
  void put(String v) => s = v;
  String take() => s;
}

// made at the first use
class L {
  static L? _i;
  static L get I => _i ??= L();
  String s = '';
  void put(String v) => s = v;
  String take() => s;
}

// a top-level variable and a top-level function
class G {
  String s = '';
}

final G _g = G();
G theG() => _g;

// a getter that hands out what another getter does
class D {
  static final D _i = D();
  static D get I => _i;
  static D get J => I;
  String s = '';
}

// two singletons
class A {
  static final A _a = A();
  static final A _b = A();
  static A get first => _a;
  static A get second => _b;
  String s = '';
  void put(String v) => s = v;
  String take() => s;
}

// a new object at each call
class N {
  N._();
  factory N() => N._();
  String s = '';
  void put(String v) => s = v;
  String take() => s;
}

void getterMethodF() {
  P.I.put(source());
  sink(P.I.take());
}

void getterFieldF() {
  Q.I.s = source();
  sink(Q.I.s);
}

void factoryF() {
  S().put(source());
  sink(S().take());
}

void staticMethodF() {
  T.inst().put(source());
  sink(T.inst().take());
}

void lazyF() {
  L.I.put(source());
  sink(L.I.take());
}

void twoStepF() {
  P.I.child.put(source());
  sink(P.I.child.take());
}

void topLevelF() {
  theG().s = source();
  sink(theG().s);
}

void chainF() {
  D.J.s = source();
  sink(D.I.s);
}

// the object that `??=` makes and hands out at the first use, written through the expression itself
G? _lazyG;

void lazyExpressionF() {
  (_lazyG ??= G()).s = source();
  sink(_lazyG!.s);
}

void writeSeparate() {
  M.I.put(source());
}

void readSeparateF() {
  sink(M.I.take());
}

class M {
  static final M _i = M();
  static M get I => _i;
  String s = '';
  void put(String v) => s = v;
  String take() => s;
}

void twoSingletonsC() {
  A.first.put(source());
  sink(A.second.take());
}

void newEachTimeC() {
  N().put(source());
  sink(N().take());
}
