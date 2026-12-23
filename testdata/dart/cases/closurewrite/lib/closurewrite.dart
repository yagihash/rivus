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
