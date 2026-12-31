// The fields of the elements stay apart where a member hands out an element of a collection or copies its elements: a function
// whose name ends in F has a finding, one that ends in C has none. (cmd/rivus/dart_elemread_test.go)
import 'dart:collection';
import 'dart:convert';
import 'lib.dart';

class R {
  String a, b;
  R(this.a, this.b);
  @override
  String toString() => '$a$b';
}
R made() => R(source(), 'x');
Iterable<R> gen() sync* { yield made(); }

void firstOtherC() {
  final l = [made()];
  sink(l.first.b);
}

void firstSameF() {
  final l = [made()];
  sink(l.first.a);
}

void firstWholeF() {
  final l = [made()];
  sink(l.first);
}

void firstTaintedF() {
  final l = jsonDecode(source()) as List<R>;
  sink(l.first.b);
}

void lastOtherC() {
  final l = [made()];
  sink(l.last.b);
}

void lastSameF() {
  final l = [made()];
  sink(l.last.a);
}

void lastWholeF() {
  final l = [made()];
  sink(l.last);
}

void lastTaintedF() {
  final l = jsonDecode(source()) as List<R>;
  sink(l.last.b);
}

void singleOtherC() {
  final l = [made()];
  sink(l.single.b);
}

void singleSameF() {
  final l = [made()];
  sink(l.single.a);
}

void singleWholeF() {
  final l = [made()];
  sink(l.single);
}

void singleTaintedF() {
  final l = jsonDecode(source()) as List<R>;
  sink(l.single.b);
}

void elementAtOtherC() {
  final l = [made()];
  sink(l.elementAt(0).b);
}

void elementAtSameF() {
  final l = [made()];
  sink(l.elementAt(0).a);
}

void elementAtWholeF() {
  final l = [made()];
  sink(l.elementAt(0));
}

void elementAtTaintedF() {
  final l = jsonDecode(source()) as List<R>;
  sink(l.elementAt(0).b);
}

void firstWhereOtherC() {
  final l = [made()];
  sink(l.firstWhere((e) => true).b);
}

void firstWhereSameF() {
  final l = [made()];
  sink(l.firstWhere((e) => true).a);
}

void firstWhereWholeF() {
  final l = [made()];
  sink(l.firstWhere((e) => true));
}

void firstWhereTaintedF() {
  final l = jsonDecode(source()) as List<R>;
  sink(l.firstWhere((e) => true).b);
}

void lastWhereOtherC() {
  final l = [made()];
  sink(l.lastWhere((e) => true).b);
}

void lastWhereSameF() {
  final l = [made()];
  sink(l.lastWhere((e) => true).a);
}

void lastWhereWholeF() {
  final l = [made()];
  sink(l.lastWhere((e) => true));
}

void lastWhereTaintedF() {
  final l = jsonDecode(source()) as List<R>;
  sink(l.lastWhere((e) => true).b);
}

void singleWhereOtherC() {
  final l = [made()];
  sink(l.singleWhere((e) => true).b);
}

void singleWhereSameF() {
  final l = [made()];
  sink(l.singleWhere((e) => true).a);
}

void singleWhereWholeF() {
  final l = [made()];
  sink(l.singleWhere((e) => true));
}

void singleWhereTaintedF() {
  final l = jsonDecode(source()) as List<R>;
  sink(l.singleWhere((e) => true).b);
}

void whereFirstOtherC() {
  final l = [made()];
  sink(l.where((e) => true).first.b);
}

void whereFirstSameF() {
  final l = [made()];
  sink(l.where((e) => true).first.a);
}

void whereFirstWholeF() {
  final l = [made()];
  sink(l.where((e) => true).first);
}

void whereFirstTaintedF() {
  final l = jsonDecode(source()) as List<R>;
  sink(l.where((e) => true).first.b);
}

void toListIndexOtherC() {
  final l = [made()];
  sink(l.toList()[0].b);
}

void toListIndexSameF() {
  final l = [made()];
  sink(l.toList()[0].a);
}

void toListIndexWholeF() {
  final l = [made()];
  sink(l.toList()[0]);
}

void toListIndexTaintedF() {
  final l = jsonDecode(source()) as List<R>;
  sink(l.toList()[0].b);
}

void firstOrNullOtherC() {
  final l = [made()];
  sink(l.firstOrNull!.b);
}

void firstOrNullSameF() {
  final l = [made()];
  sink(l.firstOrNull!.a);
}

void firstOrNullWholeF() {
  final l = [made()];
  sink(l.firstOrNull!);
}

