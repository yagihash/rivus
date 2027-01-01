// What `await` gives, put straight into a field or an element, without a variable of its own. A function whose name ends in F
// has a flow that is found; C reads the field that the value was not put in. (cmd/rivus/dart_await_test.go)
import 'dart:async';

import 'lib.dart';

class P {
  String a;
  String b;
  P(this.a, this.b);
}

class H {
  P? o;
  List<String> qs = [];
  Future<P>? pending;
  Future<List<String>>? pendingList;
}

class Box {
  P p;
  Box(this.p);
}

Future<List<String>> strings(String s) async => [s];
Future<P> make(String s) async => P(s, 'k');
FutureOr<P> makeNow(String s) => P(s, 'k');
Future<P> returnsAwait(String s) async {
  return await make(s);
}

Future<P> returnsFuture(String s) => make(s);
Future<T> same<T>(T x) async => x;
Future<void> put(H h, String s) async {
  h.o = await make(s);
}

void readA(H h) {
  sink(h.o!.a);
}

void readB(H h) {
  sink(h.o!.b);
}

Future<void> listF() async {
  final h = H();
  h.qs = await strings(source());
  sink(h.qs[0]);
}

Future<void> fieldF() async {
  final h = H();
  h.o = await make(source());
  sink(h.o!.a);
}

Future<void> fieldC() async {
  final h = H();
  h.o = await make(source());
  sink(h.o!.b);
}

Future<void> literalF() async {
  final l = [await make(source())];
  sink(l[0].a);
}

Future<void> literalC() async {
  final l = [await make(source())];
  sink(l[0].b);
}

Future<void> mapLiteralF() async {
  final m = {'k': await make(source())};
  sink(m['k']!.a);
}

Future<void> recordF() async {
  final r = (await make(source()), 1);
  sink(r.$1.a);
}

Future<void> valueF() async {
  final h = H();
  h.o = await Future.value(P(source(), 'k'));
  sink(h.o!.a);
}

Future<void> valueC() async {
  final h = H();
  h.o = await Future.value(P(source(), 'k'));
  sink(h.o!.b);
}

Future<void> variableF() async {
  final h = H();
  final f = make(source());
  h.o = await f;
  sink(h.o!.a);
}

Future<void> variableC() async {
  final h = H();
  final f = make(source());
  h.o = await f;
  sink(h.o!.b);
}

Future<void> fieldOfFutureF() async {
  final h = H();
  h.pending = make(source());
  h.o = await h.pending!;
  sink(h.o!.a);
}

Future<void> conditionalF() async {
  final h = H();
  h.o = await (h.qs.isEmpty ? make(source()) : make('z'));
  sink(h.o!.a);
}

Future<void> futureOrF() async {
  final h = H();
  h.o = await makeNow(source());
  sink(h.o!.a);
}

Future<void> genericF() async {
  final h = H();
  h.o = await same(P(source(), 'k'));
  sink(h.o!.a);
}

Future<void> cascadeF() async {
  final h = H()..o = await make(source());
  sink(h.o!.a);
}

Future<void> constructorF() async {
  sink(Box(await make(source())).p.a);
}

Future<void> returnsAwaitF() async {
  final h = H();
  h.o = await returnsAwait(source());
  sink(h.o!.a);
}

Future<void> returnsAwaitC() async {
  final h = H();
  h.o = await returnsAwait(source());
  sink(h.o!.b);
}

Future<void> returnsFutureF() async {
  final h = H();
  h.o = await returnsFuture(source());
  sink(h.o!.a);
}

Future<void> acrossF() async {
  final h = H();
  await put(h, source());
  readA(h);
}

Future<void> acrossC() async {
  final h = H();
  await put(h, source());
  readB(h);
}

// what the type does not say stays as it was
Future<void> dynamicF() async {
  final h = H();
  dynamic d = make(source());
  h.o = await d;
  sink(h.o!.a);
}

Future<void> notAFutureF() async {
  final h = H();
  h.o = await P(source(), 'k');
  sink(h.o!.a);
}

// the value of an assignment that is waited for is also what the assignment has stored
Future<void> assignedF() async {
  final h = H();
  await (h.pending = make(source()));
  sink((await h.pending!).a);
}

Future<void> assignedC() async {
  final h = H();
  await (h.pending = make(source()));
  sink((await h.pending!).b);
}

Future<void> assignedListF() async {
  final h = H();
  await (h.pendingList = strings(source()));
  sink((await h.pendingList!)[0]);
}

Future<void> assignedElementF() async {
  final m = <String, Future<P>>{};
  await (m['k'] = make(source()));
  sink((await m['k']!).a);
}

// a write through what was waited for is seen through the Future
Future<void> writtenThroughF() async {
  final f = make('z');
  (await f).a = source();
  sink((await f).a);
}

Future<void> writtenThroughC() async {
  final f = make('z');
  (await f).a = source();
  sink((await f).b);
}

