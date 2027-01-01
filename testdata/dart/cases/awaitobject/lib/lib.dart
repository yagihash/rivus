// An object that goes into a Future or a Completer and comes out by `await` (or `then`) keeps its fields apart: a
// function that ends in F has a finding, one that ends in C (another field is read) has none. The F functions without
// a C beside them are shapes whose flow must not be lost when the fields are kept apart.
import 'dart:async';
import 'dart:collection';

String source() => '';
void sink(Object? v) {}

class P {
  P(this.a, this.b);
  String a;
  String b;
}

class Box<T> {
  Box(this.t);
  T t;
}

class Holder {
  final done = Completer<P>();
  void put(P p) => done.complete(p);
  Future<P> get() => done.future;
}

P make(String s) => P(s, 'k');
Future<P> makeAsync(String s) async => P(s, 'k');
Future<T> wrap<T>(T x) => Future.value(x);
void fill(Completer<P> c, P p) => c.complete(p);

Future<void> valueF() async {
  final o = P(source(), 'k');
  final q = await Future.value(o);
  sink(q.a);
}

Future<void> valueC() async {
  final o = P(source(), 'k');
  final q = await Future.value(o);
  sink(q.b);
}

Future<void> thenF() async {
  final o = P(source(), 'k');
  await Future.value(o).then((q) {
    sink(q.a);
  });
}

Future<void> thenC() async {
  final o = P(source(), 'k');
  await Future.value(o).then((q) {
    sink(q.b);
  });
}

Future<void> completerF() async {
  final c = Completer<P>();
  c.complete(P(source(), 'k'));
  final q = await c.future;
  sink(q.a);
}

Future<void> completerC() async {
  final c = Completer<P>();
  c.complete(P(source(), 'k'));
  final q = await c.future;
  sink(q.b);
}

Future<void> earlyFutureF() async {
  final c = Completer<P>();
  final f = c.future;
  c.complete(P(source(), 'k'));
  sink((await f).a);
}

Future<void> earlyFutureC() async {
  final c = Completer<P>();
  final f = c.future;
  c.complete(P(source(), 'k'));
  sink((await f).b);
}

Future<void> filledF() async {
  final c = Completer<P>();
  fill(c, P(source(), 'k'));
  sink((await c.future).a);
}

Future<void> filledC() async {
  final c = Completer<P>();
  fill(c, P(source(), 'k'));
  sink((await c.future).b);
}

Future<void> heldF() async {
  final h = Holder();
  h.put(P(source(), 'k'));
  sink((await h.get()).a);
}

Future<void> heldC() async {
  final h = Holder();
  h.put(P(source(), 'k'));
  sink((await h.get()).b);
}

Future<void> writtenBeforeF() async {
  final o = P('k', 'k');
  final f = Future.value(o);
  o.a = source();
  sink((await f).a);
}

Future<void> writtenAfterF() async {
  final q = await Future.value(P('k', 'k'));
  q.a = source();
  sink(q.a);
}

Future<void> stringF() async {
  sink(await Future.value(source()));
}

Future<void> inListF() async {
  final q = await Future.value([make(source())]);
  sink(q[0].a);
}

Future<void> futureInListF() async {
  final q = await Future.value([makeAsync(source())]);
  sink((await q[0]).a);
}

Future<void> completedListF() async {
  final c = Completer<List<Future<P>>>();
  c.complete([Future.value(make(source()))]);
  sink((await (await c.future)[0]).a);
}

Future<void> futureOfFutureF() async {
  final q = await Future.value(makeAsync(source()));
  sink(q.a);
}

Future<void> completedWithFutureF() async {
  final c = Completer<P>();
  c.complete(makeAsync(source()));
  sink((await c.future).a);
}

Future<void> genericF() async {
  sink((await wrap(P(source(), 'k'))).a);
}

Future<void> genericListF() async {
  sink((await (await wrap([makeAsync(source())]))[0]).a);
}

Future<void> dynamicF() async {
  dynamic o = makeAsync(source());
  final q = await Future.value(o);
  sink(q.a);
}

Future<void> deepF() async {
  sink((await Future.value(Box(Box(Box(Box(P(source(), 'k'))))))).t.t.t.t.a);
}

// Each element of the list that Future.wait gives is what one of the futures that it was given holds, with its fields
// apart: whether the futures are in a literal, a variable, or an Iterable that builds them as it is read.
Future<void> waitF() async {
  final l = await Future.wait([Future.value(P(source(), 'k'))]);
  sink(l[0].a);
}

class Kept {
  List<P> ps = [];
}

// An Iterable that holds what its elements are made of in a field of its own.
class Makers extends IterableBase<Future<P>> {
  Makers(this.s);
  final String s;
  @override
  Iterator<Future<P>> get iterator => [makeAsync(s)].iterator;
}

Future<void> waitCustomF() async {
  final l = await Future.wait(Makers(source()));
  sink(l[0].a);
}

