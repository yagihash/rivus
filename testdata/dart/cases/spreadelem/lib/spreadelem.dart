// A spread puts the elements of the spread collection into the new one, one by one: a field of an element is read at the same
// depth as before the spread. A function whose name ends in F has the flow in the code; one that ends in C has none.
// (cmd/rivus/dart_spreadelem_test.go)
import 'lib.dart';

class Entry {
  String key;
  String val;
  Entry(this.key, this.val);
}

List<Entry> mk() => <Entry>[Entry(source(), 'v')];
List<Entry> mkClean() => <Entry>[Entry('k', 'v')];
List<Entry>? mkNull() => <Entry>[Entry(source(), 'v')];

void listF() {
  final o = [...mk()];
  sink(o[0].key);
}

void listOtherFieldC() {
  final o = [...mk()];
  sink(o[0].val);
}

void listCleanC() {
  final o = [...mkClean()];
  sink(o[0].key);
}

void listLoopF() {
  for (final e in [...mk()]) {
    sink(e.key);
  }
}

void listMoreF() {
  final o = [Entry('k', 'v'), ...mk()];
  sink(o[1].key);
}

void listTwiceF() {
  final a = [...mk()];
  final o = [...a];
  sink(o.first.key);
}

void nullAwareF() {
  final o = [...?mkNull()];
  sink(o[0].key);
}

void literalF() {
  final o = [...[Entry(source(), 'v')]];
  sink(o[0].key);
}

void literalC() {
  final o = [...[Entry('k', source())]];
  sink(o[0].key);
}

void localLiteralF() {
  final a = [Entry(source(), 'v')];
  final o = [...a];
  sink(o[0].key);
}

void setF() {
  final s = {...mk()};
  sink(s.first.key);
}

void setOfSetF() {
  final a = <Entry>{Entry(source(), 'v')};
  final s = <Entry>{...a};
  sink(s.first.key);
}

void setOfSetCleanC() {
  final a = <Entry>{Entry('k', 'v')};
  final s = <Entry>{...a};
  sink(s.first.key);
}

// what is written through the copy is seen through the list it was copied from: the elements are the same objects
void writeThroughF() {
  final a = mkClean();
  final o = [...a];
  o[0].key = source();
  sink(a[0].key);
}

Map<String, Entry> mkMap() => <String, Entry>{'a': Entry(source(), 'v')};

void mapF() {
  final o = {...mkMap()};
  sink(o['a']!.key);
}

void mapNullAwareF() {
  Map<String, Entry>? m = mkMap();
  final o = {...?m};
  sink(o['a']!.key);
}

Map<String, Entry> mkCleanMap() => <String, Entry>{'a': Entry('k', 'v')};

void mapCleanC() {
  final o = {...mkCleanMap()};
  sink(o['a']!.key);
}

void mapValuesListF() {
  final o = [...mkMap().values];
  sink(o[0].key);
}

// an iterable of the code: the spread asks its iterator
class OneIterator implements Iterator<Entry> {
  var _done = false;
  @override
  Entry get current => Entry(source(), 'v');
  @override
  bool moveNext() {
    final r = !_done;
    _done = true;
    return r;
  }
}

class One extends Iterable<Entry> {
  @override
  Iterator<Entry> get iterator => OneIterator();
}

void iterableF() {
  final o = [...One()];
  sink(o[0].key);
}

void stringsF() {
  final a = <String>[source()];
  final o = [...a];
  sink(o[0]);
}

void stringsC() {
  final a = <String>['k'];
  final o = [...a];
  sink(o[0]);
}

// the type of the spread value is not known: the value itself is still copied (a field of an element of unknown type is not
// read back, spread or not)
void dynamicSpreadF() {
  final dynamic a = <String>[source()];
  final o = [...a];
  sink(o[0]);
}

void dynamicSpreadC() {
  final dynamic a = mkClean();
  final o = [...a];
  sink(o[0].key);
}

// an element that is read by a place other than the first, by a loop and after the list is given away
void otherPlaceF() {
  final o = [...mkMap().values];
  sink(o[1].key);
}

void mapValuesLoopF() {
  for (final e in [...mkMap().values]) {
    sink(e.key);
  }
}
