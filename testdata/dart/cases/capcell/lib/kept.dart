// A closure that captured an object and leaves the function that made it keeps the fields of the object apart: what it
// hands back of one field holds nothing of another one.

import 'lib.dart';

class Pair {
  final String left, right;
  Pair(this.left, this.right);
}

String Function() rightOf(Pair p) => () => p.right;
Pair Function() pairOf(Pair p) => () => p;
String Function() Function() rightOfTwice(Pair p) => () => () => p.right;

class Reader {
  final String Function() read;
  Reader(this.read);
}

Reader readerOf(Pair p) => Reader(() => p.right);

String applyReader(String Function() f) => f();

void keptRightF() {
  sink(rightOf(Pair('l', source()))());
}

void keptLeftC() {
  sink(rightOf(Pair(source(), 'r'))());
}

void keptPairF() {
  sink(pairOf(Pair(source(), 'r'))().left);
}

void keptPairC() {
  sink(pairOf(Pair(source(), 'r'))().right);
}

void keptTwiceF() {
  sink(rightOfTwice(Pair('l', source()))()());
}

void keptTwiceC() {
  sink(rightOfTwice(Pair(source(), 'r'))()());
}

void keptHolderF() {
  sink(readerOf(Pair('l', source())).read());
}

void keptHolderC() {
  sink(readerOf(Pair(source(), 'r')).read());
}

void keptArgF() {
  final p = Pair('l', source());
  sink(applyReader(() => p.right));
}

void keptArgC() {
  final p = Pair(source(), 'r');
  sink(applyReader(() => p.right));
}