// A class of the project that is a Future itself, and holds what it gives in a field: the future it stands for, the value
// itself, or a field of its superclass.
class Delegating<T> implements Future<T> {
  Delegating(this.inner);
  final Future<T> inner;
  @override
  dynamic noSuchMethod(Invocation i) => null;
  @override
  Future<R> then<R>(FutureOr<R> Function(T) f, {Function? onError}) => inner.then(f, onError: onError);
}

class Ready<T> implements Future<T> {
  Ready(this._value);
  final T _value;
  @override
  dynamic noSuchMethod(Invocation i) => null;
  @override
  Future<R> then<R>(FutureOr<R> Function(T) f, {Function? onError}) => Future.value(f(_value));
}

class Holding<T> {
  Holding(this.held);
  final Future<T> held;
}

class Inheriting<T> extends Holding<T> implements Future<T> {
  Inheriting(super.held);
  @override
  dynamic noSuchMethod(Invocation i) => null;
  @override
  Future<R> then<R>(FutureOr<R> Function(T) f, {Function? onError}) => held.then(f, onError: onError);
}

Future<List<P>> waitAll(Iterable<Future<P>> futures) => Future.wait(futures);

Future<P> within(Future<P> f) => f.timeout(const Duration(seconds: 1));

Future<List<P>> waitTwo(Future<P> x, Future<P> y) => Future.wait([x, y]);

Future<List<P>> waitSpread(List<Future<P>> futures) => Future.wait([...futures]);

Future<void> waitDelegatingF() async {
  final l = await Future.wait([Delegating(makeAsync(source()))]);
  sink(l[0].a);
}

Future<void> waitReadyF() async {
  final l = await Future.wait([Ready(P(source(), 'k'))]);
  sink(l[0].a);
}

Future<void> waitInheritingF() async {
  final l = await Future.wait([Inheriting(makeAsync(source()))]);
  sink(l[0].a);
}

Future<void> waitDelegatingThroughF() async {
  final l = await waitAll([Delegating(makeAsync(source()))]);
  sink(l[0].a);
}

Future<void> waitDelegatingListedF() async {
  final l = await waitTwo(Delegating(makeAsync(source())), makeAsync('k'));
  sink(l[0].a);
}

Future<void> waitDelegatingSpreadF() async {
  final l = await waitSpread([Delegating(makeAsync(source()))]);
  sink(l[0].a);
}

Future<void> waitCustomThroughF() async {
  final l = await waitAll(Makers(source()));
  sink(l[0].a);
}

Future<void> timeoutDelegatingThroughF() async {
  final q = await within(Delegating(makeAsync(source())));
  sink(q.a);
}

Future<void> waitLitF() async {
  final l = await Future.wait([makeAsync(source())]);
  sink(l[0].a);
}

Future<void> waitLitC() async {
  final l = await Future.wait([makeAsync(source())]);
  sink(l[0].b);
}

Future<void> waitVarF() async {
  final fs = [makeAsync(source())];
  final l = await Future.wait(fs);
  sink(l[0].a);
}

Future<void> waitVarC() async {
  final fs = [makeAsync(source())];
  final l = await Future.wait(fs);
  sink(l[0].b);
}

Future<void> waitForF() async {
  for (final x in await Future.wait([makeAsync(source())])) {
    sink(x.a);
  }
}

Future<void> waitForC() async {
  for (final x in await Future.wait([makeAsync(source())])) {
    sink(x.b);
  }
}

Future<void> waitMapF() async {
  final items = [source()];
  final l = await Future.wait(items.map(makeAsync));
  sink(l.first.a);
}

Future<void> waitMapC() async {
  final items = [source()];
  final l = await Future.wait(items.map(makeAsync));
  sink(l.first.b);
}

Future<void> waitGenF() async {
  final l = await Future.wait(List.generate(2, (i) => makeAsync(source())));
  sink(l[0].a);
}

Future<void> waitGenC() async {
  final l = await Future.wait(List.generate(2, (i) => makeAsync(source())));
  sink(l[0].b);
}

Future<void> waitFieldF() async {
  final k = Kept();
  k.ps = await Future.wait([makeAsync(source())]);
  sink(k.ps[0].a);
}

Future<void> waitFieldC() async {
  final k = Kept();
  k.ps = await Future.wait([makeAsync(source())]);
  sink(k.ps[0].b);
}

Future<void> timeoutF() async {
  final q = await makeAsync(source()).timeout(const Duration(seconds: 1));
  sink(q.a);
}

Future<void> timeoutC() async {
  final q = await makeAsync(source()).timeout(const Duration(seconds: 1));
  sink(q.b);
}

Future<void> catchErrorF() async {
  final q = await makeAsync(source()).catchError((Object e) => make('k'));
  sink(q.a);
}

Future<void> catchErrorC() async {
  final q = await makeAsync(source()).catchError((Object e) => make('k'));
  sink(q.b);
}

Future<void> whenCompleteF() async {
  final q = await makeAsync(source()).whenComplete(() {});
  sink(q.a);
}

Future<void> whenCompleteC() async {
  final q = await makeAsync(source()).whenComplete(() {});
  sink(q.b);
}

Future<void> waitWrittenF() async {
  final o = P('k', 'k');
  final l = await Future.wait([Future.value(o)]);
  o.a = source();
  sink(l[0].a);
}