void firstOrNullTaintedF() {
  final l = jsonDecode(source()) as List<R>;
  sink(l.firstOrNull!.b);
}

void lastOrNullOtherC() {
  final l = [made()];
  sink(l.lastOrNull!.b);
}

void lastOrNullSameF() {
  final l = [made()];
  sink(l.lastOrNull!.a);
}

void lastOrNullWholeF() {
  final l = [made()];
  sink(l.lastOrNull!);
}

void lastOrNullTaintedF() {
  final l = jsonDecode(source()) as List<R>;
  sink(l.lastOrNull!.b);
}

void singleOrNullOtherC() {
  final l = [made()];
  sink(l.singleOrNull!.b);
}

void singleOrNullSameF() {
  final l = [made()];
  sink(l.singleOrNull!.a);
}

void singleOrNullWholeF() {
  final l = [made()];
  sink(l.singleOrNull!);
}

void singleOrNullTaintedF() {
  final l = jsonDecode(source()) as List<R>;
  sink(l.singleOrNull!.b);
}

void elementAtOrNullOtherC() {
  final l = [made()];
  sink(l.elementAtOrNull(0)!.b);
}

void elementAtOrNullSameF() {
  final l = [made()];
  sink(l.elementAtOrNull(0)!.a);
}

void elementAtOrNullWholeF() {
  final l = [made()];
  sink(l.elementAtOrNull(0)!);
}

void elementAtOrNullTaintedF() {
  final l = jsonDecode(source()) as List<R>;
  sink(l.elementAtOrNull(0)!.b);
}

void valuesFirstSameF() {
  final m = <String, R>{'k': made()};
  sink(m.values.first.a);
}

void valuesFirstWholeF() {
  final m = <String, R>{'k': made()};
  sink(m.values.first);
}

void valuesFirstTaintedF() {
  final m = jsonDecode(source()) as Map<String, R>;
  sink(m.values.first.b);
}

void listOfOtherC() {
  final l = [made()];
  sink(List<R>.of(l)[0].b);
}

void listOfSameF() {
  final l = [made()];
  sink(List<R>.of(l)[0].a);
}

void listOfWholeF() {
  final l = [made()];
  sink(List<R>.of(l)[0]);
}

void listOfTaintedF() {
  final l = jsonDecode(source()) as List<R>;
  sink(List<R>.of(l)[0].b);
}

void listFromOtherC() {
  final l = [made()];
  sink(List<R>.from(l)[0].b);
}

void listFromSameF() {
  final l = [made()];
  sink(List<R>.from(l)[0].a);
}

void listFromWholeF() {
  final l = [made()];
  sink(List<R>.from(l)[0]);
}

void listFromTaintedF() {
  final l = jsonDecode(source()) as List<R>;
  sink(List<R>.from(l)[0].b);
}

void toSetFirstOtherC() {
  final l = [made()];
  sink(l.toSet().first.b);
}

void toSetFirstSameF() {
  final l = [made()];
  sink(l.toSet().first.a);
}

void toSetFirstWholeF() {
  final l = [made()];
  sink(l.toSet().first);
}

void toSetFirstTaintedF() {
  final l = jsonDecode(source()) as List<R>;
  sink(l.toSet().first.b);
}

void indexOtherC() {
  final l = [made()];
  sink(l[0].b);
}

void indexSameF() {
  final l = [made()];
  sink(l[0].a);
}

void indexWholeF() {
  final l = [made()];
  sink(l[0]);
}

void indexTaintedF() {
  final l = jsonDecode(source()) as List<R>;
  sink(l[0].b);
}

void removeLastOtherC() {
  final l = [made()];
  sink(l.removeLast().b);
}

void removeLastSameF() {
  final l = [made()];
  sink(l.removeLast().a);
}

void removeLastWholeF() {
  final l = [made()];
  sink(l.removeLast());
}

void removeLastTaintedF() {
  final l = jsonDecode(source()) as List<R>;
  sink(l.removeLast().b);
}

void reduceOtherC() {
  final l = [made()];
  sink(l.reduce((a, b) => a).b);
}

void reduceSameF() {
  final l = [made()];
  sink(l.reduce((a, b) => a).a);
}

void reduceWholeF() {
  final l = [made()];
  sink(l.reduce((a, b) => a));
}

void reduceTaintedF() {
  final l = jsonDecode(source()) as List<R>;
  sink(l.reduce((a, b) => a).b);
}

