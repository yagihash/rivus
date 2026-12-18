// A final field and an explicit setter of the same name (valid Dart): the setter is the one function A.name=, and the value
// that a call through the supertype gives it reaches its body. (cmd/rivus/dart_finalsetter_test.go)
import 'lib.dart';

abstract class B {
  set name(String v);
}

class A implements B {
  final String name = 'a';

  @override
  set name(String v) {
    sink(v);
  }
}

mixin M {
  final String tag = 't';
  set tag(String v) {
    sink(v);
  }
}

class UsesM with M {}

// A mixin that implements (or is `on`) a type that has a setter of the same name: the supertype's setter is what the field
// and the explicit setter of the mixin override.
abstract class BT {
  set tag(String v);
}

mixin MI implements BT {
  final String tag = 't';
  @override
  set tag(String v) {
    sink(v);
  }
}

class UsesMI with MI {}

class BaseO implements BT {
  @override
  set tag(String v) {}
}

mixin MO on BaseO {
  final String tag = 't';
  @override
  set tag(String v) {
    sink(v);
  }
}

class UsesMO extends BaseO with MO {}

void viaMixinImplementsF() {
  final BT b = UsesMI();
  b.tag = source();
}

void viaMixinOnF() {
  final BaseO b = UsesMO();
  b.tag = source();
}

void viaSuperF() {
  final B b = A();
  b.name = source();
}

void viaMixinF() {
  UsesM().tag = source();
}

void main() {
  viaSuperF();
  viaMixinF();
  viaMixinImplementsF();
  viaMixinOnF();
  print(A());
}
