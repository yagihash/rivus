// An element that a getter or a member hands out of a value that names no class is read and written: a function whose name
// ends in F has a finding, one that ends in C has none (another field, or another list).
import 'lib.dart';

class P {
  String a = '';
  String b = '';
  P([this.a = '', this.b = '']);
}

class Rows {
  Rows(this.rows);
  List<P> rows;
}

void readDynamicFirstF() {
  final dynamic x = Rows([P(source(), 'b')]);
  sink(x.rows.first.a);
}

void readDynamicFirstFieldC() {
  final dynamic x = Rows([P(source(), 'b')]);
  sink(x.rows.first.b);
}

void readDynamicFirstListC() {
  final dynamic x = Rows([P(source(), 'b')]);
  final dynamic y = Rows([P('c', 'b')]);
  sink(y.rows.first.a);
}

void writeDynamicListFirstF() {
  final dynamic l = [P()];
  l.first.a = source();
  sink((l[0] as P).a);
}

void writeDynamicListFirstFieldC() {
  final dynamic l = [P()];
  l.first.a = source();
  sink((l[0] as P).b);
}

void writeObjectFirstF() {
  final List<Object> l = [P()];
  (l.first as P).a = source();
  sink((l[0] as P).a);
}

void writeObjectFirstFieldC() {
  final List<Object> l = [P()];
  (l.first as P).a = source();
  sink((l[0] as P).b);
}

void writeObjectFirstListC() {
  final List<Object> l = [P()];
  final List<Object> m = [P()];
  (l.first as P).a = source();
  sink((m[0] as P).a);
}

void readElemObjectFirstF() {
  final List<Object> l = [P()];
  (l[0] as P).a = source();
  sink((l.first as P).a);
}

void writeDynamicFirstF() {
  final List<dynamic> l = [P()];
  (l.first as P).a = source();
  sink((l[0] as P).a);
}

void writeDynamicFirstFieldC() {
  final List<dynamic> l = [P()];
  (l.first as P).a = source();
  sink((l[0] as P).b);
}

void writeDynamicFirstListC() {
  final List<dynamic> l = [P()];
  final List<dynamic> m = [P()];
  (l.first as P).a = source();
  sink((m[0] as P).a);
}

void readElemDynamicFirstF() {
  final List<dynamic> l = [P()];
  (l[0] as P).a = source();
  sink((l.first as P).a);
}

void _writeFirstF<T>(List<T> l) {
  (l.first as P).a = source();
  sink((l[0] as P).a);
}

void writeTypeVarFirstF() {
  _writeFirstF<P>([P()]);
}

void _writeFirstFieldC<T>(List<T> l) {
  (l.first as P).a = source();
  sink((l[0] as P).b);
}

void writeTypeVarFirstFieldC() {
  _writeFirstFieldC<P>([P()]);
}

void readDynamicLastF() {
  final dynamic x = Rows([P(source(), 'b')]);
  sink(x.rows.last.a);
}

void readDynamicLastFieldC() {
  final dynamic x = Rows([P(source(), 'b')]);
  sink(x.rows.last.b);
}

void readDynamicLastListC() {
  final dynamic x = Rows([P(source(), 'b')]);
  final dynamic y = Rows([P('c', 'b')]);
  sink(y.rows.last.a);
}

void writeDynamicListLastF() {
  final dynamic l = [P()];
  l.last.a = source();
  sink((l[0] as P).a);
}

void writeDynamicListLastFieldC() {
  final dynamic l = [P()];
  l.last.a = source();
  sink((l[0] as P).b);
}

void writeObjectLastF() {
  final List<Object> l = [P()];
  (l.last as P).a = source();
  sink((l[0] as P).a);
}

void writeObjectLastFieldC() {
  final List<Object> l = [P()];
  (l.last as P).a = source();
  sink((l[0] as P).b);
}

void writeObjectLastListC() {
  final List<Object> l = [P()];
  final List<Object> m = [P()];
  (l.last as P).a = source();
  sink((m[0] as P).a);
}

void readElemObjectLastF() {
  final List<Object> l = [P()];
  (l[0] as P).a = source();
  sink((l.last as P).a);
}

void writeDynamicLastF() {
  final List<dynamic> l = [P()];
  (l.last as P).a = source();
  sink((l[0] as P).a);
}

void writeDynamicLastFieldC() {
  final List<dynamic> l = [P()];
  (l.last as P).a = source();
  sink((l[0] as P).b);
}

void writeDynamicLastListC() {
  final List<dynamic> l = [P()];
  final List<dynamic> m = [P()];
  (l.last as P).a = source();
  sink((m[0] as P).a);
}

void readElemDynamicLastF() {
  final List<dynamic> l = [P()];
  (l[0] as P).a = source();
  sink((l.last as P).a);
}

void _writeLastF<T>(List<T> l) {
  (l.last as P).a = source();
  sink((l[0] as P).a);
}

void writeTypeVarLastF() {
  _writeLastF<P>([P()]);
}

void _writeLastFieldC<T>(List<T> l) {
  (l.last as P).a = source();
  sink((l[0] as P).b);
}

void writeTypeVarLastFieldC() {
  _writeLastFieldC<P>([P()]);
}

void readDynamicSingleF() {
  final dynamic x = Rows([P(source(), 'b')]);
  sink(x.rows.single.a);
}

