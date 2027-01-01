import 'cached.dart';

String source() => 'x';
void sink(Object o) {}

typedef Loader = String? Function(String key);

class Cached {
  final Loader load;
  Cached(this.load);
  String? get(String key) => load(key);
}

Loader lookup() => (k) {
  sink(k);
  return null;
};

Loader quiet() => (k) => null;

void inTx(void Function(Cached c) body) {
  body(Cached(lookup()));
}

void inTxWith(Loader l, void Function(Cached c) body) {
  body(Cached(l));
}

// The source is inside the closure that is given the function value.
void inside() {
  inTx((c) {
    final k = source();
    c.get(k);
  });
}

// The source is outside it, and comes through a captured variable.
void outside() {
  final k = source();
  inTx((c) {
    c.get(k);
  });
}

// The closure is never given to inTx: nothing gives it a function value.
void notPassed() {
  void body(Cached c) {
    final k = source();
    c.get(k);
  }

  print(body);
}

// The class and the function that gives the value are in another file.
void otherFile() {
  inStore((s) {
    final k = source();
    s.get(k);
  });
}

// Two callers give other function values: only the first reaches the sink.
void reaches() {
  inTxWith(lookup(), (c) {
    final k = source();
    c.get(k);
  });
}

void doesNotReach() {
  inTxWith(quiet(), (c) {
    final k = source();
    c.get(k);
  });
}

// One closure given twice: one finding.
void twice() {
  void body(Cached c) {
    final k = source();
    c.get(k);
  }

  inTx(body);
  inTx(body);
}

void hit(String k) {
  sink(k);
}

String? first(String k) {
  hit(k);
  return null;
}

String? second(String k) {
  hit(k);
  return null;
}

// Two callers give other function values that reach one sink by paths of the same length.
void equalPaths() {
  void body(Cached c) {
    final k = source();
    c.get(k);
  }

  inTxWith(first, body);
  inTxWith(second, body);
}
