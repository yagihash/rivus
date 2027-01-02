// An object made by a constructor of the project is a cell of the function that made it when nothing else can hold it, so
// a function that overwrites a field of it takes away what was there (internal/taint/dartobject.go). A function whose name ends in N
// has the finding, one that ends in C has none (the flow would be a false positive). The N cases are the shapes where the
// object may be held or written by something else, or the overwrite is not certain: nothing may be taken away there. A shape that
// the implementation still misses (plainSubN) is also pinned as N for now.
// (cmd/rivus/dart_objoverwrite_test.go)
import 'dart:async';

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

  Future<Chain> putLate(String s) async {
    await Future<void>.delayed(Duration.zero);
    v = s;
    return this;
  }

  Future<Chain> putAfter(Future<void> w, String s) async {
    await w;
    v = s;
    return this;
  }

  dynamic putDynamic(String s) async {
    await Future<void>.delayed(Duration.zero);
    v = s;
    return this;
  }

  Object putObject(String s) async {
    await Future<void>.delayed(Duration.zero);
    v = s;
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

Future<Chain> putTop(Chain c, String s) async {
  await Future<void>.delayed(Duration.zero);
  c.v = s;
  return c;
}

dynamic putDynamicArg(dynamic c, String s) async {
  await Future<void>.delayed(Duration.zero);
  c.v = s;
  return c;
}

// An `async` function returns a future of what it says it returns: a call that is not awaited may not have written yet.
void lateDroppedN() {
  final o = Chain();
  o.v = source();
  o.putLate('c20');
  sink(o.v);
}

void lateHeldN() async {
  final o = Chain();
  o.v = source();
  final f = o.putLate('c20');
  sink(o.v);
  await f;
}

void lateAfterN(Future<void> w) {
  final o = Chain();
  o.v = source();
  o.putAfter(w, 'c20');
  sink(o.v);
}

void lateTopN() {
  final o = Chain();
  o.v = source();
  putTop(o, 'c20');
  sink(o.v);
}

void lateDynamicN() {
  final o = Chain();
  o.v = source();
  o.putDynamic('c20');
  sink(o.v);
}

void lateObjectN() {
  final o = Chain();
  o.v = source();
  o.putObject('c20');
  sink(o.v);
}

void lateDynamicArgN() {
  final o = Chain();
  o.v = source();
  putDynamicArg(o, 'c20');
  sink(o.v);
}

// The awaited call has written, but a call of an `async` function is not taken for an overwrite: the flow is still reported (an N
// for what the implementation does, not for what the program does).
void lateAwaitedN() async {
  final o = Chain();
  o.v = source();
  await o.putLate('c20');
  sink(o.v);
}

class Typed<T> {
  String v = 'c30';

  Typed<T> put(String s) {
    v = s;
    return this;
  }
}

void selfGenericC() {
  final o = Typed<int>();
  o.put(source()).put('c20');
  sink(o.v);
}

// A call of an `async` function that is not awaited has written only what comes before the first place where the function may
// suspend; the rest is written later, so what was there is still read.
class Later {
  String v = 'c30';

  Future<void> late(String s) async {
    await Future<void>.delayed(Duration.zero);
    v = s;
  }

  Future<void> early(String s) async {
    v = s;
    await Future<void>.delayed(Duration.zero);
  }

  Future<void> onFuture(Future<void> w) async {
    await w;
    v = 'c20';
  }

  Future<void> onBranch(Future<void> w) async {
    if (d()) await w;
    v = 'c20';
  }

  Future<void> onStream(Stream<int> events) async {
    await for (final _ in events) {}
    v = 'c20';
  }

  Future<void> onElements(Stream<int> events) async {
    [await for (final e in events) e];
    v = 'c20';
  }

  Future<void> earlyThenLate(String s) async {
    v = 'c20';
    await Future<void>.delayed(Duration.zero);
    v = s;
  }
}

Future<void> lateSet(Later o) async {
  await Future<void>.delayed(Duration.zero);
  o.v = 'c20';
}

Future<void> earlySet(Later o) async {
  o.v = 'c20';
  await Future<void>.delayed(Duration.zero);
}

void lateMethodN() {
  final o = Later();
  o.v = source();
  o.late('c20');
  sink(o.v);
}

void lateUnawaitedN() {
  final o = Later();
  o.v = source();
  unawaited(o.late('c20'));
  sink(o.v);
}

void lateFunctionN() {
  final o = Later();
  o.v = source();
  lateSet(o);
  sink(o.v);
}

void lateOnFutureN(Future<void> w) {
  final o = Later();
  o.v = source();
  o.onFuture(w);
  sink(o.v);
}

void lateOnBranchN(Future<void> w) {
  final o = Later();
  o.v = source();
  o.onBranch(w);
  sink(o.v);
}

void lateOnStreamN(Stream<int> events) {
  final o = Later();
  o.v = source();
  o.onStream(events);
  sink(o.v);
}

void lateOnElementsN(Stream<int> events) {
  final o = Later();
  o.v = source();
  o.onElements(events);
  sink(o.v);
}

void lateAwaitedMethodC() async {
  final o = Later();
  o.v = source();
  await o.late('c20');
  sink(o.v);
}

void lateAwaitedFunctionC() async {
  final o = Later();
  o.v = source();
  await lateSet(o);
  sink(o.v);
}

void lateEarlyMethodC() {
  final o = Later();
  o.v = source();
  o.early('c20');
  sink(o.v);
}

void lateEarlyFunctionC() {
  final o = Later();
  o.v = source();
  earlySet(o);
  sink(o.v);
}

void lateEarlyThenLateC() {
  final o = Later();
  o.v = source();
  o.earlyThenLate('c20');
  sink(o.v);
}

// When what a call writes runs: a write after the suspension of an `async` function that is not awaited, and every write
// of a generator, which runs only when it is iterated, overwrite nothing at the call.
class Timed {
  String v = 'c30';
  String w = '';

  Future<void> twice(String s) async {
    v = 'c20';
    await Future<void>.delayed(Duration.zero);
    v = s;
  }

  Future<void> later(String s) async {
    await Future<void>.delayed(Duration.zero);
    v = s;
  }

  Future<void> writeThenRead() async {
    v = 'c20';
    await Future<void>.delayed(Duration.zero);
    sink(v);
  }

  Future<void> readLaterN() async {
    w = 'c40';
    await Future<void>.delayed(Duration.zero);
    sink(v);
  }

  Future<void> readLaterAwaitedN() async {
    w = 'c40';
    await Future<void>.delayed(Duration.zero);
    sink(v);
  }

  Future<void> readLaterNoWriterC() async {
    w = 'c40';
    await Future<void>.delayed(Duration.zero);
    sink(v);
  }

  Future<void> readAtOnceC() async {
    w = 'c40';
    sink(v);
    await Future<void>.delayed(Duration.zero);
    w = 'c41';
  }

  Iterable<int> gen(String s) sync* {
    v = s;
    yield 1;
  }

  Stream<int> asyncGen(String s) async* {
    v = s;
    yield 1;
  }
}

Iterable<int> genOn(Timed o) sync* {
  o.v = 'c20';
  yield 1;
}

Future<void> twiceOn(Timed o, String s) async {
  o.v = 'c20';
  await Future<void>.delayed(Duration.zero);
  o.v = s;
}

void twiceN() async {
  final o = Timed();
  o.twice(source());
  o.v = 'c10';
  await Future<void>.delayed(Duration.zero);
  sink(o.v);
}

void twiceFunctionN() async {
  final o = Timed();
  twiceOn(o, source());
  o.v = 'c10';
  await Future<void>.delayed(Duration.zero);
  sink(o.v);
}

void twiceAwaitedC() async {
  final o = Timed();
  o.v = source();
  await o.twice('c10');
  sink(o.v);
}

void twiceAtOnceC() {
  final o = Timed();
  o.twice(source());
  o.v = 'c10';
  sink(o.v);
}

// the read is in the function that suspends, and runs after the caller wrote
void writeThenRead() {
  final o = Timed();
  o.writeThenRead();
  o.v = source();
}

// `await f` runs other code with no call of its own
void heldThenAwaitedN() async {
  final o = Timed();
  final f = o.later(source());
  o.v = 'c10';
  await f;
  sink(o.v);
}

void notCalledYetN() {
  final o = Timed();
  o.v = source();
  final it = o.gen('c20');
  sink(o.v);
  it.toList();
}

void notCalledYetAsyncN() async {
  final o = Timed();
  o.v = source();
  final st = o.asyncGen('c20');
  sink(o.v);
  await st.toList();
}

void notCalledYetFunctionN() {
  final o = Timed();
  o.v = source();
  final it = genOn(o);
  sink(o.v);
  it.toList();
}

void iteratedLaterN() {
  final o = Timed();
  final it = o.gen(source());
  o.v = 'c10';
  it.toList();
  sink(o.v);
}

void iteratedByLoopN() {
  final o = Timed();
  final it = o.gen(source());
  o.v = 'c10';
  for (final _ in it) {}
  sink(o.v);
}

void overwrittenAfterIterationC() {
  final o = Timed();
  o.gen(source()).toList();
  o.v = 'c10';
  sink(o.v);
}

// The next two have no flow: what is awaited has written before the read. A future that is held, or given to a function, is
// not followed to its `await`, so the call is taken as not awaited and the flow is reported (an N for what the
// implementation does, not for what the program does).
void waitedN() async {
  final o = Timed();
  o.v = source();
  await Future.wait([o.later('c20')]);
  sink(o.v);
}

void thenN() async {
  final o = Timed();
  o.v = source();
  await o.later('c20').then((_) {});
  sink(o.v);
}

// the late write is made by a call after the suspension, or the unawaited call is made by a function that does not suspend
Future<void> setLater(Timed o, String s) async {
  o.v = 'c20';
  await Future<void>.delayed(Duration.zero);
  o.put(s);
}

void startTwice(Timed o, String s) {
  o.twice(s);
}

extension on Timed {
  void put(String s) {
    v = s;
  }
}

void lateThroughCallN() async {
  final o = Timed();
  setLater(o, source());
  o.v = 'c10';
  await Future<void>.delayed(Duration.zero);
  sink(o.v);
}

void twiceThroughWrapperN() async {
  final o = Timed();
  startTwice(o, source());
  o.v = 'c10';
  await Future<void>.delayed(Duration.zero);
  sink(o.v);
}

// A `yield` of an `async*` body waits as an `await` does, so what an unawaited call writes late is read after it. A `sync*`
// body handles no event at its `yield`.
Stream<int> yieldN() async* {
  final o = Timed();
  o.later(source());
  o.v = 'c10';
  yield 1;
  sink(o.v);
}

Stream<int> yieldStarN() async* {
  final o = Timed();
  o.later(source());
  o.v = 'c10';
  yield* const Stream<int>.empty();
  sink(o.v);
}

// a `yield*` of a value of no known type makes no iteration call: only the suspension says that other code ran
Stream<int> yieldStarDynamicN(dynamic events) async* {
  final o = Timed();
  o.later(source());
  o.v = 'c10';
  yield* events;
  sink(o.v);
}

Stream<int> yieldInAwaitForN(Stream<int> events) async* {
  final o = Timed();
  o.later(source());
  await for (final e in events) {
    o.v = 'c10';
    yield e;
    sink(o.v);
  }
}

Stream<int> yieldStarNoLateC(dynamic events) async* {
  final o = Timed();
  o.v = source();
  o.v = 'c10';
  yield* events;
  sink(o.v);
}

Stream<int> yieldNoLateC() async* {
  final o = Timed();
  o.v = source();
  o.v = 'c10';
  yield 1;
  sink(o.v);
}

Stream<int> yieldAfterAwaitedC() async* {
  final o = Timed();
  await o.later(source());
  o.v = 'c10';
  yield 1;
  sink(o.v);
}

Iterable<int> syncYieldC() sync* {
  final o = Timed();
  o.later(source());
  o.v = 'c10';
  yield 1;
  sink(o.v);
}

// A call that reads after it has suspended reads what an earlier unawaited call writes in the meantime. Each reader writes
// `w` first: only then does the object given to it stay the caller's own.
void startReadLater() {
  final o = Timed();
  o.twice(source());
  o.v = 'c10';
  o.readLaterN();
}

void startReadLaterAwaited() async {
  final o = Timed();
  o.twice(source());
  o.v = 'c10';
  await o.readLaterAwaitedN();
}

void startReadLaterNoWriter() async {
  final o = Timed();
  await o.twice(source());
  o.v = 'c10';
  o.readLaterNoWriterC();
}

void startReadAtOnce() {
  final o = Timed();
  o.twice(source());
  o.v = 'c10';
  o.readAtOnceC();
}

// A method that returns `this` keeps it to itself even when it overwrites nothing of it: the result is the receiver.
class Reg {
  String v = 'c30';
  List<String>? names;
  Reg add(String n) {
    names?.add(n);
    return this;
  }

  Reg setV(String s) {
    v = s;
    return this;
  }

  Reg addOrNew(String n) {
    names?.add(n);
    if (d()) return Reg();
    return this;
  }

  Reg? addOrNull() {
    if (d()) return null;
    return this;
  }

  Reg showN() {
    sink(v);
    return this;
  }

  Reg spawn() {
    Future(() => v = source());
    return this;
  }
}

class Over {
  String v = 'c30';
  Over add(String n) => this;
}

class OverSub extends Over {
  @override
  Over add(String n) => Over();
}

void retSelfOwnC() {
  final r = Reg();
  r.v = source();
  final q = r.add('n');
  q.v = 'c10';
  sink(r.v);
}

void retSelfOwnChainC() {
  final r = Reg();
  final q = r.setV(source()).add('n');
  q.setV('c10');
  sink(q.v);
}

void retSelfOwnCascadeC() {
  final r = Reg()..v = source();
  r.add('n').v = 'c10';
  sink(r.v);
}

void retSelfOwnAcrossStoreC(String s) {
  final r = Reg();
  r.v = s;
  r.add('n').v = 'c10';
  sink(r.v);
}

void retSelfOwnAcrossStart() {
  retSelfOwnAcrossStoreC(source());
}

// the value is stored through the receiver after the result is taken, and read through the result
void retSelfOwnKeptAcrossN(String s) {
  final r = Reg();
  final q = r.add('n');
  r.v = s;
  sink(q.v);
}

void retSelfOwnKeptAcrossStart() {
  retSelfOwnKeptAcrossN(source());
}

void retSelfOwnOrNewN() {
  final r = Reg();
  r.v = source();
  r.addOrNew('n').v = 'c10';
  sink(r.v);
}

void retSelfOwnOrNullN() {
  final r = Reg();
  r.v = source();
  r.addOrNull()?.v = 'c10';
  sink(r.v);
}

void retSelfOwnOverrideN() {
  final Over r = d() ? OverSub() : Over();
  r.v = source();
  r.add('n').v = 'c10';
  sink(r.v);
}

void retSelfOwnSubN() {
  final Over r = OverSub();
  r.v = source();
  r.add('n').v = 'c10';
  sink(r.v);
}

void retSelfOwnLoopN() {
  Reg? prev;
  for (var i = 0; i < 3; i++) {
    final r = Reg();
    r.v = source();
    prev ??= r.add('n');
    prev.v = 'c10';
    sink(r.v);
  }
}

void retSelfOwnThroughN() {
  final r = Reg();
  final q = r.add('n');
  r.v = source();
  sink(q.v);
}

void retSelfOwnRead() {
  final r = Reg();
  r.v = source();
  r.showN().v = 'c10';
}

void retSelfOwnSpawnN() {
  final r = Reg();
  final q = r.spawn();
  q.v = 'c10';
  sink(r.v);
}

// A value written over a string made from that same value, where the value is a parameter: the string holds all of it,
// so the value alone adds no element, and the second write is the one that is read.
void sameValueAfterMadeN(String x) {
  final o = Box();
  o.v = 'zz$x';
  o.v = x;
  sink(o.v);
}

void setValue(Box o, String s) {
  o.v = s;
}

void sameValueByCalleeN(String x) {
  final o = Box();
  setValue(o, 'zz$x');
  setValue(o, x);
  sink(o.v);
}

void constantAfterMadeC(String x) {
  final o = Box();
  o.v = 'zz$x';
  o.v = 'c10';
  sink(o.v);
}

void passSource() {
  sameValueAfterMadeN(source());
  sameValueByCalleeN(source());
  constantAfterMadeC(source());
}
