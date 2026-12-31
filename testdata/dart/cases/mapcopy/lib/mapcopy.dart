// A copy of a map (a spread, `addAll`, `Map.of`, `from`, `unmodifiable`) keeps the fields of its values apart, and so
// does a value read out by `putIfAbsent` or `update`: a function whose name ends in F has a finding, one that ends in C
// has none. (cmd/rivus/dart_mapcopy_test.go)
import 'dart:convert';
import 'lib.dart';

class It {
  String v;
  String note;
  It(this.v, this.note);
}

typedef M = Map<String, It>;

It made() => It(source(), 'x');
It clean() => It('y', 'x');
M one() => {'a': made()};

class Box {
  final M items = {};
}

void spreadOtherC() {
  final o = {...one()};
  sink(o['a']!.note);
}

void spreadSameF() {
  final o = {...one()};
  sink(o['a']!.v);
}

void spreadWholeF() {
  final o = {...one()};
  sink(o['a']);
}

void spreadMapF() {
  final o = {...one()};
  sink(o);
}

void spreadTaintedF() {
  final m = jsonDecode(source()) as M;
  final o = {...m};
  sink(o['a']!.note);
}

void spreadKeyOtherC() {
  final m = {source(): clean()};
  final o = {...m};
  sink(o['k']!.v);
}

void spreadKeyF() {
  final m = {source(): clean()};
  final o = {...m};
  for (final k in o.keys) {
    sink(k);
  }
}

M spreadOf(M m) => {...m};

void spreadParamOtherC() {
  sink(spreadOf(one())['a']!.note);
}

void spreadParamSameF() {
  sink(spreadOf(one())['a']!.v);
}

void addAllOtherC() {
  final o = <String, It>{}..addAll(one());
  sink(o['a']!.note);
}

void addAllSameF() {
  final o = <String, It>{}..addAll(one());
  sink(o['a']!.v);
}

void addAllWholeF() {
  final o = <String, It>{}..addAll(one());
  sink(o['a']);
}

void addAllTaintedF() {
  final o = <String, It>{}..addAll(jsonDecode(source()) as M);
  sink(o['a']!.note);
}

void addAllConstKeyC() {
  final m = {'a': source(), 'b': 'x'};
  final o = <String, String>{}..addAll(m);
  sink(o['b']);
}

void addAllConstKeyF() {
  final m = {'a': source(), 'b': 'x'};
  final o = <String, String>{}..addAll(m);
  sink(o['a']);
}

void addTo(M o, M m) => o.addAll(m);

void addAllParamOtherC() {
  final o = <String, It>{};
  addTo(o, one());
  sink(o['a']!.note);
}

void addAllParamSameF() {
  final o = <String, It>{};
  addTo(o, one());
  sink(o['a']!.v);
}

void addAllFieldOtherC() {
  final b = Box();
  b.items.addAll(one());
  sink(b.items['a']!.note);
}

void addAllFieldSameF() {
  final b = Box();
  b.items.addAll(one());
  sink(b.items['a']!.v);
}

void ofOtherC() {
  final o = M.of(one());
  sink(o['a']!.note);
}

void ofSameF() {
  final o = M.of(one());
  sink(o['a']!.v);
}

void ofWriteF() {
  final m = {'a': clean()};
  final o = M.of(m);
  o['a']!.v = source();
  sink(m['a']!.v);
}

void ofConstKeyC() {
  final m = {'a': source(), 'b': 'x'};
  final o = Map<String, String>.of(m);
  sink(o['b']);
}

void fromOtherC() {
  final o = M.from(one());
  sink(o['a']!.note);
}

void fromSameF() {
  final o = M.from(one());
  sink(o['a']!.v);
}

void unmodifiableOtherC() {
  final o = M.unmodifiable(one());
  sink(o['a']!.note);
}

void unmodifiableSameF() {
  final o = M.unmodifiable(one());
  sink(o['a']!.v);
}

void putResultOtherC() {
  final o = <String, It>{};
  sink(o.putIfAbsent('a', made).note);
}

void putResultSameF() {
  final o = <String, It>{};
  sink(o.putIfAbsent('a', made).v);
}

void updateResultOtherC() {
  final o = one();
  sink(o.update('a', (x) => made()).note);
}

void updateResultSameF() {
  final o = one();
  sink(o.update('a', (x) => made()).v);
}

void putReadF() {
  final o = <String, It>{};
  o.putIfAbsent('a', () => made());
  sink(o['a']!.v);
}

void putThenCopyF() {
  final m = <String, It>{};
  m.putIfAbsent('a', () => made());
  final o = M.of(m);
  sink(o['a']!.v);
}

void updateThenSpreadF() {
  final m = <String, It>{};
  m.update('a', (x) => x, ifAbsent: () => made());
  final o = {...m};
  sink(o['a']!.v);
}
