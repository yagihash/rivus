import 'dart:collection';

import 'package:dep/dep.dart';

import 'lib.dart';

// What the `toString` of an interpolated value returns is part of the string (the B direction of an implicit call): a function that
// ends in Y has a finding, one that ends in N has none.

class Src {
  @override
  String toString() => source();
}

class Clean {
  @override
  String toString() => 'clean';
}

void returnedY() {
  sink('x ${Src()}');
}

void returnedN() {
  sink('x ${Clean()}');
}

class Holder {
  Holder(this.v);
  final String v;
  @override
  String toString() => v;
}

// heldY: the string comes from a field that the constructor was given, not from a call in toString; it is
// the value held by the object that is part of the string.
void heldY() {
  sink('x ${Holder(source())}');
}

// From here: a value is in the string beside what `toString` returns unless that is surely all that is printed.

class Two {
  Two(this.v, this.w);
  final String v;
  final String w;
  @override
  String toString() => v;
}

void keptFieldY() {
  sink('x ${Two(source(), 'k')}');
}

void otherFieldN() {
  sink('x ${Two('k', source())}');
}

void otherFieldAloneN() {
  sink('${Two('k', source())}');
}

void nullableKeptY(bool b) {
  final Two? t = b ? Two(source(), 'k') : null;
  sink('x $t');
}

void nullableN(bool b) {
  final Two? t = b ? Two('k', source()) : null;
  sink('x $t');
}

// no toString anywhere: `Instance of 'Plain'`
class Plain {
  Plain(this.f);
  final String f;
}

void noOverrideN() {
  sink('${Plain(source())}');
}

void noOverrideTextN() {
  sink('a${Plain(source())}');
}

abstract class Shape {
  @override
  String toString() => 'shape';
}

class Square extends Shape {
  Square(this.f);
  final String f;
}

void inheritedN() {
  final Shape s = Square(source());
  sink('$s');
}

// The whole object is the source: the method reads a field of it, or does not.
void sourceObjectY() {
  sink('${readsSource()}');
}

void sourceObjectN() {
  sink('${constantSource()}');
}

// An abstract class that nothing read makes a value of: what prints is not read.
abstract class Lone {}

Lone loneSource() => throw 'x';

void loneSourceY() {
  sink('${loneSource()}');
}

// The static type says nothing of the class.
void objectY() {
  final Object o = Two(source(), 'k');
  sink('$o');
}

void dynamicY() {
  final dynamic o = Two(source(), 'k');
  sink('$o');
}

// A class of the SDK prints what it holds.
class Items extends ListBase<String> {
  Items(this.f);
  final String f;
  @override
  int get length => 1;
  @override
  set length(int n) {}
  @override
  String operator [](int i) => f;
  @override
  void operator []=(int i, String v) {}
  @override
  String toString() => 'items ${super.toString()}';
}

void superSdkY() {
  sink('${Items(source())}');
}

class Answers {
  Answers(this.f);
  final String f;
  @override
  noSuchMethod(Invocation i) => f;
  @override
  String toString() => noSuchMethod(Invocation.method(#print, const [])) as String;
}

void noSuchMethodY() {
  sink('${Answers(source())}');
}

class Native {
  Native(this.f);
  final String f;
  @override
  external String toString();
}

void externalY() {
  sink('${Native(source())}');
}

extension type Name(String s) {}

void extensionTypeY() {
  sink('${Name(source())}');
}

abstract class Named {}

enum Color implements Named { red }

class Label implements Named {
  Label(this.f);
  final String f;
}

void enumSubtypeY(bool b) {
  final Named n = b ? Color.red : Label(source());
  sink('$n');
}

// A class of a dependency, and one of the project that takes its toString from it. These print no source here, but a
// subclass that is not read may, so the value stays in the string.
void dependencyY() {
  sink('${Ext(source())}');
}

class FromExt extends Ext {
  FromExt(super.f);
}

void inheritsDependencyY() {
  sink('${FromExt(source())}');
}

class Calls extends Ext {
  Calls(super.f);
  @override
  String toString() => 'calls ${super.toString()}';
}

void superDependencyY() {
  sink('${Calls(source())}');
}

void bareDependencyY() {
  sink('${Bare(source())}');
}
