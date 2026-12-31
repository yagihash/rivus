// A map of the program's own, read as a Map, keeps what it holds where its own members read it: the model's move of
// the map as a whole stays, so that nothing is lost. Each function has a finding. (cmd/rivus/dart_mapcopy_test.go)
import 'dart:collection';
import 'lib.dart';

class It {
  String v;
  It(this.v);
}

class Based extends MapBase<String, It> {
  It held = It(source());
  @override
  It? operator [](Object? key) => held;
  @override
  void operator []=(String key, It value) {}
  @override
  void clear() {}
  @override
  Iterable<String> get keys => ['a'];
  @override
  It? remove(Object? key) => null;
}

class Mixed with MapMixin<String, It> {
  It held = It(source());
  @override
  It? operator [](Object? key) => held;
  @override
  void operator []=(String key, It value) {}
  @override
  void clear() {}
  @override
  Iterable<String> get keys => ['a'];
  @override
  It? remove(Object? key) => null;
}

void basedOfF() {
  final Map<String, It> m = Based();
  sink(Map<String, It>.of(m)['a']!.v);
}

void basedAddAllF() {
  final Map<String, It> m = Based();
  sink((<String, It>{}..addAll(m))['a']!.v);
}

void mixedOfF() {
  final Map<String, It> m = Mixed();
  sink(Map<String, It>.of(m)['a']!.v);
}

void mixedAddAllF() {
  final Map<String, It> m = Mixed();
  sink((<String, It>{}..addAll(m))['a']!.v);
}
