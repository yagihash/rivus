// Each function that is named after the method it must reach has one flow, which only the row of the library can
// follow.
import 'dep.dart';
import 'lib.dart';

class Printer implements Visitor {
  @override
  void visitLit(LitImpl n) {
    sink(n.value);
  }

  @override
  void visitNum(Num n) {
    sink(n.value);
  }
}

// Stripped reaches visitLit: LitImpl without the suffix.
void stripped() {
  final n = LitImpl(source());
  n.accept(Printer());
}

// Unsuffixed reaches visitNum.
void unsuffixed() {
  final n = Num(source());
  n.accept(Printer());
}

// Dynamic reaches the methods of each node through the interface.
void dynamicNode(Visitor v) {
  Node n = LitImpl(source());
  n.accept(v);
}

// Missing calls a node that no method of the visitor is named after.
void missing() {
  final n = ExtImpl(source());
  n.accept(Printer());
}

class Shapes implements ShapeVisitor {
  @override
  void visitCircleImpl(CircleImpl s) {
    sink(s.value);
  }
}

// Whole reaches visitCircleImpl: the rule takes no suffix away.
void whole() {
  final s = CircleImpl(source());
  s.accept(Shapes());
}

class Money {
  String note;
  Money(this.note);

  Object? validatorValue() {
    sink(note);
    return null;
  }
}

// Validated reaches validatorValue of the value it gives.
void validated() {
  validate(Money(source()));
}

class Plain {
  String note;
  Plain(this.note);
}

// NoValue gives a value that has no validatorValue.
void noValue() {
  validate(Plain(source()));
}

class Logger implements Hook {
  String prefix;
  Logger(this.prefix);

  @override
  void processHook(String cmd) {
    sink(prefix);
  }
}

// Hooked reaches processHook of the hook it adds.
void hooked(Client c) {
  c.addHook(Logger(source()));
}

void register(Client c, Hook h) {
  c.addHook(h);
}

// Registered reaches processHook through a parameter of the abstract type.
void registered(Client c) {
  register(c, Logger(source()));
}

class Base {
  String note;
  Base(this.note);

  Object? validatorValue() => null;
}

mixin Checked on Base {
  @override
  Object? validatorValue() {
    sink(note);
    return null;
  }
}

class Mixed extends Base with Checked {
  Mixed(super.note);
}

// mixedIn reaches the validatorValue of the mixin, which takes the place of the one of the superclass.
void mixedIn() {
  validate(Mixed(source()));
}

class Grand {
  String note;
  Grand(this.note);

  Object? validatorValue() {
    sink(note);
    return null;
  }
}

class Middle extends Grand {
  Middle(super.note);
}

class Validatable {
  Object? validatorValue() => null;
}

class Child extends Middle implements Validatable {
  Child(super.note);
}

// inherited reaches the validatorValue that comes down the superclasses, past an interface that declares one.
void inherited() {
  validate(Child(source()));
}

class Shape {
  String note;
  Shape(this.note);
}

mixin Sized on Shape {
  Object? validatorValue() {
    sink(note);
    return null;
  }
}

class Square extends Shape with Sized {
  Square(super.note);
}

void check(Shape s) {
  validate(s);
}

// throughSubtype reaches the validatorValue that a subtype of the parameter's class gets from a mixin.
void throughSubtype() {
  check(Square(source()));
}
