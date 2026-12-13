// The cells of the keys of a map literal (extractor/dart/lib/elemidx.dart, `_mapCells`): when every entry of the literal has a
// different constant integer key and the map stays in the function that makes it (it is read only by `m[k]` with a constant key and
// by `if (m case {k: …})` with constant keys), each key has a cell of its own. A function whose name ends in N has the finding
// without the note container_element_imprecision, one that ends in U has it (the map is given away, is written, is read with a key
// that is not a constant, or has a key that is not a constant), one that ends in C has no finding (the flow would be a false
// positive). (cmd/rivus/dart_litcells_test.go)
import 'lib.dart';

// --- the cells that tell the keys apart ---

void patternN() {
  final m = {1: 'c10', 2: source()};
  if (m case {2: var v}) {
    sink(v);
  }
}

void patternOtherKeyC() {
  final m = {1: 'c10', 2: source()};
  if (m case {1: var v}) {
    sink(v);
  }
}

void patternTwoKeysN() {
  final m = {1: 'c10', 2: source()};
  if (m case {1: var a, 2: var b}) {
    sink(b);
  }
}

void patternInElementN(bool c) {
  final m = {0: source(), 1: 'c10'};
  final l = [if (m case {0: var v}) v];
  sink(l.first);
}

void indexReadN() {
  final m = {1: 'c10', 2: source()};
  sink(m[2]);
}

void indexReadOtherKeyC() {
  final m = {1: 'c10', 2: source()};
  sink(m[1]);
}

void indexReadParenN() {
  var m = {3: source(), 4: 'c'};
  sink(m[(3)]);
}

// --- the cells that are not made ---

// a key that is not a constant, in the literal
void literalKeyU(int k) {
  final m = {k & 1: source(), 2: ''};
  sink(m[2]);
}

// a read with a key that is not a constant
void readKeyU(int k) {
  final m = {0: source(), 1: ''};
  sink(m[k & 1]);
}

// the same key twice: the later entry writes over the first
void sameKeyU() {
  final m = {1: source(), 1: ''};
  sink(m[1]);
}

// a key that is not an int
void stringKeyU() {
  final m = {'a': source(), 'b': ''};
  sink(m['a']);
}

// a key below no cell
void bigKeyU() {
  final m = {100: source(), 101: ''};
  sink(m[100]);
}

// a write after the literal
void writeU() {
  final m = {1: 'c10', 2: 'c20'};
  m[2] = source();
  sink(m[2]);
}

// a key that is removed
void removeU() {
  final m = {1: 'c10', 2: source()};
  m.remove(1);
  sink(m[2]);
}

// the map goes into a call
void keepU() {
  final m = {1: 'c10', 2: source()};
  keepMap(m);
  sink(m[2]);
}

// the map is written in a loop
void loopWriteU(List<int> xs) {
  final m = {1: 'c10', 2: source()};
  for (final x in xs) {
    m[x] = 'y';
  }
  sink(m[2]);
}

// a map that a pattern matches with a key that is not a constant
void patternKeyU(int k) {
  final m = {1: 'c10', 2: source()};
  if (m case {2: var v}) {
    sink(v);
  }
  sink(m[k]);
}

// the variable is written over with another literal: the second map holds 'c20' under 2
void overwriteC() {
  var m = {1: 'c10', 2: source()};
  m = {1: source(), 2: 'c20'};
  sink(m[2]);
}

// a `switch` that matches the map with a map pattern
void switchPatternU() {
  final m = {1: 'c10', 2: source()};
  switch (m) {
    case {2: var v}:
      sink(v);
  }
}

void keepMap(Map<int, String> m) {}