void takeFirstOtherC() {
  final l = [made()];
  sink(l.take(1).first.b);
}

void takeFirstSameF() {
  final l = [made()];
  sink(l.take(1).first.a);
}

void takeFirstWholeF() {
  final l = [made()];
  sink(l.take(1).first);
}

void takeFirstTaintedF() {
  final l = jsonDecode(source()) as List<R>;
  sink(l.take(1).first.b);
}

void skipFirstOtherC() {
  final l = [made()];
  sink(l.skip(0).first.b);
}

void skipFirstSameF() {
  final l = [made()];
  sink(l.skip(0).first.a);
}

void skipFirstWholeF() {
  final l = [made()];
  sink(l.skip(0).first);
}

void skipFirstTaintedF() {
  final l = jsonDecode(source()) as List<R>;
  sink(l.skip(0).first.b);
}

void reversedFirstOtherC() {
  final l = [made()];
  sink(l.reversed.first.b);
}

void reversedFirstSameF() {
  final l = [made()];
  sink(l.reversed.first.a);
}

void reversedFirstWholeF() {
  final l = [made()];
  sink(l.reversed.first);
}

void reversedFirstTaintedF() {
  final l = jsonDecode(source()) as List<R>;
  sink(l.reversed.first.b);
}

void sublistOtherC() {
  final l = [made()];
  sink(l.sublist(0)[0].b);
}

void sublistSameF() {
  final l = [made()];
  sink(l.sublist(0)[0].a);
}

void sublistWholeF() {
  final l = [made()];
  sink(l.sublist(0)[0]);
}

void sublistTaintedF() {
  final l = jsonDecode(source()) as List<R>;
  sink(l.sublist(0)[0].b);
}

void iterFirstOtherC() {
  final Iterable<R> it = [made()];
  sink(it.first.b);
}

void iterFirstSameF() {
  final Iterable<R> it = [made()];
  sink(it.first.a);
}

void iterFirstWholeF() {
  final Iterable<R> it = [made()];
  sink(it.first);
}

void iterFirstTaintedF() {
  final it = jsonDecode(source()) as Iterable<R>;
  sink(it.first.b);
}

void setFirstOtherC() {
  final s = <R>{made()};
  sink(s.first.b);
}

void setFirstSameF() {
  final s = <R>{made()};
  sink(s.first.a);
}

void setFirstWholeF() {
  final s = <R>{made()};
  sink(s.first);
}

void setFirstTaintedF() {
  final s = jsonDecode(source()) as Set<R>;
  sink(s.first.b);
}

void whereTypeOtherC() {
  final l = [made()];
  sink(l.whereType<R>().first.b);
}

void whereTypeSameF() {
  final l = [made()];
  sink(l.whereType<R>().first.a);
}

void whereTypeWholeF() {
  final l = [made()];
  sink(l.whereType<R>().first);
}

void whereTypeTaintedF() {
  final l = jsonDecode(source()) as List<R>;
  sink(l.whereType<R>().first.b);
}

void mapFirstOtherC() {
  final l = [made()];
  sink(l.map((e) => e).first.b);
}

void mapFirstSameF() {
  final l = [made()];
  sink(l.map((e) => e).first.a);
}

void mapFirstWholeF() {
  final l = [made()];
  sink(l.map((e) => e).first);
}

void mapFirstTaintedF() {
  final l = jsonDecode(source()) as List<R>;
  sink(l.map((e) => e).first.b);
}

void genFirstOtherC() {
  sink(gen().first.b);
}

void genFirstSameF() {
  sink(gen().first.a);
}

void genFirstWholeF() {
  sink(gen().first);
}

void ofLoopOtherC() {
  final l = [made()];
  final c = List<R>.of(l);
  for (final e in c) {
    sink(e.b);
  }
}

void ofLoopSameF() {
  final l = [made()];
  final c = List<R>.of(l);
  for (final e in c) {
    sink(e.a);
  }
}

void ofLoopWholeF() {
  final l = [made()];
  final c = List<R>.of(l);
  for (final e in c) {
    sink(e);
  }
}

void ofContainerF() {
  final l = [made()];
  sink(List<R>.of(l));
}

void ofLoopTaintedF() {
  final l = jsonDecode(source()) as List<R>;
  for (final e in List<R>.of(l)) {
    sink(e.b);
  }
}

void fromLoopOtherC() {
  final l = [made()];
  final c = List<R>.from(l);
  for (final e in c) {
    sink(e.b);
  }
}

