// The index of a list and the key of a map that the code fixes before it runs (extractor/dart/lib/constint.dart): an integer literal,
// a `const` variable, a local variable that is given one such value where it is declared and is never written again, and
// `- ~ + - * ~/ % & | ^ << >>` of them. Each such place is a cell of its own, as the literal `1` is. A function whose name ends in N has
// the finding without the note container_element_imprecision, one that ends in U has it (the index or the key is not fixed: it is
// written again, comes from a parameter or a call, or is read by a closure that writes it), one that ends in C has no finding (the
// flow would be a false positive). (cmd/rivus/dart_litcells_test.go)
import 'lib.dart';

const one = 1;
const two = one + 1;

// --- a list read at a place that is fixed ---

void listFinalN() {
  final k = 1;
  final l = ['y', source()];
  sink(l[k]);
}

void listFinalOtherC() {
  final k = 0;
  final l = ['y', source()];
  sink(l[k]);
}

void listArithN() {
  final k = 21;
  final l = ['y', source()];
  sink(l[k & 1]);
}

void listArithOtherC() {
  final k = 20;
  final l = ['y', source()];
  sink(l[k & 1]);
}

void listShiftN() {
  final l = ['y', 'z', source()];
  sink(l[(1 << 1)]);
}

void listConstN() {
  final l = ['y', source()];
  sink(l[one]);
}

void listConstOtherC() {
  final l = [source(), 'y', 'z'];
  sink(l[two]);
}

void listNeverWrittenVarN() {
  var k = 1;
  final l = ['y', source()];
  sink(l[k]);
}

void listNegatedN() {
  final k = -1;
  final l = ['y', source()];
  sink(l[-k]);
}

// a store at a fixed place and a read at another fixed place
void listStoreN() {
  final k = 1;
  final l = ['y', 'z'];
  l[k] = source();
  sink(l[1]);
}

void listStoreOtherC() {
  final k = 1;
  final l = ['y', 'z'];
  l[k] = source();
  sink(l[0]);
}

// --- a list read at a place that is not fixed: any element, and the note stays ---

void listAssignedAgainU() {
  var k = 0;
  k = 1;
  final l = ['y', source()];
  sink(l[k]);
}

void listIncrementedU() {
  var k = 0;
  k++;
  final l = ['y', source()];
  sink(l[k]);
}

void listCompoundU() {
  var k = 0;
  k += 1;
  final l = ['y', source()];
  sink(l[k]);
}

void listParamU(int k) {
  final l = ['y', source()];
  sink(l[k]);
}

void listCallU() {
  final l = ['y', source()];
  sink(l[d() ? 1 : 0]);
}

void listClosureWritesU() {
  var k = 1;
  void bump() {
    k = 0;
  }
  bump();
  final l = ['y', source()];
  sink(l[k]);
}

void listPatternWritesU() {
  var k = 1;
  int j;
  (k, j) = (0, 1);
  final l = ['y', source()];
  sink(l[k]);
}

void listForInWritesU(List<int> xs) {
  var k = 1;
  for (k in xs) {}
  final l = ['y', source()];
  sink(l[k]);
}

void listDivZeroU() {
  final l = ['y', source()];
  sink(l[1 ~/ (one - 1)]);
}

// --- a map read at a key that is fixed ---

void mapKeyN() {
  final k = 2;
  final m = {1: 'y', k: source()};
  sink(m[k]);
}

void mapKeyOtherC() {
  final k = 2;
  final m = {1: 'y', k: source()};
  sink(m[k - 1]);
}

void mapKeyArithN() {
  final k = 20;
  final m = {k & 1: 'y', 2: source()};
  sink(m[1 + 1]);
}

void mapKeyArithOtherC() {
  final k = 20;
  final m = {k & 1: source(), 2: 'y'};
  sink(m[2]);
}

void mapPatternKeyN() {
  final k = 2;
  final m = {1: 'y', k: source()};
  if (m case {2: var v}) {
    sink(v);
  }
}

// --- a map read at a key that is not fixed ---

void mapKeyParamU(int k) {
  final m = {1: 'y', 2: source()};
  sink(m[k]);
}

void mapKeyAssignedU() {
  var k = 1;
  k = 2;
  final m = {1: 'y', 2: source()};
  sink(m[k]);
}

// two entries whose keys fold to the same number have no place of their own
void mapKeysCollideU() {
  final k = 1;
  final m = {k: 'y', 1: source()};
  sink(m[1]);
}
