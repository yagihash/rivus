// A closure that captured an object and only reads fields of it keeps the fields apart when it leaves the function that
// made it: what it hands back of one field holds nothing of another one.
//
// A closure that does anything else with the object puts all that the object holds in one place
// (internal/taint/capfields.go says why). The functions whose names end in KnownC are the false positives that are left so.

import 'lib.dart';

class Box {
  String s = '';
}

class Pair {
  final String left, right;
  final Box box = Box();
  Pair(this.left, this.right);
  String pick() => right;
}

class Readers {
  final String Function() left, right;
  Readers(this.left, this.right);
}

String Function() rightOf(Pair p) => () => p.right;
Readers readersOf(Pair p) => Readers(() => p.left, () => p.right);

// The variable is assigned again, so the closure captures it by reference.
String Function() byRefRightOf(Pair p) {
  var q = p;
  final f = () => q.right;
  q = p;
  return f;
}

String rightIn(Pair p) => p.right;

Pair Function() pairOf(Pair p) => () => p;
String Function() methodOf(Pair p) => () => p.pick();
String Function() argOf(Pair p) => () => rightIn(p);
String Function() writingOf(Pair p) => () {
  p.box.s = 'x';
  return p.right;
};
String Function() Function() nestedRightOf(Pair p) => () => () => p.right;

// `x` of a dynamic value is a getter that reads `y`.
class Named {
  final String y;
  Named(this.y);
  String get x => y;
}

class Holder {
  final dynamic held;
  Holder(this.held);
}

String Function() dynamicOf(dynamic a) => () => a.x as String;
String Function() heldOf(Holder h) => () => h.held.x as String;
dynamic Function() heldItselfOf(Holder h) => () => h.held;

void dynamicF() {
  sink(dynamicOf(Named(source()))());
}

void heldF() {
  sink(heldOf(Holder(Named(source())))());
}

void heldItselfF() {
  sink((heldItselfOf(Holder(Named(source())))() as dynamic).x as String);
}

void keptRightF() {
  sink(rightOf(Pair('l', source()))());
}

void keptLeftC() {
  sink(rightOf(Pair(source(), 'r'))());
}

void keptTwoF() {
  sink(readersOf(Pair(source(), 'r')).left());
}

void keptTwoC() {
  sink(readersOf(Pair(source(), 'r')).right());
}

void keptByRefF() {
  sink(byRefRightOf(Pair('l', source()))());
}

void keptByRefC() {
  sink(byRefRightOf(Pair(source(), 'r'))());
}

void wholeF() {
  sink(pairOf(Pair(source(), 'r'))().left);
}

void wholeKnownC() {
  sink(pairOf(Pair(source(), 'r'))().right);
}

void methodF() {
  sink(methodOf(Pair('l', source()))());
}

void methodKnownC() {
  sink(methodOf(Pair(source(), 'r'))());
}

void argF() {
  sink(argOf(Pair('l', source()))());
}

void argKnownC() {
  sink(argOf(Pair(source(), 'r'))());
}

void writingF() {
  sink(writingOf(Pair('l', source()))());
}

void writingKnownC() {
  sink(writingOf(Pair(source(), 'r'))());
}

void nestedF() {
  sink(nestedRightOf(Pair('l', source()))()());
}

void nestedKnownC() {
  sink(nestedRightOf(Pair(source(), 'r'))()());
}
