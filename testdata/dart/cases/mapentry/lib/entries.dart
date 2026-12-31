// Flows through the entries of a map, inline and across a call. A function that ends in
// F has a finding. One that ends in N reads the side of the map that is constant: it has a finding too, and the finding says
// that the elements are not told apart, as the key and the value of an entry are not. One that ends in C has none.
import 'dart:collection';
import 'dart:convert';

import 'lib.dart';

Map<String, String> _invert(Map<String, String> m) => {for (final e in m.entries) e.value: e.key};
List<MapEntry<String, String>> _list(Map<String, String> m) => [...m.entries];
Iterable<MapEntry<String, String>> _view(Map<String, String> m) => m.entries;
List<String> _keys(Map<String, String> m) => [for (final e in m.entries) e.key];
List<String> _mapped(Map<String, String> m) => m.entries.map((e) => e.key).toList();
MapEntry<String, String> _first(Map<String, String> m) => m.entries.first;
Map<String, String> _copy(Map<String, String> m) => Map.fromEntries(m.entries);
void _sinkKeys(Map<String, String> m) {
  for (final e in m.entries) {
    sink(e.key);
  }
}

void _sinkValues(Map<String, String> m) {
  for (final e in m.entries) {
    sink(e.value);
  }
}

void invertedF() {
  for (final x in _invert({source(): 'a'}).values) {
    sink(x);
  }
}

void invertedN() {
  for (final x in _invert({'a': source()}).values) {
    sink(x);
  }
}

void listKeyF() {
  for (final e in _list({source(): 'a'})) {
    sink(e.key);
  }
}

void listKeyN() {
  for (final e in _list({'a': source()})) {
    sink(e.key);
  }
}

void listValueF() {
  for (final e in _list({'a': source()})) {
    sink(e.value);
  }
}

void listValueN() {
  for (final e in _list({source(): 'a'})) {
    sink(e.value);
  }
}

void keysF() {
  for (final k in _keys({source(): 'a'})) {
    sink(k);
  }
}

void keysN() {
  for (final k in _keys({'a': source()})) {
    sink(k);
  }
}

void viewF() {
  for (final e in _view({source(): 'a'})) {
    sink(e.key);
  }
}

void mappedF() {
  for (final k in _mapped({source(): 'a'})) {
    sink(k);
  }
}

void firstF() {
  sink(_first({source(): 'a'}).key);
}

void patternF() {
  for (final MapEntry(:key) in _list({source(): 'a'})) {
    sink(key);
  }
}

void sinkKeysF() {
  _sinkKeys({source(): 'a'});
}

void sinkKeysN() {
  _sinkKeys({'a': source()});
}

void sinkValuesF() {
  _sinkValues({'a': source()});
}

void sinkValuesN() {
  _sinkValues({source(): 'a'});
}

void inlineKeyF() {
  for (final e in {source(): 'a'}.entries) {
    sink(e.key);
  }
}

void inlineKeyN() {
  for (final e in {'a': source()}.entries) {
    sink(e.key);
  }
}

void inlineValueF() {
  for (final e in {'a': source()}.entries) {
    sink(e.value);
  }
}

void inlineValueN() {
  for (final e in {source(): 'a'}.entries) {
    sink(e.value);
  }
}

void copiedKeysF() {
  for (final k in _copy({source(): 'a'}).keys) {
    sink(k);
  }
}

void copiedKeysN() {
  for (final k in _copy({'a': source()}).keys) {
    sink(k);
  }
}

void copiedValuesF() {
  for (final x in _copy({'a': source()}).values) {
    sink(x);
  }
}

void copiedValuesN() {
  for (final x in _copy({source(): 'a'}).values) {
    sink(x);
  }
}

// an entry that is made by hand, and one that is used as a whole
void madeKeyF() {
  for (final k in Map.fromEntries([MapEntry(source(), 'a')]).keys) {
    sink(k);
  }
}

void wholeF() {
  for (final e in _list({source(): 'a'})) {
    sink('$e');
  }
}

void linkedF() {
  for (final k in LinkedHashMap.fromEntries(_list({source(): 'a'})).keys) {
    sink(k);
  }
}

// a map that holds the value as a whole has it in the keys and in the values
void wholeMapKeyF() {
  for (final e in _list((jsonDecode(source()) as Map).cast<String, String>())) {
    sink(e.key);
  }
}

void wholeMapCopyF() {
  for (final k in _copy((jsonDecode(source()) as Map).cast<String, String>()).keys) {
    sink(k);
  }
}

void forEachKeyF() {
  final m = {source(): 'a'};
  m.entries.forEach((e) => sink(e.key));
}

void forEachKeyN() {
  final m = {'a': source()};
  m.entries.forEach((e) => sink(e.key));
}

// entries that a callback hands back as they are
void sameEntryF() {
  for (final e in {source(): 'a'}.entries.map((e) => e)) {
    sink(e.key);
  }
}

void sameEntryN() {
  for (final e in {'a': source()}.entries.map((e) => e)) {
    sink(e.key);
  }
}

Iterable<MapEntry<String, String>> _yielded(Map<String, String> m) sync* {
  yield* m.entries;
}

void yieldedF() {
  for (final e in _yielded({source(): 'a'})) {
    sink(e.key);
  }
}

void yieldedN() {
  for (final e in _yielded({'a': source()})) {
    sink(e.key);
  }
}

// neither side of the map holds the value that was read from outside
void constantC() {
  source();
  for (final e in _list({'a': 'b'})) {
    sink(e.key);
    sink(e.value);
  }
}

void constantKeysC() {
  source();
  for (final k in _keys({'a': 'b'})) {
    sink(k);
  }
}
