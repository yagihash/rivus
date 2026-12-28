// A function that is handed to a function of a list, a set or a map is called with its elements: a field of an element
// object that holds the source is read (the name ends in N: a finding) or another field is (C: none). Str: the elements are
// strings. Each case is one line. (cmd/rivus/dart_callbackelem_test.go)
import 'dart:convert';
import 'package:collection/collection.dart';
import 'lib.dart';

typedef F = String Function();

// The functions are put in a set of a field by a method: a callback calls them (CapturedN: a function captured the source).
class Reg {
  final Set<F> l = {};
  void on(F f) {
    l.add(f);
  }
}

// The same with a list that a method inserts into (the element is put by the model of List.insert).
class Ins {
  final List<F> l = [];
  void on(F f) {
    l.insert(0, f);
  }
}

class T {
  final String f;
  final String g;
  T(this.f, this.g);
}

void whereFieldN() { [T(source(), 'x')].where((v) { sink(v.f); return true; }).toList(); }
void whereOtherC() { [T(source(), 'x')].where((v) { sink(v.g); return true; }).toList(); }
void whereStrN() { [source()].where((v) { sink(v); return true; }).toList(); }
void firstWhereFieldN() { [T(source(), 'x')].firstWhere((v) { sink(v.f); return true; }); }
void firstWhereOtherC() { [T(source(), 'x')].firstWhere((v) { sink(v.g); return true; }); }
void firstWhereStrN() { [source()].firstWhere((v) { sink(v); return true; }); }
void lastWhereFieldN() { [T(source(), 'x')].lastWhere((v) { sink(v.f); return true; }); }
void lastWhereOtherC() { [T(source(), 'x')].lastWhere((v) { sink(v.g); return true; }); }
void lastWhereStrN() { [source()].lastWhere((v) { sink(v); return true; }); }
void singleWhereFieldN() { [T(source(), 'x')].singleWhere((v) { sink(v.f); return true; }); }
void singleWhereOtherC() { [T(source(), 'x')].singleWhere((v) { sink(v.g); return true; }); }
void singleWhereStrN() { [source()].singleWhere((v) { sink(v); return true; }); }
void expandFieldN() { [T(source(), 'x')].expand((v) { sink(v.f); return [1]; }).toList(); }
void expandOtherC() { [T(source(), 'x')].expand((v) { sink(v.g); return [1]; }).toList(); }
void expandStrN() { [source()].expand((v) { sink(v); return [1]; }).toList(); }
void anyFieldN() { [T(source(), 'x')].any((v) { sink(v.f); return true; }); }
void anyOtherC() { [T(source(), 'x')].any((v) { sink(v.g); return true; }); }
void anyStrN() { [source()].any((v) { sink(v); return true; }); }
void everyFieldN() { [T(source(), 'x')].every((v) { sink(v.f); return true; }); }
void everyOtherC() { [T(source(), 'x')].every((v) { sink(v.g); return true; }); }
void everyStrN() { [source()].every((v) { sink(v); return true; }); }
void takeWhileFieldN() { [T(source(), 'x')].takeWhile((v) { sink(v.f); return true; }).toList(); }
void takeWhileOtherC() { [T(source(), 'x')].takeWhile((v) { sink(v.g); return true; }).toList(); }
void takeWhileStrN() { [source()].takeWhile((v) { sink(v); return true; }).toList(); }
void skipWhileFieldN() { [T(source(), 'x')].skipWhile((v) { sink(v.f); return true; }).toList(); }
void skipWhileOtherC() { [T(source(), 'x')].skipWhile((v) { sink(v.g); return true; }).toList(); }
void skipWhileStrN() { [source()].skipWhile((v) { sink(v); return true; }).toList(); }
void listRemoveWhereFieldN() { [T(source(), 'x')].removeWhere((v) { sink(v.f); return true; }); }
void listRemoveWhereOtherC() { [T(source(), 'x')].removeWhere((v) { sink(v.g); return true; }); }
void listRemoveWhereStrN() { [source()].removeWhere((v) { sink(v); return true; }); }
void retainWhereFieldN() { [T(source(), 'x')].retainWhere((v) { sink(v.f); return true; }); }
void retainWhereOtherC() { [T(source(), 'x')].retainWhere((v) { sink(v.g); return true; }); }
void retainWhereStrN() { [source()].retainWhere((v) { sink(v); return true; }); }
void indexWhereFieldN() { [T(source(), 'x')].indexWhere((v) { sink(v.f); return true; }); }
void indexWhereOtherC() { [T(source(), 'x')].indexWhere((v) { sink(v.g); return true; }); }
void indexWhereStrN() { [source()].indexWhere((v) { sink(v); return true; }); }
void lastIndexWhereFieldN() { [T(source(), 'x')].lastIndexWhere((v) { sink(v.f); return true; }); }
void lastIndexWhereOtherC() { [T(source(), 'x')].lastIndexWhere((v) { sink(v.g); return true; }); }
void lastIndexWhereStrN() { [source()].lastIndexWhere((v) { sink(v); return true; }); }
void setRemoveWhereFieldN() { ({T(source(), 'x')}).removeWhere((v) { sink(v.f); return true; }); }
void setRemoveWhereOtherC() { ({T(source(), 'x')}).removeWhere((v) { sink(v.g); return true; }); }
void setRemoveWhereStrN() { ({source()}).removeWhere((v) { sink(v); return true; }); }
void setRetainWhereFieldN() { ({T(source(), 'x')}).retainWhere((v) { sink(v.f); return true; }); }
void setRetainWhereOtherC() { ({T(source(), 'x')}).retainWhere((v) { sink(v.g); return true; }); }
void setRetainWhereStrN() { ({source()}).retainWhere((v) { sink(v); return true; }); }
void firstWhereOrNullFieldN() { [T(source(), 'x')].firstWhereOrNull((v) { sink(v.f); return true; }); }
void firstWhereOrNullOtherC() { [T(source(), 'x')].firstWhereOrNull((v) { sink(v.g); return true; }); }
void firstWhereOrNullStrN() { [source()].firstWhereOrNull((v) { sink(v); return true; }); }
void lastWhereOrNullFieldN() { [T(source(), 'x')].lastWhereOrNull((v) { sink(v.f); return true; }); }
void lastWhereOrNullOtherC() { [T(source(), 'x')].lastWhereOrNull((v) { sink(v.g); return true; }); }
void lastWhereOrNullStrN() { [source()].lastWhereOrNull((v) { sink(v); return true; }); }
void singleWhereOrNullFieldN() { [T(source(), 'x')].singleWhereOrNull((v) { sink(v.f); return true; }); }
void singleWhereOrNullOtherC() { [T(source(), 'x')].singleWhereOrNull((v) { sink(v.g); return true; }); }
void singleWhereOrNullStrN() { [source()].singleWhereOrNull((v) { sink(v); return true; }); }
void whereNotFieldN() { [T(source(), 'x')].whereNot((v) { sink(v.f); return true; }); }
void whereNotOtherC() { [T(source(), 'x')].whereNot((v) { sink(v.g); return true; }); }
void whereNotStrN() { [source()].whereNot((v) { sink(v); return true; }); }
void noneFieldN() { [T(source(), 'x')].none((v) { sink(v.f); return true; }); }
void noneOtherC() { [T(source(), 'x')].none((v) { sink(v.g); return true; }); }
void noneStrN() { [source()].none((v) { sink(v); return true; }); }
void sortFieldN() { [T(source(), 'x'), T('a', 'b')].sort((a, b) { sink(b.f); return 0; }); }
void sortOtherC() { [T(source(), 'x'), T('a', 'b')].sort((a, b) { sink(b.g); return 0; }); }
void sortStrN() { [source(), 'a'].sort((a, b) { sink(b); return 0; }); }
void reduceFieldN() { [T(source(), 'x'), T('a', 'b')].reduce((a, b) { sink(a.f); return a; }); }
void reduceOtherC() { [T(source(), 'x'), T('a', 'b')].reduce((a, b) { sink(a.g); return a; }); }
void reduceStrN() { [source(), 'a'].reduce((a, b) { sink(a); return a; }); }
void setRemoveWhereCapturedN() { final s = source(); final r = Reg(); r.on(() => s); r.l.removeWhere((v) { sink(v()); return true; }); }
void setRetainWhereCapturedN() { final s = source(); final r = Reg(); r.on(() => s); r.l.retainWhere((v) { sink(v()); return true; }); }
void firstWhereOrNullCapturedN() { final s = source(); final r = Reg(); r.on(() => s); r.l.firstWhereOrNull((v) { sink(v()); return true; }); }
void lastWhereOrNullCapturedN() { final s = source(); final r = Reg(); r.on(() => s); r.l.lastWhereOrNull((v) { sink(v()); return true; }); }
void singleWhereOrNullCapturedN() { final s = source(); final r = Reg(); r.on(() => s); r.l.singleWhereOrNull((v) { sink(v()); return true; }); }
void whereNotCapturedN() { final s = source(); final r = Reg(); r.on(() => s); r.l.whereNot((v) { sink(v()); return true; }); }
void noneCapturedN() { final s = source(); final r = Reg(); r.on(() => s); r.l.none((v) { sink(v()); return true; }); }
void anyCapturedN() { final s = source(); final r = Reg(); r.on(() => s); r.l.any((v) { sink(v()); return true; }); }
void whereCapturedN() { final s = source(); final r = Reg(); r.on(() => s); r.l.where((v) { sink(v()); return true; }); }
void otherElementCapturedN() { final s = source(); final r = Reg(); r.on(() => 'a'); r.on(() => s); r.l.removeWhere((v) { sink(v()); return true; }); }
void applyInsertedCapturedN() { final s = source(); final r = Ins(); r.on(() => s); Function.apply((F v) { sink(v()); }, r.l); }
void applyOtherListCapturedC() { final s = source(); final r = Ins(); final o = Ins(); o.on(() => s); r.on(() => 'a'); Function.apply((F v) { sink(v()); }, r.l); }

