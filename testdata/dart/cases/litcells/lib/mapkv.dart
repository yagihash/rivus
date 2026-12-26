// The keys and the values of a map are in cells of their own (`m[k] = v` writes the key to `[k]` and the value to `[]`), and
// `keys`, `values` read the one they name (internal/model/builtin/models/dart-core.yaml: `recv[k]`, `recv[]`). A function whose name ends in N
// has the finding (with the note container_element_imprecision: the map is not a literal with constant keys), one that ends in C has no finding
// (the flow would be a false positive). (cmd/rivus/dart_litcells_test.go)
import 'dart:collection';
import 'lib.dart';

void keyToKeysU() {
  final m = <String, String>{};
  m[source()] = 'v';
  sink(m.keys.first);
}

void keyToValuesC() {
  final m = <String, String>{};
  m[source()] = 'v';
  sink(m.values.first);
}

void valueToValuesU() {
  final m = <String, String>{};
  m['k'] = source();
  sink(m.values.first);
}

void valueToKeysC() {
  final m = <String, String>{};
  m['k'] = source();
  sink(m.keys.first);
}

// the spread of a map into a map literal keeps the keys and the values of it

void spreadKeyToKeysU(Map<String, String> o) {
  o[source()] = 'v';
  final m = {...o};
  sink(m.keys.first);
}

void spreadValueToValuesU(Map<String, String> o) {
  o['k'] = source();
  final m = {...o};
  sink(m.values.first);
}

// putIfAbsent and update write the key to the keys and what they compute to the values

void putIfAbsentKeyToKeysU() {
  final m = <String, String>{};
  m.putIfAbsent(source(), () => 'v');
  sink(m.keys.first);
}

void putIfAbsentKeyToValuesC() {
  final m = <String, String>{};
  m.putIfAbsent(source(), () => 'v');
  sink(m.values.first);
}

void putIfAbsentValueToValuesU() {
  final m = <String, String>{};
  m.putIfAbsent('k', () => source());
  sink(m.values.first);
}

void putIfAbsentValueToKeysC() {
  final m = <String, String>{};
  m.putIfAbsent('k', () => source());
  sink(m.keys.first);
}

void updateKeyToKeysU() {
  final m = <String, String>{};
  m.update(source(), (v) => v, ifAbsent: () => 'v');
  sink(m.keys.first);
}

void updateIfAbsentToValuesU() {
  final m = <String, String>{};
  m.update('k', (v) => v, ifAbsent: () => source());
  sink(m.values.first);
}

void updateIfAbsentToKeysC() {
  final m = <String, String>{};
  m.update('k', (v) => v, ifAbsent: () => source());
  sink(m.keys.first);
}

void updateNewValueToValuesU() {
  final m = <String, String>{};
  m.update('k', (v) => source(), ifAbsent: () => 'v');
  sink(m.values.first);
}

// update is given the old value (the cell of the values), not the whole map: the key does not come out of it as a value

void updateKeyToValuesC() {
  final m = <String, String>{};
  m.update(source(), (v) => v, ifAbsent: () => 'v');
  sink(m.values.first);
}

void updateOldValueToValuesU() {
  final m = <String, String>{};
  m['k'] = source();
  m.update('k', (v) => v + '!');
  sink(m.values.first);
}

// ... and the key of o is not a value of the result, nor the value of o a key of it

void spreadKeyToValuesC(Map<String, String> o) {
  o[source()] = 'v';
  final m = {...o};
  sink(m.values.first);
}

void spreadValueToKeysC(Map<String, String> o) {
  o['k'] = source();
  final m = {...o};
  sink(m.keys.first);
}

// a `MapBase` subclass that overrides `keys` and `values`: the spread reads the override, as `o.keys` and `o.values` do

class KeyOverMap extends MapBase<String, String> {
  KeyOverMap(this._k);
  final String _k;
  @override
  Iterable<String> get keys => [_k];
  @override
  Iterable<String> get values => ['v'];
  @override
  String? operator [](Object? key) => null;
  @override
  void operator []=(String key, String value) {}
  @override
  void clear() {}
  @override
  String? remove(Object? key) => null;
}

class ValueOverMap extends MapBase<String, String> {
  ValueOverMap(this._v);
  final String _v;
  @override
  Iterable<String> get keys => ['k'];
  @override
  Iterable<String> get values => [_v];
  @override
  String? operator [](Object? key) => null;
  @override
  void operator []=(String key, String value) {}
  @override
  void clear() {}
  @override
  String? remove(Object? key) => null;
}

void overrideKeysViaDotN() {
  final o = KeyOverMap(source());
  sink(o.keys.first);
}

void overrideKeysViaSpreadToKeysU() {
  final o = KeyOverMap(source());
  final m = {...o};
  sink(m.keys.first);
}

void overrideKeysViaSpreadToValuesC() {
  final o = KeyOverMap(source());
  final m = {...o};
  sink(m.values.first);
}

void overrideValuesViaSpreadToValuesU() {
  final o = ValueOverMap(source());
  final m = {...o};
  sink(m.values.first);
}

void overrideValuesViaSpreadToKeysC() {
  final o = ValueOverMap(source());
  final m = {...o};
  sink(m.keys.first);
}
