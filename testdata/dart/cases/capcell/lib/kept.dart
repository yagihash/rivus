// A closure that captured an object and only reads fields of it keeps the fields apart when it leaves the function that
// made it: what it hands back of one field holds nothing of another one. So does one that calls a method of it, or a
// function with it, that does no more with the object.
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

// The field is abstract: what reads it may run a getter of an implementer, which reads another field.
abstract class Source {
  abstract final String data;
}

class Computed implements Source {
  final String y;
  Computed(this.y);
  String get data => y;
}

class Stored implements Source {
  final String data;
  Stored(this.data);
}

class Wrapped {
  final Source inner;
  Wrapped(this.inner);
}

mixin Mixed {
  abstract final String data;
  String Function() reader() => () => data;
}

class UsesMixed with Mixed {
  final String y;
  UsesMixed(this.y);
  String get data => y;
}

class Plain {
  final String data;
  Plain(this.data);
}

// Fake has no field and no getter of Plain.data: noSuchMethod answers the read.
class Fake implements Plain {
  final String y;
  Fake(this.y);
  @override
  dynamic noSuchMethod(Invocation i) => y;
}

String Function() dataOf(Source s) => () => s.data;
String Function() innerDataOf(Wrapped w) => () => w.inner.data;
String Function() plainDataOf(Plain p) => () => p.data;

void abstractF() {
  sink(dataOf(Computed(source()))());
}

void storedF() {
  sink(dataOf(Stored(source()))());
}

void innerAbstractF() {
  sink(innerDataOf(Wrapped(Computed(source())))());
}

void mixinF() {
  sink(UsesMixed(source()).reader()());
}

void noSuchMethodF() {
  sink(plainDataOf(Fake(source()))());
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

void methodC() {
  sink(methodOf(Pair(source(), 'r'))());
}

void argF() {
  sink(argOf(Pair('l', source()))());
}

void argC() {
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

// The method, or the function, that the closure calls with the captured object reads a field that noSuchMethod answers,
// which is not followed as a read of another field: the object is not kept apart.
class ReadsPlain {
  final Plain inner;
  ReadsPlain(this.inner);
  String read() => inner.data;
}

String dataIn(Plain p) => p.data;

String Function() methodDataOf(ReadsPlain r) => () => r.read();
String Function() argDataOf(Plain p) => () => dataIn(p);

void openMethodF() {
  sink(methodDataOf(ReadsPlain(Fake(source())))());
}

void openArgF() {
  sink(argDataOf(Fake(source()))());
}

// A function that is kept in a field and hands back what it is given: the fields of it stay apart in the summary of the
// method that calls the field.
class Cfg {
  final String path, addr;
  Cfg(this.path, this.addr);
}

Cfg same(Cfg c) => c;

class Opener {
  late Cfg Function(Cfg) by;
  Cfg open(Cfg c) => by(c);
}

void fieldFnPathF() {
  final o = Opener();
  o.by = same;
  sink(o.open(Cfg(source(), 'a')).path);
}

void fieldFnAddrC() {
  final o = Opener();
  o.by = same;
  sink(o.open(Cfg('p', source())).path);
}
