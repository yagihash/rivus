// The places of the elements of a list literal with an `if` or a `for` element, or a spread of a local list literal (`...a`, `...?b`), the rest of a list pattern (`if (l case [_, ...var rest])`), or a Set literal (extractor/dart/lib/elemidx.dart):
// when the list stays in the function that makes it, each element has a cell of its own, and the `for` element one cell for all it
// puts. A function whose name ends in N has the finding without the note container_element_imprecision, one that ends in U has it
// (the list goes out of the function, is written after it is made, or has a shape whose places are not known), one that ends in C
// has no finding (the flow would be a false positive). (cmd/rivus/dart_litcells_test.go)
import 'lib.dart';

// --- an `if` after plain elements ---

void ifElseN(bool c) {
  final l = ['y', if (c) 'z' else source()];
  sink(l[1]);
}

void ifOtherC(bool c) {
  final l = [source(), if (c) 'y'];
  sink(l[1]);
}

// --- a `for` element: every element it puts is in one cell ---

// a later place is the cell of the `for` too
void forLaterN(List<int> xs) {
  final l = ['', for (final x in xs) source()];
  sink(l[3]);
}

void forBeforeC(List<int> xs) {
  final l = ['y', for (final x in xs) source()];
  sink(l[0]);
}

// the `for` reads a list that is one of two lists of at most one element (internal/taint/seqdart.go: fewElements)
void forInPhiN(bool c) {
  final a = source();
  final src = c && d() ? [a] : <String>[];
  final l = ['', for (final x in src) x];
  sink(l.last);
}

// one of the two lists has two elements: the order of the `for` matters
void forInPhiTwoU(bool c) {
  final a = source();
  final src = c && d() ? [a, 'b'] : <String>[];
  var r = '';
  for (final x in src) {
    r = x;
  }
  sink(r);
}

// --- shapes that keep the note ---

// the list is given to a function
void passedU(bool c) {
  final l = ['', if (c) source()];
  keep(l);
  sink(l.last);
}

// the list is captured by a closure
void capturedU(List<int> xs) {
  final l = ['', for (final x in xs) source()];
  String f() => l[2];
  sink(f());
}

// an element after a `for`
void forThenElemU(List<int> xs) {
  final l = ['', for (final x in xs) source(), 'z'];
  sink(l.last);
}

// the list is written after it is made
void writtenU(List<int> xs) {
  final l = ['', for (final x in xs) source()];
  l[0] = 'z';
  sink(l[2]);
}

// two conditional elements
void twoIfU(bool c) {
  final l = ['', if (c) 'a', if (c) source()];
  sink(l.last);
}

// an index that is not a constant reads any element
void forDynamicU(List<int> xs, int i) {
  final l = ['', for (final x in xs) source()];
  sink(l[i]);
}

// --- a spread of a local list literal: its element k is the place of the spread + k ---

void spreadN(bool c) {
  final a = [source()];
  final b = ['y'];
  final l = [...a, ...?b];
  sink(l[0]);
}

void spreadSecondN() {
  final a = ['y'];
  final b = [source()];
  final l = [...a, ...?b];
  sink(l[1]);
}

void spreadOtherC() {
  final a = [source()];
  final b = ['y'];
  final l = [...a, ...b];
  sink(l[1]);
}

void spreadThenIfN(bool c) {
  final a = ['y', source()];
  final l = [...a, if (c) 'z'];
  sink(l[1]);
}

// the list that is spread goes out of the function (or its length is not known): the elements are not told apart
void spreadEscapesU() {
  final a = [source()];
  final b = ['y'];
  keep(a);
  final l = [...a, ...b];
  sink(l[0]);
}

void spreadParamU(List<String> b) {
  final a = [source()];
  final l = [...a, ...b];
  sink(l[0]);
}

void keep(List<String> x) {}

// --- the rest of a list pattern of a list literal of known length ---

void restN() {
  final l = ['y', source()];
  if (l case [_, ...var rest]) {
    sink(rest[0]);
  }
}

void restOtherC() {
  final l = [source(), 'y'];
  if (l case [_, ...var rest]) {
    sink(rest[0]);
  }
}

void restAfterN() {
  final l = ['y', 'z', source(), 'w'];
  if (l case [_, ...var rest, _]) {
    sink(rest[1]);
  }
}

// the length is not known: the rest is a view of the list
void restParamU(bool c) {
  final l = c ? ['y', source()] : ['y', source(), 'z'];
  if (l case [_, ...var rest]) {
    sink(rest[0]);
  }
}

void restEscapesU() {
  final l = ['y', source()];
  keep(l);
  if (l case [_, ...var rest]) {
    sink(rest[0]);
  }
}

// --- the elements of a set literal ---

void setFirstN() {
  final s = <String>{source(), 'y'};
  sink(s.first);
}

void setLastN() {
  final s = <String>{'y', source()};
  sink(s.last);
}

void setEscapesU() {
  final s = <String>{'y', source()};
  for (final x in s) {
    sink(x);
  }
}

// --- a use that is not a read of a place: the cells are not made (_staysHere) ---

// a write to an element with a compound assignment
void compoundWriteU(bool c) {
  final l = [source(), if (c) 'z'];
  l[1] += 'q';
  sink(l[0]);
}

// a write to `last`
void lastWriteU(bool c) {
  final l = [source(), if (c) 'z'];
  l.last = 'q';
  sink(l[0]);
}

// the list in an interpolation
void interpolationU(bool c) {
  final l = [source(), if (c) 'z'];
  sink('$l');
}

// --- a shape that is not planned (_litCells): the elements stay any element ---

// an `if` in the `for`
void forIfU(List<int> xs, bool c) {
  final l = ['y', for (final x in xs) if (c) source()];
  sink(l[1]);
}

// an `if` that is not the last element
void ifNotLastU(bool c) {
  final l = [if (c) source(), 'y'];
  sink(l[1]);
}