Future<void> writtenThroughVariableF() async {
  final f = make('z');
  final x = await f;
  x.a = source();
  sink((await f).a);
}

Future<void> writtenThroughListF() async {
  final f = strings('z');
  (await f).add(source());
  sink((await f)[0]);
}

Future<void> listOfFuturesF() async {
  final h = H();
  final fs = [make(source())];
  h.o = await fs[0];
  sink(h.o!.a);
}

// a Future whose type argument names no class (a type parameter, dynamic, Object) is read and written where a Future of a
// class is
class Cell<T> {
  Future<T>? f;
  Map<String, Future<T>> m = {};
  List<Future<T>> l = [];
  void set(Future<T> x) {
    f = x;
  }

  Future<T> get() => f!;
  void put(String k, Future<T> x) {
    m[k] = x;
  }

  void setFirst(Future<T> x) {
    l.add(x);
  }
}

class Sub extends Cell<P> {}

class Untyped {
  Future<dynamic>? f;
  Future<Object>? o;
  Map<String, Future<dynamic>> m = {};
}

Future<void> genericStoredInsideF() async {
  final c = Cell<P>();
  c.set(make(source()));
  sink((await c.f!).a);
}

Future<void> genericStoredInsideC() async {
  final c = Cell<P>();
  c.set(make(source()));
  sink((await c.f!).b);
}

Future<void> genericReadInsideF() async {
  final c = Cell<P>();
  c.f = make(source());
  sink((await c.get()).a);
}

Future<void> genericReadInsideC() async {
  final c = Cell<P>();
  c.f = make(source());
  sink((await c.get()).b);
}

Future<void> genericListValueF() async {
  final c = Cell<List<String>>();
  c.set(strings(source()));
  sink((await c.f!)[0]);
}

Future<void> genericSubclassF() async {
  final c = Sub();
  c.set(make(source()));
  sink((await c.f!).a);
}

Future<void> genericMapF() async {
  final c = Cell<P>();
  c.put('k', make(source()));
  sink((await c.m['k']!).a);
}

Future<void> genericElementF() async {
  final c = Cell<P>();
  c.setFirst(make(source()));
  sink((await c.l[0]).a);
}

Future<void> dynamicFieldF() async {
  final d = Untyped();
  d.f = make(source());
  final P p = await d.f!;
  sink(p.a);
}

Future<void> dynamicFieldC() async {
  final d = Untyped();
  d.f = make(source());
  final P p = await d.f!;
  sink(p.b);
}

Future<void> objectFieldF() async {
  final d = Untyped();
  d.o = make(source());
  sink(((await d.o!) as P).a);
}

Future<void> dynamicMapF() async {
  final d = Untyped();
  d.m['k'] = make(source());
  final P p = await d.m['k']!;
  sink(p.a);
}

Future<void> dynamicElementF() async {
  final fs = <Future<dynamic>>[make(source())];
  final P p = await fs[0];
  sink(p.a);
}

Future<void> dynamicParameterF() async {
  final d = Untyped();
  keep(d, make(source()));
  final P p = await d.f!;
  sink(p.a);
}

void keep(Untyped d, Future<dynamic> x) {
  d.f = x;
}

// the element that a loop reads says that it is a Future of no class too
Future<void> loopF() async {
  for (final f in <Future<dynamic>>[make(source())]) {
    final P p = await f;
    sink(p.a);
  }
}

Future<void> loopC() async {
  for (final f in <Future<dynamic>>[make(source())]) {
    final P p = await f;
    sink(p.b);
  }
}

Future<void> eachObject(List<Future<Object>> l) async {
  for (final f in l) {
    sink(((await f) as P).a);
  }
}

Future<void> loopParameterF() async {
  await eachObject([make(source())]);
}

Future<void> eachGeneric<T>(List<Future<T>> l) async {
  for (final f in l) {
    sink(((await f) as P).a);
  }
}

Future<void> loopGenericF() async {
  await eachGeneric<P>([make(source())]);
}

Stream<Future<P>> pendingOnes(List<Future<P>> l) async* {
  yield l[0];
}

Future<void> awaitForF() async {
  await for (final f in pendingOnes([make(source())])) {
    sink((await f).a);
  }
}

Future<void> awaitForC() async {
  await for (final f in pendingOnes([make(source())])) {
    sink((await f).b);
  }
}

Future<void> each<T>(List<T> l, void Function(T) cb) async {
  for (final x in l) {
    cb(x);
  }
}

Future<void> eachCallbackF() async {
  await each([make(source())], (x) async {
    sink((await x).a);
  });
}

Future<void> eachCallbackC() async {
  await each([make(source())], (x) async {
    sink((await x).b);
  });
}

Future<void> eachBounded<F extends Future<dynamic>>(List<F> l) async {
  for (final x in l) {
    sink(((await x) as P).a);
  }
}

Future<void> loopBoundedF() async {
  await eachBounded([make(source())]);
}
