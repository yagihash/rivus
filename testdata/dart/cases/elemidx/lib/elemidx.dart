// Elements of a list that an index names by a constant are told apart (ir.Instr.Index of an index_load and an index_store):
// `l[0]` and `l[1]` are cells of their own. A function whose name ends in F has a finding, one that ends in C has none
// (the flow would be a false positive). A flow through a call that moves the elements (insert, removeAt, sort) must stay.
// (cmd/rivus/dart_elemidx_test.go)
import 'lib.dart';

// a literal: the element that holds the source is read, the other is not
void literalReadF() {
  final l = [source(), 'y'];
  sink(l[0]);
}

void literalOtherC() {
  final l = [source(), 'y'];
  sink(l[1]);
}

void literalSecondF() {
  final l = ['y', source()];
  sink(l[1]);
}

// a write
void storeReadF() {
  final l = ['a', 'b'];
  l[0] = source();
  sink(l[0]);
}

void storeOtherC() {
  final l = ['a', 'b'];
  l[0] = source();
  sink(l[1]);
}

// an index that is not a constant is any element
void dynamicF(int i) {
  final l = [source(), 'y'];
  sink(l[i]);
}

void dynamicStoreF(int i) {
  final l = ['a', 'b'];
  l[i] = source();
  sink(l[0]);
}

// a spread or an `if` moves the places: the elements are not told apart
void spreadF() {
  final l = [...[source()], 'y'];
  sink(l[1]);
}

void ifElementF(bool c) {
  final l = [if (c) 'x', source()];
  sink(l[0]);
}

// a literal of more than eight elements is one cell
void longLiteralF() {
  final l = ['a', 'b', 'c', 'd', 'e', 'f', 'g', 'h', source()];
  sink(l[0]);
}

// an index of eight or more is any element
void highIndexF() {
  final l = <String>['a', 'a', 'a', 'a', 'a', 'a', 'a', 'a', 'a', 'a'];
  l[9] = source();
  sink(l[8]);
}

// a list pattern
void patternReadF() {
  final [a, b] = [source(), 'y'];
  sink(a);
  sink(b);
}

void patternOtherC() {
  final [a, b] = [source(), 'y'];
  sink(b);
}

void patternRestF() {
  final [a, ...rest, z] = ['a', source(), 'b', 'c'];
  sink(rest);
}

// the keys of a map literal have cells of their own (internal/taint/mapkeycells.go)
void mapC() {
  final m = {'a': source()};
  sink(m['b']);
}

// a list that is changed: the elements move, so what was at one place is at another
void removeAtF() {
  final l = ['a', source()];
  l.removeAt(0);
  sink(l[0]);
}

void insertF() {
  final l = [source(), 'b'];
  l.insert(0, 'x');
  sink(l[1]);
}

void sortF() {
  final l = ['b', source()];
  l.sort();
  sink(l[0]);
}

void reverseF() {
  final l = [source(), 'b'].reversed.toList();
  sink(l[1]);
}

void addF() {
  final l = <String>[];
  l.add('a');
  l.add(source());
  sink(l[1]);
  sink(l[0]);
}

void setRangeF() {
  final l = ['a', 'b', source()];
  l.setRange(0, 2, l, 1);
  sink(l[0]);
}

void swapF() {
  final l = [source(), 'b'];
  final t = l[0];
  l[0] = l[1];
  l[1] = t;
  sink(l[0]);
}

void aliasF() {
  final l = ['a', 'b'];
  final m = l;
  m[1] = source();
  sink(l[1]);
}

void aliasOtherC() {
  final l = ['a', 'b'];
  final m = l;
  m[1] = source();
  sink(l[0]);
}

void sublistF() {
  final l = ['a', source()];
  final s = l.sublist(1);
  sink(s[0]);
}

void skipF() {
  final l = ['a', source()];
  final s = l.skip(1).toList();
  sink(s[0]);
}

void passedF() {
  final l = ['a', source()];
  take(l);
}

void take(List<String> l) {
  sink(l[1]);
}

void passedOtherC() {
  final l = ['a', source()];
  takeFirst(l);
}

void takeFirst(List<String> l) {
  sink(l[0]);
}

void removeF() {
  final l = ['a', source()];
  l.remove('a');
  sink(l[0]);
}

void removeRangeF() {
  final l = ['a', 'b', source()];
  l.removeRange(0, 2);
  sink(l[0]);
}

void insertAllF() {
  final l = [source(), 'b'];
  l.insertAll(0, ['x', 'y']);
  sink(l[2]);
}

void shuffleF() {
  final l = [source(), 'b'];
  l.shuffle();
  sink(l[1]);
}

void replaceRangeF() {
  final l = ['a', source()];
  l.replaceRange(0, 1, ['x', 'y']);
  sink(l[2]);
}

void removeWhereF() {
  final l = ['a', source()];
  l.removeWhere((e) => e == 'a');
  sink(l[0]);
}

void removeFirstF() {
  final l = <String>['a', source()];
  l.removeAt(0);
  l.removeLast();
  sink(l.first);
}

// the rest of a list pattern is the list from a later place: its element 0 is not the element 0 of the list
void restTakeF() {
  final l = ['a', source()];
  if (l case [_, ...var rest]) {
    sink(rest[0]);
  }
}

void restWholeF() {
  final l = [source(), 'b'];
  if (l case [...var rest]) {
    sink(rest[0]);
  }
}

// the call that moves the elements is in a function that is called: the caller's `[k]` is not where it was
void ins(List<String> l) => l.insert(0, 'z');
void srt(List<String> l) {
  l.sort();
}

void viaIns(List<String> l) {
  ins(l);
}

void calleeInsertF() {
  final l = [source(), 'c'];
  ins(l);
  sink(l[1]);
}

void calleeSortF() {
  final l = ['b', source()];
  srt(l);
  sink(l[0]);
}

void calleeTwiceF() {
  final l = [source(), 'c'];
  viaIns(l);
  sink(l[1]);
}

void calleeRemoveAtF() {
  final l = ['a', source()];
  (List<String> x) {
    x.removeAt(0);
  }(l);
  sink(l[0]);
}
