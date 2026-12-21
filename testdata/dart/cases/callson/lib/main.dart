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
