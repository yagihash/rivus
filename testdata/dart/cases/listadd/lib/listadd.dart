// What List.add puts in a list keeps its fields apart: a read of another field of an element has no finding, and every use of the
// list that does not name a field still has one. A function whose name ends in F has a finding, one that ends in C has none.
// (cmd/rivus/dart_listadd_test.go)
import 'dart:collection';
import 'dart:convert';

import 'lib.dart';

class D {
  final String a, b;
  D(this.a, this.b);
  @override
  String toString() => '$a$b';
  Map<String, Object?> toJson() => {'a': a, 'b': b};
}

D made() => D(source(), 'x');

void forOtherC() {
  final l = <D>[];
  l.add(made());
  for (final d in l) {
    sink(d.b);
  }
}

void forSameF() {
  final l = <D>[];
  l.add(made());
  for (final d in l) {
    sink(d.a);
  }
}

void indexOtherC() {
  final l = <D>[];
  l.add(made());
  sink(l[0].b);
}

void _push(List<D> l, D d) {
  l.add(d);
}

void pushedOtherC() {
  final l = <D>[];
  _push(l, made());
  for (final d in l) {
    sink(d.b);
  }
}

void pushedSameF() {
  final l = <D>[];
  _push(l, made());
  for (final d in l) {
    sink(d.a);
  }
}

class Repo {
  final rows = <D>[];
  void put(D d) => rows.add(d);
}

void fieldOtherC() {
  final r = Repo();
  r.put(made());
  for (final d in r.rows) {
    sink(d.b);
  }
}

void fieldSameF() {
  final r = Repo();
  r.put(made());
  for (final d in r.rows) {
    sink(d.a);
  }
}

// uses of the list, or of an element as a whole, that read no field
void joinF() {
  final l = <D>[];
  l.add(made());
  sink(l.join(','));
}

void toStringF() {
  final l = <D>[];
  l.add(made());
  sink(l.toString());
}

void interpolateF() {
  final l = <D>[];
  l.add(made());
  sink('$l');
}

void jsonEncodeF() {
  final l = <D>[];
  l.add(made());
  sink(jsonEncode(l));
}

void containsC() {
  final l = <D>[];
  l.add(made());
  sink(l.contains(D('', '')));
}

void firstF() {
  final l = <D>[];
  l.add(made());
  sink(l.first);
}

void wholeF() {
  final l = <D>[];
  l.add(made());
  sink(l);
}

void pushedWholeF() {
  final l = <D>[];
  _push(l, made());
  sink(l);
}

void pushedJoinF() {
  final l = <D>[];
  _push(l, made());
  sink(l.join(','));
}

void fieldWholeF() {
  final r = Repo();
  r.put(made());
  sink(r.rows);
}

void fieldJsonF() {
  final r = Repo();
  r.put(made());
  sink(jsonEncode(r.rows));
}

void toListF() {
  final l = <D>[];
  l.add(made());
  sink(l.toList());
}

void mapF() {
  final l = <D>[];
  l.add(made());
  sink(l.map((d) => d.a).join());
}

void mapOtherC() {
  final l = <D>[];
  l.add(made());
  sink(l.map((d) => d.b).join());
}

void spreadOtherC() {
  final l = <D>[];
  l.add(made());
  for (final d in [...l]) {
    sink(d.b);
  }
}

void insertOtherC() {
  final l = <D>[];
  l.insert(0, made());
  for (final d in l) {
    sink(d.b);
  }
}

void setAddOtherC() {
  final l = <D>{};
  l.add(made());
  for (final d in l) {
    sink(d.b);
  }
}

// the list is reached through another name, a call, a map, another list, a closure or a top-level variable
final _global = <D>[];

void globalF() {
  _global.add(made());
  sink(_global);
}

List<D> _listOf(Repo r) => r.rows;

void returnedListF() {
  final r = Repo();
  _listOf(r).add(made());
  for (final d in r.rows) {
    sink(d.a);
  }
}

void otherNameF() {
  final l = <D>[];
  final m = l;
  m.add(made());
  sink(l.join());
}

void mapValueF() {
  final m = <String, List<D>>{'k': <D>[]};
  m['k']!.add(made());
  sink(m['k']!.join());
}

void putIfAbsentF() {
  final m = <String, List<D>>{};
  m.putIfAbsent('k', () => <D>[]).add(made());
  sink(m);
}

