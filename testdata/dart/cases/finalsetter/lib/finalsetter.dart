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
  print(A());
}