void fromLoopSameF() {
  final l = [made()];
  final c = List<R>.from(l);
  for (final e in c) {
    sink(e.a);
  }
}

void fromLoopWholeF() {
  final l = [made()];
  final c = List<R>.from(l);
  for (final e in c) {
    sink(e);
  }
}

void fromContainerF() {
  final l = [made()];
  sink(List<R>.from(l));
}

void fromLoopTaintedF() {
  final l = jsonDecode(source()) as List<R>;
  for (final e in List<R>.from(l)) {
    sink(e.b);
  }
}

void toListLoopOtherC() {
  final l = [made()];
  final c = l.toList();
  for (final e in c) {
    sink(e.b);
  }
}

void toListLoopSameF() {
  final l = [made()];
  final c = l.toList();
  for (final e in c) {
    sink(e.a);
  }
}

void toListLoopWholeF() {
  final l = [made()];
  final c = l.toList();
  for (final e in c) {
    sink(e);
  }
}

void toListContainerF() {
  final l = [made()];
  sink(l.toList());
}

void toListLoopTaintedF() {
  final l = jsonDecode(source()) as List<R>;
  for (final e in l.toList()) {
    sink(e.b);
  }
}

void whereLoopOtherC() {
  final l = [made()];
  final c = l.where((e) => true);
  for (final e in c) {
    sink(e.b);
  }
}

void whereLoopSameF() {
  final l = [made()];
  final c = l.where((e) => true);
  for (final e in c) {
    sink(e.a);
  }
}

void whereLoopWholeF() {
  final l = [made()];
  final c = l.where((e) => true);
  for (final e in c) {
    sink(e);
  }
}

void whereContainerF() {
  final l = [made()];
  sink(l.where((e) => true));
}

void whereLoopTaintedF() {
  final l = jsonDecode(source()) as List<R>;
  for (final e in l.where((e) => true)) {
    sink(e.b);
  }
}

void toSetLoopOtherC() {
  final l = [made()];
  final c = l.toSet();
  for (final e in c) {
    sink(e.b);
  }
}

void toSetLoopSameF() {
  final l = [made()];
  final c = l.toSet();
  for (final e in c) {
    sink(e.a);
  }
}

void toSetLoopWholeF() {
  final l = [made()];
  final c = l.toSet();
  for (final e in c) {
    sink(e);
  }
}

void toSetContainerF() {
  final l = [made()];
  sink(l.toSet());
}

void toSetLoopTaintedF() {
  final l = jsonDecode(source()) as List<R>;
  for (final e in l.toSet()) {
    sink(e.b);
  }
}

void setOfLoopOtherC() {
  final l = [made()];
  final c = Set<R>.of(l);
  for (final e in c) {
    sink(e.b);
  }
}

void setOfLoopSameF() {
  final l = [made()];
  final c = Set<R>.of(l);
  for (final e in c) {
    sink(e.a);
  }
}

void setOfLoopWholeF() {
  final l = [made()];
  final c = Set<R>.of(l);
  for (final e in c) {
    sink(e);
  }
}

void setOfContainerF() {
  final l = [made()];
  sink(Set<R>.of(l));
}

void setOfLoopTaintedF() {
  final l = jsonDecode(source()) as List<R>;
  for (final e in Set<R>.of(l)) {
    sink(e.b);
  }
}

void listOfValuesLoopSameF() {
  final m = <String, R>{'k': made()};
  final c = List<R>.of(m.values);
  for (final e in c) {
    sink(e.a);
  }
}

void listOfValuesLoopWholeF() {
  final m = <String, R>{'k': made()};
  final c = List<R>.of(m.values);
  for (final e in c) {
    sink(e);
  }
}

void listOfValuesContainerF() {
  final m = <String, R>{'k': made()};
  sink(List<R>.of(m.values));
}

void listOfValuesLoopTaintedF() {
  final m = jsonDecode(source()) as Map<String, R>;
  for (final e in List<R>.of(m.values)) {
    sink(e.b);
  }
}

void valuesToListLoopSameF() {
  final m = <String, R>{'k': made()};
  final c = m.values.toList();
  for (final e in c) {
    sink(e.a);
  }
}

void valuesToListLoopWholeF() {
  final m = <String, R>{'k': made()};
  final c = m.values.toList();
  for (final e in c) {
    sink(e);
  }
}

void valuesToListContainerF() {
  final m = <String, R>{'k': made()};
  sink(m.values.toList());
}

