// Closures that write a field of an object of the caller, passed as an argument and called there. A function that ends
// in F has the flow, one that ends in C has none, one that ends
// in M has the flow and is missed for now, one that ends in X has none and is reported for now.
String source() => '';
void sink(String s) {}

class Param {
  String s = '';
  String other = '';
  void each(String a, void Function(String) f) => f(a);
  void go(String a) => each(a, (x) => s = x);
  void keep(void Function(String) f) {}
  void hold() => keep((x) => s = x);
}

void paramF() {
  final t = Param()..go(source());
  sink(t.s);
}

class Box {
  String s = '';
}

void apply(String a, void Function(String) f) => f(a);

void localArgumentF() {
  final b = Box();
  apply(source(), (x) => b.s = x);
  sink(b.s);
}

// the use of `o` names the promoted type, not the declared one
void setPromoted(dynamic o, String a) {
  if (o is Box) {
    apply(a, (x) => o.s = x);
  }
}

void promotedF() {
  final b = Box();
  setPromoted(b, source());
  sink(b.s);
}

// `o` is a type variable that `is` narrows: the closure captures an `X & Box`
void setNarrowed<X>(X o, String a) {
  if (o is Box) {
    apply(a, (x) => o.s = x);
  }
}

void narrowedF() {
  final b = Box();
  setNarrowed(b, source());
  sink(b.s);
}

void narrowedOtherObjectC() {
  final written = Box();
  final b = Box();
  setNarrowed(written, source());
  sink(b.s);
}

// `o` is captured and never narrowed: nothing writes it
void setBeside<X>(X o, Box to, String a) {
  apply(a, (x) => to.s = x);
  keepValue(() => o);
}

void keepValue(Object? Function() f) {}

void notNarrowedC() {
  final b = Box();
  setBeside(b, Box(), source());
  sink(b.s);
}

// the bound of the type variable names the class without `is`
void setBounded<T extends Box>(T o, String a) {
  apply(a, (x) => o.s = x);
}

void boundedF() {
  final b = Box();
  setBounded(b, source());
  sink(b.s);
}

void boundedOtherObjectC() {
  final written = Box();
  final b = Box();
  setBounded(written, source());
  sink(b.s);
}

void constantOtherObjectC() {
  Param().go(source());
  final c = Param()..go('const');
  sink(c.s);
}

void otherFieldC() {
  final t = Param()..go(source());
  sink(t.other);
}

void notCalledC() {
  final t = Param()..hold();
  source();
  sink(t.s);
}

// a closure that writes an object of the caller, handed back and called there
void Function(String) setterOf(Box b) => (x) => b.s = x;

void returnedF() {
  final b = Box();
  setterOf(b)(source());
  sink(b.s);
}

void returnedOtherC() {
  final b = Box();
  final c = Box();
  setterOf(b)(source());
  setterOf(c)('const');
  sink(c.s);
}

// the values of two calls, held in variables: each call is bound to its own argument
void returnedHeldOtherC() {
  final b = Box();
  final c = Box();
  final f = setterOf(b);
  final g = setterOf(c);
  f(source());
  g('const');
  sink(c.s);
}

List<void Function(String)> settersOf(Box b) => [(x) => b.s = x];

void listF() {
  final b = Box();
  settersOf(b)[0](source());
  sink(b.s);
}

void listOtherC() {
  settersOf(Box())[0](source());
  final c = Box();
  sink(c.s);
}

class Own {
  String s = '';
  void Function(String) setter() => (x) => s = x;
}

void methodF() {
  final o = Own();
  o.setter()(source());
  sink(o.s);
}

void methodOtherC() {
  final o = Own();
  final c = Own();
  o.setter()(source());
  c.setter()('const');
  sink(c.s);
}

// a call hands back a closure that it was given, or one it made: the value may be the given one
void Function(String) pick(bool c, void Function(String) f, Box b) {
  if (c) return f;
  return setterOf(b);
}

void passThroughF() {
  final a = Box();
  final b = Box();
  final f = setterOf(a);
  pick(true, f, b)(source());
  sink(a.s);
}

// the closure that a call makes captures the one it was given, made by an earlier call of the same function
void Function(String) wrap(void Function(String)? f, Box b) => (x) {
      b.s = x;
      f?.call(x);
    };

void wrapTwiceF() {
  final a = Box();
  final b = Box();
  final f = wrap(null, a);
  wrap(f, b)(source());
  sink(a.s);
}

// closures that a constructor or init() puts into a field

class CtorOwn {
  String s = '';
  late final void Function(String) f;
  CtorOwn() {
    f = (x) => s = x;
  }
}

void ctorSelfM() {
  final o = CtorOwn();
  o.f(source());
  sink(o.s);
}

class CtorObj {
  late final void Function(String) f;
  CtorObj(Box b) {
    f = (x) => b.s = x;
  }
}

void ctorObjF() {
  final b = Box();
  CtorObj(b).f(source());
  sink(b.s);
}

class InitOwn {
  String s = '';
  late void Function(String) f;
  void init() {
    f = (x) => s = x;
  }
}

void initSelfM() {
  final o = InitOwn()..init();
  o.f(source());
  sink(o.s);
}

class InitObj {
  late void Function(String) f;
  void init(Box b) {
    f = (x) => b.s = x;
  }
}

void initObjM() {
  final b = Box();
  final o = InitObj()..init(b);
  o.f(source());
  sink(b.s);
}

void ctorOtherObjectX() {
  CtorObj(Box()).f(source());
  final c = Box();
  CtorObj(c).f('const');
  sink(c.s);
}

// A call that is given and hands back nothing but a string brings nothing to the maker, whatever it reads.
final trace = <String>[];

void probe(String at) {
  trace.add(at);
}

void Function(String) probedOf(Box b) {
  probe('probedOf');
  return (x) => b.s = x;
}

void probedC() {
  final a = Box();
  final b = Box();
  probedOf(a)(source());
  probedOf(b)('const');
  sink(b.s);
}
