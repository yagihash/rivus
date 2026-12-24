// Closures that a constructor or init() puts into a field, and that write an object. A call marked `lost` calls such a
// closure with data and the write is not followed to the object: it has a note that says so, and no other line has one.
// A function that ends in N has such a loss, one that ends in F has the write followed and a finding, one that ends in C
// loses nothing.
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
  o.f(source()); // lost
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

  void initThenRun(String x) {
    init();
    run(x);
  }
}

void initSelfN() {
  final o = InitOwn()..init();
  o.f(source()); // lost
  sink(o.s);
}

// the object calls its own closure: the write is lost in the caller of the method
void initMethodN() {
  final o = InitOwn()..init();
  o.run(source()); // lost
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
  o.f(source()); // lost
  sink(b.s);
}

// the callee makes the closure and calls it: the write is lost in its caller
void initThenRunN() {
  final o = InitOwn();
  o.initThenRun(source()); // lost
  sink(o.s);
}

class ObjRun {
  late void Function(String) f;
  void init(Box b) {
    f = (x) => b.s = x;
  }

  void run(String x) => f(x);

  void both(Box b, String x) {
    init(b);
    run(x);
  }
}

void bothN() {
  final b = Box();
  ObjRun().both(b, source()); // lost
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

void localF() {
  final b = Box();
  apply(source(), (x) => b.s = x);
  sink(b.s);
}

// init() only makes the closure: nothing calls it, so there is no write to lose
void initOwnC() {
  final o = InitOwn();
  o.s = source();
  o.init();
  sink(o.s);
}

class ReadOnly {
  String s = '';
  late void Function() f;
  void init() {
    f = () => sink(s);
  }
}

void readOnlyC() {
  final o = ReadOnly();
  o.s = 'const';
  o.init();
  o.f();
}

void readOnlyInitC() {
  final o = ReadOnly();
  o.s = source();
  o.init();
}

InitOwn? held;

void store(String x) {
  held = InitOwn()..init();
  held!.run(x); // lost
}

// the object is in a package variable of the callee: the write is lost there
void viaCalleeN() {
  store(source());
  sink(held!.s);
}

// the captured object is a parameter of init()
void initObjOnlyC() {
  final b = Box()..s = source();
  InitObj().init(b);
  sink(b.s);
}

class Keeps {
  late void Function() f;
  void init() {
    final d = source();
    f = () => sink(d);
  }
}

// the captured value is data of the callee itself
void capturedLocalC() {
  Keeps().init();
}

class CapOwn {
  String s = '';
  late void Function() f;
  void init(String x) {
    f = () => s = x;
  }
}

// the closure captures a parameter of init(), and nothing calls it
void capturedParamC() {
  final o = CapOwn();
  o.init(source());
}

class CapObj {
  late void Function() f;
  void init(Box b, String x) {
    f = () {
      b.s = x;
    };
  }
}

// that write is followed where the closure is made
void capturedParamF() {
  final b = Box();
  CapObj().init(b, source());
  sink(b.s);
}

class Again {
  String got = '';
  late void Function(String) put;
  Again() {
    put = (String v) {
      got = v;
      final o = Again();
      o.put(v); // lost
      sink(o.got);
    };
  }
}

// the closure calls another instance of itself, which captured another object: that write is lost
void madeInsideN() {
  Again().put(source()); // lost
}