void nestedListF() {
  final ll = <List<D>>[<D>[]];
  ll[0].add(made());
  sink(ll);
}

void closureF() {
  final l = <D>[];
  final put = () => l.add(made());
  put();
  sink(l);
}

void tearOffF() {
  final l = <D>[];
  [made()].forEach(l.add);
  sink(l);
}

void cascadeF() {
  final l = <D>[]..add(made());
  sink(l);
}

void nullAwareF(bool b) {
  final List<D>? l = b ? <D>[] : null;
  l?.add(made());
  sink(l);
}

class Outer {
  final inner = Inner();
}

class Inner {
  final repo = Repo();
}

void deepFieldF() {
  final o = Outer();
  o.inner.repo.rows.add(made());
  sink(o);
}

void _fill(Repo r) {
  r.rows.add(made());
}

void filledF() {
  final r = Repo();
  _fill(r);
  sink(r);
}

void thenReturnedF() {
  sink(_built());
}

List<D> _built() {
  final l = <D>[];
  l.add(made());
  return l;
}

// Set and Queue
void setWholeF() {
  final l = <D>{};
  l.add(made());
  sink(l);
}

void insertWholeF() {
  final l = <D>[];
  l.insert(0, made());
  sink(l.join());
}

void queueOtherC() {
  final l = Queue<D>();
  l.add(made());
  l.addFirst(D('y', 'x'));
  l.addLast(made());
  for (final d in l) {
    sink(d.b);
  }
}

void queueSameF() {
  final l = Queue<D>();
  l.addLast(made());
  for (final d in l) {
    sink(d.a);
  }
}

void queueWholeF() {
  final l = Queue<D>();
  l.addFirst(made());
  sink(l);
}

void queueRemoveF() {
  final l = Queue<D>();
  l.add(made());
  sink(l.removeFirst().a);
}

void removeLastF() {
  final l = <D>[];
  l.add(made());
  sink(l.removeLast().a);
}

// an element read as a type that names no class (Object, dynamic, a type parameter) still is the object that was added
void objectIndexF() {
  final l = <Object>[];
  l.add(made());
  sink((l[0] as D).a);
}

void objectIndexOtherC() {
  final l = <Object>[];
  l.add(made());
  sink((l[0] as D).b);
}

void nullableObjectF() {
  final l = <Object?>[];
  l.add(made());
  sink((l[0] as D).a);
}

void rawListF() {
  final List l = [];
  l.add(made());
  sink((l[0] as D).a);
}

void objectLoopF() {
  final l = <Object>[];
  l.add(made());
  for (final o in l) {
    if (o is D) sink(o.a);
  }
}

void objectLoopOtherC() {
  final l = <Object>[];
  l.add(made());
  for (final o in l) {
    if (o is D) sink(o.b);
  }
}

void objectSwitchF() {
  final l = <Object>[];
  l.add(made());
  final o = l[0];
  switch (o) {
    case D(:final a):
      sink(a);
  }
}

void dynamicIndexF() {
  final l = <dynamic>[];
  l.add(made());
  sink(l[0].a);
}

void dynamicLoopF() {
  final l = <dynamic>[];
  l.add(made());
  for (final o in l) {
    sink(o.a);
  }
}

void objectSetF() {
  final l = <Object>{};
  l.add(made());
  for (final o in l) {
    sink((o as D).a);
  }
}

void objectQueueF() {
  final l = Queue<Object>();
  l.add(made());
  for (final o in l) {
    sink((o as D).a);
  }
}

void objectInsertF() {
  final l = <Object>[];
  l.insert(0, made());
  sink((l[0] as D).a);
}

void objectFirstF() {
  final l = <Object>[];
  l.add(made());
  sink((l.first as D).a);
}

void asDynamicF() {
  final l = <D>[];
  l.add(made());
  final List<dynamic> m = l;
  sink((m[0] as D).a);
}

class Gen<T> {
  final items = <T>[];
  String each(String Function(T) f) {
    var out = '';
    for (final x in items) {
      out += f(x);
    }
    return out;
  }
}

void genericF() {
  final g = Gen<D>();
  g.items.add(made());
  sink(g.each((d) => d.a));
}

T? _lastOf<T>(List<T> items) {
  T? last;
  for (final x in items) {
    last = x;
  }
  return last;
}

