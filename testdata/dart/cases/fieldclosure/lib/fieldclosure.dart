// Closures that a constructor or init() puts into a field, and that write an object. A function that ends in N calls
// such a closure with data and the write is not followed to the object: it has a note that says so. One that ends in F
// has the write followed and a finding, one that ends in C has nothing to say.
String source() => '';
void sink(String s) {}

class Box {
  String s = '';
}

class CtorOwn {
  String s = '';
  late final void Function(String) f;
  CtorOwn() {
    f = (x) => s = x;
  }
}

void ctorSelfN() {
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

  void run(String x) => f(x);
}

void initSelfN() {
  final o = InitOwn()..init();
  o.f(source());
  sink(o.s);
}

// the object calls its own closure: the write is lost in the caller of the method
void initMethodN() {
  final o = InitOwn()..init();
  o.run(source());
  sink(o.s);
}

class InitObj {
  late void Function(String) f;
  void init(Box b) {
    f = (x) => b.s = x;
  }
}

void initObjN() {
  final b = Box();
  final o = InitObj()..init(b);
  o.f(source());
  sink(b.s);
}

class NoWrite {
  late void Function(String) f;
  void init() {
    f = (x) => sink(x);
  }
}

void noWriteC() {
  final o = NoWrite()..init();
  o.f(source());
}

// nothing of a source reaches the closure
void constantC() {
  final o = InitOwn()..init();
  o.f('const');
  sink(o.s);
}

// a closure written where the object is, and passed on: the write is followed
void apply(String a, void Function(String) f) => f(a);

void localC() {
  final b = Box();
  apply(source(), (x) => b.s = x);
  sink(b.s);
}
