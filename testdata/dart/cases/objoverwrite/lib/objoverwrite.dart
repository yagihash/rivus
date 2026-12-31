// An object made by a constructor of the project is a cell of the function that made it when nothing else can hold it, so
// a function that overwrites a field of it takes away what was there (internal/taint/dartobject.go). A function whose name ends in N
// has the finding, one that ends in C has none (the flow would be a false positive). The N cases are the shapes where the
// object may be held or written by something else, or the overwrite is not certain: nothing may be taken away there. A shape that
// the implementation still misses (plainSubN) is also pinned as N for now.
// (cmd/rivus/dart_objoverwrite_test.go)
import 'lib.dart';

class Box {
  String v = 'c30';
}

// the constructor lets `this` out
final registry = <Leaky>[];

class Leaky {
  String v = 'c30';
  Leaky() {
    registry.add(this);
  }
}

class LeakySub extends Leaky {}

void clear(Box o) {
  o.v = 'c20';
}

void clearLeaky(Leaky o) {
  o.v = 'c20';
}

void clearIf(Box o) {
  if (d()) {
    o.v = 'c20';
  }
}

void fill(Box o) {
  o.v = source();
}

void keep(Box o) {
  registry.length;
}

void flowBeforeCallN() {
  final o = Box();
  o.v = source();
  final y = o.v;
  clear(o);
  sink(y);
}

void overwrittenC() {
  final o = Box();
  o.v = source();
  clear(o);
  sink(o.v);
}

void overwrittenCopyC() {
  final o = Box();
  final p = o;
  o.v = source();
  clear(p);
  sink(o.v);
}

void branchN() {
  final o = Box();
  o.v = source();
  clearIf(o);
  sink(o.v);
}

void writtenAfterN() {
  final o = Box();
  o.v = 'c10';
  clear(o);
  fill(o);
  sink(o.v);
}

void leakyCtorN() {
  final o = Leaky();
  o.v = source();
  clearLeaky(o);
  registry.last.v = source();
  sink(o.v);
}

void givenAwayN() {
  final o = Box();
  final list = [o];
  o.v = source();
  clear(o);
  list.first.v = source();
  sink(o.v);
}

void tryN() {
  final o = Box();
  o.v = source();
  try {
    clear(o);
  } catch (e) {
    sink(o.v);
  }
}

void leakySubN() {
  final o = LeakySub();
  o.v = source();
  clearLeaky(o);
  registry.last.v = source();
  sink(o.v);
}

// A subclass whose base does not let `this` out. The overwrite would take away the flow (it would be a C), but ctorKeepsThis
// refuses every subclass: its constructor returns the result of the super constructor, not its own object. So today the
// flow is kept (an N): it is missed. When ctorKeepsThis follows a super constructor that keeps `this`, this becomes a C.
class PlainSub extends Box {}

void plainSubN() {
  final o = PlainSub();
  o.v = source();
  clear(o);
  sink(o.v);
}

// the object was given to a call, and no other code runs between the overwrite and the read
void keptC() {
  final o = Box();
  o.v = source();
  keep(o);
  o.v = 'c20';
  sink(o.v);
}

// the call after the overwrite may write the object again
void keptThenCallN() {
  final o = Box();
  keep(o);
  o.v = 'c20';
  fill(o);
  sink(o.v);
}

// prev holds the object of the first iteration, and the read through it is not a read of the object of this one
void loopPrevN(int n) {
  Box? prev;
  for (var i = 0; i < n; i++) {
    final o = Box();
    if (i == 0) {
      o.v = source();
      prev = o;
    } else {
      o.v = 'c20';
      sink(prev!.v);
    }
  }
}

// A method that returns `this` and nothing else: what it returns is the object it was called on, so a call on the result
// overwrites what a call on the object does.
class Chain {
  String v = 'c30';

  Chain put(String s) {
    v = s;
    return this;
  }

  // rules.yaml: `this` is a source here
  Chain tagged() {
    v = 'c20';
    return this;
  }

  Chain filled() {
    v = 'c20';
    if (d()) v = source();
    return this;
  }

  Chain putOrNew(String s) {
    v = s;
    if (d()) return Chain();
    return this;
  }

  Chain putEither(Chain other) {
    v = 'c20';
    other.v = 'c20';
    if (d()) return this;
    return other;
  }
}

void selfSplitC() {
  final o = Chain();
  o.put(source());
  o.put('c20');
  sink(o.v);
}

void selfChainC() {
  final o = Chain();
  o.put(source()).put('c20');
  sink(o.v);
}

void selfAssignC() {
  var o = Chain();
  o = o.put(source()).put('c20').put('c10');
  sink(o.v);
}

void selfResultC() {
  final o = Chain();
  final p = o.put(source());
  p.put('c20');
  sink(o.v);
}

void selfLastN() {
  final o = Chain();
  o.put('c20').put(source());
  sink(o.v);
}

void selfOrNewN() {
  final o = Chain();
  o.v = source();
  o.putOrNew(o.v).put('c20');
  sink(o.v);
}

void selfEitherN() {
  final o = Chain();
  final other = Chain();
  final r = o.putEither(other);
  o.v = source();
  r.put('c20');
  sink(o.v);
}

void selfWrittenAfterN() {
  final o = Chain();
  final p = o.put('c20');
  p.v = source();
  sink(o.v);
}

// what the source says of `this` is held by the result, not by the object the caller passed
void selfParamSourceN() {
  final o = Chain();
  sink(o.tagged());
}

// what the method itself writes is on the object, and so on the result
void selfFilledN() {
  final o = Chain();
  sink(o.filled().v);
}

void selfFilledReceiverN() {
  final o = Chain();
  o.filled();
  sink(o.v);
}
