// An object that a member hands out of the values or the entries of a map is the object that the map holds: a write through it is
// read by the key of the map. A function whose name ends in F has a finding, one that ends in C has none.
import 'lib.dart';

class O {
  String name;
  String tag;
  O(this.name, this.tag);
}

Map<String, O> _make() => {'a': O('x', 'y')};
O _pick(Map<String, O> m) => m.values.first;
void _writeLast(Map<String, O> m) {
  m.values.last.name = source();
}

void _write(O o) {
  o.name = source();
}

void firstF() {
  final m = _make();
  m.values.first.name = source();
  sink(m['a']!.name);
}

void lastF() {
  final m = _make();
  m.values.last.name = source();
  sink(m['a']!.name);
}

void singleF() {
  final m = _make();
  m.values.single.name = source();
  sink(m['a']!.name);
}

void elementAtF() {
  final m = _make();
  m.values.elementAt(0).name = source();
  sink(m['a']!.name);
}

void firstWhereF() {
  final m = _make();
  m.values.firstWhere((o) => true).name = source();
  sink(m['a']!.name);
}

void lastWhereF() {
  final m = _make();
  m.values.lastWhere((o) => true).name = source();
  sink(m['a']!.name);
}

void singleWhereF() {
  final m = _make();
  m.values.singleWhere((o) => true).name = source();
  sink(m['a']!.name);
}

void toListF() {
  final m = _make();
  m.values.toList().first.name = source();
  sink(m['a']!.name);
}

void toSetF() {
  final m = _make();
  m.values.toSet().first.name = source();
  sink(m['a']!.name);
}

void whereF() {
  final m = _make();
  m.values.where((o) => true).first.name = source();
  sink(m['a']!.name);
}

void variableF() {
  final m = _make();
  final o = m.values.first;
  o.name = source();
  sink(m['a']!.name);
}

void listOfF() {
  final m = _make();
  List.of(m.values).first.name = source();
  sink(m['a']!.name);
}

void returnedF() {
  final m = _make();
  _pick(m).name = source();
  sink(m['a']!.name);
}

void writtenByCalleeF() {
  final m = _make();
  _writeLast(m);
  sink(m['a']!.name);
}

void argumentF() {
  final m = _make();
  _write(m.values.first);
  sink(m['a']!.name);
}

void entryF() {
  final m = _make();
  m.entries.first.value.name = source();
  sink(m['a']!.name);
}

void entryWhereF() {
  final m = _make();
  m.entries.firstWhere((e) => true).value.name = source();
  sink(m['a']!.name);
}

void otherFieldC() {
  final m = _make();
  m.values.first.name = source();
  sink(m['a']!.tag);
}

void entryOtherFieldC() {
  final m = _make();
  m.entries.first.value.name = source();
  sink(m['a']!.tag);
}

void otherMapC() {
  final m = _make();
  final n = _make();
  m.values.first.name = source();
  sink(n['a']!.name);
}

void newObjectC() {
  final m = _make();
  m.values.map((o) => O(o.name, o.tag)).first.name = source();
  sink(m['a']!.name);
}

void listValueF() {
  final m = {'a': <String>[]};
  m.values.first.add(source());
  sink(m['a']![0]);
}

void listElementF() {
  final l = [O('x', 'y')];
  l.first.name = source();
  sink(l[0].name);
}

void keyC() {
  final m = {source(): <String>['x']};
  sink(m.values.first[0]);
}