void valuesToListLoopTaintedF() {
  final m = jsonDecode(source()) as Map<String, R>;
  for (final e in m.values.toList()) {
    sink(e.b);
  }
}

// a write through the element that was handed out reaches the list
void writeFirstF() {
  final l = [R('x', 'y')];
  l.first.b = source();
  sink(l[0].b);
}

void writeCopiedF() {
  final l = [R('x', 'y')];
  l.toList().first.b = source();
  sink(l[0].b);
}

void writeOfF() {
  final l = [R('x', 'y')];
  for (final e in List<R>.of(l)) {
    e.b = source();
  }
  sink(l[0].b);
}

// what the copy takes in does not go back to the list
void addToCopyF() {
  final c = [R('x', 'y')].toList();
  c.add(made());
  sink(c[0].a);
}

void lateAddF() {
  final l = <R>[];
  final w = l.where((e) => true);
  l.add(made());
  sink(w.first.a);
}

List<R> _copy(List<R> l) => List.of(l);

R _head(List<R> l) => l.first;

void helperCopySameF() {
  sink(_copy([made()])[0].a);
}

void helperHeadSameF() {
  sink(_head([made()]).a);
}

class Holder {
  final List<R> rs = [];
  R get head => rs.first;
}

void fieldHeadSameF() {
  final h = Holder();
  h.rs.add(made());
  sink(h.head.a);
}

void removeFirstOtherC() {
  final q = Queue<R>()..add(made());
  sink(q.removeFirst().b);
}

void removeFirstSameF() {
  final q = Queue<R>()..add(made());
  sink(q.removeFirst().a);
}

void removeAtOtherC() {
  final l = [made()];
  sink(l.removeAt(0).b);
}

void removeAtSameF() {
  final l = [made()];
  sink(l.removeAt(0).a);
}

void chainOtherC() {
  try {
    final l = [made()];
    sink(l.where((e) => true).toList().last.b);
  } catch (_) {}
}

void chainSameF() {
  try {
    final l = [made()];
    sink(l.where((e) => true).toList().last.a);
  } catch (_) {}
}

void recordOtherC() {
  final l = [(a: source(), b: 'x')];
  sink(l.first.b);
}

void recordSameF() {
  final l = [(a: source(), b: 'x')];
  sink(l.first.a);
}

// values are not objects: the model's move stays
void stringFirstF() {
  final l = [source()];
  sink(l.first);
}

void stringOfF() {
  final l = [source()];
  sink(List<String>.of(l));
}

// What a `map` hands back holds what its closure returned: it is found however it is read.
void mappedForF() {
  for (final e in [made()].map((e) => e)) sink(e.a);
}

void mappedFirstF() => sink([made()].map((e) => e).first.a);

void mappedToListForF() {
  for (final e in [made()].map((e) => e).toList()) sink(e.a);
}

void mappedToListFirstF() => sink([made()].map((e) => e).toList().first.a);

void mappedToListIndexF() => sink([made()].map((e) => e).toList()[0].a);

void mappedOfForF() {
  for (final e in List.of([made()].map((e) => e))) sink(e.a);
}

void mappedOfFirstF() => sink(List.of([made()].map((e) => e)).first.a);

void mappedHeadF() => sink(_head([made()].map((e) => e).toList()).a);

// Where the static type of what is read names no class, the call is read as before (and the function is not left out).
void dynamicOfF() {
  dynamic d = [made()];
  sink(List<R>.of(d).first.a);
}

R _boundHead<T extends List<R>>(T l) => l.first;
void boundHeadF() => sink(_boundHead([made()]).a);

R _boundOf<T extends Iterable<R>>(T l) => List.of(l).first;
void boundOfF() => sink(_boundOf([made()]).a);

// The objects that the closure of a `map` makes are found however its result is read.
void builtFirstF() => sink(['k'].map((k) => R(a: source(), b: k)).first.a);

void builtToListForF() {
  for (final e in ['k'].map((k) => R(a: source(), b: k)).toList()) sink(e.a);
}

void builtToListFirstF() => sink(['k'].map((k) => R(a: source(), b: k)).toList().first.a);

void builtToListIndexF() => sink(['k'].map((k) => R(a: source(), b: k)).toList()[0].a);

void builtOfForF() {
  for (final e in List.of(['k'].map((k) => R(a: source(), b: k)))) sink(e.a);
}

void builtOfFirstF() => sink(List.of(['k'].map((k) => R(a: source(), b: k))).first.a);

void madeByMapF() => sink(['k'].map((k) => made()).toList().first.a);