void readDynamicSingleFieldC() {
  final dynamic x = Rows([P(source(), 'b')]);
  sink(x.rows.single.b);
}

void readDynamicSingleListC() {
  final dynamic x = Rows([P(source(), 'b')]);
  final dynamic y = Rows([P('c', 'b')]);
  sink(y.rows.single.a);
}

void writeDynamicListSingleF() {
  final dynamic l = [P()];
  l.single.a = source();
  sink((l[0] as P).a);
}

void writeDynamicListSingleFieldC() {
  final dynamic l = [P()];
  l.single.a = source();
  sink((l[0] as P).b);
}

void writeObjectSingleF() {
  final List<Object> l = [P()];
  (l.single as P).a = source();
  sink((l[0] as P).a);
}

void writeObjectSingleFieldC() {
  final List<Object> l = [P()];
  (l.single as P).a = source();
  sink((l[0] as P).b);
}

void writeObjectSingleListC() {
  final List<Object> l = [P()];
  final List<Object> m = [P()];
  (l.single as P).a = source();
  sink((m[0] as P).a);
}

void readElemObjectSingleF() {
  final List<Object> l = [P()];
  (l[0] as P).a = source();
  sink((l.single as P).a);
}

void writeDynamicSingleF() {
  final List<dynamic> l = [P()];
  (l.single as P).a = source();
  sink((l[0] as P).a);
}

void writeDynamicSingleFieldC() {
  final List<dynamic> l = [P()];
  (l.single as P).a = source();
  sink((l[0] as P).b);
}

void writeDynamicSingleListC() {
  final List<dynamic> l = [P()];
  final List<dynamic> m = [P()];
  (l.single as P).a = source();
  sink((m[0] as P).a);
}

void readElemDynamicSingleF() {
  final List<dynamic> l = [P()];
  (l[0] as P).a = source();
  sink((l.single as P).a);
}

void _writeSingleF<T>(List<T> l) {
  (l.single as P).a = source();
  sink((l[0] as P).a);
}

void writeTypeVarSingleF() {
  _writeSingleF<P>([P()]);
}

void _writeSingleFieldC<T>(List<T> l) {
  (l.single as P).a = source();
  sink((l[0] as P).b);
}

void writeTypeVarSingleFieldC() {
  _writeSingleFieldC<P>([P()]);
}

void writeObjectElementAtF() {
  final List<Object> l = [P()];
  (l.elementAt(0) as P).a = source();
  sink((l[0] as P).a);
}

void writeObjectElementAtFieldC() {
  final List<Object> l = [P()];
  (l.elementAt(0) as P).a = source();
  sink((l[0] as P).b);
}

void writeObjectElementAtListC() {
  final List<Object> l = [P()];
  final List<Object> m = [P()];
  (l.elementAt(0) as P).a = source();
  sink((m[0] as P).a);
}

void readElemObjectElementAtF() {
  final List<Object> l = [P()];
  (l[0] as P).a = source();
  sink((l.elementAt(0) as P).a);
}

void writeDynamicElementAtF() {
  final List<dynamic> l = [P()];
  (l.elementAt(0) as P).a = source();
  sink((l[0] as P).a);
}

void writeDynamicElementAtFieldC() {
  final List<dynamic> l = [P()];
  (l.elementAt(0) as P).a = source();
  sink((l[0] as P).b);
}

void writeDynamicElementAtListC() {
  final List<dynamic> l = [P()];
  final List<dynamic> m = [P()];
  (l.elementAt(0) as P).a = source();
  sink((m[0] as P).a);
}

void readElemDynamicElementAtF() {
  final List<dynamic> l = [P()];
  (l[0] as P).a = source();
  sink((l.elementAt(0) as P).a);
}

void _writeElementAtF<T>(List<T> l) {
  (l.elementAt(0) as P).a = source();
  sink((l[0] as P).a);
}

void writeTypeVarElementAtF() {
  _writeElementAtF<P>([P()]);
}

void _writeElementAtFieldC<T>(List<T> l) {
  (l.elementAt(0) as P).a = source();
  sink((l[0] as P).b);
}

void writeTypeVarElementAtFieldC() {
  _writeElementAtFieldC<P>([P()]);
}

void _readLast(dynamic l) {
  sink(l.last.a);
}

void _writeLast(dynamic l) {
  l.last.a = source();
}

void readParamF() {
  _readLast([P(source())]);
}

void writeParamF() {
  final l = [P()];
  _writeLast(l);
  sink(l[0].a);
}

void writeRemoveLastF() {
  final p = P();
  final List<Object> l = [p];
  (l.removeLast() as P).a = source();
  sink(p.a);
}

void writeMapRemoveF() {
  final p = P();
  final Map<String, Object> m = {'k': p};
  (m.remove('k') as P).a = source();
  sink(p.a);
}

void writeNestedF() {
  final List<List<Object>> l = [[P()]];
  (l.first.first as P).a = source();
  sink((l[0][0] as P).a);
}

void writeMapValuesFirstF() {
  final Map<String, Object> m = {'k': P()};
  (m.values.first as P).a = source();
  sink((m['k'] as P).a);
}

void writeMapValuesFirstFieldC() {
  final Map<String, Object> m = {'k': P()};
  (m.values.first as P).a = source();
  sink((m['k'] as P).b);
}
