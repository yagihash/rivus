// A field of an element that was taken out of a list, a set or a map that a caller filled: every way that hands the
// element out gives the object, so its field has what the caller put there. A function whose name ends in F has a flow
// that is found, C has none, X has none but one is reported, with a note that says why it may be wrong, and P has one that goes through aliasing and says so.
// (cmd/rivus/dart_elemfield_test.go)
import 'lib.dart';

class O {
  O(this.a, this.b);
  String a;
  final String b;
}

void forInF(List<O> l) {
  for (final e in l) {
    sink(e.a);
  }
}

void forInC(List<O> l) {
  for (final e in l) {
    sink(e.b);
  }
}

void iteratorF(List<O> l) {
  final it = l.iterator;
  while (it.moveNext()) {
    sink(it.current.a);
  }
}

void setForInF(Set<O> l) {
  for (final e in l) {
    sink(e.a);
  }
}

void setLookupF(Set<O> l, O o) {
  sink(l.lookup(o)!.a);
}

void entriesF(Map<String, String> m) {
  for (final e in m.entries) {
    sink(e.value);
  }
}

void firstF(List<O> l) {
  sink(l.first.a);
}

void firstC(List<O> l) {
  sink(l.first.b);
}

void lastF(List<O> l) {
  sink(l.last.a);
}

void singleF(List<O> l) {
  sink(l.single.a);
}

void elementAtF(List<O> l) {
  sink(l.elementAt(0).a);
}

void firstWhereF(List<O> l) {
  sink(l.firstWhere((x) => true).a);
}

void whereFirstF(List<O> l) {
  sink(l.where((x) => true).first.a);
}

void mapValuesF(Map<String, O> m) {
  sink(m.values.first.a);
}

void mapRemoveF(Map<String, O> m) {
  sink(m.remove('k')!.a);
}

void removeAtF(List<O> l) {
  sink(l.removeAt(0).a);
}

void removeLastF(List<O> l) {
  sink(l.removeLast().a);
}

void nestedF(List<List<O>> l) {
  sink(l.first.first.a);
}

// a write through the element that was taken out reaches the list of the caller
void write(List<O> l) {
  l.first.a = source();
}

void writtenF() {
  final l = [O('', '')];
  write(l);
  sink(l[0].a);
}

// the positions of the elements of a list are not told apart: a write through the last one is read at the first too,
// with a note that says so
void writeLast(List<O> l) {
  l.last.a = source();
}

void writtenOtherX() {
  final l = [O('', ''), O('', '')];
  writeLast(l);
  sink(l[0].a);
}

// the field that was never tainted of an element that is taken out of a list of this function
void removeLastOtherC() {
  final l = [O(source(), '')];
  sink(l.removeLast().b);
}

void removeAtOtherC() {
  final l = [O(source(), '')];
  sink(l.removeAt(0).b);
}

// a write through an element that a call handed out is read through the name that it was put in with: by aliasing
void aliasLastP() {
  final x = O('', ''), y = O('', '');
  final l = [x, y];
  l.last.a = source();
  sink(x.a);
}

void aliasRemoveLastP() {
  final x = O('', ''), y = O('', '');
  final l = [x, y];
  l.removeLast().a = source();
  sink(x.a);
}

void aliasRemoveAtP() {
  final x = O('', ''), y = O('', '');
  final l = [x, y];
  l.removeAt(1).a = source();
  sink(x.a);
}

void emptyC() {
  sink(<O>[].first.a);
}

void main() {
  forInF([O(source(), '')]);
  forInC([O(source(), '')]);
  iteratorF([O(source(), '')]);
  setForInF({O(source(), '')});
  setLookupF({O(source(), '')}, O('', ''));
  entriesF({'k': source()});
  firstF([O(source(), '')]);
  firstC([O(source(), '')]);
  lastF([O(source(), '')]);
  singleF([O(source(), '')]);
  elementAtF([O(source(), '')]);
  firstWhereF([O(source(), '')]);
  whereFirstF([O(source(), '')]);
  mapValuesF({'k': O(source(), '')});
  mapRemoveF({'k': O(source(), '')});
  removeAtF([O(source(), '')]);
  removeLastF([O(source(), '')]);
  removeLastOtherC();
  removeAtOtherC();
  aliasLastP();
  aliasRemoveLastP();
  aliasRemoveAtP();
  nestedF([
    [O(source(), '')]
  ]);
}
