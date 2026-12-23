// Closures that write a field of an object of the caller, passed as an argument and called there. A function that ends
// in F has the flow, one that ends in C has none.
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
