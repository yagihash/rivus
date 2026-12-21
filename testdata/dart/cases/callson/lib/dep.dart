// The libraries that call a method of an object they are given: what they call is said by rules.yaml.
abstract class Visitor {
  void visitLit(LitImpl n);
  void visitNum(Num n);
}

abstract class Node {
  void accept(Visitor v);
}

class LitImpl implements Node {
  String value;
  LitImpl(this.value);

  @override
  void accept(Visitor v) {}
}

class Num implements Node {
  String value;
  Num(this.value);

  @override
  void accept(Visitor v) {}
}

class ExtImpl {
  String value;
  ExtImpl(this.value);

  void accept(Visitor v) {}
}

abstract class ShapeVisitor {
  void visitCircleImpl(CircleImpl s);
}

class CircleImpl {
  String value;
  CircleImpl(this.value);

  void accept(ShapeVisitor v) {}
}

void validate(Object? v) {}

abstract class Hook {
  void processHook(String cmd);
}

class Client {
  void addHook(Hook h) {}
}