void genericFunctionF() {
  final l = <D>[];
  l.add(made());
  sink(_lastOf(l)!.a);
}

void objectParamF() {
  final l = <D>[];
  l.add(made());
  sink(_aOf(l));
}

String _aOf(List<Object> items) {
  var out = '';
  for (final o in items) {
    if (o is D) out += o.a;
  }
  return out;
}

void objectSpreadF() {
  final l = <Object>[];
  l.add(made());
  for (final o in [...l]) {
    sink((o as D).a);
  }
}

void objectMapF() {
  final l = <Object>[];
  l.add(made());
  sink(l.map((o) => (o as D).a).join());
}

void objectToListF() {
  final l = <Object>[];
  l.add(made());
  sink((l.toList()[0] as D).a);
}

void objectRemoveLastF() {
  final l = <Object>[];
  l.add(made());
  sink((l.removeLast() as D).a);
}

void objectElementAtF() {
  final l = <Object>[];
  l.add(made());
  sink((l.elementAt(0) as D).a);
}

void insertSameF() {
  final l = <D>[];
  l.insert(0, made());
  for (final d in l) {
    sink(d.a);
  }
}

void setSameF() {
  final l = <D>{};
  l.add(made());
  for (final d in l) {
    sink(d.a);
  }
}

// an object that is made here and held, or one that holds another
class W {
  final Object inner;
  W(this.inner);
}

void wrappedF() {
  final l = <W>[];
  l.add(W(made()));
  sink((l[0].inner as D).a);
}

void wrappedObjectF() {
  final l = <Object>[];
  l.add(W(made()));
  sink(((l[0] as W).inner as D).a);
}

void _wrapInto(List<Object> l, D d) {
  l.add(W(d));
}

void wrappedParamF() {
  final l = <Object>[];
  _wrapInto(l, made());
  sink(((l[0] as W).inner as D).a);
}

void nestedObjectF() {
  final inner = <Object>[];
  inner.add(made());
  final l = <Object>[];
  l.add(inner);
  sink(((l[0] as List)[0] as D).a);
}

void laterWriteF() {
  final h = Holder();
  final l = <Object>[];
  l.add(h);
  h.d = made();
  sink((l[0] as Holder).d!.a);
}

class Holder {
  D? d;
}

void heldFieldF() {
  final h = Holder()..d = made();
  final l = <Object>[];
  l.add(h.d!);
  sink((l[0] as D).a);
}

void _fillObjects(List<Object> l) {
  l.add(made());
}

void filledObjectF() {
  final l = <Object>[];
  _fillObjects(l);
  sink((l[0] as D).a);
}

// helpers that add their parameter, read as a value of no class
void _put(List<Object> l, Object o) {
  l.add(o);
}

void _putTwice(List<Object> l, Object o) {
  _put(l, o);
}

void putObjectF() {
  final l = <Object>[];
  _putTwice(l, made());
  sink((l[0] as D).a);
}

void putThenFilledF() {
  final h = Holder();
  final l = <Object>[];
  _put(l, h);
  h.d = made();
  sink((l[0] as Holder).d!.a);
}

void filledThenPutF() {
  final h = Holder()..d = made();
  final l = <Object>[];
  _put(l, h);
  sink((l[0] as Holder).d!.a);
}

void _putField(List<Object> l, Holder h) {
  l.add(h.d!);
}

void putFieldF() {
  final l = <Object>[];
  _putField(l, Holder()..d = made());
  sink((l[0] as D).a);
}

void _putString(List<Object> l, String v) {
  l.add(D(v, 'x'));
}

void putMadeF() {
  final l = <Object>[];
  _putString(l, source());
  sink((l[0] as D).a);
}

void putWholeF() {
  final l = <Object>[];
  _put(l, D('y', source()));
  sink(l.join());
}

void repoObjectF() {
  final r = Repo();
  r.put(made());
  final List<Object> m = r.rows;
  sink((m[0] as D).a);
}

class Box {
  Object? o;
}

void _putBox(List<Object> l, Box b) {
  l.add(b.o!);
}

void putBoxF() {
  final b = Box()..o = made();
  final l = <Object>[];
  _putBox(l, b);
  sink((l[0] as D).a);
}

// a value that is not an object is put in the list as the model says
void stringF() {
  final l = <String>[];
  l.add(source());
  sink(l[0]);
}
