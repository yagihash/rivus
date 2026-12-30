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

// a value that is not an object is put in the list as the model says
void stringF() {
  final l = <String>[];
  l.add(source());
  sink(l[0]);
}
