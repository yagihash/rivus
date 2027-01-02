// A method called on a value read from a field of an object. Each scenario function passes a source to such a call:
// one whose name ends in C can only run A there; one that ends in F may run B too.
import 'lib.dart';

abstract class Out {
  void put(String s);
}

class A implements Out {
  @override
  void put(String s) {
    sink(s);
  }
}

class B implements Out {
  @override
  void put(String s) {
    sink(s);
  }
}

class X {
  Out out;
  X(this.out);
  void add(String s) {
    out.put(s);
  }

  void reset() {
    out = B();
  }
}

X make(Out o) => X(o);

void forward(X x, String s) {
  x.add(s);
}

void other() {
  X(B()).add('k');
}

void literalC() {
  final a = X(A());
  a.add(source());
}

void factoryC() {
  make(B()).add('k');
  final a = make(A());
  a.add(source());
}

void setterC() {
  final a = X(B());
  final b = X(A());
  a.add('k');
  b.out = A();
  b.add(source());
}

void passedOnC() {
  final a = X(A());
  forward(a, source());
}

void writtenTwiceF() {
  final a = X(A());
  a.out = B();
  a.add(source());
}

void writtenByCalleeF() {
  final a = X(A());
  a.reset();
  a.add(source());
}

void writtenByCascadeF() {
  final a = X(A())..reset();
  a.add(source());
}

void writtenThroughListF() {
  final a = X(A());
  final all = [a];
  all[0].out = B();
  a.add(source());
}

void writtenThroughDynamicF() {
  final a = X(A());
  final dynamic d = a;
  d.out = B();
  a.add(source());
}

class Y extends X {
  Y() : super(A());
  void swap() {
    out = B();
  }
}

void writtenByHeirF() {
  final a = Y();
  a.swap();
  a.add(source());
}

void run() {
  other();
  literalC();
  factoryC();
  setterC();
  passedOnC();
  writtenTwiceF();
  writtenByCalleeF();
  writtenByCascadeF();
  writtenThroughListF();
  writtenThroughDynamicF();
  writtenByHeirF();
}
