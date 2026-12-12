// A `MapBase` subclass of the code that does not override `values` (the getter is MapMixin's, which no code of the program and
// no model names), and a subclass of it that does. The static type of the spread (and of `o.values`) is the base; the value comes
// from the subclass. A function whose name ends in F has the flow in the code; one that ends in C has none.
// (cmd/rivus/dart_basemapspread_test.go)
import 'dart:collection';
import 'lib.dart';

abstract class BaseMap extends MapBase<String, String> {
  @override
  Iterable<String> get keys => ['k'];
  @override
  String? operator [](Object? key) => null;
  @override
  void operator []=(String key, String value) {}
  @override
  void clear() {}
  @override
  String? remove(Object? key) => null;
}

class SubMap extends BaseMap {
  SubMap(this._k, this._v);
  final String _k;
  final String _v;
  @override
  Iterable<String> get keys => [_k];
  @override
  Iterable<String> get values => [_v];
}

BaseMap make(String k, String v) => SubMap(k, v);

void spreadValuesF() {
  final BaseMap o = make('k', source());
  final m = {...o};
  sink(m.values.first);
}

void spreadValuesC() {
  final BaseMap o = make(source(), 'v');
  final m = {...o};
  sink(m.values.first);
}

void dotValuesListF() {
  final BaseMap o = make('k', source());
  final l = [...o.values];
  sink(l.first);
}

void dotValuesListC() {
  final BaseMap o = make(source(), 'v');
  final l = [...o.values];
  sink(l.first);
}