// A function of a map is called with a key and a value, each from its own cell. The finding of KeyOtherFieldN is on a
// flow that is not there: the fields of a key are not told apart, as in a `for` over the keys (keysOtherFieldN).
class Fns {
  final Map<String, F> m = {};
  void on(F f) {
    m['a'] = f;
  }
}

class KeyFns {
  final Map<F, int> m = {};
  void on(F f) {
    m[f] = 1;
  }
}

void forEachValueFieldN() { ({'a': T(source(), 'x')}).forEach((k, v) { sink(v.f); }); }
void removeWhereValueFieldN() { ({'a': T(source(), 'x')}).removeWhere((k, v) { sink(v.f); return true; }); }
void mapValueFieldN() { ({'a': T(source(), 'x')}).map((k, v) { sink(v.f); return MapEntry(1, 2); }); }
void forEachValueOtherC() { ({'a': T(source(), 'x')}).forEach((k, v) { sink(v.g); }); }
void removeWhereValueOtherC() { ({'a': T(source(), 'x')}).removeWhere((k, v) { sink(v.g); return true; }); }
void mapValueOtherC() { ({'a': T(source(), 'x')}).map((k, v) { sink(v.g); return MapEntry(1, 2); }); }
void forEachValueStrN() { ({'a': source()}).forEach((k, v) { sink(v); }); }
void removeWhereValueStrN() { ({'a': source()}).removeWhere((k, v) { sink(v); return true; }); }
void mapValueStrN() { ({'a': source()}).map((k, v) { sink(v); return MapEntry(1, 2); }); }
void forEachValueStrKeyC() { ({'a': source()}).forEach((k, v) { sink(k); }); }
void removeWhereValueStrKeyC() { ({'a': source()}).removeWhere((k, v) { sink(k); return true; }); }
void mapValueStrKeyC() { ({'a': source()}).map((k, v) { sink(k); return MapEntry(1, 2); }); }
void forEachKeyStrN() { ({source(): 'a'}).forEach((k, v) { sink(k); }); }
void removeWhereKeyStrN() { ({source(): 'a'}).removeWhere((k, v) { sink(k); return true; }); }
void mapKeyStrN() { ({source(): 'a'}).map((k, v) { sink(k); return MapEntry(1, 2); }); }
void forEachKeyStrValueC() { ({source(): 'a'}).forEach((k, v) { sink(v); }); }
void removeWhereKeyStrValueC() { ({source(): 'a'}).removeWhere((k, v) { sink(v); return true; }); }
void mapKeyStrValueC() { ({source(): 'a'}).map((k, v) { sink(v); return MapEntry(1, 2); }); }
void forEachKeyFieldN() { ({T(source(), 'x'): 'a'}).forEach((k, v) { sink(k.f); }); }
void removeWhereKeyFieldN() { ({T(source(), 'x'): 'a'}).removeWhere((k, v) { sink(k.f); return true; }); }
void mapKeyFieldN() { ({T(source(), 'x'): 'a'}).map((k, v) { sink(k.f); return MapEntry(1, 2); }); }
void forEachKeyFieldValueC() { ({T(source(), 'x'): 'a'}).forEach((k, v) { sink(v); }); }
void removeWhereKeyFieldValueC() { ({T(source(), 'x'): 'a'}).removeWhere((k, v) { sink(v); return true; }); }
void mapKeyFieldValueC() { ({T(source(), 'x'): 'a'}).map((k, v) { sink(v); return MapEntry(1, 2); }); }
void forEachKeyOtherFieldN() { ({T(source(), 'x'): 'a'}).forEach((k, v) { sink(k.g); }); }
void removeWhereKeyOtherFieldN() { ({T(source(), 'x'): 'a'}).removeWhere((k, v) { sink(k.g); return true; }); }
void mapKeyOtherFieldN() { ({T(source(), 'x'): 'a'}).map((k, v) { sink(k.g); return MapEntry(1, 2); }); }
void forEachNestedListN() { ({'a': [source()]}).forEach((k, v) { sink(v[0]); }); }
void removeWhereNestedListN() { ({'a': [source()]}).removeWhere((k, v) { sink(v[0]); return true; }); }
void mapNestedListN() { ({'a': [source()]}).map((k, v) { sink(v[0]); return MapEntry(1, 2); }); }
void forEachNestedListKeyC() { ({'a': [source()]}).forEach((k, v) { sink(k); }); }
void removeWhereNestedListKeyC() { ({'a': [source()]}).removeWhere((k, v) { sink(k); return true; }); }
void mapNestedListKeyC() { ({'a': [source()]}).map((k, v) { sink(k); return MapEntry(1, 2); }); }
void forEachNestedListFieldN() { ({'a': [T(source(), 'x')]}).forEach((k, v) { sink(v[0].f); }); }
void removeWhereNestedListFieldN() { ({'a': [T(source(), 'x')]}).removeWhere((k, v) { sink(v[0].f); return true; }); }
void mapNestedListFieldN() { ({'a': [T(source(), 'x')]}).map((k, v) { sink(v[0].f); return MapEntry(1, 2); }); }
void forEachNestedListOtherC() { ({'a': [T(source(), 'x')]}).forEach((k, v) { sink(v[0].g); }); }
void removeWhereNestedListOtherC() { ({'a': [T(source(), 'x')]}).removeWhere((k, v) { sink(v[0].g); return true; }); }
void mapNestedListOtherC() { ({'a': [T(source(), 'x')]}).map((k, v) { sink(v[0].g); return MapEntry(1, 2); }); }
void forEachNestedMapN() { ({'a': {'b': source()}}).forEach((k, v) { sink(v['b']); }); }
void removeWhereNestedMapN() { ({'a': {'b': source()}}).removeWhere((k, v) { sink(v['b']); return true; }); }
void mapNestedMapN() { ({'a': {'b': source()}}).map((k, v) { sink(v['b']); return MapEntry(1, 2); }); }
void forEachNestedMapFieldN() { ({'a': {'b': T(source(), 'x')}}).forEach((k, v) { sink(v['b']!.f); }); }
void removeWhereNestedMapFieldN() { ({'a': {'b': T(source(), 'x')}}).removeWhere((k, v) { sink(v['b']!.f); return true; }); }
void mapNestedMapFieldN() { ({'a': {'b': T(source(), 'x')}}).map((k, v) { sink(v['b']!.f); return MapEntry(1, 2); }); }
void forEachNestedMapOtherC() { ({'a': {'b': T(source(), 'x')}}).forEach((k, v) { sink(v['b']!.g); }); }
void removeWhereNestedMapOtherC() { ({'a': {'b': T(source(), 'x')}}).removeWhere((k, v) { sink(v['b']!.g); return true; }); }
void mapNestedMapOtherC() { ({'a': {'b': T(source(), 'x')}}).map((k, v) { sink(v['b']!.g); return MapEntry(1, 2); }); }
void keysOtherFieldN() { for (final k in {T(source(), 'x'): 'a'}.keys) { sink(k.g); } }
void mapEntryValueN() { sink({'a': source()}.map((k, v) => MapEntry(k, v)).values.first); }
void mapEntryKeyN() { sink({source(): 'a'}.map((k, v) => MapEntry(k, v)).keys.first); }
void mapEntryValueFieldN() { sink({'a': T(source(), 'x')}.map((k, v) => MapEntry(k, v.f)).values.first); }
void mapEntryValueOtherC() { sink({'a': T(source(), 'x')}.map((k, v) => MapEntry(k, v.g)).values.first); }
void mapEntryValueToKeyN() { sink({'a': T(source(), 'x')}.map((k, v) => MapEntry(v.f, k)).keys.first); }
void mapEntryObjectFieldN() { sink({'a': T(source(), 'x')}.map((k, v) => MapEntry(k, v)).values.first.f); }
void mapEntryEntriesN() { sink({'a': source()}.map((k, v) => MapEntry(k, v)).entries.first.value); }
void mapEntryIndexN() { sink({'a': source()}.map((k, v) => MapEntry(k, v))['a']); }
void forEachDecodedValueN() { (jsonDecode(source()) as Map).forEach((k, v) { sink(v); }); }
void forEachDecodedKeyN() { (jsonDecode(source()) as Map).forEach((k, v) { sink(k); }); }
void forEachCopiedN() { Map.from({'a': source()}).forEach((k, v) { sink(v); }); }
void forEachAddAllN() { final m = <String, String>{}; m.addAll({'a': source()}); m.forEach((k, v) { sink(v); }); }
void forEachIndexStoreN() { final m = <String, String>{}; m['a'] = source(); m.forEach((k, v) { sink(v); }); }
void forEachPutIfAbsentN() { final m = <String, String>{}; m.putIfAbsent('a', () => source()); m.forEach((k, v) { sink(v); }); }
void forEachUpdateN() { final m = <String, String>{'a': 'b'}; m.update('a', (v) => source()); m.forEach((k, v) { sink(v); }); }
void forEachFromEntriesN() { Map.fromEntries([MapEntry('a', source())]).forEach((k, v) { sink(v); }); }
void forEachCapturedValueN() { final s = source(); final r = Fns(); r.on(() => s); (r.m).forEach((k, v) { sink(v()); }); }
void removeWhereCapturedValueN() { final s = source(); final r = Fns(); r.on(() => s); (r.m).removeWhere((k, v) { sink(v()); return true; }); }
void mapCapturedValueN() { final s = source(); final r = Fns(); r.on(() => s); (r.m).map((k, v) { sink(v()); return MapEntry(1, 2); }); }
void forEachCapturedKeyN() { final s = source(); final r = KeyFns(); r.on(() => s); (r.m).forEach((k, v) { sink(k()); }); }
void removeWhereCapturedKeyN() { final s = source(); final r = KeyFns(); r.on(() => s); (r.m).removeWhere((k, v) { sink(k()); return true; }); }
void mapCapturedKeyN() { final s = source(); final r = KeyFns(); r.on(() => s); (r.m).map((k, v) { sink(k()); return MapEntry(1, 2); }); }
void forEachOtherCapturedValueN() { final s = source(); final r = Fns(); r.on(() => 'a'); r.on(() => s); (r.m).forEach((k, v) { sink(v()); }); }
void removeWhereOtherCapturedValueN() { final s = source(); final r = Fns(); r.on(() => 'a'); r.on(() => s); (r.m).removeWhere((k, v) { sink(v()); return true; }); }
void mapOtherCapturedValueN() { final s = source(); final r = Fns(); r.on(() => 'a'); r.on(() => s); (r.m).map((k, v) { sink(v()); return MapEntry(1, 2); }); }
void forEachLiteralCapturedValueN() { final s = source(); (<String, F>{'a': () => s}).forEach((k, v) { sink(v()); }); }
void removeWhereLiteralCapturedValueN() { final s = source(); (<String, F>{'a': () => s}).removeWhere((k, v) { sink(v()); return true; }); }
void mapLiteralCapturedValueN() { final s = source(); (<String, F>{'a': () => s}).map((k, v) { sink(v()); return MapEntry(1, 2); }); }
void forEachCopiedCapturedN() { final s = source(); final r = Fns(); r.on(() => s); Map.from(r.m).forEach((k, v) { sink(v()); }); }
void forEachAddAllCapturedN() { final s = source(); final r = Fns(); r.on(() => s); final m = <String, F>{}; m.addAll(r.m); m.forEach((k, v) { sink(v()); }); }
void forEachPutIfAbsentCapturedN() { final s = source(); final m = <String, F>{}; m.putIfAbsent('a', () => () => s); m.forEach((k, v) { sink(v()); }); }
void forEachOfCapturedN() { final s = source(); Map<String, F>.of({'a': () => s}).forEach((k, v) { sink(v()); }); }
