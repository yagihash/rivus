// An object that goes into a Future or a Completer and comes out by `await` (or `then`) keeps its fields apart: a
// function that ends in F has a finding, one that ends in C (another field is read) has none. The F functions without
// a C beside them are shapes whose flow must not be lost when the fields are kept apart.
import 'dart:async';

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

// Future.wait has its own move, which does not keep the fields apart: the list that it gives must still carry them.
Future<void> waitF() async {
  final l = await Future.wait([Future.value(P(source(), 'k'))]);
  sink(l[0].a);
}
